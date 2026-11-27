package store

import "testing"

// The world tables start empty, like every other table: an empty table costs
// nothing, a migration later costs a lot.
func TestWorldTablesStartEmpty(t *testing.T) {
	db := NewDB()
	if n := len(db.Worlds); n != 0 {
		t.Errorf("worlds не пуста: %d", n)
	}
	if n := len(db.WorldEvents); n != 0 {
		t.Errorf("world_events не пуста: %d", n)
	}
	if n := len(db.Outbox); n != 0 {
		t.Errorf("outbox не пуста: %d", n)
	}
}

// The first answer wins. A world that answers the same question two ways is
// a contradiction generator, and a party already reading the world would see
// it change under its feet.
func TestTheFirstWorldAnswerWins(t *testing.T) {
	db := NewDB()
	first, fresh := db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "weather", Text: "rain"})
	if !fresh {
		t.Fatal("the first answer was not taken")
	}
	second, fresh := db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "weather", Text: "fog"})
	if fresh {
		t.Error("the second answer overwrote the first")
	}
	if second.Text != "rain" {
		t.Errorf("the world holds %q, expected the first answer %q", second.Text, "rain")
	}
	if first.Text != "rain" {
		t.Errorf("the first record holds %q", first.Text)
	}
}

// Two worlds do not see each other. The world id is the boundary.
func TestWorldsAreSeparate(t *testing.T) {
	db := NewDB()
	db.RecordWorldFact(WorldFact{WorldID: "a", Topic: "weather", Text: "rain"})
	db.RecordWorldFact(WorldFact{WorldID: "b", Topic: "weather", Text: "snow"})

	a, _ := db.WorldFact(WorldKey{WorldID: "a", Topic: "weather"})
	b, _ := db.WorldFact(WorldKey{WorldID: "b", Topic: "weather"})
	if a.Text != "rain" || b.Text != "snow" {
		t.Errorf("the worlds leaked into each other: a=%q b=%q", a.Text, b.Text)
	}
}

// The facts of a world come back in a stable order. A projection that
// reorders between two calls would make the world look like it is changing
// when it is not.
func TestWorldFactsComeBackInAStableOrder(t *testing.T) {
	db := NewDB()
	db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "tide", Text: "low"})
	db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "weather", Text: "rain"})
	db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "market", Text: "closed"})

	got := db.WorldFacts("w")
	want := []string{"market", "tide", "weather"}
	if len(got) != len(want) {
		t.Fatalf("the world holds %d facts, expected %d", len(got), len(want))
	}
	for i, f := range got {
		if f.Topic != want[i] {
			t.Errorf("fact %d is %q, expected %q", i, f.Topic, want[i])
		}
	}
}

// The projection into the canon does not overwrite. The canon is the case's
// own ambient layer; a shared world that overwrote it would be a way to
// rewrite the case's voice.
func TestProjectingIntoTheCanonDoesNotOverwrite(t *testing.T) {
	db := NewDB()
	db.Canon[CanonKey{CaseID: "harbour", Topic: "weather"}] = CanonFact{
		CaseID: "harbour", Topic: "weather", Text: "the case's own weather",
	}
	db.RecordWorldFact(WorldFact{WorldID: "w", Topic: "weather", Text: "rain"})

	if db.ProjectWorldFact(WorldFact{WorldID: "w", Topic: "weather", Text: "rain"}, "harbour") {
		t.Error("the world overwrote the canon")
	}
	got := db.Canon[CanonKey{CaseID: "harbour", Topic: "weather"}]
	if got.Text != "the case's own weather" {
		t.Errorf("the canon holds %q", got.Text)
	}
}

// The projection is idempotent: projecting twice writes once.
func TestProjectingIntoTheCanonIsIdempotent(t *testing.T) {
	db := NewDB()
	f := WorldFact{WorldID: "w", Topic: "tide", Text: "low"}

	if !db.ProjectWorldFact(f, "harbour") {
		t.Fatal("the first projection wrote nothing")
	}
	if db.ProjectWorldFact(f, "harbour") {
		t.Error("the second projection wrote again")
	}
}

// The event log is append-only, and the store assigns the id: the order of
// the world cannot be left to an agreement between the caller and the store.
func TestTheWorldEventLogIsAppendOnly(t *testing.T) {
	db := NewDB()
	a := db.AppendWorldEvent(WorldEvent{WorldID: "w", Topic: "one", Text: "x"})
	b := db.AppendWorldEvent(WorldEvent{WorldID: "w", Topic: "two", Text: "y"})

	if a.ID == "" || b.ID == "" {
		t.Fatal("the store did not assign the event ids")
	}
	if a.ID == b.ID {
		t.Errorf("the two events share the id %q", a.ID)
	}
	if len(db.WorldEventsOf("w")) != 2 {
		t.Errorf("the world holds %d events, expected two", len(db.WorldEventsOf("w")))
	}
	if n := len(db.WorldEventsOf("other")); n != 0 {
		t.Errorf("another world sees %d events", n)
	}
}

// The outbox is the publication queue: a message that was published keeps its
// mark, and publishing twice is not an error.
func TestPublishingIsIdempotent(t *testing.T) {
	db := NewDB()
	m := db.AppendOutbox(OutboxMessage{WorldID: "w", Topic: "weather"})

	if len(db.PendingOutbox()) != 1 {
		t.Fatalf("the outbox holds %d pending messages, expected one", len(db.PendingOutbox()))
	}
	db.MarkPublished(m.ID)
	db.MarkPublished(m.ID)
	if len(db.PendingOutbox()) != 0 {
		t.Errorf("the outbox still holds %d pending messages", len(db.PendingOutbox()))
	}
}
