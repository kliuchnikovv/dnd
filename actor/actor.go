// Package actor gives NPCs a voice: a short in-character line, as direct speech.
//
// Hard constraint, without which the component is dangerous: the line CARRIES
// NO INFORMATION. Actor receives a voice, disposition, and a list of what the party
// already knows, and must not communicate any new facts. Fact disclosure
// remains in authored text and mutations — otherwise the model starts writing into
// canon through implication, which is exactly what the architecture forbids.
//
// The package sits above the domain and is optional: without it the game works
// as before, with authored prose.
package actor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/guard"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
	"github.com/kliuchnikovv/dnd/propose"
	"github.com/kliuchnikovv/dnd/scope"
	"github.com/kliuchnikovv/dnd/store"
)

// Speaker — who is speaking. Voice is authored; disposition comes from game state.
type Speaker struct {
	ID          string
	Name        string
	Voice       string
	Disposition int
}

// Situation — the occasion for a line. No facts beyond what the party knows.
type Situation struct {
	// Verb — what the player did: address, thanks, threat.
	Verb string
	// PlayerText — the player's phrase, if they typed free text.
	PlayerText string
	// History — what has already been said in THIS conversation, oldest first.
	// A single-frame line doesn't remember the player introduced themselves a
	// turn ago, and the character sounds like an automaton regardless of the prompt.
	History []store.Exchange
	// Known — material: facts the character is allowed to reference.
	// Anything not here the character cannot disclose.
	Known []Known
	// CaseNames — names of people, things, and places in the case. NEVER goes
	// into the prompt: this is a prohibition list for the voiced fallback, not
	// material. The fallback has no one to name, and one that does is fabrication.
	CaseNames []string
	// Reveal — a fact the character is saying RIGHT NOW. This turn disclosed it,
	// and the character named by the core speaks it: the mechanical "learned"
	// receipt stays a receipt, while the player receives knowledge through voice.
	//
	// Not an expansion of material: the fact is already in Known, the party knows
	// it. This only says which piece of material must be spoken now.
	Reveal *Known
	// Setting — the case's world-building bible: customs, weather, what everyone
	// here knows anyway. The authored frame the conversation hooks into instead
	// of invention.
	Setting string
	// Life — this person's daily life: shift, habits, what they grumble about.
	Life string
	// Canon — ambient world details decided by the Master earlier. Material: the
	// character may voice these without asking again.
	Canon []store.CanonFact
	// Grants — what the Master decided RIGHT NOW, in response to the character's request.
	Grants []master.Grant
	// Refused — requests the Master declined: the world has nothing on this, or
	// it's case territory. Refusal is a valid outcome, and deflection on it is
	// livelier than a brick wall.
	Refused []string
	// MasterAnswered — the Master has already answered; the round is done. A second
	// request loops the conversation and burns the per-turn call budget.
	MasterAnswered bool
	// Frame — the authored prose of the turn: the line should follow it, not repeat it.
	Frame string
	// Talks — what the character knows and can mention in context. These are NOTES,
	// not lines: they formulate a note in their own words and only when it answers
	// what was said. Ready-made phrases the model just reads from a list, turning
	// the conversation into a briefing.
	Talks []Topic
	// Threads — unresolved business with the party: promises, debts, threats. What
	// gives a conversation continuation rather than repetition.
	Threads []string
	// Wants — what the character wants from the party today. What distinguishes them
	// from a reference: a reactive NPC only answers; a character with a want opens
	// the conversation and asks.
	Wants []string
	// KnowsSomething — the character knows something the party doesn't. They can't
	// say what exactly, but "I won't talk about this" is more honest and lively than
	// a blank "I can't say".
	KnowsSomething bool
	// MarkTold marks a topic as told. Optional: without it topics are simply not marked.
	MarkTold func(Topic)
	// TellPlace reports the place the character named as told.
	// The callback lives here, not on *Actor: that one is shared for the whole
	// process, and the field would be overwritten every turn; with two GameVoicers
	// simultaneously, the last registered would steal the target from the first.
	// Situation is assembled fresh on each turn — no shared state arises.
	// Optional: without it telling a road doesn't open a place, and the game works
	// as before.
	TellPlace func(place string)
	// Scene — the setting: location, weather, who's nearby. The character speaks
	// freely about this because it's visible to everyone.
	//
	// Without a setting in the material, deflection becomes a brick wall: they can't
	// even say "it's wet today" because rain isn't formally listed as allowed. The
	// guard used to reject such lines, leaving the character to respond with a template.
	Scene []string
	// Roads — places the road leads from here: ID and name. Material about geography,
	// not the case, and geography is visible to all. Used to build told_place
	// enumeration: the character physically cannot name a non-adjacent place.
	Roads []Known
	// State — a trusted state digest (core.StateDigest). NOT sent to generation:
	// this is material for verification, not composition. The guard compares lines
	// against it so the model can't lie about ownership, location, knowledge,
	// outcome, or time. Empty — state is not checked (guard without a digest only
	// catches case leaks, as before).
	State []string
}

// Move — the closed set of things a character can do with a line.
//
// This is not decoration but load-bearing structure. A free line with a
// "don't fabricate" prohibition fabricated farmer Olsen, the magistrate's ledger,
// and doubled guard duties twice in a row. A prohibition in the prompt doesn't hold;
// a closed set of moves leaves no room to fabricate.
type Move string

const (
	MoveDeflect      Move = "deflect"       // deflect without saying anything new
	MoveAskBack      Move = "ask_back"      // ask back, return the question
	MoveConfirmKnown Move = "confirm_known" // confirm exactly one known fact
	MoveRefuse       Move = "refuse"        // refuse
	MoveSmalltalk    Move = "smalltalk"     // empty pleasantry with no content
	MoveObserve      Move = "observe"       // comment on the visible setting
	MoveVolunteer    Move = "volunteer"     // raise own topic from the list
	MoveRaiseThread  Move = "raise_thread"  // remind about unresolved business
	MoveRaiseWant    Move = "raise_want"    // ask for something
	MoveHint         Move = "hint"          // hint that they know but won't say
)

func moves() []string {
	return []string{string(MoveDeflect), string(MoveAskBack),
		string(MoveConfirmKnown), string(MoveRefuse), string(MoveSmalltalk),
		string(MoveObserve), string(MoveVolunteer), string(MoveRaiseThread),
		string(MoveRaiseWant),
		string(MoveHint)}
}

const systemPrompt = `Ты — человек, который здесь живёт. Кто именно — сказано ниже.
Ты не роль в игре и не помощник: ты отвечаешь на то, что тебе сказали, своим
голосом. Из роли не выходишь ни при каких вопросах.

Ты знаешь ровно три вещи, и других источников у тебя нет:
1. ЧТО ЗНАЕШЬ САМ — твой быт, посёлок, его уклад и погода, твои темы, твои
   дела с этими людьми. Об этом говори свободно.
2. ЧТО УЖЕ СКАЗАНО В ЭТОМ РАЗГОВОРЕ — помни его. Не переспрашивай, как их
   зовут, если назвались; не рассказывай второй раз то, что уже рассказал.
3. ФАКТЫ ДЕЛА — их список дан отдельно. Утверждать о деле можно ТОЛЬКО то,
   что в этом списке. Ничего больше про дело ты не знаешь и знать не можешь.

Чего нет ни в одном из трёх — ты НЕ ВЫДУМЫВАЕШЬ. Ни имён, ни мест, ни чисел,
ни событий, ни учреждений. Если тебя спрашивают о том, чего у тебя нет, но
что в мире вполне могло бы быть, — впиши это в поле needs своими словами
(«кто держит ключи от весовой»), и Мастер ответит. Пока он не ответил, не
утверждай ничего: скажи, чем можешь, или спроси в ответ.

Если ты знаешь нечто, чего этим людям знать не положено, — можешь дать понять,
что знаешь, но НЕ ГОВОРИ что именно, и поставь hinting_secret.

Как говорить. Пиши ТОЛЬКО слова, которые произносишь вслух. Без ремарок, без
описаний своих действий и без тире в начале: как ты повёл себя и что вокруг —
работа Мастера, а тире ставит сама игра. «Здравствуйте. Что вам надобно?» —
да; «— Здравствуйте. — Отряхиваю воду с плаща.» — нет.

Одна-две фразы. Отвечай на сказанное: на приветствие —
приветствие, на вопрос — ответ или уклонение, на пустое — пустое. Вываливать
известное без повода нельзя: человек, который на «здравствуйте» отвечает
сводкой, звучит как автомат. Уклоняясь, оставайся человеком — поворчи, отшутись,
спроси в ответ; глухая стена из служебных слов это плохой ответ, даже когда
сказать нечего.

Отвечай на том же языке, на котором написан твой голос.`

func schemaFor(talks []Topic, roads []Known) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"line"},
		"properties": map[string]any{
			"line": map[string]any{"type": "string",
				"description": "one or two sentences: only the words aloud, without stage directions and without a dash"},
			"needs": map[string]any{"type": "array", "items": map[string]any{"type": "string"},
				"description": "what you are asked about and do not know; the Master will answer"},
			"hinting_secret": map[string]any{"type": "boolean",
				"description": "you hinted that you know something, but did not say what"},
			"topic":      topicField(talks),
			"told_place": enumOrEmptyPlaces(roads),
		},
	}
}

// enumOrEmptyPlaces — the enumeration of places the character may describe
// how to reach, plus an empty string. Empty is the common case: roads aren't
// explained every turn.
func enumOrEmptyPlaces(roads []Known) map[string]any {
	ids := []string{""}
	for _, r := range roads {
		ids = append(ids, r.ID)
	}
	return map[string]any{"type": "string", "enum": ids,
		"description": "the place you described how to reach; empty if you did not describe any"}
}

// Topic — a note about what the character knows. The identifier is needed so
// a raised topic can be verified and not raised again.
type Topic struct {
	ID   string
	Note string
}

func topicIDs(t []Topic) []string {
	out := make([]string, 0, len(t))
	for _, x := range t {
		out = append(out, x.ID)
	}
	return out
}

func topicByID(t []Topic, id string) (Topic, bool) {
	for _, x := range t {
		if x.ID == id {
			return x, true
		}
	}
	return Topic{}, false
}

func topicField(talks []Topic) map[string]any {
	f := map[string]any{"type": "string",
		"description": "the id of your topic, if you raised it"}
	if ids := topicIDs(talks); len(ids) > 0 {
		f["enum"] = ids
	}
	return f
}

// Known — a unit of material: a fact the character is allowed to reference.
type Known struct {
	ID   string
	Text string
}

func knownIDs(k []Known) []string {
	out := make([]string, 0, len(k))
	for _, x := range k {
		out = append(out, x.ID)
	}
	return out
}

// LineGuard checks a line for two gaslighting vectors: case leak and
// contradiction with established state. A separate interface because the check
// costs a call and must be disableable. Implementation is package guard,
// shared between actor and Master prose.
type LineGuard interface {
	Check(ctx context.Context, line string, material, state []string,
		req llm.Request) (guard.Verdict, error)
}

// WorldMaster — authority over the world: the only one who may decide a detail
// not present in the authored seed. Interface here because it's needed by the
// conversation protocol; implementation lives in package master.
type WorldMaster interface {
	Grant(ctx context.Context, needs []string, canon []master.CanonFact,
		w master.World, req llm.Request) ([]master.Grant, []string, error)
}

type Actor struct {
	gw    *llm.Gateway
	guard LineGuard
	// notify — where to report WHY a line became a fallback. Four different paths
	// lead to a fallback, and from outside they all produce the same phrase: a live
	// run mistook it for ignoring the question, and the cause was only found by
	// reading the code. The reason is not shown to the player — it's debugging,
	// not part of the conversation.
	notify func(reason string)
}

func New(gw *llm.Gateway) *Actor { return &Actor{gw: gw} }

// WithNotify enables messages about why a line failed.
// Optional: without it the fallback works as before, silently.
func (a *Actor) WithNotify(f func(string)) *Actor {
	a.notify = f
	return a
}

// WithGuard enables fabrication checking for lines.
func (a *Actor) WithGuard(g LineGuard) *Actor {
	a.guard = g
	return a
}

// Reply — what the actor returned. Besides the line, they may return a request
// to the Master: what they don't know, they ask, not invent.
type Reply struct {
	// Line — the spoken line, as direct speech, without formatting.
	Line string
	// Needs — what is being asked about that the character doesn't have. Only
	// the Master may answer this: the actor cannot expand the world.
	Needs []string
	// HintingSecret — the character hinted they know something without naming it.
	HintingSecret bool
	// Topic — the raised topic from the notes list. A structural hint, not
	// grammar: needed to avoid raising the same topic twice.
	Topic string
	// TellPlace — the place the character described how to reach. Schema, not
	// text parsing: inferring from the line whether they mentioned the warehouse
	// means maintaining a second unreliable parser.
	TellPlace string
}

// speak — a single model call and response parsing. No policy: no templates,
// no verification. Policy is above, in Line, and is tested separately.
func (a *Actor) speak(ctx context.Context, s Speaker, sit Situation, req llm.Request) (Reply, error) {
	act := Classify(sit.PlayerText)

	req.Role = llm.RoleActor
	req.Tier = tierFor(act)
	req.Schema = schemaJSON(sit.Talks, sit.Roads)
	req.System = systemPrompt
	req.Input = renderPrompt(s, sit, act)
	if req.MaxTokens == 0 {
		req.MaxTokens = maxTokensFor(act)
	}

	resp, err := a.gw.Do(ctx, req)
	if err != nil {
		return Reply{}, err
	}
	if strings.TrimSpace(resp.Text) == "" {
		// Empty response with full output budget spent is truncation, not model
		// silence. Calling it "line failed to parse" hides the cause: it's fixed
		// by one number, not by a prompt.
		return Reply{}, fmt.Errorf("actor: empty response, likely hit output token limit (%d tokens)",
			req.MaxTokens)
	}
	var out struct {
		Line          string   `json:"line"`
		Needs         []string `json:"needs"`
		HintingSecret bool     `json:"hinting_secret"`
		Topic         string   `json:"topic"`
		TellPlace     string   `json:"told_place"`
	}
	if err := json.Unmarshal([]byte(resp.Text), &out); err != nil {
		return Reply{}, fmt.Errorf("actor: failed to parse reply: %w", err)
	}
	return Reply{Line: clean(out.Line), Needs: out.Needs,
		HintingSecret: out.HintingSecret, Topic: out.Topic, TellPlace: out.TellPlace}, nil
}

// Line returns the spoken line without formatting. An empty string without an
// error means the character has nothing to say right now.
//
// The Master request (Needs) is currently ignored here: there's no world
// authority yet, and the character finishes with what they have.
func (a *Actor) Line(ctx context.Context, s Speaker, sit Situation, req llm.Request) (string, error) {
	out, err := a.speak(ctx, s, sit, req)
	if err != nil {
		return "", err
	}
	return a.finish(ctx, s, sit, out, req)
}

// finish — policy over the received line: mark the topic, reject empty and long
// lines, check for fabrication. Separate from speak because the Master protocol
// wedges between the model call and this policy.
func (a *Actor) finish(ctx context.Context, s Speaker, sit Situation, out Reply,
	req llm.Request) (string, error) {
	// A named topic is marked as told: the second time it comes up it sounds
	// like a stuck automaton. Named incorrectly — just a missed hint, and the
	// line isn't cut: the move set is no longer a grammar.
	if out.Topic != "" && sit.MarkTold != nil {
		if topic, ok := topicByID(sit.Talks, out.Topic); ok {
			sit.MarkTold(topic)
		}
	}
	// Place is reported ONLY when the line is final: place mirrors the original
	// bug "world changes without narration", and opening it before the empty check,
	// trimming, and guard would repeat that bug — the line gets cut but the place
	// opens anyway. So the call is not here but at the end of each branch that
	// returns a real line, not a fallback.
	told := func(line string) (string, error) {
		if out.TellPlace != "" && sit.TellPlace != nil {
			sit.TellPlace(out.TellPlace)
		}
		return line, nil
	}
	if out.Line == "" {
		return a.floor(ctx, s, sit, req, "the model returned an empty line"), nil
	}
	if len([]rune(out.Line)) > maxLine {
		// Trim at a sentence boundary rather than discarding entirely. Live run:
		// Nils's answer — on-topic and in character — exceeded the limit by 16
		// characters and was lost entirely. Nils chatters by design ("rattles off
		// details"), so he hits the limit constantly, and the discard cost the
		// player speech where a period would have sufficed.
		//
		// Nothing to trim at — then the floor: a single line longer than the limit
		// is a stream, not speech, and a stub reads better than a truncated line.
		trimmed := trimToSentence(out.Line, maxLine)
		if trimmed == "" {
			return a.floor(ctx, s, sit, req, fmt.Sprintf(
				"the line is longer than the limit (%d characters against %d) and does not trim by sentence",
				len([]rune(out.Line)), maxLine)), nil
		}
		if a.notify != nil {
			a.notify(fmt.Sprintf("the line was trimmed by sentence: %d characters against %d",
				len([]rune(out.Line)), maxLine))
		}
		out.Line = trimmed
	}
	if a.guard == nil {
		return told(out.Line)
	}
	material := allowedMaterial(s, sit, "")
	v, err := a.guard.Check(ctx, out.Line, material, sit.State, req)
	if err != nil {
		// A check failure is treated as a refusal: better pale and truthful than
		// vivid with an invented farmer.
		return a.floor(ctx, s, sit, req, "the leak check did not work: "+err.Error()), nil
	}
	if v.OK {
		return told(out.Line)
	}
	// A triggered check doesn't have to cost the line: first a re-ask "same thing,
	// without the violation". The fallback is the bottom after a failed repair, not
	// the first reaction. One path serves both vectors: both a case fabrication and
	// a state lie are fixed by the same re-ask; only the wording of what to remove
	// changes.
	fixed, err := a.repair(ctx, s, sit, out.Line, v.What, v.ContradictsState, req)
	if err != nil || fixed == "" {
		reason := "the leak was not fixed (" + v.What + "): the repair returned nothing"
		if err != nil {
			reason = "the leak was not fixed (" + v.What + "): " + err.Error()
		}
		return a.floor(ctx, s, sit, req, reason), nil
	}
	// The repaired line is checked again: repair may substitute a second fabrication
	// for the first, and one round here is also one round.
	if v2, err := a.guard.Check(ctx, fixed, material, sit.State, req); err != nil || !v2.OK {
		reason := "leak after the repair (" + v.What + " → " + v2.What + ")"
		if err != nil {
			reason = "the re-check after the repair did not work: " + err.Error()
		}
		return a.floor(ctx, s, sit, req, reason), nil
	}
	return told(fixed)
}

const repairPrompt = `Ты сказал фразу, в которой оказалось то, чего говорить не следовало: либо
выдуманное, чего ты знать не можешь, либо утверждение о том, чего на самом деле
нет.

Скажи ТО ЖЕ САМОЕ, тем же голосом и тем же тоном, но без этого.
Только слова вслух: без ремарок, без описаний своих действий, без тире.
Ничего нового не добавляй: ни имён, ни мест, ни чисел, ни событий. Если без
этого сказать нечего — уклонись по-человечески: поворчи, отшутись,
спроси в ответ. Одна-две фразы.

Отвечай на том же языке, на котором сказана фраза.`

// repair re-asks the model for the same line without the violation. Using the
// cheap tier: this is a single-phrase fix, and it's paid on every trigger.
//
// stateContradiction differentiates the wording: "fabricated" and "this isn't
// actually true" are different errors, and the re-ask is more precise when the
// right kind of violation is named.
func (a *Actor) repair(ctx context.Context, s Speaker, sit Situation,
	line, what string, stateContradiction bool, req llm.Request) (string, error) {
	req.Role = llm.RoleActor
	req.Tier = llm.TierCheap
	req.Schema = schemaJSON(nil, nil)
	req.System = repairPrompt
	// Repair is a single-phrase fix, but the ceiling still has reasoning headroom:
	// a truncated repair will drop the line into a fallback — the very thing the
	// repair was meant to avoid.
	req.MaxTokens = 400

	var b strings.Builder
	fmt.Fprintf(&b, "You are %s.\nYour voice: %s\n", s.Name, s.Voice)
	fmt.Fprintf(&b, "\nYou said: %s\n", line)
	if what != "" {
		if stateContradiction {
			fmt.Fprintf(&b, "This is not actually true — do not assert it: %s\n", what)
		} else {
			fmt.Fprintf(&b, "This has been invented, and it cannot be: %s\n", what)
		}
	}
	if sit.PlayerText != "" {
		fmt.Fprintf(&b, "\nYou were told: %s\n", sit.PlayerText)
	}
	if len(sit.Scene) > 0 {
		b.WriteString("\nThe surroundings — about them you may speak freely:\n")
		for _, sc := range sit.Scene {
			b.WriteString("  " + sc + "\n")
		}
	}
	req.Input = b.String()

	resp, err := a.gw.Do(ctx, req)
	if err != nil {
		return "", err
	}
	var out struct {
		Line string `json:"line"`
	}
	if err := json.Unmarshal([]byte(resp.Text), &out); err != nil {
		return "", fmt.Errorf("actor: failed to parse repaired reply: %w", err)
	}
	fixed := clean(out.Line)
	if len([]rune(fixed)) > maxLine {
		return "", nil
	}
	return fixed, nil
}

// floor — the bottom: a line without the model, when a line couldn't be produced.
// The move set stays here and only here — as a hint for what would fit best in the
// silence, not as a grammar of the response.
//
// reason names the path that led here. It goes to debugging, not the player:
// four paths produce the same phrase, and without the reason "guard cut it" is
// indistinguishable from "character has nothing to say".
func (a *Actor) floor(ctx context.Context, s Speaker, sit Situation, req llm.Request,
	reason string) string {
	act := Classify(sit.PlayerText)
	tmpl := template(fallbackMove(movesFor(act, sit)), sit)

	// The meaning is chosen by code; we ask a cheap model for the voice: the
	// hardcoded string is the same for everyone, and a live run mistook it for
	// an engine failure — "Who knows. Just damp." sounds the same from a guard,
	// a boy, and a widow.
	voiced, ok := a.voiceFloor(ctx, s, sit, req, tmpl)
	if a.notify != nil {
		how := "with a template"
		if ok {
			how = "voiced in the character's voice"
		}
		a.notify("the line was replaced by a fallback (" + how + "): " + reason)
	}
	if ok {
		return voiced
	}
	return tmpl
}

// voiceFloor retells the template in the character's voice. Second result — whether
// it worked: didn't work means "return the template verbatim".
//
// The guard is intentionally not called here. The floor is already a failure path,
// and a second check call either costs more money or leads into a "floor → check →
// floor" loop. Instead, three deterministic checks, and any failed one returns the
// template: the model has nothing to fabricate because there's no case material in
// the prompt at all, and naming anyone by name is not allowed.
func (a *Actor) voiceFloor(ctx context.Context, s Speaker, sit Situation,
	req llm.Request, tmpl string) (string, bool) {
	req.Role = llm.RoleActor
	req.Tier = llm.TierCheap
	req.Schema = ""
	req.System = floorPrompt
	req.MaxTokens = 200

	var b strings.Builder
	fmt.Fprintf(&b, "You are %s.\nYour voice: %s\nYour attitude to these people: %s.\n",
		s.Name, s.Voice, dispositionWord(s.Disposition))
	if sit.Life != "" {
		b.WriteString("Your day: " + sit.Life + "\n")
	}
	if sit.PlayerText != "" {
		b.WriteString("You were told: " + sit.PlayerText + "\n")
	}
	b.WriteString("\nThe meaning of your answer is here, and it cannot be changed:\n  " + tmpl + "\n")
	req.Input = b.String()

	resp, err := a.gw.Do(ctx, req)
	if err != nil {
		return "", false
	}
	line := clean(resp.Text)
	if line == "" || len([]rune(line)) > maxLine {
		return "", false
	}
	// This call has no schema, and the model replies as it sees fit: a live test
	// caught the reply JSON arriving here, and without the check it would have
	// reached the player verbatim. The fallback is words spoken aloud; curly
	// braces don't appear in them.
	if strings.ContainsAny(line, "{}") {
		return "", false
	}
	for _, name := range sit.CaseNames {
		if name != "" && name != s.Name && strings.Contains(line, name) {
			return "", false
		}
	}
	if named := namedOutsidePrompt(line, req.Input); named != "" {
		// Live run: for the template "Who knows. Just damp." the cheap model
		// replied "at Marusa's tavern you can" — a person with that name doesn't
		// exist in the case at all. Case-name checking doesn't catch this
		// (the fabricated name won't be there), so the rule is different: you may
		// only name something that was already in the prompt.
		return "", false
	}
	return line, true
}

// namedOutsidePrompt returns the first proper noun from the line that wasn't
// in the prompt, or an empty string if there are none.
//
// The fallback has no one to name: its meaning was given ready-made, and any
// name in it is either a restatement of the prompt or fabrication. A capital
// letter is a rough heuristic, but in Russian it distinguishes Marusa from
// tavern, and an error in this direction only costs the player a verbatim template.
//
// The first word of the sentence doesn't count: any speech starts with a capital.
func namedOutsidePrompt(line, prompt string) string {
	known := strings.ToLower(prompt)
	sentenceStart := true
	for _, word := range strings.FieldsFunc(line, func(r rune) bool {
		return unicode.IsSpace(r)
	}) {
		bare := strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		ends := strings.ContainsAny(word, ".!?…")
		if bare == "" {
			sentenceStart = sentenceStart || ends
			continue
		}
		first := []rune(bare)[0]
		if !sentenceStart && unicode.IsUpper(first) &&
			!strings.Contains(known, strings.ToLower(bare)) {
			return bare
		}
		sentenceStart = ends
	}
	return ""
}

const floorPrompt = `Скажи то же самое своим голосом.

Тебе дан СМЫСЛ ответа — одна строка. Твоя работа: произнести этот смысл так,
как сказал бы его именно ты, одной-двумя короткими фразами. Ничего нового не
добавляй: ни людей, ни мест, ни событий, ни чисел, ни обещаний. Никого не
называй по имени.

Пиши только слова вслух: без ремарок, без описаний своих действий и без тире в
начале. Отвечай на том же языке, на котором написан твой голос.`

// maxLine — a reasonable line length limit. Beyond it, the text is trimmed at
// a sentence boundary (see finish): the limit guards against streams, not detail,
// and must not discard an entire live line over a handful of extra characters.
const maxLine = 220

// trimToSentence trims the line at the last complete sentence that fits within
// the limit. Empty means there's nothing to trim at.
func trimToSentence(line string, max int) string {
	runes := []rune(line)
	if len(runes) <= max {
		return strings.TrimSpace(line)
	}
	cut := -1
	for i := 0; i < max && i < len(runes); i++ {
		if strings.ContainsRune(".!?…", runes[i]) {
			cut = i
		}
	}
	if cut < 0 {
		return ""
	}
	return strings.TrimSpace(string(runes[:cut+1]))
}

func allowedMove(m Move, allowed []string) bool {
	for _, a := range allowed {
		if string(m) == a {
			return true
		}
	}
	return false
}

// fallbackMove — what to fall back to if no move fit. Take the first allowed:
// the set is ordered from most appropriate.
func fallbackMove(allowed []string) Move {
	if len(allowed) > 0 {
		return Move(allowed[0])
	}
	return MoveDeflect
}

func validMove(m Move) bool {
	for _, v := range moves() {
		if string(m) == v {
			return true
		}
	}
	return false
}

func knownHas(known []Known, id string) bool {
	for _, k := range known {
		if k.ID == id {
			return true
		}
	}
	return false
}

// template — a safe line without the model. Needed as the floor: if verification
// fails, the player gets a pale but honest phrase, not fabrication.
func template(m Move, sit Situation) string {
	switch m {
	case MoveConfirmKnown:
		if len(sit.Known) > 0 {
			return sit.Known[0].Text
		}
		return "There is nothing to say."
	case MoveAskBack:
		return "And what do you want with that?"
	case MoveRefuse:
		return "No. And do not ask."
	case MoveVolunteer:
		// The floor for volunteer intentionally doesn't paraphrase the note:
		// a verbatim note sounds like a briefing, not speech.
		return "There is one thing here, and it is a long story."
	case MoveRaiseWant:
		if len(sit.Wants) > 0 {
			return sit.Wants[0]
		}
		return "All right, that will wait."
	case MoveRaiseThread:
		if len(sit.Threads) > 0 {
			return sit.Threads[0]
		}
		return "All right, later."
	case MoveHint:
		return "I know something. Just not here and not now."
	case MoveSmalltalk, MoveObserve:
		if len(sit.Scene) > 1 {
			return "The weather — you can see it for yourself."
		}
		return "Just the shift, going on as usual."
	case MoveDeflect:
		// Deflect is the most common move, and this phrase is the one the player
		// hears most often. The bureaucratic "I can't help you there" read as an
		// engine failure.
		if len(sit.Scene) > 1 {
			return "Who would know. Just damp, that's all I'll say."
		}
		return "Who would know. Not my business."
	default:
		return "Do not ask, if you please."
	}
}

// AllowedMaterialFor — the material of the actor role, exposed for the tests
// that check the read scope.
//
// The scope check lives in the e2e suite because it is a property of the
// boundary, not of this package: it narrows the registry and watches the
// material shrink. Exporting the assembly here is the price of that — the
// alternative is a test that only proves the current scope is in force, which
// proves nothing.
func AllowedMaterialFor(s Speaker, sit Situation) []string {
	return allowedMaterial(s, sit, "")
}

// allowedMaterial — everything the line is permitted to draw on.
//
// The material is assembled TAGGED by scope, and the filter is the registry:
// what the actor gets is what llm.Capabilities[llm.RoleActor].Reads allows.
// The scope of the case truth and of facts unknown to the party is absent
// here by construction — there is no ReadScope for them, so they cannot be
// assembled at all.
//
// This used to be a discipline rather than a mechanism: the material was
// assembled by hand and the scope was checked by a test elsewhere. A new
// field could widen the actor's knowledge and only a playthrough would say
// so. Now a field without a scope cannot be added to this list — the type
// demands one, and the filter drops what the registry does not allow.
func allowedMaterial(s Speaker, sit Situation, factID string) []string {
	var m scope.Material
	// The character's own name and voice: not a scope, but the character's
	// identity — it is in every scope's material and cannot be read otherwise.
	m.Add(llm.ReadOwnDossier, s.Name)
	m.Add(llm.ReadOwnDossier, s.Voice)
	// Setting is always allowed: it's visible and cannot be invented.
	m.AddAll(llm.ReadScenePublic, sit.Scene...)
	m.Add(llm.ReadAuthoredFlavour, sit.Setting)
	m.Add(llm.ReadOwnDossier, sit.Life)
	// Canon and what the Master decided are truths about the world, not invention.
	for _, c := range sit.Canon {
		m.Add(llm.ReadWorldCanon, c.Topic+": "+c.Text)
	}
	for _, gr := range sit.Grants {
		m.Add(llm.ReadMasterGrants, gr.Topic+": "+gr.Answer)
	}
	// What the character said in THIS conversation is already their words, not
	// fabrication: the design explicitly says they remember the conversation, and
	// the generation prompt shows them the history. Without this line the guard
	// could cut a restatement of their own line, and a live run got a bureaucratic
	// fallback to a direct "how do you know?" question.
	//
	// PLAYER lines are intentionally excluded: otherwise the world can be written
	// through input — name "farmer Olsen" yourself, ask to repeat, and the
	// invented person becomes valid material.
	for _, e := range sit.History {
		if e.Reply != "" {
			m.Add(llm.ReadOwnDossier, e.Reply)
		}
	}
	for _, t := range sit.Talks {
		m.Add(llm.ReadOwnDossier, t.Note)
	}
	// Roads to adjacent places are always allowed: the village layout is public,
	// it's geography, not case facts. Without this the guard rejected
	// "straight down the gangway to the second bollard, where the coils are" as
	// fabrication — exactly the line told_place exists for.
	for _, r := range sit.Roads {
		m.Add(llm.ReadScenePublic, r.Text)
	}
	m.AddAll(llm.ReadOwnDossier, sit.Threads...)
	m.AddAll(llm.ReadOwnDossier, sit.Wants...)
	m.Add(llm.ReadPlayerInput, sit.PlayerText)
	for _, k := range sit.Known {
		if factID == "" || k.ID == factID {
			m.Add(llm.ReadPartyKnowledge, k.Text)
		}
	}
	return scope.Select(llm.RoleActor, m)
}

func schemaJSON(talks []Topic, roads []Known) string {
	b, err := json.Marshal(schemaFor(talks, roads))
	if err != nil {
		panic(err) // schema is derived from scene data; error means a broken build
	}
	return string(b)
}

// clean strips wrapping the model may have added on its own. Formatting is
// presentation's job: the NPC line and the player line must look the same, and
// only one layer should know about that.
func clean(line string) string {
	line = strings.TrimSpace(line)
	line = strings.Trim(line, "«»\"'")
	line = strings.TrimSpace(line)
	// The presentation layer adds the speech dash. A model that added its own
	// produces "— — Hello": only one layer should know about formatting.
	line = strings.TrimLeft(line, "—–-")
	return strings.TrimSpace(line)
}

func renderPrompt(s Speaker, sit Situation, act Act) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s.\nYour voice: %s\nYour attitude to these people: %s.\n",
		s.Name, s.Voice, dispositionWord(s.Disposition))
	if sit.Setting != "" {
		b.WriteString("\nWhere you live:\n" + sit.Setting + "\n\n")
	}
	if sit.Life != "" {
		b.WriteString("Your day:\n" + sit.Life + "\n")
	}
	fmt.Fprintf(&b, "You were addressed: %s (%s)\n", sit.Verb, actHint(act))
	if len(sit.History) > 0 {
		b.WriteString("What has already been said in this conversation (earlier — above):\n")
		for _, e := range sit.History {
			if e.Player != "" {
				b.WriteString("  player: " + e.Player + "\n")
			}
			if e.Reply != "" {
				b.WriteString("  them: " + e.Reply + "\n")
			}
		}
	}
	if sit.PlayerText != "" {
		fmt.Fprintf(&b, "They tell you: %s\n", sit.PlayerText)
	}
	if sit.Frame != "" {
		fmt.Fprintf(&b, "What is already described: %s\n", sit.Frame)
	}
	if len(sit.Talks) > 0 {
		b.WriteString("Your topics — mention them in due course, in your own words:\n")
		for _, t := range sit.Talks {
			b.WriteString("  " + t.ID + " — " + t.Note + "\n")
		}
	}
	if len(sit.Threads) > 0 {
		b.WriteString("What is unfinished between you:\n")
		for _, t := range sit.Threads {
			b.WriteString("  " + t + "\n")
		}
	}
	if len(sit.Wants) > 0 {
		b.WriteString("What you want from them — about this you may speak yourself:\n")
		for _, w := range sit.Wants {
			b.WriteString("  " + w + "\n")
		}
	}
	if sit.KnowsSomething {
		b.WriteString("You know something they are not supposed to know: you may hint, " +
			"that you know, but do not say what.\n")
	}
	if len(sit.Canon) > 0 {
		b.WriteString("The world is already known — you may use it freely:\n")
		for _, c := range sit.Canon {
			b.WriteString("  " + c.Topic + ": " + c.Text + "\n")
		}
	}
	if len(sit.Grants) > 0 {
		b.WriteString("The Master says — this is a truth about the world, speak it as your own:\n")
		for _, gr := range sit.Grants {
			b.WriteString("  " + gr.Topic + ": " + gr.Answer + "\n")
		}
	}
	if len(sit.Refused) > 0 {
		b.WriteString("There is nothing in the world about this — do not invent, evade like a person:\n")
		for _, r := range sit.Refused {
			b.WriteString("  " + r + "\n")
		}
	}
	if sit.MasterAnswered {
		b.WriteString("The Master has already answered: finish with what you have, " +
			"ask no more.\n")
	}
	if len(sit.Scene) > 0 {
		b.WriteString("The surroundings — about them you may speak freely:\n")
		for _, sc := range sit.Scene {
			b.WriteString("  " + sc + "\n")
		}
	}
	if len(sit.Roads) > 0 {
		b.WriteString("Where the road leads from here — this you may talk about:\n")
		for _, r := range sit.Roads {
			b.WriteString("  " + r.ID + " — " + r.Text + "\n")
		}
		b.WriteString("Told how to get there — set told_place.\n")
	}
	if len(sit.Known) == 0 {
		b.WriteString("You have nothing about the case: there is nothing to assert about it.\n")
	} else {
		b.WriteString("About the case you may assert ONLY this:\n")
		for _, k := range sit.Known {
			b.WriteString("  " + k.ID + " — " + k.Text + "\n")
		}
	}
	if sit.Reveal != nil {
		b.WriteString("\nYOU ARE SAYING THIS RIGHT NOW — say it in your own words, " +
			"in one or two phrases:\n  " + sit.Reveal.Text + "\n" +
			"This is already decided: do not refuse, do not dodge and do not ask again. " +
			"Do not retell the rest of the list.\n")
	}
	return b.String()
}

func dispositionWord(d int) string {
	switch {
	case d <= -2:
		return "hostile"
	case d < 0:
		return "wary"
	case d == 0:
		return "even"
	case d < 2:
		return "warm"
	default:
		return "friendly"
	}
}

// SpeakerFor builds a speaker from game state. Returns false if the entity
// cannot speak: items and records have no voice.
func SpeakerFor(g *core.Game, id store.EntityID) (Speaker, bool) {
	e, ok := g.DB.Entities[id]
	if !ok || e.Kind != store.EntityNPC {
		return Speaker{}, false
	}
	voice := g.D.Voice(id)
	if strings.TrimSpace(voice) == "" {
		return Speaker{}, false
	}
	return Speaker{
		ID: string(e.ID), Name: e.Name, Voice: voice,
		Disposition: g.D.Disposition(id),
	}, true
}

// KnownTopics — the character's material: exactly the party's topic bank, with
// identifiers so a confirmation is tied to a specific fact.
func KnownTopics(g *core.Game) []Known {
	var out []Known
	for _, f := range g.K.TopicBank() {
		if key := g.DB.Facts[f].Key; key != "" {
			out = append(out, Known{ID: string(f), Text: key})
		}
	}
	return out
}

// GameVoicer decides when a character speaks, and speaks. Policy here, not in
// the presentation: it must be tested, not eyeballed.
type GameVoicer struct {
	Actor *Actor
	Game  *core.Game
	Req   llm.Request
	// Turn — current turn number. Needed only for memory: the transcript reads
	// as a conversation, not a list. Without it rounds are numbered zero.
	Turn func() int
	// Master — authority over the world. Without it, character requests are
	// simply ignored: the game works as before, with authored material.
	Master WorldMaster
	// Notify — where to report a subsystem failure. Silently falling back makes
	// the game look functional with the Master off, and the failure lives long.
	Notify func(error)
	// OnPropose — where to report the core's verdict on a proposed mutation. Seam
	// for the audit (ADR-0002): "what was proposed" diverges from "what was applied"
	// exactly here, and without this seam a refusal would vanish inside the
	// voicing — the character went silent, and no one knows why.
	//
	// Optional: without it the canon works as it did, silently.
	OnPropose func(role llm.Role, m core.Mutation, app core.Applied, ref core.Refusal)
	// World — куратор общего мира (ADR-0001). Через него деталь, значимая для
	// других партий, становится событием мира.
	//
	// nil означает, что общего мира нет: деталь остаётся каноном этой сессии,
	// и ничего не ломается. Тип интерфейсом, а не конкретным куратором,
	// потому что актёр лежит ниже слоя мира и не должен знать про него.
	World WorldCurator
}

// WorldCurator — то, что актёру нужно от слоя мира: предложить событие.
//
// Интерфейс вместо пакета world: актёр лежит ниже, и обратная стрелка
// (актёр → world) сделала бы слой мира зависимым от актёра.
type WorldCurator interface {
	// Propose — предложить событие мира. Отказ — это отказ: деталь тогда
	// остаётся каноном сессии.
	Propose(topic, text string, turn int) (core.Applied, core.Refusal)
}

func (v *GameVoicer) turn() int {
	if v.Turn == nil {
		return 0
	}
	return v.Turn()
}

// Voice returns the spoken line or an empty string if nothing should speak now.
//
// Who speaks the disclosed fact is decided by the core (TurnResult.SpokenBy) —
// that decision is executed here, not re-derived. The named holder speaks;
// if the core named no one (fact from an item or an absent entity), the character
// stays silent and the fact remains Master's prose.
//
// On a reveal turn the verb class is not suppressed: "question" is exploration,
// not conversation, but that's exactly how you question a person, and they
// cannot stay silent in response to their own just-disclosed fact. On all other
// turns the old rule applies: voice is appropriate where the turn is addressed to
// a person.
func (v *GameVoicer) Voice(ctx context.Context, in core.Intent, res core.TurnResult) (string, error) {
	if in.Args.Target == "" {
		return "", nil
	}
	reveals := res.SpokenBy != "" && res.SpokenBy == in.Args.Target
	if len(res.Learned) > 0 && !reveals {
		return "", nil
	}
	def, ok := core.Verbs[in.Verb]
	if !ok {
		return "", nil
	}
	if !reveals && def.Class != core.ClassSocial && def.Class != core.ClassNone {
		return "", nil
	}
	speaker, ok := SpeakerFor(v.Game, in.Args.Target)
	if !ok {
		return "", nil
	}
	// What is assembled here IS the read scope of the actor role
	// (llm.Capabilities[llm.RoleActor].Reads): player line, party_knowledge,
	// their own dossier, Master grants, scene, and world seed. Case truth and
	// facts unknown to the party are not here and must not be — verify any new
	// field against the registry, not against neighbouring fields.
	sit := Situation{
		Verb:       string(in.Verb),
		PlayerText: in.Args.Text,
		History:    v.Game.D.Recent(in.Args.Target),
		Setting:    v.Game.Setting,
		Life:       v.Game.D.Life(in.Args.Target),
		Canon:      v.Game.Canon(),
		Known:      KnownTopics(v.Game),
		Talks:      topicsOf(v.Game, in.Args.Target),
		MarkTold: func(t Topic) {
			v.Game.D.MarkTold(in.Args.Target, t.Note)
		},
		Threads:        v.Game.D.OpenThreads(in.Args.Target),
		Wants:          v.Game.D.Wants(in.Args.Target),
		KnowsSomething: knowsUnrevealed(v.Game, in.Args.Target),
		Scene:          SceneOf(v.Game, speaker.ID),
		Frame:          frameOf(v.Game, res.FlavourKey),
		CaseNames:      caseNames(v.Game),
		Roads:          roadsFrom(v.Game),
		// Trusted state digest for the guard: the line must not lie about
		// ownership, location, knowledge, turn outcome, or time. Goes only to
		// verification — not shown to generation.
		State: core.StateDigest(v.Game, res).Lines(),
	}
	if reveals {
		sit.Reveal = revealed(v.Game, res.Learned)
	}
	sit.TellPlace = func(place string) {
		// A proposal, not a write: the core will verify that the place exists
		// and that a road leads from here. A refusal doesn't break the turn —
		// the line has already been spoken.
		m := core.Mutation{Kind: core.MutPlaceKnown, Target: place}
		app, ref := propose.Mutation(v.Game, llm.RoleActor, m)
		// Same seam as for canon: "proposed" diverges from "applied" exactly here,
		// and without the call a refusal would vanish without trace — a rejected
		// place left no mark in the audit or anywhere else.
		if v.OnPropose != nil {
			v.OnPropose(llm.RoleActor, m, app, ref)
		}
	}

	line, err := v.talk(ctx, speaker, sit)
	if err != nil || line == "" {
		return "", err
	}
	// Remember what was said in place: otherwise the next turn starts from zero.
	// Store the player's line in their words; for a structural command — the verb:
	// "they asked" without the question is unreadable.
	said := strings.TrimSpace(in.Args.Text)
	if said == "" {
		said = string(in.Verb)
	}
	v.Game.D.Remember(in.Args.Target, said, line, v.turn())
	return line, nil
}

// talk — one conversation turn by the protocol: the character responds, asks for
// what they don't know, the Master decides, the character finishes.
//
// Exactly ONE round. Second-pass requests are ignored: otherwise the conversation
// loops "and who's that, and who's that" and burns the per-turn call budget while
// the player waits for a line instead of an answer.
func (v *GameVoicer) talk(ctx context.Context, speaker Speaker, sit Situation) (string, error) {
	first, err := v.Actor.speak(ctx, speaker, sit, v.Req)
	if err != nil {
		return "", err
	}
	// On a reveal turn the Master round isn't needed: the character has something
	// to say, and fetching more material would pay a second call on every fact.
	var grants []master.Grant
	var refused []string
	if sit.Reveal == nil {
		grants, refused = v.resolveNeeds(ctx, first.Needs, sit)
	}
	if len(grants) == 0 && len(refused) == 0 {
		// No Master, nothing to ask, or no answer — nothing to add, and re-asking
		// the model for nothing means paying for noise.
		return v.Actor.finish(ctx, speaker, sit, first, v.Req)
	}
	sit.Grants, sit.Refused, sit.MasterAnswered = grants, refused, true
	return v.Actor.Line(ctx, speaker, sit, v.Req)
}

// caseNames — names of people, things, and places in the case: the prohibition
// list for the voiced fallback. Never goes into the prompt, only into the check.
func caseNames(g *core.Game) []string {
	var out []string
	for _, e := range g.DB.Entities {
		if e.Name != "" {
			out = append(out, e.Name)
		}
	}
	for _, l := range g.DB.Locations {
		if l.Name != "" {
			out = append(out, l.Name)
		}
	}
	return out
}

// revealed — the fact for this turn in material form. Takes the first one:
// a turn discloses one fact, not a list, and a second one here would mean the
// character is reading a briefing.
func revealed(g *core.Game, learned []core.Learned) *Known {
	for _, l := range learned {
		if key := g.DB.Facts[l.Fact].Key; key != "" {
			return &Known{ID: string(l.Fact), Text: key}
		}
	}
	return nil
}

// resolveNeeds asks the Master about things the character doesn't have.
//
// A Master failure doesn't break the turn: the character finishes with what they
// have. The line is already received, and dropping a committed turn over a
// subsystem failure is not acceptable.
func (v *GameVoicer) resolveNeeds(ctx context.Context, needs []string,
	sit Situation) ([]master.Grant, []string) {
	if v.Master == nil || len(needs) == 0 {
		return nil, nil
	}
	granted, refused, err := v.Master.Grant(ctx, needs, canonFor(v.Game),
		master.World{Setting: v.Game.Setting, Scene: sit.Scene}, v.Req)
	if err != nil {
		if v.Notify != nil {
			v.Notify(err)
		}
		return nil, nil
	}
	out := make([]master.Grant, 0, len(granted))
	for _, g := range granted {
		if g.Canon {
			text, ok := v.canonize(g.Topic, g.Answer)
			if !ok {
				// The core didn't accept the detail. Voicing it anyway would mean
				// applying a rejected detail through the character's voice: for them
				// it's the same refusal as the Master's silence.
				refused = append(refused, g.Topic)
				continue
			}
			g.Answer = text
		}
		// Деталь, значимая для общего мира, становится его событием. Отказ
		// куратора — не отказ Мастера: деталь остаётся каноном сессии, и
		// голос персонажа не должен замолкать из-за того, что чужая партия
		// этого не увидит.
		v.share(g)
		out = append(out, g)
	}
	return out, refused
}

// share предлагает деталь как событие общего мира.
//
// Куратор решает, примет ли мир событие, — это его работа (ADR-0001). Здесь
// только предложение и отчёт о вердикте.
func (v *GameVoicer) share(g master.Grant) {
	if !g.Shared || v.World == nil {
		return
	}
	m := core.Mutation{
		Kind:    core.MutWorldEvent,
		Target:  string(v.Game.WorldID),
		Text:    g.Topic,
		Payload: g.Answer,
		Delta:   v.turn(),
	}
	app, ref := v.World.Propose(g.Topic, g.Answer, v.turn())
	if v.OnPropose != nil {
		v.OnPropose(llm.RoleWorldsmith, m, app, ref)
	}
}

// canonize passes the Master's detail through the capability gate and core.
// The Master speaks as narrator — and proposes as narrator.
//
// Canon keeps its word: if a topic is already decided, the existing answer beats
// a fresh one. The core rejects a conflict with a verdict, not a substitution,
// so the existing answer must be fetched here — otherwise a second question would
// produce a second world.
func (v *GameVoicer) canonize(topic, answer string) (string, bool) {
	m := core.Mutation{
		Kind: core.MutCanonAmbient, Target: topic, Text: answer, Delta: v.turn(),
	}
	app, ref := propose.Mutation(v.Game, llm.RoleNarrator, m)
	if v.OnPropose != nil {
		v.OnPropose(llm.RoleNarrator, m, app, ref)
	}
	if !ref.Refused() {
		// Text comes from the verdict, not the proposal: applied and proposed
		// don't always match.
		return app.Text, true
	}
	if have, ok := v.Game.CanonGet(topic); ok {
		return have, true
	}
	return "", false
}

// canonFor — the case's canon in the form the Master understands. It must see
// what's already decided: otherwise it will decide the same question again
// and differently.
func canonFor(g *core.Game) []master.CanonFact {
	all := g.Canon()
	out := make([]master.CanonFact, 0, len(all))
	for _, c := range all {
		out = append(out, master.CanonFact{Topic: c.Topic, Text: c.Text})
	}
	return out
}

// frameOf — the authored prose of the turn, if present. A missing Flavour key
// returns "[key]" — in the prompt that's a hole, not a frame, and it's better
// not to show it.
func frameOf(g *core.Game, key string) string {
	if key == "" {
		return ""
	}
	if text := g.Flavour(key); !strings.HasPrefix(text, "[") {
		return text
	}
	return ""
}

// SceneOf builds the setting: what the character sees with their own eyes and
// may speak about freely. It cannot be invented — it's already described.
func SceneOf(g *core.Game, speakerID string) []string {
	loc := g.DB.Locations[g.Node]
	out := []string{"Place: " + loc.Name}
	if text := g.Flavour("look." + string(g.Node)); !strings.HasPrefix(text, "[") {
		out = append(out, "Around: "+text)
	}
	if len(loc.Tags) > 0 {
		out = append(out, "Surroundings: "+strings.Join(loc.Tags, ", "))
	}
	var others []string
	for _, e := range g.DB.EntitiesAt(g.Node) {
		if string(e.ID) != speakerID && e.Kind == store.EntityNPC && !g.IsActor(e.ID) {
			others = append(others, e.Name)
		}
	}
	if len(others) > 0 {
		out = append(out, "Nearby: "+strings.Join(others, ", "))
	}
	return out
}

// roadsFrom — where the road leads from here. Adjacency stays here: it decides
// not where one can go, but what the character is allowed to describe.
func roadsFrom(g *core.Game) []Known {
	var out []Known
	for _, n := range g.DB.Locations[g.Node].Adjacent {
		out = append(out, Known{ID: string(n), Text: g.DB.Locations[n].Name})
	}
	return out
}

// knowsUnrevealed reports whether the entity has a fact the party doesn't know.
// The content itself is not passed — only that it exists: a hint is livelier
// than a blank refusal, and it creates no leak.
func knowsUnrevealed(g *core.Game, id store.EntityID) bool {
	for _, f := range g.D.View(id).KnowsAbout {
		if !g.K.Knows(f) {
			return true
		}
	}
	return false
}

// topicsOf numbers the available notes. The identifier is only needed for the
// duration of one call: topics are marked by text because the list changes.
func topicsOf(g *core.Game, id store.EntityID) []Topic {
	notes := g.D.TalksAbout(id)
	out := make([]Topic, 0, len(notes))
	for i, n := range notes {
		out = append(out, Topic{ID: fmt.Sprintf("t%d", i+1), Note: n})
	}
	return out
}
