package cli

import (
	"strings"
	"testing"
)

// Full-screen mode needs one turn at a time: it owns the loop, not the session.
// The logic is the same either way, and both drivers must give identical output.
func TestFeedRunsOneTurn(t *testing.T) {
	g := renderGame(t)
	var out strings.Builder
	s := NewSession(g, strings.NewReader(""), &out)

	s.Start()
	if !strings.Contains(out.String(), "==") {
		t.Error("Start did not print the opening scene")
	}
	if done := s.Feed("look"); done {
		t.Error("look ended the game")
	}
	if done := s.Feed("quit"); !done {
		t.Error("quit did not end the game")
	}
}

// A turn is counted once per input: it is the ceiling for model call budgeting,
// and a wrong count means a wrong limit.
func TestFeedCountsTurns(t *testing.T) {
	g := renderGame(t)
	s := NewSession(g, strings.NewReader(""), &strings.Builder{})
	s.Start()
	s.Feed("look")
	s.Feed("look")
	if got := s.Turn(); got != 2 {
		t.Errorf("turns: %d, want 2", got)
	}
}

// Run is the same as Feed in a loop: line-by-line mode must remain byte-identical,
// otherwise scripts and tests will diverge from the game.
func TestRunAndFeedAgree(t *testing.T) {
	script := "look\nfacts\nquit\n"

	var viaRun strings.Builder
	if err := NewSession(renderGame(t), strings.NewReader(script), &viaRun).Run(); err != nil {
		t.Fatal(err)
	}

	var viaFeed strings.Builder
	s := NewSession(renderGame(t), strings.NewReader(""), &viaFeed)
	s.Start()
	for _, line := range []string{"look", "facts", "quit"} {
		if s.Feed(line) {
			break
		}
	}

	if viaRun.String() != viaFeed.String() {
		t.Errorf("drivers diverged:\n--- Run ---\n%s\n--- Feed ---\n%s",
			viaRun.String(), viaFeed.String())
	}
}

// The game opens with a briefing: who you are, what happened, what is expected
// of you. A live playtest stalled exactly on its absence — "we know nothing about
// the case at the start", and everything that followed relying on the warehouse
// and the magistrate's warrant read as knowledge from nowhere. The case had the
// material: a start fact and an item in the inventory. The game was not showing
// them.
func TestStartOpensWithABriefing(t *testing.T) {
	g := harbourGame(t)
	var out strings.Builder
	NewSession(g, strings.NewReader(""), &out).Start()

	got := out.String()
	// Authored briefing text.
	if !strings.Contains(got, g.Briefing) || strings.TrimSpace(g.Briefing) == "" {
		t.Errorf("authored briefing not printed:\n%s", got)
	}
	// What is known: the start fact is named in its own words.
	if !strings.Contains(got, "Халдена") {
		t.Errorf("known case facts not shown:\n%s", got)
	}
	// What is carried: without this "present the warrant" has no source.
	if !strings.Contains(got, "Предписание магистрата") {
		t.Errorf("inventory not shown:\n%s", got)
	}
	// And only then the scene.
	if strings.Index(got, "== ") < strings.Index(got, "Халдена") {
		t.Errorf("scene printed before the briefing:\n%s", got)
	}
}

// The briefing is printed ONCE, at start: repeating it every turn is noise, and
// it can be re-read with the facts and items commands.
func TestBriefingIsPrintedOnce(t *testing.T) {
	g := harbourGame(t)
	var out strings.Builder
	s := NewSession(g, strings.NewReader(""), &out)
	s.Start()
	s.Feed("look")

	if got := strings.Count(out.String(), g.Briefing); got != 1 {
		t.Errorf("briefing printed %d times, want 1", got)
	}
}
