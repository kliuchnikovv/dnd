package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

func transcript(t *testing.T, seed int64, script string) string {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(seed).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	in := strings.NewReader(script)
	var out bytes.Buffer
	if err := NewSession(g, in, &out).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestScriptModeRunsEveryLine(t *testing.T) {
	g := renderGame(t)
	in := strings.NewReader("look\nfacts\nstate\nquit\n")
	var out bytes.Buffer
	if err := NewSession(g, in, &out).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.Len() == 0 {
		t.Fatal("run produced no output")
	}
}

func TestUnknownCommandDoesNotStopTheRun(t *testing.T) {
	g := renderGame(t)
	in := strings.NewReader("interrogate ivar\nfacts\nquit\n")
	var out bytes.Buffer
	if err := NewSession(g, in, &out).Run(); err != nil {
		t.Fatalf("unknown command crashed the run: %v", err)
	}
	if !strings.Contains(out.String(), "cannot") {
		t.Errorf("no refusal message: %q", out.String())
	}
}

// TestScriptedAccuseConsumesItsSlotLines is a regression test for the shared
// scanner: Session.accuse() used to create its own bufio.Scanner on top of the
// same s.In that Run() was already reading, which caused accuse() to lose all
// four slot-value lines (the first Scan() in Run() drained the rest of the
// script into its internal buffer). The script below drives `accuse` through
// the real REPL loop and verifies that all four answers arrived and the
// accusation was confirmed.
func TestScriptedAccuseConsumesItsSlotLines(t *testing.T) {
	g := renderGame(t)
	in := strings.NewReader("accuse\ntoke\ncord\nnight\naudit\nquit\n")
	var out bytes.Buffer
	if err := NewSession(g, in, &out).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "Accusation correct.") {
		t.Errorf("correct accusation not recognised: %q", got)
	}
	for _, slot := range []string{"who:", "how:", "when:", "why:"} {
		if !strings.Contains(got, slot) {
			t.Errorf("slot %q was not requested: %q", slot, got)
		}
	}
}

func TestSameSeedSameTranscript(t *testing.T) {
	// A (seed, script) pair fully determines the output — that is the harness.
	script := "look\nexamine body\nfacts\nquit\n"
	first := transcript(t, 7, script)
	second := transcript(t, 7, script)
	if first != second {
		t.Error("same seed produced different transcripts")
	}
	if other := transcript(t, 8, script); other == first {
		t.Log("different seeds produced the same transcript — acceptable for a short script")
	}
}

func TestPartialMoveStillArrives(t *testing.T) {
	// Move taxonomy: PARTIAL — "hit + worsened position". The player must end up
	// in the new node; otherwise the cost of arrival is taken without arrival.
	//
	// What is tested here is the presentation rule, not the roll: move_zone in
	// M1a does not roll at all, but flee and everything that arrives with a fight
	// in M1b will follow the same path.
	g := renderGame(t)
	start := g.Node
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(""), &out)
	partial := core.TurnResult{Res: &core.Resolution{Class: core.OutcomePartial}}
	s.afterAction(core.Intent{Verb: "move_zone", Args: core.Args{Node: "n_forge"}}, partial)

	if g.Node == start {
		t.Errorf("on PARTIAL player stayed at %s — cost taken without arrival", start)
	}
}

func TestFailedMoveDoesNotArrive(t *testing.T) {
	g := renderGame(t)
	start := g.Node
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(""), &out)
	fail := core.TurnResult{Res: &core.Resolution{Class: core.OutcomeFail}}
	s.afterAction(core.Intent{Verb: "move_zone", Args: core.Args{Node: "n_forge"}}, fail)

	if g.Node != start {
		t.Errorf("on FAILURE player still reached %s", g.Node)
	}
}

// --- free-text interpreter ---

type fakeInterp struct {
	intent *core.Intent
	probe  string
	// probeClass — the verb class suggested by the parser. Untrusted: the core
	// validates it independently.
	probeClass core.VerbClass
	clarify    string
	err        error
	seen       []string
	// with, pending — the conversation context that reached the parse.
	with    []store.EntityID
	pending []string
}

func (f *fakeInterp) Interpret(_ context.Context, text string, with store.EntityID,
	pending string) (*core.Intent, core.Probe, string, error) {
	f.seen = append(f.seen, text)
	f.with = append(f.with, with)
	f.pending = append(f.pending, pending)
	return f.intent, core.Probe{Text: f.probe, Class: f.probeClass}, f.clarify, f.err
}

func runWith(t *testing.T, interp Interpreter, script string) (string, *core.Game) {
	t.Helper()
	g := renderGame(t)
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(script), &out)
	if interp != nil {
		s.WithInterpreter(interp)
	}
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String(), g
}

// Without an interpreter the behaviour is unchanged: structured input and refusal.
func TestUnparsedInputStillRefusedWithoutInterpreter(t *testing.T) {
	out, _ := runWith(t, nil, "поболтать с кузнецом о погоде\nquit\n")
	if !strings.Contains(out, "cannot") {
		t.Errorf("no refusal: %q", out)
	}
}

func TestInterpreterTurnsFreeTextIntoAction(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "look"}}
	out, _ := runWith(t, fi, "оглядываюсь по сторонам\nquit\n")
	if strings.Contains(out, "cannot") {
		t.Errorf("interpreter did not pick up the input: %q", out)
	}
	if len(fi.seen) != 1 || fi.seen[0] != "оглядываюсь по сторонам" {
		t.Errorf("interpreter received %v", fi.seen)
	}
}

// Structured input must go directly: it is deterministic, and reproducibility
// depends on that. The interpreter is not involved.
func TestStructuredInputBypassesInterpreter(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "look"}}
	runWith(t, fi, "look\nfacts\nstate\nquit\n")
	if len(fi.seen) != 0 {
		t.Errorf("interpreter called on structured input: %v", fi.seen)
	}
}

func TestInterpreterClarificationIsShown(t *testing.T) {
	fi := &fakeInterp{clarify: "К кузнецу или к стражнику?"}
	out, _ := runWith(t, fi, "спрошу его\nquit\n")
	if !strings.Contains(out, "К кузнецу или к стражнику?") {
		t.Errorf("question not shown: %q", out)
	}
}

// A channel failure must not look like a world refusal.
func TestInterpreterFailureIsDistinguishedFromRefusal(t *testing.T) {
	fi := &fakeInterp{err: errors.New("spend limit")}
	out, _ := runWith(t, fi, "что-нибудь непонятное\nquit\n")
	if !strings.Contains(out, "translator unavailable") {
		t.Errorf("channel failure presented as world refusal: %q", out)
	}
	if !strings.Contains(out, "spend limit") {
		t.Errorf("failure reason hidden: %q", out)
	}
}

// A move through the interpreter must work the same as through the command.
func TestInterpretedMoveChangesNode(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "move_zone",
		Args: core.Args{Node: "n_forge"}}}
	g := renderGame(t)
	// The movement gate is knowledge, not adjacency (core/places.go): the forge
	// in minimal.json is adjacent to the quay but not declared by the author,
	// so we make it known directly through the store, bypassing the domain —
	// the act of learning is not what this test verifies.
	g.DB.KnowPlace("party", g.CaseID, "n_forge")
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("пойду в кузницу\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if g.Node != "n_forge" {
		t.Errorf("node %q — interpreter and command behave differently", g.Node)
	}
}

// --- NPC voice ---

type fakeVoicer struct {
	line  string
	err   error
	calls int
}

func (f *fakeVoicer) Voice(_ context.Context, _ core.Intent, _ core.TurnResult) (string, error) {
	f.calls++
	return f.line, f.err
}

func TestVoicerLinePrintedAfterTurn(t *testing.T) {
	fv := &fakeVoicer{line: "Мокро сегодня."}
	g := renderGame(t)
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("talk_to toke\nquit\n"), &out).WithVoicer(fv)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "— Мокро сегодня.") {
		t.Errorf("line not printed: %q", out.String())
	}
}

// A refusal costs no turn, so there is no reason to call the model.
func TestVoicerNotCalledOnRefusal(t *testing.T) {
	fv := &fakeVoicer{line: "should not be spoken"}
	g := renderGame(t)
	var out bytes.Buffer
	NewSession(g, strings.NewReader("talk_to призрак\nquit\n"), &out).WithVoicer(fv).Run()
	if fv.calls != 0 {
		t.Errorf("voice called on refusal (%d times)", fv.calls)
	}
}

// Voicing is optional: its failure must not interrupt a turn that has already passed.
func TestVoicerFailureDoesNotBreakTurn(t *testing.T) {
	fv := &fakeVoicer{err: errors.New("spend limit")}
	g := renderGame(t)
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("talk_to toke\nfacts\nquit\n"), &out).WithVoicer(fv)
	if err := s.Run(); err != nil {
		t.Fatalf("voice failure crashed the run: %v", err)
	}
	if !strings.Contains(out.String(), "the character stayed silent") {
		t.Errorf("failure not shown: %q", out.String())
	}
	if !strings.Contains(out.String(), "0.500") {
		t.Errorf("turn after voice failure did not continue: %q", out.String())
	}
}

func TestWithoutVoicerNothingChanges(t *testing.T) {
	g := renderGame(t)
	var out bytes.Buffer
	if err := NewSession(g, strings.NewReader("talk_to toke\nquit\n"), &out).Run(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "—") {
		t.Errorf("direct speech appeared without a voicer: %q", out.String())
	}
}

// Interpreting and voicing a single line of input is one turn: otherwise the
// per-turn call limit is counted across different buckets and limits nothing.
func TestInterpretAndVoiceShareOneTurn(t *testing.T) {
	var seen []string
	fi := &fakeInterp{intent: &core.Intent{Verb: "talk_to",
		Args: core.Args{Target: "e_toke"}}}
	fv := &turnRecordingVoicer{seen: &seen, line: "Да?"}
	g := renderGame(t)
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("поздороваться\nпоздороваться\nquit\n"), &out).
		WithInterpreter(fi).WithVoicer(fv)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 {
		t.Fatalf("voice calls: %d, expected 2", len(seen))
	}
	if seen[0] == seen[1] {
		t.Errorf("two input lines got the same turn number: %v", seen)
	}
	if seen[0] == "" {
		t.Error("turn number not set — per-turn limit will not apply")
	}
}

type turnRecordingVoicer struct {
	seen *[]string
	line string
}

func (v *turnRecordingVoicer) Voice(ctx context.Context, _ core.Intent, _ core.TurnResult) (string, error) {
	*v.seen = append(*v.seen, llm.TurnIDFrom(ctx))
	return v.line, nil
}

// A remark into the air is not a remark: the character must understand they are
// being addressed, otherwise they will not reply.
func TestSpeechGetsAddresseeByName(t *testing.T) {
	g := renderGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	s := NewSession(g, strings.NewReader("«Токе, что слышно?»\nquit\n"), &out).WithVoicer(fv)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if fv.last.Args.Target != "e_toke" {
		t.Errorf("addressee %q, expected e_toke", fv.last.Args.Target)
	}
	if fv.last.Args.Text != "Токе, что слышно?" {
		t.Errorf("said %q", fv.last.Args.Text)
	}
}

// If there is one person in the scene, addressing them is obvious and there is
// nothing to ask.
func TestSpeechFallsBackToSoleNPC(t *testing.T) {
	g := renderGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	NewSession(g, strings.NewReader("«Что нового?»\nquit\n"), &out).WithVoicer(fv).Run()
	if fv.last.Args.Target != "e_toke" {
		t.Errorf("addressee %q — there is one NPC in the scene, they are the recipient", fv.last.Args.Target)
	}
}

type intentRecordingVoicer struct{ last core.Intent }

func (v *intentRecordingVoicer) Voice(_ context.Context, in core.Intent, _ core.TurnResult) (string, error) {
	v.last = in
	return "Ничего нового.", nil
}

// Exactly this case: two people in the scene, no name in the line — before,
// the character was silent and the player did not know if anything had happened.
func TestSpeechAsksWhenAddresseeAmbiguous(t *testing.T) {
	g := twoNPCGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	NewSession(g, strings.NewReader("«Что за труп?»\nquit\n"), &out).WithVoicer(fv).Run()
	if !strings.Contains(out.String(), "whom are you addressing") {
		t.Errorf("silence instead of question: %q", out.String())
	}
	if fv.last.Verb != "" {
		t.Error("turn reached the engine without an addressee")
	}
}

// The conversation continues with the same person: once named, the player does
// not have to repeat the name in every line.
func TestConversationRemembersAddressee(t *testing.T) {
	g := twoNPCGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	NewSession(g, strings.NewReader("«Берн, что слышно?»\n«А труп?»\nquit\n"), &out).
		WithVoicer(fv).Run()
	if strings.Contains(out.String(), "whom are you addressing") {
		t.Errorf("second line lost the addressee: %q", out.String())
	}
	if fv.last.Args.Target != "e_bern" {
		t.Errorf("second line went to %q, expected e_bern", fv.last.Args.Target)
	}
}

// A question mark is not worth a model call.
func TestMeaninglessInputCostsNoModelCall(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "look"}}
	g := renderGame(t)
	var out bytes.Buffer
	NewSession(g, strings.NewReader("?\n...\nquit\n"), &out).WithInterpreter(fi).Run()
	if len(fi.seen) != 0 {
		t.Errorf("model called on meaningless input: %v", fi.seen)
	}
	if !strings.Contains(out.String(), "not understood") {
		t.Errorf("player not told that input was not understood: %q", out.String())
	}
}

// Free text through the model must follow the same path as a command: otherwise
// the addressee is lost in one of the modes.
func TestInterpretedSpeechAlsoGetsAddressee(t *testing.T) {
	g := twoNPCGame(t)
	fi := &fakeInterp{intent: &core.Intent{Verb: "say",
		Args: core.Args{Text: "Берн, что слышно?"}}}
	fv := &intentRecordingVoicer{}
	var out bytes.Buffer
	NewSession(g, strings.NewReader("скажу Берну пару слов\nquit\n"), &out).
		WithInterpreter(fi).WithVoicer(fv).Run()
	if fv.last.Args.Target != "e_bern" {
		t.Errorf("addressee %q — free text did not go through resolution", fv.last.Args.Target)
	}
}

// twoNPCGame — a scene with two people: without it ambiguity cannot be tested.
func twoNPCGame(t *testing.T) *core.Game {
	t.Helper()
	g := renderGame(t)
	g.DB.Entities["e_bern"] = store.Entity{ID: "e_bern", Name: "Берн, стражник",
		Kind: store.EntityNPC, Voice: "сухой", Node: g.Node}
	g.DB.Entities["e_nils"] = store.Entity{ID: "e_nils", Name: "Нильс, посыльный",
		Kind: store.EntityNPC, Voice: "торопливый", Node: g.Node}
	delete(g.DB.Entities, "e_toke")
	return g
}

// Exactly this input: the addressee is named outside the quotes, the question inside.
func TestAddresseeFromTextOutsideQuotes(t *testing.T) {
	g := twoNPCGame(t)
	fv := &intentRecordingVoicer{}
	var out bytes.Buffer
	NewSession(g, strings.NewReader(`Обращаясь к Нильсу - "А ты ничего не видел?"`+"\nquit\n"), &out).
		WithVoicer(fv).Run()
	if fv.last.Args.Target != "e_nils" {
		t.Errorf("addressee %q, expected e_nils", fv.last.Args.Target)
	}
	if fv.last.Args.Text != "А ты ничего не видел?" {
		t.Errorf("said %q", fv.last.Args.Text)
	}
	if strings.Contains(out.String(), "о чём именно спросить") {
		t.Errorf("speech went to question instead of say: %q", out.String())
	}
}

func TestSurveyIsAvailableAndFree(t *testing.T) {
	out := transcript(t, 1, "survey\nclocks\nquit\n")
	if !strings.Contains(out, "Ящики у стены") {
		t.Errorf("survey did not show prop: %q", out)
	}
	if !strings.Contains(out, "0/6") {
		t.Errorf("free probe moved the clock: %q", out)
	}
}

// The scene on arrival is the same honest list as survey. Printing only holders
// here would reveal the graph with every transition.
func TestSceneListsPropsAlongsideHolders(t *testing.T) {
	out := transcript(t, 1, "look\nquit\n")
	if !strings.Contains(out, "Ящики у стены") {
		t.Errorf("scene did not show prop: %q", out)
	}
}

// DoD M1a — "up to the read resolution". A correct accusation must print the
// summation and the aftermath, not a status line.
func TestCorrectAccusationPrintsSummationAndAftermath(t *testing.T) {
	out := transcript(t, 1, "accuse\ntoke\ncord\nnight\naudit\nquit\n")
	for _, want := range []string{"шнур", "Токе увели"} {
		if !strings.Contains(out, want) {
			t.Errorf("aftermath missing %q:\n%s", want, out)
		}
	}
}

// A wrong accusation prints no aftermath: the game does not explain the
// solution to someone who has not found it.
func TestWrongAccusationPrintsNoAftermath(t *testing.T) {
	out := transcript(t, 1, "accuse\ntoke\ncord\nnight\ncord\nquit\n")
	if strings.Contains(out, "Токе увели") {
		t.Errorf("aftermath printed on wrong accusation:\n%s", out)
	}
}

func TestStalledCaseEndsWithColdCaseText(t *testing.T) {
	g := renderGame(t)
	g.C.Tick("c_suspicion", 6)
	in := strings.NewReader("look\nfacts\n")
	var out bytes.Buffer
	if err := NewSession(g, in, &out).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "Прилив пришёл и ушёл") {
		t.Errorf("cold case ended silently:\n%s", out.String())
	}
	if strings.Contains(out.String(), "подтверждён тремя") {
		t.Errorf("run continued after cold case:\n%s", out.String())
	}
}

func TestRunEndsOnCorrectAccusation(t *testing.T) {
	out := transcript(t, 1, "accuse\ntoke\ncord\nnight\naudit\nfacts\n")
	if strings.Contains(out, "подтверждён тремя") {
		t.Errorf("run continued after resolution:\n%s", out)
	}
}

// --- parse conversation context ---

// The game asked — so the player's next phrase is an answer, and the parse
// must know the question. A live run got stuck exactly here: "how exactly?" →
// "with my hand" → "clarify what exactly you are doing" again.
func TestPendingQuestionReachesTheNextParse(t *testing.T) {
	fi := &fakeInterp{clarify: "with what exactly?"}
	out, _ := runWith(t, fi, "достаю предписание\nрукой\nquit\n")

	if len(fi.pending) < 2 {
		t.Fatalf("parse called %d times: %v", len(fi.pending), fi.seen)
	}
	if fi.pending[0] != "" {
		t.Errorf("first input arrived with a question from nowhere: %q", fi.pending[0])
	}
	if fi.pending[1] != "with what exactly?" {
		t.Errorf("pending question did not reach the next parse: %q", fi.pending[1])
	}
	if !strings.Contains(out, "with what exactly?") {
		t.Errorf("question not shown to player:\n%s", out)
	}
}

// The answer arrived — the question is closed. Otherwise the old context is
// imposed on the model for any number of turns in a row.
func TestAnsweredQuestionIsNotAskedAgain(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "look"}}
	fi.clarify = ""
	runWith(t, fi, "осмотреться\nещё раз осмотреться\nquit\n")

	for i, p := range fi.pending {
		if p != "" {
			t.Errorf("parse %d received a question that was never asked: %q", i, p)
		}
	}
}

// The interlocutor reaches the parse: the conversation is with them, and
// "ask them again" cannot be parsed otherwise.
func TestInterlocutorReachesTheParse(t *testing.T) {
	fi := &fakeInterp{intent: &core.Intent{Verb: "talk_to",
		Args: core.Args{Target: "e_toke"}}}
	runWith(t, fi, "поздороваться с Токе\nа что нового\nquit\n")

	if len(fi.with) < 2 {
		t.Fatalf("parse called %d times", len(fi.with))
	}
	if fi.with[1] != "e_toke" {
		t.Errorf("interlocutor did not arrive: %q", fi.with[1])
	}
}

// Asking about inventory in words is as valid as using the command: the player
// is not required to know that one requires a phrase and the other a command.
// And it is not worth a model call — the game already has the answer.
func TestAskingAboutInventoryInWordsShowsIt(t *testing.T) {
	fi := &fakeInterp{clarify: "should not be needed"}
	g := renderGame(t)
	g.DB.Items["i_writ"] = store.Item{ID: "i_writ", Kind: "credential", Name: "Предписание магистрата"}
	g.Acquire("i_writ")

	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("что у меня в карманах?\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Предписание магистрата") {
		t.Errorf("inventory not shown:\n%s", out.String())
	}
	if len(fi.seen) != 0 {
		t.Errorf("interpreter spent on inventory query: %v", fi.seen)
	}
}

// "Reaching into a pocket" is an action, not a question about pockets: such a
// phrase goes to the interpreter, otherwise the game replies with a list instead
// of an action.
func TestReachingIntoAPocketIsNotAnInventoryQuery(t *testing.T) {
	fi := &fakeInterp{clarify: "что вы достаёте?"}
	var out bytes.Buffer
	s := NewSession(renderGame(t), strings.NewReader("достаю из кармана\nquit\n"), &out).
		WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if len(fi.seen) != 1 {
		t.Errorf("phrase did not reach the interpreter: %v", fi.seen)
	}
}

// An open question to someone who has nothing to say does not end in refusal:
// the turn executes, the player sees prose, not "cannot". A flat refusal on an
// attempt to speak is exactly the "witnesses are silent" problem that caused
// playtesters to decide the mechanic was unavailable to them.
func TestUnanswerableOpenQuestionDoesNotRefuse(t *testing.T) {
	g := renderGame(t)
	var out bytes.Buffer
	// e_toke in minimal.json holds no facts behind a question gate.
	s := NewSession(g, strings.NewReader("question toke\nquit\n"), &out)
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "cannot") {
		t.Errorf("open question ended in refusal:\n%s", out.String())
	}
}

// --- chat mode: one call gives parse and reply, core resolves ---

type fakeChat struct {
	intent     *core.Intent
	reply      string
	probe      string
	probeClass core.VerbClass
	clarify    string
	err        error
	calls      int
}

func (f *fakeChat) InterpretChat(_ context.Context, text string, with store.EntityID,
	pending string) (*core.Intent, string, core.Probe, string, error) {
	f.calls++
	return f.intent, f.reply, core.Probe{Text: f.probe, Class: f.probeClass}, f.clarify, f.err
}

func runChat(t *testing.T, fc *fakeChat, script string) (string, *core.Game) {
	t.Helper()
	g := renderGame(t)
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(script), &out).WithChat(fc)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String(), g
}

// The Master's reply comes BEFORE the outcome: that is the whole point — the
// player gets the answer immediately, then reads what it led to on the next line.
func TestChatReplyComesBeforeTheOutcome(t *testing.T) {
	fc := &fakeChat{
		intent: &core.Intent{Verb: "question", Args: core.Args{Target: "e_toke"}},
		reply:  "Вы поворачиваетесь к Токе.",
	}
	out, _ := runChat(t, fc, "спрошу Токе, что слышно\nquit\n")

	said := strings.Index(out, "поворачиваетесь")
	if said < 0 {
		t.Fatalf("Master reply not printed:\n%s", out)
	}
	// The turn reached the core: something must be printed after the reply,
	// otherwise the reply replaced the outcome rather than preceded it.
	if strings.TrimSpace(out[said:]) == "Вы поворачиваетесь к Токе." {
		t.Errorf("outcome not printed after reply:\n%s", out)
	}
}

// A core refusal eats the reply. Showing a lead-up to an action that will not
// happen is lying to the player: the core is above the Master, not the other way.
func TestChatRefusalEatsTheReply(t *testing.T) {
	fc := &fakeChat{
		// A topic the party does not know: the core will refuse on validation.
		intent: &core.Intent{Verb: "question",
			Args: core.Args{Target: "e_toke", Topic: "f_нет"}},
		reply: "Вы наклоняетесь к нему и спрашиваете вполголоса.",
	}
	out, _ := runChat(t, fc, "спрошу Токе про несуществующее\nquit\n")

	if strings.Contains(out, "наклоняетесь") {
		t.Errorf("reply shown for a turn the core rejected:\n%s", out)
	}
	if !strings.Contains(out, "cannot") {
		t.Errorf("refusal not printed:\n%s", out)
	}
}

// A core refusal must still count as a dry turn: a stuck player produces
// exactly refusals, and without this the companion is silent precisely when
// needed (docs/status.md §3.3). Chat mode must not lose this count.
func TestChatRefusalStillCountsAsADryTurn(t *testing.T) {
	fc := &fakeChat{
		intent: &core.Intent{Verb: "question",
			Args: core.Args{Target: "e_toke", Topic: "f_нет"}},
		reply: "Вы наклоняетесь к нему.",
	}
	// The "Harbour" case, not the minimal one: in the minimal case the only hint
	// is about a fact the party knows from the start, and there is nothing for
	// the companion to say — there would be nothing to test.
	g := harbourGame(t)
	fc.intent = &core.Intent{Verb: "question",
		Args: core.Args{Target: "e_bern", Topic: "f_нет"}}
	var out bytes.Buffer
	script := strings.Repeat("спрошу Берна про несуществующее\n", core.HintAfter) + "quit\n"
	if err := NewSession(g, strings.NewReader(script), &out).
		WithChat(fc).WithHunch().Run(); err != nil {
		t.Fatal(err)
	}

	for _, line := range g.Hints {
		if strings.Contains(out.String(), line) {
			return
		}
	}
	t.Errorf("hunch did not trigger after %d consecutive refusals:\n%s", core.HintAfter, out.String())
}

func harbourGame(t *testing.T) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/harbour/case.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(1).Stream("resolve")
	return core.NewGame(*withActorCharacter(cfg))
}

// System commands must not reach the model: the player must not be locked in a
// dialogue without help or a way out.
func TestChatLeavesCommandsAlone(t *testing.T) {
	fc := &fakeChat{intent: &core.Intent{Verb: "look"}}
	if _, _ = runChat(t, fc, "help\nfacts\nstate\nlook\nquit\n"); fc.calls != 0 {
		t.Errorf("commands went to the model: %d calls", fc.calls)
	}
}

// Unrecognised input becomes a question, not a refusal: chat mode negotiates at
// the vocabulary boundary the same way as ordinary parsing.
func TestChatClarifiesInsteadOfRefusing(t *testing.T) {
	fc := &fakeChat{clarify: "Что именно вы достаёте?"}
	out, _ := runChat(t, fc, "достаю из кармана\nquit\n")
	if !strings.Contains(out, "Что именно вы достаёте?") {
		t.Errorf("clarifying question not asked:\n%s", out)
	}
}

// A channel failure must not look like a world refusal: the player must
// understand the tool is at fault, not their idea.
func TestChatChannelFailureIsNotAWorldRefusal(t *testing.T) {
	fc := &fakeChat{err: errors.New("gateway closed")}
	out, _ := runChat(t, fc, "осмотреть бочки\nquit\n")
	if !strings.Contains(out, "gateway closed") {
		t.Errorf("channel failure not named:\n%s", out)
	}
}

// An experiment must be measured, not debated: the fraction of replies eaten by
// core refusals is its price. A high fraction means the model confidently
// replies to turns that the world does not permit.
func TestChatCountsRepliesAndTheOnesEatenByTheCore(t *testing.T) {
	g := renderGame(t)
	fc := &fakeChat{reply: "Вы наклоняетесь к нему."}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("прошёл\nотказ\nquit\n"), &out).WithChat(fc)

	// The first turn the world accepts, the second it does not.
	fc.intent = &core.Intent{Verb: "question", Args: core.Args{Target: "e_toke"}}
	s.Feed("прошёл")
	fc.intent = &core.Intent{Verb: "question",
		Args: core.Args{Target: "e_toke", Topic: "f_нет"}}
	s.Feed("отказ")

	shown, eaten := s.ChatStats()
	if shown != 1 || eaten != 1 {
		t.Errorf("shown %d, eaten %d; expected 1 and 1", shown, eaten)
	}
}

// The game asked "who?" — so the answer must FINISH the held intent, not start
// a new one. A live run hit exactly this: «"Where did you hear about the money?"»
// → "who?" → "Nils", and the player's question disappeared. A single name-word
// was intercepted as an address, and the Master replied "you start a conversation
// about the weather" instead of what was actually said.
func TestAnswerToWhomFinishesTheHeldIntent(t *testing.T) {
	g := twoNPCGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	NewSession(g, strings.NewReader("«Что за труп?»\nБерн\nquit\n"), &out).
		WithVoicer(fv).Run()

	if fv.last.Verb != "say" {
		t.Errorf("turn reached engine as %q, expected say: name replaced the line", fv.last.Verb)
	}
	if fv.last.Args.Target != "e_bern" {
		t.Errorf("addressee %q, expected e_bern", fv.last.Args.Target)
	}
	if !strings.Contains(fv.last.Args.Text, "труп") {
		t.Errorf("player's words did not arrive: %q", fv.last.Args.Text)
	}
}

// An unanswered "whom?" does not hold the intent forever: the player changed
// their mind, and locking them in a question they do not want to answer is not
// allowed.
func TestUnansweredWhomIsDroppedNotHeldForever(t *testing.T) {
	g := twoNPCGame(t)
	var out bytes.Buffer
	fv := &intentRecordingVoicer{}
	NewSession(g, strings.NewReader("«Что за труп?»\nlook\nquit\n"), &out).
		WithVoicer(fv).Run()

	if fv.last.Verb == "say" {
		t.Error("released line went to the engine together with another command")
	}
}

// addressGame — "Harbour" from the start: at the quay there are TWO people.
// One is substituted automatically, and with one NPC the addressee bug is
// invisible.
func addressGame(t *testing.T) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(1).Stream("resolve")
	return core.NewGame(*withActorCharacter(cfg))
}

// Look is not an address. A live run under -chat got "к кому ты обращаешься?"
// on "Осмотреться", and the turn was held: the look did not happen at all.
//
// The cause was two substitutions at once. ClassNone was used as the sign of an
// address, and look is in that class; the second sign was a non-empty Args.Text,
// which the interpreter fills for ANY verb because the player's words are needed
// by the actor even during a look.
func TestLookIsNotAnAddress(t *testing.T) {
	g := addressGame(t)
	fc := &fakeChat{intent: &core.Intent{Verb: "look", Args: core.Args{Text: "Осмотреться"}}}
	out, _ := runChatOn(t, g, fc, "Осмотреться\nquit\n")
	if strings.Contains(out, "whom are you addressing") {
		t.Errorf("look asked for an addressee:\n%s", out)
	}
	if !strings.Contains(out, "Пристань") {
		t.Errorf("look did not happen — turn held by question:\n%s", out)
	}
}

// Look gets no target even where only one NPC is present: a substituted target
// on an addressless turn goes to the actor, and the person replies to a look.
func TestLookGetsNoTargetEvenWithOneNPC(t *testing.T) {
	g := renderGame(t)
	fc := &fakeChat{intent: &core.Intent{Verb: "look", Args: core.Args{Text: "Осмотреться"}}}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("Осмотреться\nquit\n"), &out).WithChat(fc)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, e := range g.DB.CommandLog {
		if strings.Contains(string(e.Intent), "target") {
			t.Errorf("look was given an addressee: %s", e.Intent)
		}
	}
}

// Speech still requires an addressee: the rule narrowed to speech, not
// abolished. The player reads silence as a broken game.
func TestSpeechStillAsksWhom(t *testing.T) {
	g := addressGame(t)
	fc := &fakeChat{intent: &core.Intent{Verb: "say", Args: core.Args{Text: "добрый день"}}}
	out, _ := runChatOn(t, g, fc, "«добрый день»\nquit\n")
	if !strings.Contains(out, "whom are you addressing") {
		t.Errorf("speech without an addressee went into the void:\n%s", out)
	}
}

func runChatOn(t *testing.T, g *core.Game, fc *fakeChat, script string) (string, *core.Game) {
	t.Helper()
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(script), &out).
		WithChat(fc).WithJournal(NewJournal(g.DB, "s-addr", "snap", 1))
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String(), g
}
