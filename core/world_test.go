package core

import (
	"testing"

	"github.com/kliuchnikovv/dnd/store"
)

// The core records a world event and does not apply it. The worker — a layer
// that lives between turns — decides what the event means for the world.
func TestAWorldEventIsRecordedButNotApplied(t *testing.T) {
	g := testGame()
	g.World = store.NewDB()

	app, ref := g.ProposeMutation(Mutation{
		Kind: MutWorldEvent, Target: "w", Text: "weather", Payload: "rain", Delta: 3,
	})
	if ref.Refused() {
		t.Fatalf("the event was refused: %s", ref.Reason)
	}
	if len(g.World.WorldEvents) != 1 {
		t.Fatalf("the event was not recorded: %d", len(g.World.WorldEvents))
	}
	ev := g.World.WorldEvents[0]
	if ev.WorldID != "w" || ev.Topic != "weather" || ev.Text != "rain" || ev.At != 3 {
		t.Errorf("the event carries %+v", ev)
	}
	if _, ok := g.World.WorldFact(store.WorldKey{WorldID: "w", Topic: "weather"}); ok {
		t.Error("the core applied the event — that is the worker's job")
	}
	if app.Kind != MutWorldEvent || app.Target != "w" {
		t.Errorf("the verdict carries %+v", app)
	}
}

// The event needs a world, a topic and a text. An event that says nothing
// nobody can look up and nobody can read.
func TestAnIncompleteWorldEventIsRefused(t *testing.T) {
	g := testGame()
	g.World = store.NewDB()
	cases := []struct {
		name string
		m    Mutation
	}{
		{"no world", Mutation{Kind: MutWorldEvent, Text: "weather", Payload: "rain"}},
		{"no topic", Mutation{Kind: MutWorldEvent, Target: "w", Payload: "rain"}},
		{"no text", Mutation{Kind: MutWorldEvent, Target: "w", Text: "weather"}},
		{"blank text", Mutation{Kind: MutWorldEvent, Target: "w", Text: "weather", Payload: "   "}},
	}
	for _, c := range cases {
		if _, ref := g.ProposeMutation(c.m); !ref.Refused() {
			t.Errorf("%s: the event was accepted", c.name)
		}
	}
	if len(g.World.WorldEvents) != 0 {
		t.Errorf("a refused event was recorded: %d", len(g.World.WorldEvents))
	}
}

// The event may not be about a fact of the case. The case is written by the
// author; a world event that carries a fact of the case would be a second
// way to hand it out, and the guard on fact_holders would be bypassed.
func TestAWorldEventAboutACaseFactIsRefused(t *testing.T) {
	g := testGame()
	g.World = store.NewDB()
	g.DB.Facts["f_body_found"] = store.Fact{
		ID: "f_body_found", Key: "Тело сборщика податей Халдена найдено на складе у пристани",
	}

	// Both spellings of the same fact are refused: the identifier and the
	// authored key. They are one attempt, not two.
	for _, topic := range []string{"f_body_found", "Тело сборщика податей Халдена найдено на складе у пристани"} {
		_, ref := g.ProposeMutation(Mutation{
			Kind: MutWorldEvent, Target: "w", Text: topic, Payload: "some text",
		})
		if !ref.Refused() {
			t.Errorf("the event about %q was accepted", topic)
		}
	}
	if len(g.World.WorldEvents) != 0 {
		t.Errorf("a refused event was recorded: %d", len(g.World.WorldEvents))
	}
}

// The event goes to the outbox as well as to the log: the record of an event
// and its publication must not diverge.
func TestAWorldEventGoesToTheOutbox(t *testing.T) {
	g := testGame()
	g.World = store.NewDB()
	g.ProposeMutation(Mutation{
		Kind: MutWorldEvent, Target: "w", Text: "weather", Payload: "rain",
	})

	pending := g.World.PendingOutbox()
	if len(pending) != 1 {
		t.Fatalf("the outbox holds %d messages, expected one", len(pending))
	}
	if pending[0].WorldID != "w" || pending[0].Topic != "weather" {
		t.Errorf("the message carries %+v", pending[0])
	}
}

// The topic is normalised the way the canon's is: the case and extra
// whitespace are the same question, and a second answer to it would be a
// second event.
func TestTheWorldEventTopicIsNormalised(t *testing.T) {
	g := testGame()
	g.World = store.NewDB()
	g.ProposeMutation(Mutation{
		Kind: MutWorldEvent, Target: "w", Text: "  The   Weather  ", Payload: "rain",
	})

	ev := g.World.WorldEvents[0]
	if ev.Topic != "the weather" {
		t.Errorf("the topic is %q, expected the normalised %q", ev.Topic, "the weather")
	}
}
