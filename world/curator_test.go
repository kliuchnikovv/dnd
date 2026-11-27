package world

import (
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/propose"
	"github.com/kliuchnikovv/dnd/store"
)

// newGame — a game with just enough to propose against.
func newGame() *core.Game {
	db := store.NewDB()
	db.Locations["n_quay"] = store.Location{ID: "n_quay"}
	return core.NewGame(core.Config{DB: db, World: store.NewDB(), Start: "n_quay"})
}

// proposeAs — a proposal through the capability gate, as a named role.
func proposeAs(g *core.Game, role llm.Role, m core.Mutation) (core.Applied, core.Refusal) {
	return propose.Mutation(g, role, m)
}

// A curator may propose a world event: the capability registry says so.
func TestTheCuratorMayProposeAWorldEvent(t *testing.T) {
	g := newGame()
	c := &Curator{Game: g, World: "w"}

	app, ref := c.Propose("weather", "rain", 3)
	if ref.Refused() {
		t.Fatalf("the curator was refused: %s", ref.Reason)
	}
	if app.Kind != core.MutWorldEvent {
		t.Errorf("the verdict carries %q", app.Kind)
	}
	if len(g.World.WorldEvents) != 1 {
		t.Fatalf("the event was not recorded: %d", len(g.World.WorldEvents))
	}
	ev := g.World.WorldEvents[0]
	if ev.Topic != "weather" || ev.Text != "rain" {
		t.Errorf("the event carries %+v", ev)
	}
	if ev.At != 3 {
		t.Errorf("the event is at turn %d, expected 3", ev.At)
	}
}

// The role that is not the curator may not propose a world event. The
// capability gate is the whole point of the registry: a second list of roles
// would lag behind the permissions.
func TestAnotherRoleMayNotProposeAWorldEvent(t *testing.T) {
	g := newGame()
	m := core.Mutation{
		Kind: core.MutWorldEvent, Target: "w", Text: "weather", Payload: "rain",
	}
	_, ref := proposeAs(g, llm.RoleNarrator, m)
	if !ref.Refused() {
		t.Fatal("the narrator proposed a world mutation")
	}
	if len(g.World.WorldEvents) != 0 {
		t.Errorf("the event was recorded anyway: %d", len(g.World.WorldEvents))
	}
}

// The core refuses an event about a case fact. The case is written by the
// author, and a world event that carries a fact of the case would be a
// second way to hand it out.
func TestAnEventAboutACaseFactIsRefused(t *testing.T) {
	g := newGame()
	c := &Curator{Game: g, World: "w"}

	_, ref := c.Propose("f_body_found", "the body was found in the warehouse", 1)
	if !ref.Refused() {
		t.Fatal("a world event about a case fact was accepted")
	}
	if len(g.World.WorldEvents) != 0 {
		t.Errorf("the event was recorded anyway: %d", len(g.World.WorldEvents))
	}
}

// The event needs a world, a topic and a text. An event that says nothing
// nobody can look up and nobody can read.
func TestAnIncompleteEventIsRefused(t *testing.T) {
	g := newGame()

	cases := []struct {
		name string
		m    core.Mutation
	}{
		{"no world", core.Mutation{Kind: core.MutWorldEvent, Text: "weather", Payload: "rain"}},
		{"no topic", core.Mutation{Kind: core.MutWorldEvent, Target: "w", Payload: "rain"}},
		{"no text", core.Mutation{Kind: core.MutWorldEvent, Target: "w", Text: "weather"}},
	}
	for _, c := range cases {
		_, ref := g.ProposeMutation(c.m)
		if !ref.Refused() {
			t.Errorf("%s: the event was accepted", c.name)
		}
	}
}

// The outbox holds what the world log holds: the record of an event and its
// publication must not diverge.
func TestTheEventGoesToTheOutbox(t *testing.T) {
	g := newGame()
	c := &Curator{Game: g, World: "w"}
	c.Propose("weather", "rain", 3)

	pending := g.World.PendingOutbox()
	if len(pending) != 1 {
		t.Fatalf("the outbox holds %d messages, expected one", len(pending))
	}
	if pending[0].WorldID != "w" || pending[0].Topic != "weather" {
		t.Errorf("the message carries %+v", pending[0])
	}
}

// The worker publishes what the log holds, and publishing is idempotent.
func TestTheWorkerPublishesTheOutbox(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})
	db.AppendOutbox(store.OutboxMessage{WorldID: "w", Topic: "weather"})

	w := New(db, Policy{})
	w.Run()

	if len(db.PendingOutbox()) != 0 {
		t.Errorf("the outbox still holds %d unpublished messages", len(db.PendingOutbox()))
	}
}

// The whole path: the curator proposes, the core records, the worker
// applies, and the next turn's scene sees the world.
func TestTheWholePathFromProposalToTheNextScene(t *testing.T) {
	g := newGame()
	c := &Curator{Game: g, World: "w"}

	if _, ref := c.Propose("tide", "low", 1); ref.Refused() {
		t.Fatalf("the proposal was refused: %s", ref.Reason)
	}
	// Recorded, but not applied: the world has not moved yet.
	if _, ok := g.World.WorldFact(store.WorldKey{WorldID: "w", Topic: "tide"}); ok {
		t.Fatal("the world moved at the proposal")
	}

	w := New(g.World, Policy{})
	out := w.Run()
	if out.Admitted != 1 {
		t.Fatalf("the worker admitted %d events, expected one", out.Admitted)
	}

	// The world fact reaches the canon, and the canon is what the Master's
	// prompt carries — that is the bridge into the next turn's scene.
	snap := w.Snapshot("w")
	snap.ProjectInto(g.DB, g.CaseID)
	f, ok := g.DB.Canon[store.CanonKey{CaseID: g.CaseID, Topic: "tide"}]
	if !ok {
		t.Fatal("the world fact did not reach the canon")
	}
	if f.Text != "low" {
		t.Errorf("the canon holds %q, expected %q", f.Text, "low")
	}
}
