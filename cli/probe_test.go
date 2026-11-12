package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// A probe lands as prose, not as a refusal. Before this branch the same input
// reached the player as "that won't work: the vocabulary does not cover it" —
// system-speak about the game's internals instead of a world response (ADR-0003, T1).
func TestProbeLandsAsProseNotRefusal(t *testing.T) {
	g := renderGame(t)
	fi := &fakeInterp{probe: "принюхивается к воздуху за бочками"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("принюхиваюсь за бочками\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	got := out.String()
	if strings.Contains(got, "так не получится") || strings.Contains(got, "нельзя:") {
		t.Errorf("probe arrived as a refusal:\n%s", got)
	}
	if !strings.Contains(got, probeFallback) {
		t.Errorf("no probe response:\n%s", got)
	}
}

// A pure probe costs no turn: observation is free, like look. Otherwise
// exploration would spend clock ticks, and ticks are case pressure.
func TestProbeCostsNoTime(t *testing.T) {
	g := renderGame(t)
	before := g.C.Snapshot()
	fi := &fakeInterp{probe: "ковыряет щель в настиле"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("ковыряю щель\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	after := g.C.Snapshot()
	for i := range before {
		if before[i].Filled != after[i].Filled {
			t.Errorf("probe ticked clock %q: %d → %d",
				before[i].ID, before[i].Filled, after[i].Filled)
		}
	}
}

// probeGame — a node where behind the body stands an authored gate on an
// unknown fact, and a pile of nets is inert. minimal.json does not work here:
// its only fact is known from the start, so the target is exhausted before the
// first turn.
func probeGame(t *testing.T) *core.Game {
	t.Helper()
	db := store.NewDB()
	db.Locations["n_quay"] = store.Location{ID: "n_quay", Name: "Пристань"}
	db.Entities["e_body"] = store.Entity{ID: "e_body", Name: "Тело Халдена",
		Kind: store.EntityThing, Node: "n_quay"}
	db.Props["n_quay"] = []store.SceneProp{
		{ID: "p_nets", Node: "n_quay", Name: "Ворох сетей", Kind: "clutter"},
	}
	db.Characters["pc"] = &store.Character{ID: "pc", Grit: 3}
	db.Facts["f_ligature"] = store.Fact{ID: "f_ligature", Key: "След шнура на шее"}
	db.Holders["f_ligature"] = []store.FactHolder{{
		FactID: "f_ligature", HolderID: "e_body", Mandatory: true,
		Gate: store.Gate{Verbs: []string{"examine"}, Threshold: "easy"},
	}}
	db.Clocks["c_suspicion"] = &store.Clock{ID: "c_suspicion", Segments: 6, TickPolicy: "on_cost"}
	return core.NewGame(core.Config{
		DB: db, Rules: threshold.New(), Dice: dice.NewSource(1).Stream("resolve"),
		Truth:   accusation.NewTruth("toke", "cord", "night", "debt"),
		Flavour: map[string]string{}, Start: "n_quay", Actor: "pc",
	})
}

// A probe that named an authored target becomes a full turn: journal, core,
// fact. This is how authored content becomes reachable with words, not only
// with a command.
func TestProbeOnAuthoredTargetBecomesATurn(t *testing.T) {
	g := probeGame(t)
	fi := &fakeInterp{probe: "щупает шею у тела"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("щупаю шею у тела\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !g.K.Knows("f_ligature") {
		t.Errorf("probe did not reach the authored fact:\n%s", out.String())
	}
	if strings.Contains(out.String(), probeFallback) {
		t.Errorf("matched probe went to narration:\n%s", out.String())
	}
}

// An unmatched probe leaves the canon untouched — no facts, no clocks. Canon
// only changes through the core's validated path.
func TestUnmatchedProbeLeavesCanonAlone(t *testing.T) {
	g := probeGame(t)
	fi := &fakeInterp{probe: "ковыряет ворох сетей"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("ковыряю сети\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if g.K.Knows("f_ligature") {
		t.Error("pure probe produced a fact")
	}
	if !strings.Contains(out.String(), probeFallback) {
		t.Errorf("no probe response:\n%s", out.String())
	}
}

// The response to a pure probe is a prose request to the Master, not a ready
// line. Without the Master the frame is printed: a game without models must work
// as it did before.
func TestPureProbeAsksTheMasterForProse(t *testing.T) {
	g := probeGame(t)
	var got Prose
	r := Render{Narrate: func(p Prose) string {
		got = p
		return "Сети пахнут тиной; ничего, кроме тины."
	}}
	fi := &fakeInterp{probe: "ковыряет ворох сетей"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("ковыряю сети\nquit\n"), &out).WithInterpreter(fi)
	s.r = r
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got.Kind != ProseProbe {
		t.Errorf("prose request arrived with kind %q", got.Kind)
	}
	if got.Probe != "ковыряет ворох сетей" {
		t.Errorf("probe did not reach the Master: %q", got.Probe)
	}
	if !strings.Contains(out.String(), "ничего, кроме тины") {
		t.Errorf("Master's prose not printed:\n%s", out.String())
	}
}

// The Master must not be given what the party does not know. The whole request
// is verified, not just the frame: a leak travels the same path as prose
// (ADR-0003, T2).
func TestProbeProseNamesNoUnknownFact(t *testing.T) {
	g := probeGame(t)
	var got Prose
	s := NewSession(g, strings.NewReader("ковыряю сети\nquit\n"), &bytes.Buffer{}).
		WithInterpreter(&fakeInterp{probe: "ковыряет ворох сетей"})
	s.r = Render{Narrate: func(p Prose) string { got = p; return "" }}
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	material := got.Frame + " " + got.Probe + " " +
		strings.Join(got.Scene, " ") + " " + strings.Join(got.Outcome, " ")
	for id, f := range g.DB.Facts {
		if g.K.Knows(id) {
			continue
		}
		if f.Key != "" && strings.Contains(material, f.Key) {
			t.Errorf("unknown fact %q leaked into the probe prose request", f.Key)
		}
	}
}

// In chat mode a probe takes the same route: authored first, then narration.
// Chat must not have a separate branch — two parses of the same phrase would
// diverge silently.
func TestChatProbeRoutesLikeTheOtherMode(t *testing.T) {
	g := probeGame(t)
	fc := &fakeChat{probe: "щупает шею у тела"}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("щупаю шею у тела\nquit\n"), &out).WithChat(fc)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !g.K.Knows("f_ligature") {
		t.Errorf("chat-mode probe did not reach the authored fact:\n%s", out.String())
	}
}

// The Master's reply does not precede a probe. A reply precedes an ACTION; for
// a probe the response IS the whole text: showing both would describe the same
// event twice, the second time in the same voice.
func TestChatReplyDoesNotPrecedeAProbe(t *testing.T) {
	g := probeGame(t)
	fc := &fakeChat{probe: "ковыряет ворох сетей", reply: "Вы тянетесь к сетям."}
	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("ковыряю сети\nquit\n"), &out).WithChat(fc)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.Contains(out.String(), "Вы тянетесь к сетям") {
		t.Errorf("reply preceded the probe — one event described twice:\n%s", out.String())
	}
	if !strings.Contains(out.String(), probeFallback) {
		t.Errorf("no probe response:\n%s", out.String())
	}
}

// A chat-mode probe leaves an audit trail: the model spoke on untrusted input,
// and injection lives exactly here (ADR-0002, ADR-0003 T4).
func TestChatProbeLeavesAnAuditTrail(t *testing.T) {
	g := probeGame(t)
	fc := &fakeChat{probe: "ковыряет ворох сетей"}
	s := NewSession(g, strings.NewReader("ковыряю сети\nquit\n"), &bytes.Buffer{}).
		WithChat(fc).WithJournal(NewJournal(g.DB, "s-chat-probe", "snap", 1))
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	var found bool
	for _, e := range g.DB.Audit {
		if strings.Contains(e.LLMProposal, "ковыряет ворох сетей") {
			found = true
		}
	}
	if !found {
		t.Errorf("chat-mode probe left no trace in the audit: %+v", g.DB.Audit)
	}
	if len(g.DB.CommandLog) != 0 {
		t.Errorf("pure probe reached the command log: %+v", g.DB.CommandLog)
	}
}

// A class hint travels from the parser to the core — otherwise the channel
// exists only on paper. Delivery is what is verified: the body has two authored
// gates on different verbs, and without the hint a probe would land on the first
// of them.
func TestProbeClassHintReachesTheCore(t *testing.T) {
	newGame := func() *core.Game {
		g := probeGame(t)
		g.DB.Facts["f_wound"] = store.Fact{ID: "f_wound", Key: "Рана от удара"}
		g.DB.Holders["f_wound"] = []store.FactHolder{{
			FactID: "f_wound", HolderID: "e_body", Mandatory: true,
			Gate: store.Gate{Verbs: []string{"grapple"}, Threshold: "hard"},
		}}
		return g
	}
	run := func(g *core.Game, class core.VerbClass) string {
		var out bytes.Buffer
		fi := &fakeInterp{probe: "берётся за тело", probeClass: class}
		s := NewSession(g, strings.NewReader("берусь за тело\nquit\n"), &out).WithInterpreter(fi)
		if err := s.Run(); err != nil {
			t.Fatalf("run: %v", err)
		}
		return out.String()
	}

	plain := newGame()
	out := run(plain, "")
	if !plain.K.Knows("f_ligature") || plain.K.Knows("f_wound") {
		t.Errorf("without hint probe did not land on examine:\n%s", out)
	}

	hinted := newGame()
	out = run(hinted, core.ClassAttack)
	if !hinted.K.Knows("f_wound") {
		t.Errorf("attack hint did not reach the core:\n%s", out)
	}
}

// A class hint does not produce a turn where the author wrote nothing. Otherwise
// a model-supplied class would become a way to open actions that do not exist in
// the case.
func TestProbeClassHintCreatesNoTurnOfItsOwn(t *testing.T) {
	g := probeGame(t)
	var out bytes.Buffer
	fi := &fakeInterp{probe: "бьёт по вороху сетей", probeClass: core.ClassAttack}
	s := NewSession(g, strings.NewReader("бью по сетям\nquit\n"), &out).WithInterpreter(fi)
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if g.K.Knows("f_ligature") {
		t.Error("hint opened a fact on a target the author put nothing behind")
	}
	if !strings.Contains(out.String(), probeFallback) {
		t.Errorf("probe with hint did not land as prose:\n%s", out.String())
	}
}
