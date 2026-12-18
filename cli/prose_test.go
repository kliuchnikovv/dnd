package cli

import (
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

func proseGame(t *testing.T) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	return core.NewGame(*withActorCharacter(cfg))
}

// The briefing is not gated on state: State is intentionally empty, Frame is
// the authored text.
func TestBriefingProseHasNoState(t *testing.T) {
	g := proseGame(t)
	p := BriefingProse(g)
	if p.Kind != ProseBriefing {
		t.Fatalf("kind %q", p.Kind)
	}
	if len(p.State) != 0 {
		t.Fatalf("briefing has a state: %v", p.State)
	}
}

// Place prose carries the examine frame and the state digest — the same ones
// that Render.Scene prints.
func TestPlaceProseCarriesFrameAndState(t *testing.T) {
	g := proseGame(t)
	p := PlaceProse(g)
	if p.Kind != ProsePlace {
		t.Fatalf("kind %q", p.Kind)
	}
	if p.Frame != g.Flavour("look."+string(g.Node)) {
		t.Fatalf("place frame diverged from Flavour")
	}
	if len(p.State) == 0 {
		t.Fatalf("place prose without digest — nothing to gate on")
	}
}

// A refused turn produces no outcome prose: there is nothing to describe.
func TestOutcomeProseSkipsRefused(t *testing.T) {
	g := proseGame(t)
	if _, ok := OutcomeProse(g, core.Intent{}, core.TurnResult{Refused: true}); ok {
		t.Fatal("refused turn must not have outcome prose")
	}
	if _, ok := OutcomeProse(g, core.Intent{}, core.TurnResult{}); ok {
		t.Fatal("without FlavourKey there is no outcome prose")
	}
}

// NPC reply: a conversation turn with a speaker and an authored frame produces
// ProseReply with the speaker's name; without a speaker or without a frame it
// does not (nothing to say / no one to say it).
func TestReplyProse(t *testing.T) {
	g := proseGame(t)
	talk := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_bern"}}

	p, ok := ReplyProse(g, talk, core.TurnResult{FlavourKey: "talk.e_bern"})
	if !ok {
		t.Fatal("conversation turn with a speaker must have a reply")
	}
	if p.Kind != ProseReply {
		t.Fatalf("kind %q, want reply", p.Kind)
	}
	if p.Speaking != "Берн, стражник" {
		t.Fatalf("speaker %q", p.Speaking)
	}
	if p.SpeakerID != "e_bern" {
		t.Fatalf("speakerID %q, want e_bern", p.SpeakerID)
	}

	if _, ok := ReplyProse(g, core.Intent{Verb: "examine", Args: core.Args{Target: "e_bern"}}, core.TurnResult{FlavourKey: "examine.e_bern"}); ok {
		t.Fatal("non-social examine on NPC without Learned must not trigger ReplyProse")
	}
	g.DB.Entities[store.EntityID(g.Actor)] = store.Entity{ID: store.EntityID(g.Actor), Name: "Hero", Kind: store.EntityNPC, Node: g.Node}
	if _, ok := ReplyProse(g, core.Intent{Verb: "talk_to", Args: core.Args{Target: store.EntityID(g.Actor)}}, core.TurnResult{FlavourKey: "talk_to"}); ok {
		t.Fatal("actor entity must not trigger ReplyProse")
	}
	if _, ok := ReplyProse(g, core.Intent{}, core.TurnResult{FlavourKey: "talk.e_bern"}); ok {
		t.Fatal("without a target NPC there is no one to speak — no reply")
	}
	if _, ok := ReplyProse(g, talk, core.TurnResult{}); ok {
		t.Fatal("without FlavourKey the reply has nothing to ground on")
	}
	if _, ok := ReplyProse(g, talk, core.TurnResult{FlavourKey: "talk.e_bern", Refused: true}); ok {
		t.Fatal("refused turn has no reply")
	}
}

// The responding NPC's card arrives with the frame: without it the Master saw
// only the small-talk line and started about the weather every time identically.
// Verify that voice and biography from the dossier are attached, and that the
// last-round memory is present.
func TestReplyProseCarriesSpeakerCard(t *testing.T) {
	g := proseGame(t)
	// One conversation round in the dossier: the next turn's reply must see the
	// previous one, otherwise it will repeat it verbatim (a live playtest did
	// exactly that).
	g.D.Remember("e_bern", "Добрый день!",
		"Погода? Да что тут о ней говорить.", 1)

	p, ok := ReplyProse(g, core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_bern"}},
		core.TurnResult{FlavourKey: "talk.e_bern"})
	if !ok || p.Speaker == nil {
		t.Fatal("reply has no speaker card")
	}
	if p.Speaker.Name == "" || p.Speaker.Voice == "" || p.Speaker.Life == "" {
		t.Fatalf("card without voice/biography: %+v", p.Speaker)
	}
	if len(p.Speaker.Recent) == 0 {
		t.Fatal("card has no last-round memory — the Master will repeat it verbatim")
	}
}
