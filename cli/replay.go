package cli

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// ErrNoJournal — replay without a journal. A refusal, not silent operation:
// without a journal there is nothing to verify the snapshot and seed against,
// and a replay that skips verification reproduces a coincidence, not a session.
var ErrNoJournal = errors.New("replay without a journal: cannot verify snapshot and seed")

// Replay runs the command journal through this session: (case + seed + journal)
// → session state. The player's raw input is not needed and not used — the
// replay truth is the structured intent (ADR-0002).
//
// Replay goes through THE SAME path as a live turn, not a separate branch.
// This is deliberate: movement lives in afterAction (the known seam — the core
// resolves the roll, the presentation changes the node), and a replay that
// bypasses the presentation would leave the player standing still for the whole
// recorded session.
//
// There should be no model during replay: voicing is non-deterministic and
// costs money, and does not affect state. Sessions assembled for replay are
// built without models.
//
// While state is not snapshotted anywhere, recovery after a crash is a replay
// of THE WHOLE journal, not just the pending tail: nothing remains in memory
// after a crash for the tail to append to. Double-apply cannot happen by
// construction: replay does not append to the journal, and an interrupted
// command only gets its "applied" mark.
func (s *Session) Replay(entries []store.CommandLogEntry) error {
	if s.journal == nil {
		return ErrNoJournal
	}
	for _, e := range entries {
		if err := s.checkEntry(e); err != nil {
			return err
		}
		var c loggedCommand
		if err := json.Unmarshal(e.Intent, &c); err != nil {
			return fmt.Errorf("seq %d: intent cannot be parsed: %w", e.Seq, err)
		}
		// The turn number is restored from the journal, not recomputed: the
		// idempotency key is based on it, and without this replay would write
		// the same commands a second time under different numbers.
		s.turn = e.DiceCtx.Turn
		s.raw, s.llmRole, s.llmProposal = "", "", ""
		entry := e
		s.replaying = &entry
		err := s.replayOne(c)
		s.replaying = nil
		if err != nil {
			return fmt.Errorf("seq %d: %w", e.Seq, err)
		}
	}
	return nil
}

// checkEntry verifies the entry header against what it is being replayed on.
// A mismatch is an explicit error, not silent drift: changing rules changes the
// outcome of past rolls, and replay must say so, not silently produce a
// different session under the name of the original.
func (s *Session) checkEntry(e store.CommandLogEntry) error {
	if e.CoreVersion != core.Version {
		return fmt.Errorf("seq %d: journal recorded on core %q, now %q",
			e.Seq, e.CoreVersion, core.Version)
	}
	// Seed is verified before snapshot, even though it is part of the snapshot:
	// otherwise a launch with the wrong seed explains itself as a hash mismatch,
	// but the player just used the wrong flag.
	if e.DiceCtx.Seed != s.journal.seed {
		return fmt.Errorf("seq %d: journal recorded on seed %d, session on %d",
			e.Seq, e.DiceCtx.Seed, s.journal.seed)
	}
	if e.SnapshotID != s.journal.snapshot {
		return fmt.Errorf("seq %d: journal recorded on snapshot %q, session on %q",
			e.Seq, e.SnapshotID, s.journal.snapshot)
	}
	return nil
}

// replayOne executes one recorded command. The branches are the same bodies
// as for live input: a divergence between input and replay would be a bug
// visible in only one of them.
func (s *Session) replayOne(c loggedCommand) error {
	switch c.Verb {
	case "accuse":
		if c.Form == nil {
			return errors.New("accusation without a form")
		}
		s.resolveAccusation(*c.Form)
	case "rest":
		s.applyRest(c.Args.Text)
	case "compare":
		if len(c.Args.Facts) != 2 {
			return fmt.Errorf("comparison is not a pair of facts: %v", c.Args.Facts)
		}
		s.applyCompare(c.Args.Facts)
	default:
		// The intent is recorded already resolved: actor and addressee were
		// resolved on the live turn, and resolving them a second time gives a
		// different answer.
		s.execute(c.Intent)
	}
	return nil
}
