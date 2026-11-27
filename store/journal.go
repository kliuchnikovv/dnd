package store

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Action journal (ADR-0002). Two streams by purpose: the command journal is
// the truth of the replay, the audit is the truth of incident analysis. Both
// are append-only and shaped like the future Postgres schema: the key is
// (session_id, seq), the intent is a jsonb column.

type SessionID string

// CommandStatus — the state of a command. Writing it before processing means
// the row appears as pending before the core mutates anything, and applied is
// set after that.
type CommandStatus string

const (
	CommandPending CommandStatus = "pending"
	CommandApplied CommandStatus = "applied"
)

// DiceCtx — the determinism context of a turn: the session seed and the turn
// number. The same roll is enough to repeat a die: the streams are named and
// deterministic.
type DiceCtx struct {
	Seed int64 `json:"seed"`
	Turn int   `json:"turn"`
}

// CommandLogEntry — a row of the command journal.
//
// Intent lives as raw JSON rather than as a struct: store does not import core
// (the dependency arrow is one-way), and a second copy of the intent shape
// inside store would drift from the real one. In Postgres this is a jsonb
// column.
type CommandLogEntry struct {
	SessionID      SessionID       `json:"session_id"`
	Seq            int             `json:"seq"`
	SnapshotID     string          `json:"snapshot_id"`
	CoreVersion    string          `json:"core_version"`
	Intent         json.RawMessage `json:"intent"`
	DiceCtx        DiceCtx         `json:"dice_ctx"`
	IdempotencyKey string          `json:"idempotency_key"`
	Status         CommandStatus   `json:"status"`
}

// AuditEntry — a row of the audit stream: raw player input, the model's
// proposal and the core's verdict. Not the source of truth for the replay —
// the source of truth for analysis: without it an injection into --nl cannot
// be told apart from an honest turn after the fact.
type AuditEntry struct {
	SessionID   SessionID `json:"session_id"`
	Seq         int       `json:"seq"`
	RawInput    string    `json:"raw_input"`
	LLMRole     string    `json:"llm_role"`
	LLMProposal string    `json:"llm_proposal"`
	CoreVerdict string    `json:"core_verdict"`
}

// AppendCommand writes a command as pending and returns the stored row. The
// store assigns the sequence number: the replay order cannot be left to an
// agreement between caller and store. The second result says whether the row
// was added: with an already known idempotency key the existing record comes
// back with false, so that replaying the tail does not apply the turn twice.
func (db *DB) AppendCommand(e CommandLogEntry) (CommandLogEntry, bool) {
	if e.IdempotencyKey != "" {
		for _, have := range db.CommandLog {
			if have.SessionID == e.SessionID && have.IdempotencyKey == e.IdempotencyKey {
				return have, false
			}
		}
	}
	e.Seq = db.nextSeq(e.SessionID)
	e.Status = CommandPending
	db.CommandLog = append(db.CommandLog, e)
	return e, true
}

// nextSeq — the next number within a session. The numbering is local: a
// foreign session must not shift this one's order, or multi-party play would
// rewrite past replays.
func (db *DB) nextSeq(s SessionID) int {
	max := 0
	for _, have := range db.CommandLog {
		if have.SessionID == s && have.Seq > max {
			max = have.Seq
		}
	}
	return max + 1
}

// MarkApplied flips a command from pending → applied. A repeat is a no-op:
// replaying the tail must be idempotent. An unknown command is an error, not
// a silent drift: a mismatch between the journal and the state must be heard
// right away.
func (db *DB) MarkApplied(s SessionID, seq int) error {
	for i := range db.CommandLog {
		if db.CommandLog[i].SessionID != s || db.CommandLog[i].Seq != seq {
			continue
		}
		db.CommandLog[i].Status = CommandApplied
		return nil
	}
	return fmt.Errorf("command not found: session %q, seq %d", s, seq)
}

// AppendAudit writes an audit row. No checks and no rejections: the audit is
// not the source of truth for the replay, and dropping it during validation
// would drop the only trace of untrusted input.
func (db *DB) AppendAudit(e AuditEntry) {
	db.Audit = append(db.Audit, e)
}

// Commands — the commands of a session in Seq order. The append-only slice is
// a storage detail; the number sets the replay order.
func (db *DB) Commands(s SessionID) []CommandLogEntry {
	return db.commands(s, func(CommandLogEntry) bool { return true })
}

// PendingTail — the unfinished commands of a session: what has to be played
// out after a crash between "written" and "applied".
func (db *DB) PendingTail(s SessionID) []CommandLogEntry {
	return db.commands(s, func(e CommandLogEntry) bool { return e.Status == CommandPending })
}

func (db *DB) commands(s SessionID, keep func(CommandLogEntry) bool) []CommandLogEntry {
	var out []CommandLogEntry
	for _, e := range db.CommandLog {
		if e.SessionID == s && keep(e) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// AuditFor — the audit tied to a specific command.
func (db *DB) AuditFor(s SessionID, seq int) []AuditEntry {
	var out []AuditEntry
	for _, e := range db.Audit {
		if e.SessionID == s && e.Seq == seq {
			out = append(out, e)
		}
	}
	return out
}
