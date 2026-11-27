package store

import (
	"encoding/json"
	"sort"
)

// The world layer (ADR-0001). Above the domain: shared, authoritative, slow.
//
// The world is what several parties see and one party cannot rewrite. The
// environment — the projection a session plays inside — is local and
// reversible; the world is not. The split exists because the two answer
// different questions: the environment answers "what does this player see
// now", the world answers "what actually happened".
//
// The session opens on a frozen snapshot of the world. Inside the session the
// curator changes only the environment. Changes significant to the shared
// world are recorded by the core as events, and the worker applies them
// asynchronously. The race — "the player changed what the worker rewrote" —
// is resolved on the world's side: the world is the truth, and the
// environment is re-projected at the next opening. A live session is not torn
// apart by a rewrite of the world, because it reads the snapshot.

// WorldKey — the key of a world fact: the world plus the topic. The same
// shape as the canon key, and for the same reason: a world that answers the
// same question two ways is a contradiction generator.
//
// The topic is the question, normalised. The text is the answer, and the
// first answer wins — overwriting would mean the world changes under every
// question, which is exactly what the world layer exists to prevent.
type WorldKey struct {
	WorldID WorldID
	Topic   string
}

// WorldID — which world. A region today, a shard of the shared world
// tomorrow; the id is opaque here on purpose.
type WorldID string

// WorldFact — one settled thing about the world, as opposed to the
// environment of a single session.
//
// Turn — the turn of the session that caused it, not the turn of the world:
// the world moves at its own pace, and the two counters do not agree.
type WorldFact struct {
	WorldID WorldID
	Topic   string
	Text    string
	Turn    int
}

// Key — the key of the fact.
func (f WorldFact) Key() WorldKey { return WorldKey{WorldID: f.WorldID, Topic: f.Topic} }

// WorldEvent — what happened in the shared world and is visible to other
// parties.
//
// An event is a record, not an effect: it says that something happened, and
// the worker decides what that means for the world. The payload carries the
// event's own data; nothing here says how the world changes, because that
// decision belongs to the worker and to the policy it follows.
type WorldEvent struct {
	ID       EventID  `json:"id"`
	WorldID  WorldID  `json:"world_id"`
	RegionID RegionID `json:"region_id"`
	Kind     string   `json:"kind"`
	Topic    string   `json:"topic"`
	Text     string   `json:"text"`
	Payload  json.RawMessage
	// At — the turn of the session that produced the event. The worker's own
	// clock is separate: it moves between turns, not during them.
	At int `json:"at"`
	// Origin — who caused the event. A party id for a player's action, empty
	// for the world's own movement. Two parties acting on the same topic is
	// the conflict the world layer exists to resolve.
	Origin PartyID `json:"origin"`
	// Admitted — whether the worker applied this event to the world. An event
	// that was refused stays in the log with the reason: the log is the
	// trace, and a dropped event would be a gap in it.
	Admitted bool `json:"admitted"`
	// Reason — why the worker refused it, if it did. Empty when admitted.
	Reason string `json:"reason"`
}

// OutboxMessage — an outgoing effect waiting to be delivered. Transactional
// outbox: the record of an event and its publication must not diverge.
type OutboxMessage struct {
	ID        EventID `json:"id"`
	Topic     string  `json:"topic"`
	WorldID   WorldID `json:"world_id"`
	Payload   json.RawMessage
	Published bool `json:"published"`
}

// World — the shared, authoritative state.
//
// It is a map of settled facts, not a document: the world is read by topic,
// and a fact that nobody asks about is still a fact. First answer wins, so
// the world is monotonic — it grows, and a fact does not change under the
// feet of a party that is already reading it.
type World map[WorldKey]WorldFact

// WorldOf returns the world of an id, creating it if it is absent. An empty
// world is a legal world: the worker starts one.
func (db *DB) WorldOf(id WorldID) World {
	if db.Worlds == nil {
		db.Worlds = map[WorldID]World{}
	}
	w, ok := db.Worlds[id]
	if !ok {
		w = World{}
		db.Worlds[id] = w
	}
	return w
}

// AllWorlds — every world in the store.
func (db *DB) AllWorlds() map[WorldID]World { return db.Worlds }

// RecordWorldFact settles a fact in a world and returns it.
//
// First answer wins: the existing fact comes back unchanged, and the caller
// learns that its answer lost. Overwriting would make the world rewrite
// itself under a party that is already reading it.
func (db *DB) RecordWorldFact(f WorldFact) (WorldFact, bool) {
	w := db.WorldOf(f.WorldID)
	key := f.Key()
	if have, ok := w[key]; ok {
		return have, false
	}
	w[key] = f
	return f, true
}

// WorldFact reads a settled fact. Exact match on the normalised topic: the
// world answers questions, it does not search.
func (db *DB) WorldFact(key WorldKey) (WorldFact, bool) {
	w, ok := db.Worlds[key.WorldID]
	if !ok {
		return WorldFact{}, false
	}
	f, ok := w[key]
	return f, ok
}

// WorldFacts — the facts of a world in a stable order by topic. A map has
// no order of its own, and a projection that reorders between two calls
// would make the world look like it is changing when it is not.
func (db *DB) WorldFacts(id WorldID) []WorldFact {
	w, ok := db.Worlds[id]
	if !ok {
		return nil
	}
	out := make([]WorldFact, 0, len(w))
	for _, f := range w {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Topic < out[j].Topic })
	return out
}

// ProjectWorldFact — the bridge from the world into a case's ambient canon.
//
// The world's settled fact becomes a canon fact, so that the next turn's
// scene and the Master's prompt see it without a second reading path.
//
// It does not overwrite: the canon is the case's own ambient layer, and a
// shared world that overwrote it would be a way to rewrite the case's
// voice. The world's word stands where the world is settled; the canon keeps
// its own where it is not.
//
// The return value says whether anything was written. A projection that ran
// twice writes once.
func (db *DB) ProjectWorldFact(f WorldFact, caseID CaseID) bool {
	if db.Canon == nil {
		db.Canon = map[CanonKey]CanonFact{}
	}
	key := CanonKey{CaseID: caseID, Topic: f.Topic}
	if _, ok := db.Canon[key]; ok {
		return false
	}
	db.Canon[key] = CanonFact{CaseID: caseID, Topic: f.Topic, Text: f.Text, Turn: f.Turn}
	return true
}

// AppendWorldEvent records an event in the world log and returns it with its
// id. The log is append-only: an event that happened is a fact about the
// world's history, and history is not rewritten.
func (db *DB) AppendWorldEvent(e WorldEvent) WorldEvent {
	if e.ID == "" {
		e.ID = db.nextEventID()
	}
	db.WorldEvents = append(db.WorldEvents, e)
	return e
}

// nextEventID — the next event id. The store assigns it, for the same reason
// it assigns the command sequence: the order of the world cannot be left to
// an agreement between the caller and the store.
func (db *DB) nextEventID() EventID {
	return EventID("e" + itoa(len(db.WorldEvents)+1))
}

// WorldEventsOf — the events of a world in the order they were recorded.
func (db *DB) WorldEventsOf(id WorldID) []WorldEvent {
	var out []WorldEvent
	for _, e := range db.WorldEvents {
		if e.WorldID == id {
			out = append(out, e)
		}
	}
	return out
}

// PendingOutbox — the outbox messages that were not published yet. The
// worker publishes them; the transactional outbox exists so that the record
// of an event and its publication cannot diverge.
func (db *DB) PendingOutbox() []OutboxMessage {
	var out []OutboxMessage
	for _, m := range db.Outbox {
		if !m.Published {
			out = append(out, m)
		}
	}
	return out
}

// AppendOutbox queues a message for publication.
func (db *DB) AppendOutbox(m OutboxMessage) OutboxMessage {
	if m.ID == "" {
		m.ID = db.nextEventID()
	}
	db.Outbox = append(db.Outbox, m)
	return m
}

// MarkPublished flips an outbox message to published. A repeat is a no-op:
// publishing twice is not an error, it just must not duplicate.
func (db *DB) MarkPublished(id EventID) {
	for i := range db.Outbox {
		if db.Outbox[i].ID == id {
			db.Outbox[i].Published = true
			return
		}
	}
}

// itoa — a small decimal conversion, kept here so the store does not grow an
// import for one call.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
