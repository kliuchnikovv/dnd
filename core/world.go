package core

import (
	"encoding/json"
	"strings"

	"github.com/kliuchnikovv/dnd/store"
)

// The world event (ADR-0001). A world event is something that happened in the
// shared world and is visible to other parties.
//
// The core does not apply it. The core validates the proposal and records the
// event; the worker — a layer that lives between turns — decides what the
// event means for the world and applies that. The split is the whole point:
// a live session reads a snapshot, and the worker may rewrite the world under
// it without tearing the session apart.
//
// What the core refuses:
//
//   - an event whose topic belongs to the case facts. The case is written by
//     the author; a world event that carries a fact of the case would be a
//     second way to hand it out, and the guard on fact_holders would be
//     bypassed;
//   - an event with no world, no topic or no text. An event says that
//     something happened; without a topic nobody can look it up, and without
//     a text nobody can read it.
//
// What the core does NOT check is whether the event is a good idea. Whether
// the world should accept it is the worker's judgement, and the worker may
// refuse it for reasons the core knows nothing about.

// proposeWorldEvent records a world event. It does not apply it.
//
// The event goes into the world log and into the outbox: the record of the
// event and its publication must not diverge, or a party that was never told
// would have no way to find out that something happened.
//
// Target — the world the event belongs to. Text — the topic, the question.
// Payload — what happened, the answer. Delta — the turn of the session that
// produced it, which is not the turn of the world: the world moves between
// turns, not during them.
func (g *Game) proposeWorldEvent(m Mutation) (Applied, Refusal) {
	if g.World == nil {
		return refuseMutation(m, "there is no world to record the event in")
	}
	world := store.WorldID(strings.TrimSpace(m.Target))
	topic := canonTopic(m.Text)
	body := strings.TrimSpace(m.Payload)
	if world == "" {
		return refuseMutation(m, "a world event needs a world")
	}
	if topic == "" || body == "" {
		return refuseMutation(m, "a world event needs a topic and a text")
	}
	if g.factTopic(topic) {
		return refuseMutation(m, "the topic belongs to the case facts — a world event does not hand them out")
	}
	ev := store.WorldEvent{
		WorldID: world,
		Kind:    "world_event",
		Topic:   topic,
		Text:    body,
		At:      m.Delta,
	}
	g.World.AppendWorldEvent(ev)
	g.World.AppendOutbox(store.OutboxMessage{
		Topic:   topic,
		WorldID: world,
		Payload: worldEventPayload(ev),
	})
	return Applied{Kind: MutWorldEvent, Target: string(world), Text: topic}, Refusal{}
}

// worldEventPayload — the serialised event, for the outbox. A failure to
// serialise leaves the payload empty rather than dropping the event: the
// event itself is already in the log, and a lost record would be a gap in
// the trace of the world.
func worldEventPayload(ev store.WorldEvent) []byte {
	b, err := json.Marshal(ev)
	if err != nil {
		return nil
	}
	return b
}
