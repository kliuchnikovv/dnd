package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// journalRun drives a script through the real turn loop with the journal
// enabled and returns the DB: the journal lives in the same tables as the rest
// of the state.
func journalRun(t *testing.T, script string) *store.DB {
	t.Helper()
	db, _ := journalSession(t, script, nil)
	return db
}

// journalSession assembles a session on top of the minimal case. spy, if set,
// replaces the rule system: only that way is it visible that the journal is
// written BEFORE the core.
func journalSession(t *testing.T, script string, spy core.RuleSystem) (*store.DB, string) {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	if spy != nil {
		cfg.Rules = spy
	}
	cfg.Dice = dice.NewSource(3).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(script), &out).
		WithJournal(NewJournal(g.DB, "s1", "minimal@test", 3))
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return g.DB, out.String()
}

// beforeApply — a rule system that peeks at the journal at the moment of the
// roll. The roll happens inside core.Apply, so what is seen here is what was
// in the journal BEFORE the turn was processed.
type beforeApply struct {
	inner core.RuleSystem
	db    *store.DB
	seen  []store.CommandLogEntry
}

func (b *beforeApply) Resolve(in core.Intent, v core.SceneView, d core.Dice) core.Resolution {
	b.seen = append(b.seen, b.db.Commands("s1")...)
	return b.inner.Resolve(in, v, d)
}

// The main invariant of the phase: the command is in the journal as pending
// before the core has processed it. A crash between "written" and "applied" is
// recovered by replaying the tail — but only if the tail had time to appear.
func TestCommandIsPendingBeforeCoreApplies(t *testing.T) {
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	spy := &beforeApply{inner: threshold.New()}
	cfg.Rules = spy
	cfg.Dice = dice.NewSource(3).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))
	spy.db = g.DB

	var out bytes.Buffer
	s := NewSession(g, strings.NewReader("examine body\nquit\n"), &out).
		WithJournal(NewJournal(g.DB, "s1", "minimal@test", 3))
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(spy.seen) == 0 {
		t.Fatal("no roll happened — the test checked nothing")
	}
	if len(spy.seen) != 1 {
		t.Fatalf("at the moment of the roll the journal has %d commands, expected 1", len(spy.seen))
	}
	if spy.seen[0].Status != store.CommandPending {
		t.Errorf("status at the moment of the roll = %q, expected %q",
			spy.seen[0].Status, store.CommandPending)
	}
}

// After the turn the command is marked applied: the journal does not leave an
// applied turn dangling in the tail, otherwise replay would apply it twice.
func TestCommandIsAppliedAfterTurn(t *testing.T) {
	db := journalRun(t, "examine body\nquit\n")
	cmds := db.Commands("s1")
	if len(cmds) != 1 {
		t.Fatalf("commands in journal: %d, expected 1", len(cmds))
	}
	if cmds[0].Status != store.CommandApplied {
		t.Errorf("status after turn = %q, expected %q", cmds[0].Status, store.CommandApplied)
	}
	if n := len(db.PendingTail("s1")); n != 0 {
		t.Errorf("pending tail non-empty after a completed turn: %d", n)
	}
}

// Seq order is turn order: replay reproduces the session by it.
func TestSeqFollowsTurnOrder(t *testing.T) {
	db := journalRun(t, "examine body\nsearch quay\nlook\nquit\n")
	cmds := db.Commands("s1")
	if len(cmds) != 3 {
		t.Fatalf("commands in journal: %d, expected 3", len(cmds))
	}
	verbs := []core.Verb{"examine", "search", "look"}
	for i, want := range verbs {
		if cmds[i].Seq != i+1 {
			t.Errorf("%d: seq = %d", i, cmds[i].Seq)
		}
		if got := journaledVerb(t, cmds[i]); got != want {
			t.Errorf("%d: verb = %q, expected %q", i, got, want)
		}
		if cmds[i].DiceCtx.Turn != i+1 {
			t.Errorf("%d: turn number = %d", i, cmds[i].DiceCtx.Turn)
		}
	}
}

// Help and free probes do not change state and do not go into the command
// journal: the journal is the truth of replay, not a keypress log.
func TestFreeQueriesAreNotJournaled(t *testing.T) {
	db := journalRun(t, "survey\nfacts\nstate\nitems\nclocks\nhelp\nquit\n")
	if n := len(db.Commands("s1")); n != 0 {
		t.Errorf("queries reached the journal: %d commands", n)
	}
}

// Rest and compare change state (clocks and inferred facts), and without them
// a journal replay will diverge from the original run.
func TestStateChangingNonIntentTurnsAreJournaled(t *testing.T) {
	db := journalRun(t, "rest short\ncompare f_ligature f_ligature\nquit\n")
	cmds := db.Commands("s1")
	if len(cmds) != 2 {
		t.Fatalf("commands in journal: %d, expected 2", len(cmds))
	}
	if got := journaledVerb(t, cmds[0]); got != "rest" {
		t.Errorf("rest recorded as %q", got)
	}
	if got := journaledVerb(t, cmds[1]); got != "compare" {
		t.Errorf("compare recorded as %q", got)
	}
	var decoded struct {
		Args struct {
			Facts []store.FactID `json:"facts"`
		} `json:"args"`
	}
	if err := json.Unmarshal(cmds[1].Intent, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Args.Facts) != 2 {
		t.Errorf("compare recorded without its fact pair: %v", decoded.Args.Facts)
	}
}

// Accusation is a turn that ends the case, and it is journaled together with
// the form: without it replay cannot repeat it.
func TestAccusationIsJournaledWithItsForm(t *testing.T) {
	db := journalRun(t, "accuse\ntoke\ncord\nnight\naudit\nquit\n")
	cmds := db.Commands("s1")
	if len(cmds) != 1 {
		t.Fatalf("commands in journal: %d, expected 1", len(cmds))
	}
	if got := journaledVerb(t, cmds[0]); got != "accuse" {
		t.Errorf("accusation recorded as %q", got)
	}
	var decoded struct {
		Form *struct {
			Who string `json:"who"`
			Why string `json:"why"`
		} `json:"form"`
	}
	if err := json.Unmarshal(cmds[0].Intent, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Form == nil {
		t.Fatal("accusation form not recorded")
	}
	if decoded.Form.Who != "toke" || decoded.Form.Why != "audit" {
		t.Errorf("form recorded incorrectly: %+v", *decoded.Form)
	}
}

// A world refusal is also a processed turn: the pre-processing record cannot
// know in advance that the core will refuse, and leaving such a command in the
// tail is not allowed.
func TestRefusedTurnIsJournaledAndApplied(t *testing.T) {
	db, out := journalSession(t, "question ghost\nquit\n", nil)
	if !strings.Contains(out, "cannot") {
		t.Fatalf("turn was not refused, test checked nothing: %q", out)
	}
	cmds := db.Commands("s1")
	if len(cmds) != 1 {
		t.Fatalf("commands in journal: %d, expected 1", len(cmds))
	}
	if cmds[0].Status != store.CommandApplied {
		t.Errorf("refused turn left as %q", cmds[0].Status)
	}
}

// The determinism context and snapshot are written to every row: without them
// the journal cannot reproduce the dice, and therefore cannot reproduce the session.
func TestEveryRowCarriesDeterminismContext(t *testing.T) {
	db := journalRun(t, "examine body\nquit\n")
	e := db.Commands("s1")[0]
	if e.DiceCtx.Seed != 3 {
		t.Errorf("seed = %d, expected 3", e.DiceCtx.Seed)
	}
	if e.SnapshotID != "minimal@test" {
		t.Errorf("snapshot = %q", e.SnapshotID)
	}
	if e.CoreVersion == "" {
		t.Error("core version not recorded — replay cannot verify it")
	}
	if e.IdempotencyKey == "" {
		t.Error("idempotency key not recorded — replay would apply the turn twice")
	}
}

// The idempotency key is deterministic: the same run produces the same keys,
// otherwise replay cannot recognise an already-applied command.
func TestIdempotencyKeyIsDeterministic(t *testing.T) {
	script := "examine body\nsearch quay\nquit\n"
	first, second := journalRun(t, script), journalRun(t, script)
	a, b := first.Commands("s1"), second.Commands("s1")
	if len(a) != len(b) || len(a) == 0 {
		t.Fatalf("runs produced different command counts: %d and %d", len(a), len(b))
	}
	for i := range a {
		if a[i].IdempotencyKey != b[i].IdempotencyKey {
			t.Errorf("%d: keys diverged: %q and %q",
				i, a[i].IdempotencyKey, b[i].IdempotencyKey)
		}
	}
	if a[0].IdempotencyKey == a[1].IdempotencyKey {
		t.Error("two different turns got the same key")
	}
}

// A session without a journal writes nothing and prints the same output: a game
// without superstructures must work as it did before.
func TestSessionWithoutJournalWritesNothing(t *testing.T) {
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(3).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	var out bytes.Buffer
	if err := NewSession(g, strings.NewReader("examine body\nquit\n"), &out).Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if n := len(g.DB.CommandLog); n != 0 {
		t.Errorf("journal filled without being asked: %d rows", n)
	}

	_, journaled := journalSession(t, "examine body\nquit\n", nil)
	if journaled != out.String() {
		t.Errorf("journal changed the game output:\nwithout: %q\nwith:    %q", out.String(), journaled)
	}
}

// journaledVerb extracts the verb from the jsonb column of a command entry.
func journaledVerb(t *testing.T, e store.CommandLogEntry) core.Verb {
	t.Helper()
	var decoded struct {
		Verb core.Verb `json:"verb"`
	}
	if err := json.Unmarshal(e.Intent, &decoded); err != nil {
		t.Fatalf("parse intent: %v", err)
	}
	return decoded.Verb
}

// journalGame — the same run as journalRun, but returns the game: state must
// be compared against state, not against output.
func journalGame(t *testing.T, script string) *core.Game {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(3).Stream("resolve")
	g := core.NewGame(*withActorCharacter(cfg))

	var out bytes.Buffer
	s := NewSession(g, strings.NewReader(script), &out).
		WithJournal(NewJournal(g.DB, "s1", "minimal@test", 3))
	if err := s.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return g
}

// sessionOver — a session on top of the same DB into which the journal was
// written. Good only for checks about the journal itself: the state in that DB
// has already been played, and comparing it after replay is meaningless (for
// that — replayGame and e2e).
func sessionOver(t *testing.T, db *store.DB, snapshot string, seed int64) *Session {
	t.Helper()
	cfg, err := cases.Load("../cases/testdata/minimal.json")
	if err != nil {
		t.Fatalf("load case: %v", err)
	}
	cfg.Rules = threshold.New()
	cfg.Dice = dice.NewSource(seed).Stream("resolve")
	cfg.DB = db
	g := core.NewGame(*withActorCharacter(cfg))
	return NewSession(g, strings.NewReader(""), &bytes.Buffer{}).
		WithJournal(NewJournal(db, "s1", snapshot, seed))
}
