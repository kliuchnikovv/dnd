package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// fileRun runs a script with a journal written to a "disk" buffer and returns
// what was written.
func fileRun(t *testing.T, script string) (*bytes.Buffer, *core.Game) {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(3).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	var file, out bytes.Buffer
	j := NewJournal(g.DB, "s1", "minimal@test", 3).WithWriter(&file)
	if err := NewSession(g, strings.NewReader(script), &out).WithJournal(j).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if err := j.Err(); err != nil {
		t.Fatalf("journal not written: %v", err)
	}
	return &file, g
}

// The header is written immediately: a session that produced no turns must still
// be identifiable.
func TestHeaderIsWrittenBeforeAnyTurn(t *testing.T) {
	var file bytes.Buffer
	NewJournal(store.NewDB(), "s1", "minimal@test", 3).WithWriter(&file)

	dump, err := ReadJournal(&file)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if dump.Session != "s1" || dump.Snapshot != "minimal@test" || dump.Seed != 3 {
		t.Errorf("header incomplete: %+v", dump)
	}
	if dump.CoreVersion != core.Version {
		t.Errorf("core version = %q", dump.CoreVersion)
	}
	if len(dump.Commands) != 0 {
		t.Errorf("commands from nowhere: %d", len(dump.Commands))
	}
}

// The command row is written before the "applied" mark, not together with it:
// a file that becomes readable only after the turn is processed does not protect
// against a crash mid-turn.
func TestCommandLineIsWrittenBeforeItsAppliedMark(t *testing.T) {
	file, _ := fileRun(t, "examine body\nquit\n")
	lines := strings.Split(strings.TrimSpace(file.String()), "\n")
	var kinds []string
	for _, line := range lines {
		switch {
		case strings.Contains(line, `"kind":"header"`):
			kinds = append(kinds, "header")
		case strings.Contains(line, `"kind":"command"`):
			kinds = append(kinds, "command")
		case strings.Contains(line, `"kind":"applied"`):
			kinds = append(kinds, "applied")
		case strings.Contains(line, `"kind":"audit"`):
			kinds = append(kinds, "audit")
		}
	}
	got := strings.Join(kinds, ",")
	if got != "header,command,applied,audit" {
		t.Errorf("record order = %s", got)
	}
}

// Round-trip: a journal written to disk reads back and replays into the same
// state. This is the --journal/--replay pair without the filesystem.
func TestJournalFileReplaysIntoTheSameState(t *testing.T) {
	file, live := fileRun(t, "examine body\nrest short\ntalk_to toke\nquit\n")

	dump, err := ReadJournal(file)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(dump.Commands) != 3 {
		t.Fatalf("commands in file: %d, expected 3", len(dump.Commands))
	}
	for _, c := range dump.Commands {
		if c.Status != store.CommandApplied {
			t.Errorf("seq %d read as %q: applied marks lost",
				c.Seq, c.Status)
		}
	}
	if len(dump.Audit) == 0 {
		t.Error("audit did not reach disk")
	}

	s, replayed, _ := replayGame(t, "minimal@test", 3)
	if err := s.Replay(dump.Commands); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if got, want := fingerprint(replayed), fingerprint(live); got != want {
		t.Errorf("state diverged:\nreplay %s\nrun    %s", got, want)
	}
}

// A journal without a header cannot be replayed: there is nothing to verify the
// snapshot and seed against.
func TestJournalWithoutHeaderIsRejected(t *testing.T) {
	_, err := ReadJournal(strings.NewReader(
		`{"kind":"command","command":{"seq":1}}` + "\n"))
	if err == nil {
		t.Error("journal without header read silently")
	}
}

// A broken line is an error with a line number. A journal with a gap reproduces
// a different session than was recorded, and skipping the gap is not allowed.
func TestBrokenLineNamesItsPlace(t *testing.T) {
	_, err := ReadJournal(strings.NewReader(
		`{"kind":"header","session":"s1"}` + "\n" + "{not json\n"))
	if err == nil {
		t.Fatal("broken line read silently")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error does not name the location: %v", err)
	}
}

// An unknown record kind is also a rejection: a journal from a future version
// does not pretend to be a journal from today.
func TestUnknownRecordKindIsRejected(t *testing.T) {
	_, err := ReadJournal(strings.NewReader(
		`{"kind":"header","session":"s1"}` + "\n" + `{"kind":"world_event"}` + "\n"))
	if err == nil {
		t.Error("unknown record read silently")
	}
}

// A write failure is sticky and visible from outside: a journal that lost a row
// is no longer a journal, and reproducibility depends on that.
func TestWriteFailureIsSticky(t *testing.T) {
	j := NewJournal(store.NewDB(), "s1", "minimal@test", 3).WithWriter(brokenWriter{})
	if j.Err() == nil {
		t.Fatal("write failure not noticed")
	}
	if _, err := j.begin(core.Intent{Verb: "look"}, nil, 1); err == nil {
		t.Error("command written after failure was reported as successful")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }
