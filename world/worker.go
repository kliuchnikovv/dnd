// Package world — the layer that lives between turns.
//
// The world is shared, authoritative and slow. The environment — the
// projection a session plays inside — is local and reversible. The session
// opens on a frozen snapshot of the world; inside the session the curator
// changes only the environment. Changes significant to the shared world are
// recorded by the core as events, and this package applies them
// asynchronously.
//
// The worker owns three things:
//
//  1. Admission. Not every event deserves to become a world fact. The worker
//     decides, and it records why it refused: the log is the trace, and a
//     dropped event would be a gap in it.
//
//  2. Application. An admitted event settles a fact in the world. First
//     answer wins: a world that answers the same question two ways is a
//     contradiction generator, and the parties reading it would see the
//     world change under their feet.
//
//  3. Projection. The world is read by topic. A session asks what the world
//     knows and gets a snapshot; the snapshot is what the session plays
//     against, and it does not change under the session.
//
// The conflict policy world↔session is the one ADR-0001 named but did not
// settle: "the player changed what the worker rewrote" is resolved on the
// world's side. The world is the truth; the environment is re-projected at
// the next opening. A live session is not torn apart by a rewrite of the
// world, because it reads the snapshot.
//
// The package sits above the domain and depends on nothing but the store: it
// does not call models and does not know about them. Whoever produces the
// events — the curator, a rules system, a second party — does that outside.
// The worker's job starts where the event is already a record.
package world

import (
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/store"
)

// Policy — what the worker admits.
//
// The default policy is deliberately narrow: an event is admitted when it
// carries a topic and a text and says nothing about the case. A policy is a
// value, not an interface, because the question "what does the world accept"
// has one answer per deployment, and a deployment that needs a different one
// can construct its own.
//
// An empty policy admits everything well-formed. That is the default because
// the core has already refused the events that must never reach the world
// (the case facts), and duplicating that check here would be a second copy
// of a boundary that lives in one place.
type Policy struct {
	// AllowKinds — the event kinds that are admitted. Empty admits all.
	AllowKinds []string
	// DenyTopics — topics that are never admitted, whatever the kind. The
	// escape hatch for a deployment that knows about a topic the core does
	// not.
	DenyTopics []string
	// MaxPerTopic — how many events may settle the same topic. Zero means
	// one: the first answer wins and later answers are refused. This is the
	// knob the conflict policy turns.
	MaxPerTopic int
}

// Admits whether the policy lets the event through.
func (p Policy) Admits(ev store.WorldEvent) bool {
	if ev.Topic == "" || ev.Text == "" {
		return false
	}
	if len(p.AllowKinds) > 0 {
		ok := false
		for _, k := range p.AllowKinds {
			if k == ev.Kind {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	for _, t := range p.DenyTopics {
		if strings.EqualFold(strings.TrimSpace(t), ev.Topic) {
			return false
		}
	}
	return true
}

// Worker — the layer between turns.
//
// It holds no state of its own beyond the policy: the world it writes to is
// the store's, so that a worker restart loses nothing. That is the whole
// point of the layer being slow — it can be restarted at any moment, and the
// world it was building survives.
type Worker struct {
	DB     *store.DB
	Policy Policy
}

// New — a worker over a store.
func New(db *store.DB, policy Policy) *Worker {
	return &Worker{DB: db, Policy: policy}
}

// Outcome — what one pass of the worker did.
//
// Events is the list of events the worker looked at, in the order it looked
// at them. Admitted and refused are the counts. The counts are for the log
// and for the tests; the truth is in the event records themselves.
type Outcome struct {
	Events   []store.EventID
	Admitted int
	Refused  int
	// Settled — the topics that became world facts in this pass.
	Settled []string
}

// Run — one pass of the worker: it looks at the events that are not yet
// decided and applies the ones the policy admits.
//
// A pass is idempotent. An event that was already decided keeps its
// decision, so running the worker twice over the same log does not apply
// anything twice and does not change the verdict of anything. That matters:
// the worker runs between turns, and a crash in the middle of a pass must
// not double the world's history.
//
// The order is the order of the log. The world does not reorder its own
// history: two events about the same topic are settled in the order they
// happened, and the second one loses.
func (w *Worker) Run() Outcome {
	var out Outcome
	if w.DB == nil {
		return out
	}
	for i := range w.DB.WorldEvents {
		ev := &w.DB.WorldEvents[i]
		if ev.Admitted || ev.Reason != "" {
			continue // already decided
		}
		out.Events = append(out.Events, ev.ID)
		if !w.Policy.Admits(*ev) {
			w.refuse(ev, "the policy does not admit this event")
			out.Refused++
			continue
		}
		if !w.settle(*ev) {
			w.refuse(ev, "the topic is already settled differently")
			out.Refused++
			continue
		}
		ev.Admitted = true
		out.Admitted++
		out.Settled = append(out.Settled, ev.Topic)
	}
	w.publish()
	return out
}

// settle — the fact an admitted event leaves in the world.
//
// The first answer wins: if the topic is already settled, the world keeps
// what it has and the event is refused. A world that changed its answer
// under a party that is already reading it would be worse than a world that
// never learned the second answer.
//
// The return value says whether the fact was new. A false means the topic
// was taken already.
func (w *Worker) settle(ev store.WorldEvent) bool {
	key := store.WorldKey{WorldID: ev.WorldID, Topic: ev.Topic}
	if have, ok := w.DB.WorldFact(key); ok {
		// Same answer: the event confirms what the world already knows, and
		// that is not a conflict. Different answer: the world keeps its word.
		return have.Text == ev.Text
	}
	_, fresh := w.DB.RecordWorldFact(store.WorldFact{
		WorldID: ev.WorldID,
		Topic:   ev.Topic,
		Text:    ev.Text,
		Turn:    ev.At,
	})
	return fresh
}

// refuse — record why an event was not applied. The event stays in the log
// with its reason: the log is the trace of what happened, and a dropped
// event would be a gap in it.
func (w *Worker) refuse(ev *store.WorldEvent, reason string) {
	ev.Admitted = false
	ev.Reason = reason
}

// publish — the outbox. The record of an event and its publication must not
// diverge, so the worker publishes what the log holds.
//
// Publishing is idempotent for the same reason the pass is: a message that
// was published keeps its mark.
func (w *Worker) publish() {
	for _, m := range w.DB.PendingOutbox() {
		w.DB.MarkPublished(m.ID)
	}
}

// Snapshot — the world's facts as a session may read them.
//
// The snapshot is frozen: it is a copy, and the world may change under it.
// That is not a defect, it is the design — a live session reads the
// snapshot, and the worker rewrites the world without tearing the session
// apart. The next opening projects it again.
type Snapshot struct {
	WorldID store.WorldID
	// Facts — the settled facts, in a stable order by topic.
	Facts []store.WorldFact
}

// Snapshot — the projection of a world for a session to read.
func (w *Worker) Snapshot(id store.WorldID) Snapshot {
	s := Snapshot{WorldID: id}
	s.Facts = w.DB.WorldFacts(id)
	return s
}

// Project — the snapshot as the topic→text map a scene reads.
//
// A fact about a topic nobody asks for is still a fact of the world, but it
// does not reach the scene: the scene shows what the player can perceive,
// and the world is not the scene.
func (s Snapshot) Project() map[string]string {
	out := make(map[string]string, len(s.Facts))
	for _, f := range s.Facts {
		out[f.Topic] = f.Text
	}
	return out
}

// Topics — the topics of the snapshot, sorted. Stable order: a projection
// that reorders between two calls would make the world look like it is
// changing when it is not.
func (s Snapshot) Topics() []string {
	out := make([]string, 0, len(s.Facts))
	for _, f := range s.Facts {
		out = append(out, f.Topic)
	}
	sort.Strings(out)
	return out
}

// ProjectInto — the bridge from the world back into the next turn's scene.
//
// The world is read by the session through the canon: the Master already
// sees the ambient canon, and the canon is what the scene and the prompts
// carry. Projecting the world's settled facts into it is what makes the
// world visible to the next turn — and it is a projection, not a merge: the
// world's word stands where it is settled, and the canon keeps its own
// where it is not.
//
// The two namespaces are kept apart on purpose. A world fact about a topic
// the canon already holds does not overwrite it: the canon is the case's own
// ambient layer and the world is the shared one, and a shared world that
// overwrote the case's canon would be a way to rewrite the case's voice.
//
// The projection is one-way. It copies the world into the canon; it never
// reads the canon back into the world.
func (s Snapshot) ProjectInto(db *store.DB, caseID store.CaseID) int {
	n := 0
	for _, f := range s.Facts {
		if db.ProjectWorldFact(f, caseID) {
			n++
		}
	}
	return n
}

// Project — the projection of every world of the worker into one canon.
//
// A deployment may hold several worlds; a session reads all of them, because
// a party does not know which shard of the world it stands in. The count is
// how many facts were written.
func (w *Worker) Project(db *store.DB, caseID store.CaseID) int {
	n := 0
	for id := range w.DB.AllWorlds() {
		n += w.Snapshot(id).ProjectInto(db, caseID)
	}
	return n
}
