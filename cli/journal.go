package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/store"
)

// Journal keeps the action journal for a session (ADR-0002). Lives here, not
// in the core: the core stays clean and knows nothing about persistence, and
// writing around an Apply call is the orchestrator's job.
//
// A nil pointer is a valid operating state: a session without a journal writes
// nothing and prints the same output. A game without superstructure must work
// as it did before.
type Journal struct {
	db      *store.DB
	session store.SessionID
	// snapshot — what the session started from: the case plus the seed. Replay
	// starts from exactly this, so the identifier lives in every row.
	snapshot string
	seed     int64
	// w — the journal file, if the session is being written to disk. A line
	// goes there immediately: a journal readable only after closing the file
	// does not survive a crash mid-turn.
	w io.Writer
	// werr — the first write failure. Sticky: a journal with a gap reproduces
	// a different session than the one being recorded.
	werr error
}

func NewJournal(db *store.DB, session store.SessionID, snapshot string, seed int64) *Journal {
	return &Journal{db: db, session: session, snapshot: snapshot, seed: seed}
}

// loggedCommand — what lives in the command's jsonb column: the parsed intent
// plus the accusation form, which cannot be expressed as an intent. An
// accusation ends the case, and without the form replay cannot reproduce it.
type loggedCommand struct {
	core.Intent
	Form *accusation.Form `json:"form,omitempty"`
}

// begin writes the command before processing: the row appears as pending
// before the core touches state. The returned entry is needed to mark it
// applied after Apply.
func (j *Journal) begin(in core.Intent, form *accusation.Form, turn int) (store.CommandLogEntry, error) {
	if j == nil {
		return store.CommandLogEntry{}, nil
	}
	payload, err := json.Marshal(loggedCommand{Intent: in, Form: form})
	if err != nil {
		// Nothing to write — and staying silent about it is not an option: the
		// turn will reach the core with no trace in the journal, and replay
		// will not reconcile.
		return store.CommandLogEntry{}, fmt.Errorf("intent cannot be serialized: %w", err)
	}
	dice := store.DiceCtx{Seed: j.seed, Turn: turn}
	e, appended := j.db.AppendCommand(store.CommandLogEntry{
		SessionID:      j.session,
		SnapshotID:     j.snapshot,
		CoreVersion:    core.Version,
		Intent:         payload,
		DiceCtx:        dice,
		IdempotencyKey: idempotencyKey(j.session, dice, payload),
	})
	if appended {
		j.write(journalRecord{Kind: recordCommand, Command: &e})
	}
	return e, j.werr
}

// commit marks the command applied. A world refusal is also applied: the
// pre-write cannot know the core will refuse, and leaving such a command in
// the pending tail means replaying it on the next start.
func (j *Journal) commit(e store.CommandLogEntry) error {
	if j == nil || e.Seq == 0 {
		return nil
	}
	if err := j.db.MarkApplied(e.SessionID, e.Seq); err != nil {
		return err
	}
	j.write(journalRecord{Kind: recordApplied, Seq: e.Seq})
	return j.werr
}

// idempotencyKey — a deterministic turn key: session, dice context, and the
// intent itself. Deterministic because replay must recognise the recorded
// command as the same one, not write it a second time.
func idempotencyKey(s store.SessionID, d store.DiceCtx, payload []byte) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%d|%d|", s, d.Seed, d.Turn)
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// llmProposal — what the model proposed for untrusted input. Stored in the
// audit as JSON, not as text: the role says who proposed it, and the shape
// says whether it was a parse, a line, or a question to the player.
type llmProposal struct {
	Intent  *core.Intent `json:"intent,omitempty"`
	Reply   string       `json:"reply,omitempty"`
	Clarify string       `json:"clarify,omitempty"`
	Line    string       `json:"line,omitempty"`
	// Probe — a free probe: input the vocabulary could not express, which
	// landed in fiction. Its own field, not Clarify: the dispute about a probe
	// is about what the model understood from the phrase, not about what the
	// game asked the player.
	Probe string `json:"probe,omitempty"`
	// Mutation — a proposed world change: not a player command, but a canon
	// extension. Its own field, because they are examined differently: for a
	// command the dispute is about the phrase parse; for a mutation it is about
	// what the model decided about the world.
	Mutation *proposedMutation `json:"mutation,omitempty"`
	// Options — words the Master gave the option set. They do not go into the
	// command journal: the replay truth is the intent, and words live for
	// exactly one display.
	Options []string `json:"options,omitempty"`
}

// proposedMutation — a mutation proposal in audit form. A copy of three
// core.Mutation fields, not the struct itself: the parse column must hold what
// is being disputed, not the full core structure with numeric fields that canon
// does not have.
type proposedMutation struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Text   string `json:"text,omitempty"`
}

func (p llmProposal) encode() string {
	b, err := json.Marshal(p)
	if err != nil {
		// The audit does not refuse: losing track of untrusted input is worse
		// than recording it poorly.
		return err.Error()
	}
	return string(b)
}

// audit writes a row to the audit stream. The command reference is seq; a
// zero seq means there was no command: the turn went through the model but
// never reached the core.
func (j *Journal) audit(e store.AuditEntry) {
	if j == nil {
		return
	}
	e.SessionID = j.session
	j.db.AppendAudit(e)
	j.write(journalRecord{Kind: recordAudit, Audit: &e})
}

// AuditMutation writes the core's verdict on a proposed mutation to the audit.
//
// This is exactly the point where "proposed" diverges from "applied"
// (ADR-0002): the mutation boundary returns applied or refusal, and without
// this row a refusal would vanish without a trace — the character's line is in
// the audit, but the rejected world detail left no record anywhere.
//
// The refusal reason lives in the same column as the outcome class, with a
// "refused:" prefix: a verdict without a reason is useless for incident
// analysis, and there is no second column for it in the schema.
func (s *Session) AuditMutation(role llm.Role, m core.Mutation, app core.Applied, ref core.Refusal) {
	verdict := "applied"
	switch {
	case ref.Refused():
		verdict = "refused: " + ref.Reason
	case app.Text != "" && app.Text != strings.TrimSpace(m.Text):
		// The proposal was accepted, but the world did not change from it: an
		// existing value on that topic takes precedence. For incident analysis
		// this is a distinct case — the model decided about the world differently
		// than the world had already decided.
		verdict = "applied: existing value stronger than proposed"
	}
	proposal := llmProposal{Mutation: &proposedMutation{
		Kind: string(m.Kind), Target: m.Target, Text: m.Text,
	}}
	s.journal.audit(store.AuditEntry{
		Seq:         s.auditSeq,
		RawInput:    s.raw,
		LLMRole:     string(role),
		LLMProposal: proposal.encode(),
		CoreVerdict: verdict,
	})
}

// verdictOf — the core's verdict as a data value, not a UI string. The outcome
// class is printed to the player in Russian, but the audit column must hold a
// value that can be filtered in incident analysis, not a UI string.
func verdictOf(res core.TurnResult) string {
	switch {
	case res.Refused:
		return "refused"
	case res.Res == nil:
		// A turn without a roll: the core applied it; there is no outcome class.
		return "applied"
	case res.Res.Class == core.OutcomeCrit:
		return "crit"
	case res.Res.Class == core.OutcomeSuccess:
		return "success"
	case res.Res.Class == core.OutcomePartial:
		return "partial"
	default:
		return "fail"
	}
}
