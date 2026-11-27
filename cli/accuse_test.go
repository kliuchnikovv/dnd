package cli

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// The accusation used to read four lines with a nested loop. Full-screen mode
// delivers input one line at a time and cannot block, so the slot set is session
// state, not a nested loop.
func TestAccusationFillsSlotsOneFeedAtATime(t *testing.T) {
	g := renderGame(t)
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithSink(rec)

	s.startAccusation()
	if !s.awaitingAccusation() {
		t.Fatal("after starting the accusation the session is not waiting for a token")
	}
	for i, tok := range []string{"toke", "cord", "night", "audit"} {
		if !s.awaitingAccusation() {
			t.Fatalf("on slot %d the session stopped waiting for input", i)
		}
		s.feedAccusation(tok)
	}
	if s.awaitingAccusation() {
		t.Error("after four tokens the accusation is still waiting for input")
	}
	if !s.Game.Solved() {
		t.Error("correct accusation did not close the case")
	}
}

// An empty slot ends the set rather than leaving the session waiting for input
// the player cannot provide.
func TestEmptySlotEndsAccusation(t *testing.T) {
	// A game with no tokens at all: minimal.json returns the who slot immediately,
	// and an empty slot cannot be reproduced there.
	g := core.NewGame(core.Config{DB: store.NewDB()})
	rec := &recordSink{}
	s := NewSession(g, strings.NewReader(""), &strings.Builder{}).WithSink(rec)
	s.startAccusation()
	if s.awaitingAccusation() {
		t.Error("session is waiting for a token that has no source")
	}
	var said string
	for _, e := range rec.events {
		said += e.Text
	}
	if !strings.Contains(said, "empty") {
		t.Errorf("player not told the slot is empty: %q", said)
	}
}
