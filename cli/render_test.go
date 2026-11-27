package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// withActorCharacter — the actor's character sheet no longer lives in case.json:
// the caller provides it. Tests that load a case through cases.Load use this
// helper for that. Does not overwrite an already-saved character: sessionOver
// calls it on a DB already played through, where Harm and other state is no
// longer at the starting value.
func withActorCharacter(cfg *core.Config) *core.Config {
	if _, ok := cfg.DB.CharacterByID(cfg.Actor); !ok {
		cfg.DB.SaveCharacter(&store.Character{ID: cfg.Actor, Grit: 3})
	}
	return cfg
}

func renderGame(t *testing.T) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(1).Stream("resolve")
	return core.NewGame(*withActorCharacter(cfg))
}

func refusedResult(msg string) core.TurnResult {
	return core.TurnResult{Refused: true, Refusal: msg}
}

func TestRefusalReadsDifferentlyFromFailure(t *testing.T) {
	// The player must immediately see the difference: a refusal did not spend a turn.
	g := renderGame(t)
	r := Render{}
	refusal := r.Turn(g, core.Intent{}, refusedResult("парти об этом ничего не знает"))
	if !strings.Contains(refusal, "cannot") {
		t.Errorf("refusal not marked as refusal: %q", refusal)
	}
	if strings.Contains(refusal, "FAIL") {
		t.Errorf("refusal presented as failure: %q", refusal)
	}
}

func TestFactsShowSourcesAndConfidence(t *testing.T) {
	g := renderGame(t)
	g.K.Learn("f_ligature", "e_body")
	g.K.Learn("f_ligature", "e_toke")
	out := Render{}.Facts(g)
	if !strings.Contains(out, "0.75") {
		t.Errorf("confidence not shown: %q", out)
	}
	if !strings.Contains(out, "e_body") || !strings.Contains(out, "e_toke") {
		t.Errorf("sources not shown: %q", out)
	}
}

func TestStateShowsAttemptsAndGrit(t *testing.T) {
	g := renderGame(t)
	out := Render{}.State(g)
	for _, want := range []string{"node", "grit", "attempt"} {
		if !strings.Contains(strings.ToLower(out), want) {
			t.Errorf("state missing %q: %q", want, out)
		}
	}
}

// TestStateSurfacesHarmOnlyWhenWounded — state prints meters from the ruleset
// descriptors and only surfaced ones: a wound is silent at full health and
// surfaces on injury. This is the same surfacing that the client will receive,
// verified here in the console output.
func TestStateSurfacesHarmOnlyWhenWounded(t *testing.T) {
	g := renderGame(t)
	if strings.Contains(Render{}.State(g), "wounds") {
		t.Errorf("state showed wounds at full health: %q", Render{}.State(g))
	}
	g.DB.Characters[g.Actor].Harm = 1
	if !strings.Contains(Render{}.State(g), "wounds: 1/3") {
		t.Errorf("wound did not surface in state: %q", Render{}.State(g))
	}
}

func TestRenderNeverPrintsTruth(t *testing.T) {
	g := renderGame(t)
	all := Render{}.Scene(g) + Render{}.Facts(g) + Render{}.State(g) + Render{}.Clocks(g)
	for _, leak := range []string{"toke_is_killer", "<redacted>"} {
		if strings.Contains(all, leak) {
			t.Errorf("output contains %q", leak)
		}
	}
}

func TestHelpListsEveryPlayerCommand(t *testing.T) {
	out := Render{}.Help()
	for _, cmd := range []string{"question", "examine", "search", "compare",
		"cross_reference", "stake_out", "theorize", "accuse", "facts", "state", "clocks"} {
		if !strings.Contains(out, cmd) {
			t.Errorf("help does not mention %q", cmd)
		}
	}
}

// survey — the only mechanism under the gate criterion "is it clear what to do
// next without a hint". The list must be honest: holders and props in one list,
// without marking. A marked list is a solution map.
func TestSurveyListsPropsAndHoldersWithoutMarking(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Survey(g)

	for _, want := range []string{"Тело Халдена", "Ящики у стены", "Погасший фонарь"} {
		if !strings.Contains(out, want) {
			t.Errorf("survey missing target %q: %q", want, out)
		}
	}

	prefixes := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "·") {
			continue
		}
		prefixes[line[:strings.Index(line, "·")+len("·")]] = true
	}
	if len(prefixes) != 1 {
		t.Errorf("targets marked differently, list reveals the graph: %q", out)
	}
}

// Order is arbitrary but stable: a scripted run must be reproducible, and the
// player must not see the list being reshuffled.
func TestSurveyOrderIsStable(t *testing.T) {
	g := renderGame(t)
	first := Render{}.Survey(g)
	for i := 0; i < 20; i++ {
		got := Render{}.Survey(g)
		if got != first {
			t.Fatalf("survey order drifted on run %d:\n%q\n%q", i, first, got)
		}
	}
}

// A safe transition does not touch the dice, and printing "[d20=0 vs 0]" means
// showing the player a roll that never happened.
func TestNoRollNoRollLine(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Turn(g, core.Intent{}, core.TurnResult{Res: &core.Resolution{Class: core.OutcomeSuccess}})
	if strings.Contains(out, "d20") {
		t.Errorf("non-existent roll was printed: %q", out)
	}
}

// The cost of failure must be visible in the same turn. A tick that only becomes
// noticeable when the clock fills is not a cost — it is a surprise twenty minutes later.
func TestCostIsShownTheSameTurn(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Turn(g, core.Intent{}, core.TurnResult{
		Res:   &core.Resolution{Class: core.OutcomeFail, Log: core.RollLog{Die: 4}},
		Costs: []core.CostKind{core.CostTickClock, core.CostDispositionDown},
	})
	for _, want := range []string{"clocks", "disposition"} {
		if !strings.Contains(out, want) {
			t.Errorf("cost %q not shown: %q", want, out)
		}
	}
}

func TestSuccessShowsNoCostLine(t *testing.T) {
	g := renderGame(t)
	out := Render{}.Turn(g, core.Intent{}, core.TurnResult{
		Res: &core.Resolution{Class: core.OutcomeSuccess, Log: core.RollLog{Die: 18}},
	})
	if strings.Contains(out, "цена") {
		t.Errorf("success has a cost: %q", out)
	}
}

// --- Master prose ---

type fakeNarrator struct {
	prose    string
	err      error
	calls    int
	frames   []string
	outcome  []string
	kinds    []ProseKind
	speaking []string
}

func (n *fakeNarrator) Narrate(_ context.Context, p Prose) (string, error) {
	n.calls++
	n.kinds = append(n.kinds, p.Kind)
	n.frames = append(n.frames, p.Frame)
	n.outcome = append(n.outcome, p.Outcome...)
	n.speaking = append(n.speaking, p.Speaking)
	return n.prose, n.err
}

// The scene is described by the Master, not by static flavour. The structure
// stays in code: heading, targets, exits are printed by the presenter.
func TestMasterProseReplacesFlavourInScene(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "Дождь не унимается, доски скользят."}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)

	got := s.r.Scene(g)
	if !strings.Contains(got, "Дождь не унимается") {
		t.Errorf("Master prose did not reach the scene: %q", got)
	}
	if !strings.Contains(got, "==") {
		t.Errorf("scene structure was lost: %q", got)
	}
	if n.calls != 1 || !strings.Contains(n.frames[0], g.Flavour("look."+string(g.Node))) {
		t.Errorf("authored frame did not reach the Master: %d %v", n.calls, n.frames)
	}
}

// Mechanical lines do not belong to the Master: the roll, "learned" and cost
// are printed by code — otherwise prose would start lying about mechanics.
func TestMechanicalLinesStayWithTheCode(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "Вы всматриваетесь в темноту склада."}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)

	res := g.Apply(core.Intent{Verb: "examine", Args: core.Args{Target: "e_body"}})
	got := s.r.Turn(g, core.Intent{}, res)
	if !strings.Contains(got, "Вы всматриваетесь") {
		t.Errorf("Master prose did not reach the outcome: %q", got)
	}
	if len(res.Learned) > 0 && !strings.Contains(got, "+ узнали") {
		t.Errorf("mechanical line disappeared: %q", got)
	}
	// The outcome must reach the Master: they describe what happened.
	if n.calls != 1 {
		t.Fatalf("Master called %d times", n.calls)
	}
}

// A Master failure does not crash the turn: the authored text is printed, as
// without -nl.
func TestNarratorFailureFallsBackToAuthoredProse(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{err: errors.New("gateway closed")}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)

	got := s.r.Scene(g)
	if !strings.Contains(got, g.Flavour("look."+string(g.Node))) {
		t.Errorf("authored prose was not substituted after failure: %q", got)
	}
}

// Without a Master everything is as before: authored text is printed.
func TestWithoutNarratorAuthoredProseIsPrinted(t *testing.T) {
	g := renderGame(t)
	s := NewSession(g, strings.NewReader(""), &strings.Builder{})
	if got := s.r.Scene(g); !strings.Contains(got, g.Flavour("look."+string(g.Node))) {
		t.Errorf("authored prose not printed: %q", got)
	}
}

// A silent superstructure failure is the worst kind: the player sees just pale
// text, and the developer sees nothing. This is exactly how Master prose was
// not working for a whole phase with written code and green tests.
func TestNarratorFailureIsReported(t *testing.T) {
	g := renderGame(t)
	var out strings.Builder
	s := NewSession(g, strings.NewReader(""), &out).
		WithNarrator(&fakeNarrator{err: errors.New("role not routed")})

	fmt.Fprint(&out, s.r.Scene(g))
	if !strings.Contains(out.String(), "role not routed") {
		t.Errorf("Master failure not named to the player:\n%s", out.String())
	}
	// Named once, not on every line of prose: noise is worse than silence.
	if n := strings.Count(out.String(), "role not routed"); n != 1 {
		t.Errorf("failure named %d times", n)
	}
}

// Scene and outcome are different Master tasks, and the code distinguishes them
// rather than guessing from an empty outcome: a social turn has no mechanics at
// all, and "say hello" was described as "the player looks around".
func TestProseKindTellsPlaceFromOutcome(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "prose"}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)

	s.r.Scene(g)
	talk := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_toke"}}
	s.r.Turn(g, talk, g.Apply(talk))

	if len(n.kinds) != 2 {
		t.Fatalf("prose calls: %d", len(n.kinds))
	}
	if n.kinds[0] != ProsePlace {
		t.Errorf("scene described as %q", n.kinds[0])
	}
	if n.kinds[1] != ProseOutcome {
		t.Errorf("social turn described as %q — it has no mechanics, but it is an outcome", n.kinds[1])
	}
}

// Outcome prose is printed BEFORE the character's line, so the Master must
// know who will speak next — otherwise they will finish the sentence and
// contradict them.
func TestSpeakerReachesTheNarrator(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "prose"}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)

	talk := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_toke"}}
	s.r.Turn(g, talk, g.Apply(talk))
	if len(n.speaking) != 1 || n.speaking[0] == "" {
		t.Fatalf("speaker did not reach the Master: %v", n.speaking)
	}
	if !strings.Contains(n.speaking[0], "Токе") {
		t.Errorf("speaker named as %q", n.speaking[0])
	}

	// Examining a thing gives no one the floor: a prohibition there would be noise.
	look := core.Intent{Verb: "examine", Args: core.Args{Target: "e_body"}}
	s.r.Turn(g, look, g.Apply(look))
	if got := n.speaking[1]; got != "" {
		t.Errorf("speaker named as %q where no one is to reply", got)
	}
}

// The player must see what they are carrying: they will need to present it by
// name, and guessing pocket contents is not the game.
func TestItemsListsWhatYouCarry(t *testing.T) {
	g := renderGame(t)
	g.DB.Items["i_writ"] = store.Item{ID: "i_writ", Kind: "credential",
		Name: "Предписание магистрата", Text: "Лист с печатью магистрата."}
	g.Acquire("i_writ")

	got := Render{}.Items(g)
	if !strings.Contains(got, "i_writ") || !strings.Contains(got, "Предписание магистрата") {
		t.Errorf("list did not name the item:\n%s", got)
	}
}

// Empty pockets are not an error and not an empty screen.
func TestEmptyItemsSaysSo(t *testing.T) {
	if got := (Render{}).Items(renderGame(t)); strings.TrimSpace(got) == "" {
		t.Error("empty inventory printed nothing")
	}
}

// The command is in help: otherwise it is learned from source code.
func TestHelpMentionsItems(t *testing.T) {
	if !strings.Contains(Render{}.Help(), "items") {
		t.Error("help does not mention the items command")
	}
}

// Who speaks a fact is decided by the core, and the attribution must read that
// decision rather than re-derive it from "does the turn have Learned". That
// signal was too coarse: it silenced both the guard who has something to say
// and the corpse that has nothing.
func TestSpeakerFollowsTheCoreDecision(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "prose"}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)
	talkTo := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_toke"}}

	// A fact from a person in the scene: they will speak it, so the Master must
	// not speak for them. The outcome is passed directly — this test is about
	// attribution branching, not fact delivery.
	s.r.Turn(g, talkTo, core.TurnResult{FlavourKey: "talk_to",
		Learned:  []core.Learned{{Fact: "f_ligature", From: "e_toke"}},
		SpokenBy: "e_toke"})
	if got := n.speaking[0]; got == "" {
		t.Error("Master allowed to speak for someone who is about to speak the fact")
	}

	// A fact from a thing: no one is there to speak it, and the Master is the
	// only voice. Forbidding their reaction means losing it entirely — a live run
	// lost exactly this: the guard's reaction to the presented writ.
	s.r.Turn(g, talkTo, core.TurnResult{FlavourKey: "talk_to",
		Learned: []core.Learned{{Fact: "f_ligature", From: "e_body"}}})
	if got := n.speaking[1]; got != "" {
		t.Errorf("Master forbidden to speak for %q even though no one else will", got)
	}

	// A turn with no delivery: the character will reply on the next line, the prohibition is needed.
	s.r.Turn(g, talkTo, core.TurnResult{FlavourKey: "talk_to"})
	if got := n.speaking[2]; got == "" {
		t.Error("Master allowed to speak for someone who is about to reply")
	}

}

// The facts screen legend explained the asterisk and was silent about whether
// it is mandatory. The second playtest concluded that accusation requires three
// independent sources, and stopped having everything needed: confirmation makes
// the case strong, but accusation is possible without it.
func TestFactsLegendDoesNotImplyAGate(t *testing.T) {
	g := renderGame(t)
	got := Render{}.Facts(g)
	if !strings.Contains(got, "accuse") {
		t.Errorf("legend does not say that confirmation is not a condition for accusing:\n%s", got)
	}
}

// The fact's content is not given to the Master when a character will speak it.
// Forbidding "do not speak for them" is not enough: a live run got exactly this
// — the Master must show how the turn ended, and it ended with a fact, so they
// put the fact in Nils's quotation marks. Then Nils said the same thing himself.
// Fixed not by wording but by giving nothing to say: the prompt has no content.
func TestNarratorIsNotGivenAFactSomebodyElseWillSpeak(t *testing.T) {
	g := renderGame(t)
	n := &fakeNarrator{prose: "prose"}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithNarrator(n)
	talkTo := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_toke"}}

	// A person speaks the fact: the Master does not receive it at all.
	out := s.r.Turn(g, talkTo, core.TurnResult{FlavourKey: "talk_to",
		Learned:  []core.Learned{{Fact: "f_ligature", From: "e_toke"}},
		SpokenBy: "e_toke"})
	for _, o := range n.outcome {
		if strings.HasPrefix(o, "learned:") {
			t.Errorf("Master given what the character will say: %q", o)
		}
	}
	// The receipt is still there: a voice failure must not cost the knowledge.
	if !strings.Contains(out, "+ learned:") {
		t.Errorf("receipt disappeared:\n%s", out)
	}

	// A fact from a thing has no one to speak it — the content is needed by the
	// Master here, otherwise the turn outcome remains undescribed.
	n.outcome = nil
	s.r.Turn(g, core.Intent{Verb: "examine", Args: core.Args{Target: "e_body"}},
		core.TurnResult{FlavourKey: "examine",
			Learned: []core.Learned{{Fact: "f_ligature", From: "e_body"}}})
	var told bool
	for _, o := range n.outcome {
		if strings.HasPrefix(o, "learned:") {
			told = true
		}
	}
	if !told {
		t.Errorf("fact from a thing did not reach the Master: %v", n.outcome)
	}
}
