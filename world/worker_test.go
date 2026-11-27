package world

import (
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

func newDB() *store.DB { return store.NewDB() }

// An event that the policy admits settles a fact in the world.
func TestAdmittedEventSettlesAFact(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain", Kind: "world_event"})

	w := New(db, Policy{})
	out := w.Run()

	if out.Admitted != 1 || out.Refused != 0 {
		t.Fatalf("admitted=%d refused=%d, expected one admitted", out.Admitted, out.Refused)
	}
	f, ok := db.WorldFact(store.WorldKey{WorldID: "w", Topic: "weather"})
	if !ok {
		t.Fatal("the fact did not settle in the world")
	}
	if f.Text != "rain" {
		t.Errorf("the fact holds %q, expected %q", f.Text, "rain")
	}
}

// The first answer wins. A world that answers the same question two ways is
// a contradiction generator, and a party already reading the world would see
// it change under its feet.
func TestFirstAnswerWinsAndTheSecondIsRefused(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "fog"})

	w := New(db, Policy{})
	out := w.Run()

	if out.Admitted != 1 || out.Refused != 1 {
		t.Fatalf("admitted=%d refused=%d, expected one of each", out.Admitted, out.Refused)
	}
	f, _ := db.WorldFact(store.WorldKey{WorldID: "w", Topic: "weather"})
	if f.Text != "rain" {
		t.Errorf("the world holds %q, expected the first answer %q", f.Text, "rain")
	}
}

// The same answer twice is not a conflict: it confirms what the world already
// knows. The event is admitted — it agrees — and the world keeps one fact.
func TestTheSameAnswerTwiceIsNotAConflict(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})

	w := New(db, Policy{})
	out := w.Run()

	if out.Refused != 0 {
		t.Fatalf("refused=%d, expected none: the second event agrees", out.Refused)
	}
	f, ok := db.WorldFact(store.WorldKey{WorldID: "w", Topic: "weather"})
	if !ok || f.Text != "rain" {
		t.Errorf("the fact did not survive: %+v", f)
	}
	if n := len(db.WorldFacts("w")); n != 1 {
		t.Errorf("the world holds %d facts, expected one", n)
	}
}

// A pass is idempotent. The worker runs between turns, and a crash in the
// middle of a pass must not double the world's history.
func TestRunIsIdempotent(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})

	w := New(db, Policy{})
	first := w.Run()
	second := w.Run()

	if first.Admitted != 1 {
		t.Fatalf("the first pass admitted %d, expected one", first.Admitted)
	}
	if second.Admitted != 0 || second.Refused != 0 {
		t.Errorf("the second pass did work: admitted=%d refused=%d", second.Admitted, second.Refused)
	}
	if n := len(db.WorldFacts("w")); n != 1 {
		t.Errorf("the world holds %d facts, expected one", n)
	}
}

// A refused event stays in the log with its reason. The log is the trace of
// what happened, and a dropped event would be a gap in it.
func TestARefusedEventKeepsItsReason(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})

	w := New(db, Policy{AllowKinds: []string{"other_kind"}})
	w.Run()

	if len(db.WorldEvents) != 1 {
		t.Fatalf("the event left the log: %d events left", len(db.WorldEvents))
	}
	if db.WorldEvents[0].Reason == "" {
		t.Error("the refusal left no reason")
	}
	if db.WorldEvents[0].Admitted {
		t.Error("a refused event is marked as admitted")
	}
}

// The policy is a value, not a guess: a deployment that admits only its own
// kinds must see only those applied.
func TestPolicyDecidesWhatIsAdmitted(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "a", Text: "x", Kind: "allowed"})
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "b", Text: "y", Kind: "forbidden"})

	w := New(db, Policy{AllowKinds: []string{"allowed"}})
	out := w.Run()

	if out.Admitted != 1 || out.Refused != 1 {
		t.Fatalf("admitted=%d refused=%d, expected one of each", out.Admitted, out.Refused)
	}
	if _, ok := db.WorldFact(store.WorldKey{WorldID: "w", Topic: "b"}); ok {
		t.Error("a forbidden kind settled a fact")
	}
}

// A denied topic stays out whatever the kind says.
func TestDeniedTopicStaysOut(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "secrets", Text: "x"})

	w := New(db, Policy{DenyTopics: []string{"secrets"}})
	out := w.Run()

	if out.Admitted != 0 {
		t.Errorf("a denied topic was admitted: %d", out.Admitted)
	}
}

// Two worlds do not see each other. The world id is the boundary.
func TestTwoWorldsAreSeparate(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "a", Topic: "weather", Text: "rain"})
	db.AppendWorldEvent(store.WorldEvent{WorldID: "b", Topic: "weather", Text: "snow"})

	w := New(db, Policy{})
	w.Run()

	fa, _ := db.WorldFact(store.WorldKey{WorldID: "a", Topic: "weather"})
	fb, _ := db.WorldFact(store.WorldKey{WorldID: "b", Topic: "weather"})
	if fa.Text != "rain" || fb.Text != "snow" {
		t.Errorf("the worlds leaked into each other: a=%q b=%q", fa.Text, fb.Text)
	}
}

// The snapshot is frozen: the world may change under it, and the snapshot
// does not. That is the design — a live session reads the snapshot.
func TestTheSnapshotIsFrozen(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})

	w := New(db, Policy{})
	w.Run()
	snap := w.Snapshot("w")

	db.RecordWorldFact(store.WorldFact{WorldID: "w", Topic: "weather", Text: "snow"})

	if len(snap.Facts) != 1 || snap.Facts[0].Text != "rain" {
		t.Errorf("the snapshot changed under the session: %+v", snap.Facts)
	}
}

// The projection into the canon is one-way and does not overwrite. The canon
// is the case's own ambient layer; a shared world that overwrote it would
// be a way to rewrite the case's voice.
func TestProjectionIntoTheCanonDoesNotOverwrite(t *testing.T) {
	db := newDB()
	db.Canon[store.CanonKey{CaseID: "harbour", Topic: "weather"}] = store.CanonFact{
		CaseID: "harbour", Topic: "weather", Text: "the case's own weather",
	}
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "weather", Text: "rain"})
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "tide", Text: "low"})

	w := New(db, Policy{})
	w.Run()
	snap := w.Snapshot("w")
	n := snap.ProjectInto(db, "harbour")

	if n != 1 {
		t.Errorf("projected %d facts, expected one (the tide)", n)
	}
	got := db.Canon[store.CanonKey{CaseID: "harbour", Topic: "weather"}]
	if got.Text != "the case's own weather" {
		t.Errorf("the world overwrote the canon: %q", got.Text)
	}
	if db.Canon[store.CanonKey{CaseID: "harbour", Topic: "tide"}].Text != "low" {
		t.Error("the world fact did not reach the canon")
	}
}

// The projection is idempotent: projecting twice does not double the canon.
func TestProjectionIsIdempotent(t *testing.T) {
	db := newDB()
	db.AppendWorldEvent(store.WorldEvent{WorldID: "w", Topic: "tide", Text: "low"})

	w := New(db, Policy{})
	w.Run()
	snap := w.Snapshot("w")

	if n := snap.ProjectInto(db, "harbour"); n != 1 {
		t.Fatalf("the first projection wrote %d facts, expected one", n)
	}
	if n := snap.ProjectInto(db, "harbour"); n != 0 {
		t.Errorf("the second projection wrote %d facts, expected none", n)
	}
}

// The world layer does not depend on the domain's rules: it reads the store
// and nothing else. The import list is the proof, and the architecture test
// is the guard.
func TestTheWorkerNeedsNoGame(t *testing.T) {
	db := newDB()
	w := New(db, Policy{})
	if w.DB != db {
		t.Error("the worker does not hold its store")
	}
	// A worker over a nil store must not panic: a misconfigured deployment
	// should be quiet, not a crash of the layer between turns.
	empty := New(nil, Policy{})
	if out := empty.Run(); out.Admitted != 0 {
		t.Errorf("a worker over no store did work: %+v", out)
	}
}

// The core records the event; it does not apply it. The world changes when
// the worker runs, not when the proposal is accepted.
func TestTheCoreRecordsButDoesNotApply(t *testing.T) {
	db := store.NewDB()
	db.Locations["n_quay"] = store.Location{ID: "n_quay"}
	g := core.NewGame(core.Config{DB: db, World: store.NewDB(), Start: "n_quay"})
	before := len(g.World.WorldEvents)

	app, ref := g.ProposeMutation(core.Mutation{
		Kind: core.MutWorldEvent, Target: "w", Text: "weather", Payload: "rain",
	})
	if ref.Refused() {
		t.Fatalf("the event was refused: %s", ref.Reason)
	}
	if len(g.World.WorldEvents) != before+1 {
		t.Fatalf("the event was not recorded: %d", len(g.World.WorldEvents))
	}
	if _, ok := g.World.WorldFact(store.WorldKey{WorldID: "w", Topic: "weather"}); ok {
		t.Error("the core applied the event — that is the worker's job")
	}
	if app.Kind != core.MutWorldEvent {
		t.Errorf("the verdict carries %q", app.Kind)
	}
}
