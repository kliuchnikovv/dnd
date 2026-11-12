package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// replayGame — fresh session for the same case on the same seed. A replay
// starts from exactly this: the prototype snapshot is the case plus the seed.
func replayGame(t *testing.T, snapshot string, seed int64) (*Session, *core.Game, *bytes.Buffer) {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(seed).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(""), &out).
		WithJournal(NewJournal(g.DB, "s1", snapshot, seed))
	return s, g, &out
}

// fingerprint — state snapshot of a session. A replay must arrive at the same
// state, not merely at similar output.
func fingerprint(g *core.Game) string {
	var b strings.Builder
	for _, f := range g.K.TopicBank() {
		if g.K.Knows(f) {
			b.WriteString(string(f) + " ")
		}
	}
	b.WriteString("| " + string(g.Node))
	for _, c := range g.C.Snapshot() {
		b.WriteString(" | " + string(c.ID) + ":")
		b.WriteString(string(rune('0' + c.Filled)))
	}
	if g.Solved() {
		b.WriteString(" | solved")
	}
	return b.String()
}

// A recorded session replays into an identical state. This is the executable
// form of the ADR-0001 contract: (snapshot, seed, journal) reproduces the session.
func TestReplayReproducesState(t *testing.T) {
	live := journalRun(t, "examine body\nrest short\ntalk_to toke\nquit\n")
	entries := live.Commands("s1")
	if len(entries) != 3 {
		t.Fatalf("commands recorded: %d, expected 3", len(entries))
	}

	replayed, g, _ := replayGame(t, "minimal@test", 3)
	if err := replayed.Replay(entries); err != nil {
		t.Fatalf("replay: %v", err)
	}

	liveGame := journalGame(t, "examine body\nrest short\ntalk_to toke\nquit\n")
	if got, want := fingerprint(g), fingerprint(liveGame); got != want {
		t.Errorf("state diverged:\nreplay %s\nrun    %s", got, want)
	}
}

// Replay does not write the journal a second time: the idempotency key
// recognises an already-recorded command. Otherwise each journal replay would
// double it.
func TestReplayDoesNotDuplicateTheJournal(t *testing.T) {
	live := journalRun(t, "examine body\nrest short\nquit\n")
	before := len(live.CommandLog)

	// The journal's own property is tested here, so the same DB is used:
	// state does not matter, what matters is that no rows were added.
	s := sessionOver(t, live, "minimal@test", 3)
	if err := s.Replay(live.Commands("s1")); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if after := len(live.CommandLog); after != before {
		t.Errorf("journal grew during replay: before %d, after %d", before, after)
	}
}

// A pending tail is an interrupted turn. Replay finishes it and marks it
// applied exactly once.
func TestPendingTailIsReplayedOnce(t *testing.T) {
	live := journalRun(t, "examine body\nquit\n")
	// Crash between "written" and "applied": command exists, no applied status.
	interrupted, appended := live.AppendCommand(store.CommandLogEntry{
		SessionID:      "s1",
		SnapshotID:     "minimal@test",
		CoreVersion:    core.Version,
		Intent:         []byte(`{"verb":"rest","args":{"text":"short"}}`),
		DiceCtx:        store.DiceCtx{Seed: 3, Turn: 2},
		IdempotencyKey: "interrupted",
	})
	if !appended {
		t.Fatal("interrupted turn not recorded")
	}
	if n := len(live.PendingTail("s1")); n != 1 {
		t.Fatalf("pending tail: %d, expected 1", n)
	}

	s := sessionOver(t, live, "minimal@test", 3)
	before := len(live.CommandLog)
	if err := s.Replay(live.Commands("s1")); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if after := len(live.CommandLog); after != before {
		t.Errorf("replay re-recorded commands: before %d, after %d", before, after)
	}
	if n := len(live.PendingTail("s1")); n != 0 {
		t.Errorf("pending tail remained after replay: %d", n)
	}
	if got := live.Commands("s1")[interrupted.Seq-1].Status; got != store.CommandApplied {
		t.Errorf("interrupted turn not marked applied: %q", got)
	}
}

// A core version mismatch is an explicit error. A rule change shifts the
// outcome of past rolls, and silently producing a different session as the same
// one is not allowed.
func TestReplayRejectsCoreVersionMismatch(t *testing.T) {
	live := journalRun(t, "examine body\nquit\n")
	entries := live.Commands("s1")
	entries[0].CoreVersion = "core-0"

	s, _, _ := replayGame(t, "minimal@test", 3)
	err := s.Replay(entries)
	if err == nil {
		t.Fatal("replay on a different core version passed silently")
	}
	if !strings.Contains(err.Error(), "core-0") {
		t.Errorf("error does not name the journal version: %v", err)
	}
}

// A foreign snapshot and foreign seed are also a rejection: the journal of one
// session is not the journal of another, even if the commands in it are executable.
func TestReplayRejectsForeignSnapshotAndSeed(t *testing.T) {
	live := journalRun(t, "examine body\nquit\n")

	s, _, _ := replayGame(t, "harbour@other", 3)
	if err := s.Replay(live.Commands("s1")); err == nil {
		t.Error("replay of a foreign snapshot passed silently")
	}

	s, _, _ = replayGame(t, "minimal@test", 7)
	if err := s.Replay(live.Commands("s1")); err == nil {
		t.Error("replay on a foreign seed passed silently")
	}
}

// Replay without a journal refuses: there is nothing to verify the snapshot and
// seed against, and an unverified replay reproduces coincidence, not a session.
func TestReplayWithoutJournalRefuses(t *testing.T) {
	g := renderGame(t)
	s := NewSession(g, strings.NewReader(""), &bytes.Buffer{})
	if err := s.Replay(nil); err != ErrNoJournal {
		t.Errorf("error = %v, expected ErrNoJournal", err)
	}
}

// A broken entry makes replay fail loudly at the named location, not silently skip.
func TestReplayFailsLoudlyOnBrokenEntry(t *testing.T) {
	s, _, _ := replayGame(t, "minimal@test", 3)
	err := s.Replay([]store.CommandLogEntry{{
		Seq: 4, SnapshotID: "minimal@test", CoreVersion: core.Version,
		DiceCtx: store.DiceCtx{Seed: 3, Turn: 1},
		Intent:  []byte(`{"verb":"accuse"}`),
	}})
	if err == nil {
		t.Fatal("accusation without a form passed silently")
	}
	if !strings.Contains(err.Error(), "seq 4") {
		t.Errorf("error does not name the location: %v", err)
	}
}
