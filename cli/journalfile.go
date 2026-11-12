package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// The journal file is newline-delimited JSON, not a single document. This is
// deliberate: the journal is written BEFORE a turn is processed, and a file
// that becomes readable only after it is closed does not survive a crash
// mid-turn — that is, it does not protect against anything.
//
// Three row kinds reflect three events: session header, recorded command, and
// the "applied" mark. The mark is a separate row because the status changes
// after the core mutation: merging it with the command would mean writing the
// command after processing, which is exactly what a WAL does not do.
const (
	recordHeader  = "header"
	recordCommand = "command"
	recordApplied = "applied"
	recordAudit   = "audit"
)

type journalRecord struct {
	Kind        string                 `json:"kind"`
	Session     store.SessionID        `json:"session,omitempty"`
	Snapshot    string                 `json:"snapshot,omitempty"`
	Seed        int64                  `json:"seed,omitempty"`
	CoreVersion string                 `json:"core_version,omitempty"`
	Seq         int                    `json:"seq,omitempty"`
	Command     *store.CommandLogEntry `json:"command,omitempty"`
	Audit       *store.AuditEntry      `json:"audit,omitempty"`
}

// JournalDump — a session journal read from disk.
type JournalDump struct {
	Session     store.SessionID
	Snapshot    string
	Seed        int64
	CoreVersion string
	Commands    []store.CommandLogEntry
	Audit       []store.AuditEntry
}

// WithWriter sends the journal to disk line by line. The header is written
// immediately: a session that did not complete even one turn must still be
// identifiable.
func (j *Journal) WithWriter(w io.Writer) *Journal {
	j.w = w
	j.write(journalRecord{
		Kind: recordHeader, Session: j.session, Snapshot: j.snapshot,
		Seed: j.seed, CoreVersion: core.Version,
	})
	return j
}

// Err — the first write-to-disk failure. Sticky: a journal that lost one row
// is no longer a journal, and staying silent about it is not an option —
// reproducibility depends on it.
func (j *Journal) Err() error {
	if j == nil {
		return nil
	}
	return j.werr
}

func (j *Journal) write(rec journalRecord) {
	if j.w == nil || j.werr != nil {
		return
	}
	line, err := json.Marshal(rec)
	if err != nil {
		j.werr = fmt.Errorf("journal record cannot be serialized: %w", err)
		return
	}
	if _, err := fmt.Fprintf(j.w, "%s\n", line); err != nil {
		j.werr = fmt.Errorf("journal write failed: %w", err)
	}
}

// ReadJournal reads a journal file. A malformed row is an error with a line
// number, not a skip: a journal with a gap reproduces a different session than
// the one that was recorded.
func ReadJournal(r io.Reader) (JournalDump, error) {
	var dump JournalDump
	// Statuses arrive as separate rows, so commands are collected by seq rather
	// than simply accumulated.
	applied := map[int]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for line := 1; sc.Scan(); line++ {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var rec journalRecord
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			return JournalDump{}, fmt.Errorf("line %d: %w", line, err)
		}
		switch rec.Kind {
		case recordHeader:
			dump.Session, dump.Snapshot = rec.Session, rec.Snapshot
			dump.Seed, dump.CoreVersion = rec.Seed, rec.CoreVersion
		case recordCommand:
			if rec.Command == nil {
				return JournalDump{}, fmt.Errorf("line %d: command row with no content", line)
			}
			dump.Commands = append(dump.Commands, *rec.Command)
		case recordApplied:
			applied[rec.Seq] = true
		case recordAudit:
			if rec.Audit == nil {
				return JournalDump{}, fmt.Errorf("line %d: audit row with no content", line)
			}
			dump.Audit = append(dump.Audit, *rec.Audit)
		default:
			return JournalDump{}, fmt.Errorf("line %d: unknown record kind %q", line, rec.Kind)
		}
	}
	if err := sc.Err(); err != nil {
		return JournalDump{}, err
	}
	if dump.Session == "" {
		return JournalDump{}, fmt.Errorf("journal has no header: cannot verify snapshot and seed")
	}
	for i := range dump.Commands {
		if applied[dump.Commands[i].Seq] {
			dump.Commands[i].Status = store.CommandApplied
		}
	}
	return dump, nil
}
