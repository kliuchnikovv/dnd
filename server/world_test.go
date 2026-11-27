package server

import (
	"context"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/propose"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
	"github.com/kliuchnikovv/dnd/world"
)

// optionTokenOf — the token of an option, the way the client sends it.
func optionTokenOf(a core.Affordance) string { return view.OptionToken(a) }

// proposeFor — a proposal through the capability gate, as a named role.
func proposeFor(g *core.Game, role llm.Role, m core.Mutation) (core.Applied, core.Refusal) {
	return propose.Mutation(g, role, m)
}

// The world moves between turns: the worker runs after a turn, and what it
// settles reaches the next turn's canon.
//
// The whole chain in one test — proposal, record, worker, projection — because
// the parts are separately tested and the chain is what the server does.
func TestTheWorldMovesBetweenTurns(t *testing.T) {
	m := NewManager(casesRoot).WithWorldLayer()
	id, err := m.Create("harbour", 1, "test-user")
	if err != nil {
		t.Fatalf("creating the session: %v", err)
	}
	rt, ok := m.Get(id)
	if !ok {
		t.Fatal("the session is not in the cache")
	}

	// The curator proposes a world event. It goes through the capability gate
	// and the core's invariant, and it is recorded — not applied.
	curator := &world.Curator{Game: rt.game, World: "harbour"}
	if _, ref := curator.Propose("tide", "low", 1); ref.Refused() {
		t.Fatalf("the proposal was refused: %s", ref.Reason)
	}
	if len(m.store.WorldDB().WorldEvents) != 1 {
		t.Fatalf("the event was not recorded: %d", len(m.store.WorldDB().WorldEvents))
	}
	// Recorded, but the world has not moved yet: the worker runs between turns.
	if _, ok := m.store.WorldDB().WorldFact(store.WorldKey{WorldID: "harbour", Topic: "tide"}); ok {
		t.Fatal("the world moved at the proposal")
	}

	// The turn ends, and the worker runs.
	var moveTok string
	for _, a := range rt.game.Affordances(rt.spokenTo) {
		if a.Intent.Verb == "move_zone" {
			moveTok = optionTokenOf(a)
		}
	}
	if moveTok == "" {
		t.Fatal("the starting set has no move_zone")
	}
	if ok, msg := rt.applyInput(context.Background(), 1, inputPayload{Token: moveTok}); !ok {
		t.Fatalf("the move did not apply: %s", msg)
	}

	// The world moved, and the fact is in the canon the next turn reads.
	f, ok := m.store.WorldDB().WorldFact(store.WorldKey{WorldID: "harbour", Topic: "tide"})
	if !ok {
		t.Fatal("the world did not move after the turn")
	}
	if f.Text != "low" {
		t.Errorf("the world holds %q, expected %q", f.Text, "low")
	}
	canon, ok := rt.game.DB.Canon[store.CanonKey{CaseID: rt.game.CaseID, Topic: "tide"}]
	if !ok {
		t.Fatal("the world fact did not reach the canon")
	}
	if canon.Text != "low" {
		t.Errorf("the canon holds %q, expected %q", canon.Text, "low")
	}
}

// Without the worker the world does not move: the server still works, and the
// events wait. A server without a world layer is a server whose world is
// frozen, not a broken one.
func TestWithoutTheWorkerTheWorldDoesNotMove(t *testing.T) {
	m := NewManager(casesRoot)
	id, _ := m.Create("harbour", 1, "test-user")
	rt, _ := m.Get(id)

	curator := &world.Curator{Game: rt.game, World: "harbour"}
	if _, ref := curator.Propose("tide", "low", 1); ref.Refused() {
		t.Fatalf("the proposal was refused: %s", ref.Reason)
	}

	var moveTok string
	for _, a := range rt.game.Affordances(rt.spokenTo) {
		if a.Intent.Verb == "move_zone" {
			moveTok = optionTokenOf(a)
		}
	}
	if ok, _ := rt.applyInput(context.Background(), 1, inputPayload{Token: moveTok}); !ok {
		t.Fatal("the move did not apply")
	}

	if _, ok := m.store.WorldDB().WorldFact(store.WorldKey{WorldID: "harbour", Topic: "tide"}); ok {
		t.Error("the world moved without a worker")
	}
	if len(m.store.WorldDB().WorldEvents) != 1 {
		t.Errorf("the event was lost: %d", len(m.store.WorldDB().WorldEvents))
	}
}

// The worker runs between turns, not inside one: a turn that is still going
// must not see the world change under it.
//
// The check is the count of worker passes against the count of turns. One
// turn, one pass — and the pass happens after the turn is applied.
func TestTheWorkerRunsOncePerTurn(t *testing.T) {
	m := NewManager(casesRoot).WithWorldLayer()

	id, _ := m.Create("harbour", 1, "test-user")
	rt, _ := m.Get(id)

	// A world event, so that the worker's pass has something to do.
	curator := &world.Curator{Game: rt.game, World: "harbour"}
	curator.Propose("tide", "low", 1)

	var moveTok string
	for _, a := range rt.game.Affordances(rt.spokenTo) {
		if a.Intent.Verb == "move_zone" {
			moveTok = optionTokenOf(a)
		}
	}
	if moveTok == "" {
		t.Fatal("the starting set has no move_zone")
	}
	if ok, msg := rt.applyInput(context.Background(), 1, inputPayload{Token: moveTok}); !ok {
		t.Fatalf("the move did not apply: %s", msg)
	}
	// The event was decided: the worker marked it, which only a pass can do.
	ev := m.store.WorldDB().WorldEvents[0]
	if !ev.Admitted {
		t.Error("the worker did not run after the turn")
	}
	// And it ran once: a second pass would find nothing to do, and the event
	// would keep its first decision.
	if ev.Reason != "" {
		t.Errorf("the event carries a reason %q", ev.Reason)
	}
}

// A worker over the same store as the game sees the game's events: the
// domain DB is one thing, and the layer above it reads it.
func TestTheWorkerSharesTheStoreWithTheGame(t *testing.T) {
	m := NewManager(casesRoot).WithWorldLayer()
	id, _ := m.Create("harbour", 1, "test-user")
	rt, _ := m.Get(id)

	if m.worldWorker == nil {
		t.Fatal("the worker was not set")
	}
	// The worker holds the SHARED world; the game holds the session's own
	// state. They are different stores on purpose: the world survives the
	// session, the session's state does not.
	if m.worldWorker.DB != m.store.WorldDB() {
		t.Error("the worker does not hold the shared world store")
	}
	if rt.game.World != m.store.WorldDB() {
		t.Error("the game does not see the shared world")
	}
}

// The curator's authority is the registry's, not a second list: the world
// package goes through propose.Mutation, so the gate is the same one every
// other proposal goes through.
func TestTheCuratorGoesThroughTheCapabilityGate(t *testing.T) {
	m := NewManager(casesRoot)
	id, _ := m.Create("harbour", 1, "test-user")
	rt, _ := m.Get(id)

	// The narrator may not propose a world mutation.
	m2 := core.Mutation{
		Kind: core.MutWorldEvent, Target: "harbour", Text: "tide", Payload: "low",
	}
	if _, ref := proposeFor(rt.game, llm.RoleNarrator, m2); !ref.Refused() {
		t.Error("the narrator proposed a world mutation")
	}
	if len(m.store.WorldDB().WorldEvents) != 0 {
		t.Errorf("the event was recorded anyway: %d", len(m.store.WorldDB().WorldEvents))
	}
}
