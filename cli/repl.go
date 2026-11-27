package cli

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/naming"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

// Session runs the same loop for both an interactive REPL and a script:
// a run is reproducible from a (seed, command file) pair.
type Session struct {
	Game *core.Game
	In   io.Reader
	// sink — where output goes. The session prints only through it: otherwise
	// full-screen mode would have to be a second output format, not a second
	// receiver.
	sink   Sink
	r      Render
	sc     *bufio.Scanner
	interp Interpreter
	// chat — chat-mode translator. Mutually exclusive with interp: two parses
	// of one phrase would mean two different answers to one input.
	chat     ChatInterpreter
	voicer   Voicer
	narrator Narrator
	// refuse — the Master's voice for world refusals. Empty means the old
	// byte-identical "cannot: …" output: a game without models must work as
	// it did before.
	refuse func(string) string
	// noted — which superstructure failures have already been reported.
	// Complaining every line would drown the game output in noise.
	noted map[string]bool
	turn  int
	// spokenTo — the last entity addressed. Conversation continues with the
	// same person: the player does not have to name them in every line.
	spokenTo store.EntityID
	// held — a turn deferred by the question "whom are you addressing?". The
	// answer COMPLETES the started intent, not starts a new one: without this,
	// the player's phrase disappeared and the named entity arrived in the engine
	// as a separate address — a live run got "you open a conversation about the
	// weather" instead of their actual question.
	held *core.Intent
	// pending — the question the game asked the player. Their next phrase is
	// the answer, and the parser must know that.
	pending string
	// world — проход воркера общего мира между ходами (ADR-0001). nil — мира
	// нет, и ходы идут как раньше.
	world func()
	// hunch — whether to show hunch hints. Off by default: live playtesting
	// showed that the hunch fires while the player is calmly exploring the world
	// — the idle-turn counter counts any turn without a find, and an examination
	// without a find is a normal examination, not being "stuck". Until the
	// "stuck" signal becomes more honest, hints are silent: an ill-timed hint
	// is worse than none, because it reads the solution aloud.
	hunch bool
	// affordances — whether to print the option set and expand numbers.
	// Off by default: scripted runs and tests compare output verbatim, and a
	// list appearing in them on its own would change the truth of each at once.
	// Enabled by the wiring in cmd/dnd — where a human is playing.
	affordances bool
	// offered — the last option set shown to the player. A number is expanded
	// against it, not recomputed: state did not change between printing and
	// input, but recomputation would make that assumption invisible.
	offered []core.Affordance
	// optionVoicer — optional Master's words for the option set.
	optionVoicer OptionVoicer
	// offeredWords — words for the shown set; empty means code labels.
	// voicedKey — fingerprint of the set for which words have already been requested.
	offeredWords []string
	voicedKey    string
	// chatShown, chatEaten — how many Master's lines the player saw and how
	// many were swallowed by core refusals. The experiment must be measured:
	// a high eaten fraction means the model confidently replies to turns the
	// world does not allow — in which case the "reply first" order is wrong.
	chatShown, chatEaten int
	// raw, llmRole, llmProposal — audit of the current turn: the player's raw
	// input and the model's proposal for it (ADR-0002). They live for exactly
	// one turn: the audit is written alongside the command, not accumulated.
	raw         string
	llmRole     string
	llmProposal string
	// auditSeq — the command of the current turn. An NPC's line arrives after
	// the apply, and it needs something to attach to. Zero means no command.
	auditSeq int
	// replaying — the journal entry the session is currently replaying. Non-nil
	// means replay: the journal is being read, not written.
	replaying *store.CommandLogEntry
	// journal — the session's action journal (ADR-0002). nil means "not
	// writing": the flag wiring lives in cmd/dnd, and a game without a journal
	// must work as it did before.
	journal *Journal
	// log — the game recording: a human-readable run transcript. nil means "not
	// writing".
	log *GameLog
	// accusing — the open accusation slot set. Non-nil while the session is
	// waiting for the next token: full-screen mode hands input one line at a
	// time and cannot wait for the next one inside a single turn.
	accusing *accusation4
}

func NewSession(g *core.Game, in io.Reader, out io.Writer) *Session {
	return &Session{Game: g, In: in, sink: TextSink{W: out}}
}

// WithSink replaces the output receiver.
func (s *Session) WithSink(k Sink) *Session {
	s.sink = k
	return s
}

// WithJournal enables the action journal: the command is written before the
// core processes it and marked applied after. Without it the session writes
// nothing.
func (s *Session) WithJournal(j *Journal) *Session {
	s.journal = j
	return s
}

// WithLog enables the game recording. Without it the session writes nothing,
// and screen output is byte-identical.
func (s *Session) WithLog(l *GameLog) *Session {
	s.log = l
	if l != nil {
		l.note = s.noteOnce
	}
	return s
}

// journalBegin writes the command before processing. A journal failure does
// not cancel the turn: reporting it is necessary, but a game that crashes
// because of its superstructure is worse than a game without one.
func (s *Session) journalBegin(in core.Intent) store.CommandLogEntry {
	return s.journalBeginForm(in, nil)
}

func (s *Session) journalBeginForm(in core.Intent, form *accusation.Form) store.CommandLogEntry {
	if s.replaying != nil {
		// Replay reads the journal, not writes it: the command is already there,
		// and a second copy would make the journal twice as long as the run.
		// The "applied" mark is set by journalApplied — which also heals an
		// interrupted turn.
		return *s.replaying
	}
	e, err := s.journal.begin(in, form, s.turn)
	if err != nil {
		s.noteOnce("journal: " + err.Error())
	}
	return e
}

// journalApplied marks the command applied after returning from the core.
func (s *Session) journalApplied(e store.CommandLogEntry) {
	if err := s.journal.commit(e); err != nil {
		s.noteOnce("journal: " + err.Error())
	}
}

// journalAudit writes the audit line for the current turn: the player's raw
// input, the model's proposal, the core's verdict. It answers the one
// question the command journal does not: what was proposed versus what was
// applied.
func (s *Session) journalAudit(verdict string) {
	if s.replaying != nil {
		// The live turn's audit is already written. A second line would say the
		// player was silent that turn — but they were not; they played it then.
		return
	}
	s.journal.audit(store.AuditEntry{
		Seq:         s.auditSeq,
		RawInput:    s.raw,
		LLMRole:     s.llmRole,
		LLMProposal: s.llmProposal,
		CoreVerdict: verdict,
	})
}

// noteProposal records what the model proposed for this input. It has no
// verdict: the core issues that, and they meet in one line later.
func (s *Session) noteProposal(role llm.Role, p llmProposal) {
	s.llmRole, s.llmProposal = string(role), p.encode()
}

// emitEvent — the single point where an event goes out. One funnel, not five
// receiver calls: the game recording must see EVERYTHING the player saw, and
// output emitted past it falls out of the recording silently — detectable only
// by what is absent.
func (s *Session) emitEvent(e Event) {
	s.sink.Emit(e)
	s.log.event(e)
}

// emit — a formatted event. The wrapper exists so that call sites change only
// the event kind, not the output mechanism.
func (s *Session) emit(kind EventKind, format string, args ...any) {
	s.emitEvent(Event{Kind: kind, Text: fmt.Sprintf(format, args...)})
}

func (s *Session) emitText(kind EventKind, text string) {
	s.emitEvent(Event{Kind: kind, Text: text})
}

// emitSpeech — direct speech with attribution. There are several places where
// someone speaks (NPC, player), and all of them must produce the same event
// format; otherwise full-screen mode would learn to identify the speaker by
// call site, not by data.
func (s *Session) emitSpeech(speaker, format string, args ...any) {
	s.emitEvent(Event{Kind: EventSpeech, Speaker: speaker, Text: fmt.Sprintf(format, args...)})
}

// WithRefusalVoice hands world refusals to the Master. The wording is not his
// to decide: the refusal text comes from the core, the Master only dresses it
// in speech — otherwise "allowed" would have a second source of truth. A voice
// that returns an empty string (model failure) means falling back to the old
// output.
func (s *Session) WithRefusalVoice(v func(string) string) *Session {
	s.refuse = v
	return s
}

// turnNotSpent — the mechanical tail of a refusal. Printed by CODE, not by
// voice: "turn not spent" is an engine fact, and giving it to prose means
// letting prose lie about it. Without it a live formulation swallows the only
// signal by which the player distinguishes a refusal from a failure.
const turnNotSpent = "  (turn not spent)\n"

// emitTurn prints the turn outcome. A refusal takes its own path: it has an
// author, and it is the only thing the game hands to the Master to rephrase.
func (s *Session) emitTurn(in core.Intent, res core.TurnResult) {
	if res.Refused {
		s.emitRefusal(res.Refusal)
		return
	}
	s.emitText(EventProse, s.r.Turn(s.Game, in, res))
}

// emitRefusal — a world refusal. One place for the whole game: refusals come
// from three commands, and divergence between them would be a bug visible in
// only one.
func (s *Session) emitRefusal(refusal string) {
	if s.refuse != nil {
		if said := strings.TrimSpace(s.refuse(refusal)); said != "" {
			s.emitEvent(Event{Kind: EventRefusal, Speaker: MasterName,
				Text: said + "\n" + turnNotSpent})
			return
		}
	}
	s.emit(EventRefusal, "cannot: %s\n", refusal)
}

// WithHunch enables hunch hints. Off by default — see the hunch field.
// WithWorld подключает слой общего мира: после каждого хода воркер
// разбирает накопленные события и решает, что из них становится фактом мира.
//
// Без него мир не живёт: события копятся в журнале и ждут.
func (s *Session) WithWorld(w func()) *Session {
	s.world = w
	return s
}

func (s *Session) WithHunch() *Session {
	s.hunch = true
	return s
}

// ChatStats — how many chat-mode lines were shown and how many were eaten by
// core refusals. Zeros mean chat mode was not active.
// WithAffordances enables the option set: printing a list each turn and
// accepting numbers alongside words.
func (s *Session) WithAffordances() *Session {
	s.affordances = true
	return s
}

// WithOptionVoicer hands option set words to the Master. A failure or a
// spending cap falls back to code labels: a list without words is worse than
// a code-label list, and a list without a model must work as it did before.
func (s *Session) WithOptionVoicer(v OptionVoicer) *Session {
	s.optionVoicer = v
	return s
}

// OfferedWords — words for the shown option set. Empty means code labels are
// being printed: the full-screen panel must see exactly what line-by-line mode
// printed.
func (s *Session) OfferedWords() []string { return s.offeredWords }

func (s *Session) ChatStats() (shown, eaten int) { return s.chatShown, s.chatEaten }

// Start prints the opening scene. Separate from Run, because there are two
// drivers: line-by-line reads stdin itself, full-screen owns its own loop.
func (s *Session) Start() {
	// Briefing — the Master's voice; the known-facts list — code output. Separated
	// for the same reason the roll does not belong to the Master: prose cannot be
	// trusted for accuracy, and the briefing is the one place where the player
	// must receive the case facts verbatim.
	if text := s.r.Briefing(s.Game); text != "" {
		s.emitText(EventProse, text)
	}
	if known := s.r.Known(s.Game); known != "" {
		s.emitText(EventSystem, known)
	}
	s.emitText(EventScene, s.r.Scene(s.Game))
	s.offerAffordances()
}

// offerAffordances prints the option set and stores it for number parsing.
// One place for all turn branches — action, probe, clarification, refusal:
// a list appearing only after some outcomes would read as a signal that the
// turn was "wrong".
func (s *Session) offerAffordances() {
	if !s.affordances {
		return
	}
	s.offered = s.Game.Affordances(s.spokenTo)
	s.offeredWords = s.voiceOptions(s.offered)
	if text := s.r.Affordances(s.Game, s.offered, s.offeredWords); text != "" {
		s.emitText(EventOptions, text)
	}
}

// voiceOptions asks the Master for words. An empty response means code labels
// — a legitimate outcome: a superstructure failure must not break the turn.
//
// Words are applied all-or-nothing. Partial application would sign a line
// under the wrong intent: a player who chose "thank" would threaten.
func (s *Session) voiceOptions(list []core.Affordance) []string {
	if s.optionVoicer == nil || len(list) == 0 {
		return nil
	}
	key := optionsKey(list)
	if key == s.voicedKey {
		return s.offeredWords
	}
	words, err := s.optionVoicer.VoiceOptions(s.turnContext(), optionsFor(s.Game, list))
	if err != nil {
		s.noteOnce("The Master named no options: " + err.Error())
		return nil
	}
	if len(words) != len(list) {
		return nil
	}
	// The key is stored only on success. Storing it earlier would cause a
	// transient network error or a spending cap to stick until the set changes
	// — and in a conversation the set changes rarely: the player would spend
	// a dozen turns with code labels because of one second-long error.
	s.voicedKey = key
	// Words are model output on untrusted input, and they account for
	// themselves separately from the parse: their own audit line for the same
	// command. noteProposal does not work here: the set is offered from
	// afterFeed/Start, already AFTER journalAudit ran for this turn, and the
	// next Feed wipes the proposal fields in its first line. As with the NPC
	// line in speak, write directly to the journal, bypassing the parse queue.
	s.journal.audit(store.AuditEntry{
		Seq:         s.auditSeq,
		RawInput:    s.raw,
		LLMRole:     string(llm.RoleOptions),
		LLMProposal: llmProposal{Options: words}.encode(),
	})
	return words
}

// Offered — the last option set shown to the player.
//
// As a structure, not text: full-screen mode draws it in its own panel and
// highlights the selected option, and parsing the printed lines for that
// would mean parsing the game's own output.
func (s *Session) Offered() []core.Affordance { return s.offered }

// chosen expands an option number. It is parsed BEFORE the structured parser:
// "3" comes out of that as an unknown action, and the free-text translator
// rejects it as meaningless — one digit does not reach two letters.
func (s *Session) chosen(line string) (core.Intent, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || !s.affordances || len(s.offered) == 0 {
		return core.Intent{}, false
	}
	if n < 1 || n > len(s.offered) {
		s.emit(EventRefusal, "there is no such option — there are %d\n", len(s.offered))
		return core.Intent{}, false
	}
	return s.offered[n-1].Intent, true
}

// chosenToken expands an option token into its intent. The server lives here:
// the token is matched against the SHOWN set for this turn, not decoded on
// faith — and the found intent still goes through applyIntent for validation.
// The client does not compose intents; it only references what was offered.
func (s *Session) chosenToken(line string) (core.Intent, bool) {
	if !s.affordances || len(s.offered) == 0 {
		return core.Intent{}, false
	}
	line = strings.TrimSpace(line)
	for _, a := range s.offered {
		if view.OptionToken(a) == line {
			return a.Intent, true
		}
	}
	return core.Intent{}, false
}

// Feed executes ONE input line and reports whether to stop. Everything that
// used to be the body of the Run loop lives here: parsing, free-text
// translation, execution, and end-state checking.
func (s *Session) Feed(line string) bool {
	s.turn++
	// Raw input is the audit truth, but NOT the replay truth: replaying text
	// through the model is not possible — a second run gives a different intent.
	// Replay takes the intent from the command journal; incident analysis takes
	// this line.
	s.raw, s.llmRole, s.llmProposal, s.auditSeq = line, "", "", 0
	s.log.turn(s.turn)
	s.log.input(line)
	if s.awaitingAccusation() {
		s.feedAccusation(line)
		return s.ended()
	}
	if s.resumeHeld(line) {
		return s.ended()
	}
	// A number and words are one application path: an intent expanded from an
	// option goes through the same applyIntent as a parsed phrase. Replay truth
	// does not depend on input method — the turn goes into the journal, and "3"
	// stays in the audit.
	if in, ok := s.chosen(line); ok {
		s.applyIntent(in)
		return s.afterFeed()
	}
	if numeric(line) {
		// Number out of range: the turn did not happen, and there is nothing
		// more to parse. Sending "9" to the model would mean paying for a typo.
		return s.afterFeed()
	}
	// An option token is the same path as a number: the client sends an opaque
	// token, the session expands it into the shown set's intent and runs it
	// through the same applyIntent. Before numbers: a digit is cheaper to
	// recognise, and tokens do not overlap with digits by shape.
	if in, ok := s.chosenToken(line); ok {
		s.applyIntent(in)
		return s.afterFeed()
	}
	cmd, err := Parse(line)
	if err != nil {
		s.interpret(line, err)
	} else if done := s.dispatch(cmd); done {
		return true
	}
	return s.afterFeed()
}

// afterFeed closes the turn: resolution first, then the option set. Printing
// the list after a solved case would offer moves in a finished game.
func (s *Session) afterFeed() bool {
	if s.ended() {
		return true
	}
	// Слой мира — между ходами. Ход уже применён, и мир переписывается под
	// сессией, а не внутри неё (ADR-0001).
	s.runWorld()
	s.offerAffordances()
	return false
}

// runWorld — проход воркера мира после хода. nil — сервер без общего мира.
func (s *Session) runWorld() {
	if s.world == nil {
		return
	}
	s.world()
}

// numeric — the string is entirely a number. Separate from chosen, because
// the questions are different: chosen answers "which option is this", and
// this one answers "is it worth looking for words at all".
func numeric(line string) bool {
	_, err := strconv.Atoi(strings.TrimSpace(line))
	return err == nil
}

// resumeHeld completes the turn deferred by "whom are you addressing?". The
// deferred turn is released unconditionally: if the player changed their mind
// and wrote something else, they must not be trapped in the question — the
// input goes through the normal path as a new turn.
func (s *Session) resumeHeld(line string) bool {
	held := s.held
	if held == nil {
		return false
	}
	s.held = nil
	id, ok := naming.Resolve(line, s.npcsHere())
	if !ok {
		return false
	}
	held.Args.Target = store.EntityID(id)
	s.execute(*held)
	return true
}

func (s *Session) Run() error {
	s.Start()
	s.sc = bufio.NewScanner(s.In)
	if s.ended() {
		return nil
	}
	for s.sc.Scan() {
		if s.Feed(s.sc.Text()) {
			return nil
		}
	}
	return s.sc.Err()
}

// ended closes the run with the resolution. A solved case already printed the
// player's speech and the aftermath; a cold case still needs to print its own
// text. Continuing after either outcome has nothing to do.
func (s *Session) ended() bool {
	if s.Game.Solved() {
		return true
	}
	if !s.Game.Stalled() {
		return false
	}
	if cold := s.Game.ColdCase(); cold != "" {
		s.emit(EventSystem, "\n%s\n", cold)
	}
	return true
}

func (s *Session) dispatch(cmd Command) bool {
	g, r := s.Game, s.r
	switch cmd.Kind {
	case CmdNone:
	case CmdQuit:
		return true
	case CmdHelp:
		s.emitText(EventSystem, r.Help())
	case CmdSurvey:
		s.emitText(EventSystem, r.Survey(g))
	case CmdFacts:
		s.emitText(EventSystem, r.Facts(g))
	case CmdState:
		s.emitText(EventSystem, r.State(g))
	case CmdItems:
		s.emitText(EventSystem, r.Items(g))
	case CmdClocks:
		s.emitText(EventSystem, r.Clocks(g))
	case CmdCompare:
		s.applyCompare(cmd.Facts)
	case CmdAccuse:
		s.startAccusation()
	case CmdRest:
		s.applyRest(cmd.Text)
	case CmdAction:
		s.applyIntentWithHint(cmd.Intent, cmd.Text)
	}
	return false
}

// afterAction — consequences of an action that cannot be expressed as a
// mutation. Movement lives here, not in the core, and this is a known seam:
// the core resolves the roll, the presentation changes the node. Extracted so
// that structured input and the free-text translator behave identically.
//
// PARTIAL in the move taxonomy — "arrived + position worsened": the player
// gets there and pays. Requiring SUCCESS would take the cost of arriving while
// not letting them arrive.
func (s *Session) afterAction(in core.Intent, res core.TurnResult) {
	s.speak(in, res)
	// The hunch kicks in when the investigation is stuck. The text is authored;
	// the moment is chosen by the engine: a hint on every turn reads the
	// solution aloud, and no hint ever is a closed console on the first session.
	//
	// The event's author is the hunch itself, not a character. Previously the
	// hint was spoken by a partner who was then held responsible for words the
	// engine chose: four of Harbour's six hints name a person or a record —
	// exactly what the guard must cut as character invention.
	if s.hunch {
		if line, ok := s.Game.Hint(); ok {
			s.emitEvent(Event{Kind: EventHunch, Speaker: HunchName,
				Text: HunchMark + line + "\n"})
		}
	}
	if in.Verb == "move_zone" && res.Res != nil && res.Res.Class >= core.OutcomePartial {
		s.Game.MoveTo(in.Args.Node)
		s.emitText(EventScene, s.r.Scene(s.Game))
	}
}

// addressee fills in the conversation partner by trying three methods from
// most reliable to most plausible: named by name, the conversation is already
// with them, they are the only one in the scene. Without an addressee the line
// goes into the air — the worst outcome, because the player cannot tell whether
// anything worked.
func (s *Session) addressee(in *core.Intent, hint string) {
	if in.Args.Target != "" || !utterance(in.Verb) {
		return
	}
	npcs := s.npcsHere()
	// A hint outside quotes is more reliable than the line itself: the player
	// names the addressee there.
	for _, source := range []string{hint, in.Args.Text} {
		if source == "" {
			continue
		}
		if id, ok := naming.Resolve(source, npcs); ok {
			in.Args.Target = store.EntityID(id)
			return
		}
	}
	if s.spokenTo != "" && containsID(npcs, string(s.spokenTo)) {
		in.Args.Target = s.spokenTo
		return
	}
	if len(npcs) == 1 {
		in.Args.Target = store.EntityID(npcs[0].ID)
	}
}

// needsAddressee reports that what was said has nobody to hear it. Then we
// must ask, not stay silent.
func (s *Session) needsAddressee(in core.Intent) bool {
	if in.Args.Target != "" || in.Args.Text == "" || !utterance(in.Verb) {
		return false
	}
	return len(s.npcsHere()) > 0
}

// utterance — does the turn carry the player's words TO someone. Previously
// ClassNone was used here, which was wrong: it includes look, and looking
// around is not an address.
//
// A non-empty Args.Text cannot be the speech signal either: the translator
// fills it for any verb, because the player's words are needed by the actor
// on examination as well as on questioning. A live run under -chat got
// "whom are you addressing?" on "Look around" — and the turn was deferred,
// meaning the examination never happened.
//
// The set is closed and small deliberately. emote is not in it: a gesture is
// shown, not spoken, and filling in the sole person present for it is a
// separate decision this list does not make.
func utterance(v core.Verb) bool { return v == "say" }

func (s *Session) npcsHere() []naming.Candidate {
	var out []naming.Candidate
	for _, e := range s.Game.DB.EntitiesAt(s.Game.Node) {
		if e.Kind == store.EntityNPC {
			out = append(out, naming.Candidate{ID: string(e.ID), Name: e.Name})
		}
	}
	return out
}

func containsID(list []naming.Candidate, id string) bool {
	for _, c := range list {
		if c.ID == id {
			return true
		}
	}
	return false
}

// remember stores the conversation partner so the next line goes to them too.
func (s *Session) remember(in core.Intent) {
	if in.Args.Target == "" {
		return
	}
	if e, ok := s.Game.DB.Entities[in.Args.Target]; ok && e.Kind == store.EntityNPC {
		s.spokenTo = in.Args.Target
	}
}

// applyCompare — comparison as a turn. Shared body for command and replay:
// two paths to one turn would diverge, and silently.
//
// Comparison reveals facts, i.e. changes state, and goes into the journal
// alongside actions: without it replay diverges from the run.
func (s *Session) applyCompare(facts []store.FactID) {
	in := core.Intent{Verb: "compare", Args: core.Args{Facts: facts}}
	entry := s.journalBegin(in)
	s.auditSeq = entry.Seq
	res := s.Game.Compare(facts[0], facts[1])
	s.journalApplied(entry)
	s.journalAudit(verdictOf(res))
	s.emitTurn(core.Intent{Verb: "compare"}, res)
}

// applyRest — rest as a turn. The length lives in Text: replay needs to know
// whether it was short or long.
func (s *Session) applyRest(text string) {
	kind := core.RestShort
	if text == "long" {
		kind = core.RestLong
	}
	if clocks := s.Game.RestPreview(kind); len(clocks) > 0 {
		s.emit(EventSystem, "a long rest will move the clocks: %v\n", clocks)
	}
	entry := s.journalBegin(core.Intent{Verb: "rest", Args: core.Args{Text: text}})
	s.auditSeq = entry.Seq
	res := s.Game.Rest(kind)
	s.journalApplied(entry)
	s.journalAudit(verdictOf(res))
	s.emitTurn(core.Intent{Verb: "rest"}, res)
}

// applyIntent — the single path through which an intent reaches the engine.
// Both a command and free text go through it: a divergence between the two
// inputs would be a bug visible in only one mode.
func (s *Session) applyIntent(in core.Intent) { s.applyIntentWithHint(in, "") }

// applyIntentWithHint accepts an addressee hint from the part of the line
// that was outside quotes: "Addressing Nils" lives exactly there.
func (s *Session) applyIntentWithHint(in core.Intent, hint string) {
	ready, ok := s.prepare(in, hint)
	if !ok {
		return
	}
	s.execute(ready)
}

// prepare brings the intent to a ready-to-execute state: actor, addressee,
// and a question to the player if the addressee cannot be found. Separated
// from execution for chat mode: there, the turn must be known to happen BEFORE
// the player sees the Master's line — and "whom are you addressing?" means it
// will not.
//
// false means the turn will not proceed: the game has something to ask.
func (s *Session) prepare(in core.Intent, hint string) (core.Intent, bool) {
	in.Actor = s.Game.Actor
	s.addressee(&in, hint)
	if s.needsAddressee(in) {
		// Asking is cheaper than staying silent: silence reads as a crash,
		// not as the absence of an addressee.
		var names []string
		for _, c := range s.npcsHere() {
			names = append(names, c.Name)
		}
		s.emit(EventPrompt, "whom are you addressing? here: %s\n", strings.Join(names, ", "))
		// The turn is deferred: the answer to the question will complete it.
		// Otherwise the said line disappears, and the player answers the game's
		// question into the void.
		s.held = &in
		return in, false
	}
	return in, true
}

// execute — the single place where an intent reaches the engine. Command,
// free text, and chat mode all go through it: a divergence between inputs
// would be a bug visible in only one mode.
func (s *Session) execute(in core.Intent) {
	s.remember(in)
	// Write before processing: the command is in the journal before the core
	// touches state. A crash between these two lines is the only case that
	// replay of the pending tail must heal.
	entry := s.journalBegin(in)
	s.auditSeq = entry.Seq
	res := s.Game.Apply(in)
	s.journalApplied(entry)
	s.journalAudit(verdictOf(res))
	if said := spokenAloud(in); said != "" && !res.Refused {
		// The player's line is shown as direct speech. Describing that they
		// "said it aloud" on every phrase reads as noise.
		s.emitSpeech(PlayerName, "%s\n", Spoken(said))
	} else {
		s.emitTurn(in, res)
	}
	s.afterAction(in, res)
}

// spokenAloud returns what the player said aloud, if that is what the turn was.
func spokenAloud(in core.Intent) string {
	if in.Verb != "say" {
		return ""
	}
	return strings.TrimSpace(in.Args.Text)
}
