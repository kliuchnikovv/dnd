package actor

import (
	"context"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
	"github.com/kliuchnikovv/dnd/store"
)

// A shared detail becomes an event of the shared world. The Master decides
// that the detail concerns other parties; the curator proposes it; the core
// records it.
func TestASharedGrantBecomesAWorldEvent(t *testing.T) {
	g := harbour(t)
	g.World = store.NewDB()
	g.WorldID = "w"

	a, _ := repliesInOrder(t,
		`{"line":"Сейчас скажу.","needs":["кто держит ключи от весовой"]}`,
		`{"line":"Ключи у смотрителя весов, к нему и идите."}`)
	m := &fakeMaster{grants: []master.Grant{
		{Topic: "ключи от весовой", Answer: "у смотрителя весов", Canon: true, Shared: true}}}

	var proposed []core.Mutation
	v := &GameVoicer{
		Actor: a, Game: g, Master: m, Turn: func() int { return 2 },
		World: &recordingCurator{g},
		OnPropose: func(role llm.Role, mut core.Mutation, _ core.Applied, _ core.Refusal) {
			proposed = append(proposed, mut)
		},
	}

	if _, err := v.Voice(context.Background(), core.Intent{Verb: "talk_to",
		Args: core.Args{Target: "e_bern", Text: "а ключи у кого?"}}, core.TurnResult{}); err != nil {
		t.Fatal(err)
	}

	if len(g.World.WorldEvents) != 1 {
		t.Fatalf("the world holds %d events, expected one", len(g.World.WorldEvents))
	}
	ev := g.World.WorldEvents[0]
	if ev.Topic != "ключи от весовой" || ev.Text != "у смотрителя весов" {
		t.Errorf("the event carries %+v", ev)
	}
	if ev.At != 2 {
		t.Errorf("the event is at turn %d, expected 2", ev.At)
	}
	// The verdict reached the audit seam: a refused event would otherwise
	// vanish inside the voicing.
	if len(proposed) == 0 {
		t.Error("the proposal left no trace in the audit")
	}
}

// A detail that is not shared stays in the session: no event, no world.
func TestANonSharedGrantDoesNotReachTheWorld(t *testing.T) {
	g := harbour(t)
	g.World = store.NewDB()
	g.WorldID = "w"

	a, _ := repliesInOrder(t,
		`{"line":"Сейчас скажу.","needs":["кто держит ключи от весовой"]}`,
		`{"line":"Ключи у смотрителя весов, к нему и идите."}`)
	m := &fakeMaster{grants: []master.Grant{
		{Topic: "ключи от весовой", Answer: "у смотрителя весов", Canon: true}}}

	v := &GameVoicer{
		Actor: a, Game: g, Master: m, Turn: func() int { return 2 },
		World: &recordingCurator{g},
	}

	if _, err := v.Voice(context.Background(), core.Intent{Verb: "talk_to",
		Args: core.Args{Target: "e_bern", Text: "а ключи у кого?"}}, core.TurnResult{}); err != nil {
		t.Fatal(err)
	}

	if len(g.World.WorldEvents) != 0 {
		t.Errorf("a private detail reached the world: %d events", len(g.World.WorldEvents))
	}
}

// Without a curator the game works as before: the detail stays canon.
func TestWithoutACuratorTheWorldIsUntouched(t *testing.T) {
	g := harbour(t)
	g.World = store.NewDB()
	g.WorldID = "w"

	a, _ := repliesInOrder(t,
		`{"line":"Сейчас скажу.","needs":["кто держит ключи от весовой"]}`,
		`{"line":"Ключи у смотрителя весов, к нему и идите."}`)
	m := &fakeMaster{grants: []master.Grant{
		{Topic: "ключи от весовой", Answer: "у смотрителя весов", Canon: true, Shared: true}}}

	v := &GameVoicer{Actor: a, Game: g, Master: m, Turn: func() int { return 2 }}

	if _, err := v.Voice(context.Background(), core.Intent{Verb: "talk_to",
		Args: core.Args{Target: "e_bern", Text: "а ключи у кого?"}}, core.TurnResult{}); err != nil {
		t.Fatal(err)
	}

	if len(g.World.WorldEvents) != 0 {
		t.Errorf("the event was recorded without a curator: %d", len(g.World.WorldEvents))
	}
	// The canon still holds the detail: nothing was lost.
	if got, ok := g.CanonGet("ключи от весовой"); !ok || got != "у смотрителя весов" {
		t.Errorf("the canon holds %q, expected the detail", got)
	}
}

// recordingCurator — настоящий куратор, работающий с миром игры. Обёртка
// нужна только потому, что пакет actor не должен знать про пакет world.
type recordingCurator struct {
	g *core.Game
}

func (c *recordingCurator) Propose(topic, text string, turn int) (core.Applied, core.Refusal) {
	m := core.Mutation{
		Kind: core.MutWorldEvent, Target: string(c.g.WorldID),
		Text: topic, Payload: text, Delta: turn,
	}
	return c.g.ProposeMutation(m)
}
