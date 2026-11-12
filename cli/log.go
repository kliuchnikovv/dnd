package cli

import (
	"fmt"
	"io"
	"strings"
)

// Game recording — a human-readable run transcript: what the player wrote and
// what the game answered.
//
// Intentionally separate from the journal (ADR-0002). The journal is machine:
// it stores the replay truth — intents — and the audit of untrusted input.
// The output the player ACTUALLY SAW is not there at all: scene, prose, roll,
// finds, and refusals are printed by code. The recording answers a different
// question and therefore lives apart, rather than extending the journal with
// a sixth row kind.

// GameLog — a recording of one run.
//
// Records everything the player saw, including mechanics: rolls, finds, costs.
// A recording without them does not answer "why did they act that way then",
// and that is the question it exists for.
type GameLog struct {
	w io.Writer
	// prev — the author of the last written line. The attribution label is
	// written on a speaker change: a label above every line of the same speaker
	// is noise.
	prev string
	// unsigned — the last written block was a system block (no attribution).
	// Needed to decide whether to print an empty separator before the next
	// block: between two consecutive system blocks (e.g. "What is known" and
	// "Carried") no separator is needed, but at the boundary with a Master's
	// line one is needed — otherwise the system text runs into the prose and
	// reads as its continuation.
	unsigned bool
	// broken — the failure has already been reported. Complaining every line
	// would drown the game output in noise.
	broken bool
	// note — where to report a failure. Nil means silence, and that is only
	// valid in tests of the recording itself.
	note func(string)
}

// NewGameLog opens a recording. The header is written immediately: an empty
// run must still leave a file that shows the run happened.
func NewGameLog(w io.Writer, header string) *GameLog {
	l := &GameLog{w: w}
	if strings.TrimSpace(header) != "" {
		l.write(header + "\n")
	}
	return l
}

// turn marks the start of a turn. The number is the same as in the command
// journal: a human-readable line and a machine line are reconciled by it, and
// incident analysis goes from one to the other.
func (l *GameLog) turn(n int) {
	if l == nil {
		return
	}
	l.prev = ""
	l.unsigned = false
	l.write(fmt.Sprintf("\n[ход %d]\n", n))
}

// input records what the player entered.
//
// Written HERE, not as an event, and that is load-bearing: an event would
// print a second echo on the screen — the player can already see what they
// typed — and the game output would no longer be byte-identical.
func (l *GameLog) input(line string) {
	if l == nil || strings.TrimSpace(line) == "" {
		return
	}
	l.prev = PlayerName
	l.write(PlayerName + ": " + strings.TrimSpace(line) + "\n")
}

// event records what the game replied.
func (l *GameLog) event(e Event) {
	if l == nil {
		return
	}
	// The option panel is not a transcript line but a panel: it replaces itself
	// each turn, and in a stream it would accumulate in dozens of stale copies.
	// The same reason it was given its own event kind.
	if e.Kind == EventOptions {
		return
	}
	text := strings.TrimRight(e.Text, "\n")
	if strings.TrimSpace(text) == "" {
		return
	}
	who := SpeakerOf(e)
	lines := strings.Split(text, "\n")
	if who == "" {
		// System output (EventSystem and similar) is printed WITHOUT indentation
		// — flush with the left margin, not under someone's label. Indentation
		// in this recording is not decoration, it means attribution: attributed
		// text sits indented under its label, and printing a system list with the
		// same indent would visually attribute it to whoever's label appears above,
		// even though l.prev is reset after the block. Since the list CANNOT be
		// labelled with anyone's name (SpeakerOf is empty for it), the format must
		// say "this is not someone's line" through the shape of the line itself —
		// no indent.
		if !l.unsigned && l.prev != "" {
			l.write("\n")
		}
		for _, line := range lines {
			l.write(line + "\n")
		}
		l.unsigned = true
		l.prev = ""
		return
	}
	// An empty author is system output and means RESET of attribution, not "same
	// speaker as before": the return above already handled that. Here we have an
	// ordinary attributed line: if a system block came before it, separate it
	// with an empty line for the same reason (indentation alone does not prevent
	// text from running together visually).
	if l.unsigned {
		l.write("\n")
	}
	if who != l.prev {
		l.write(who + ":\n")
	}
	l.prev = who
	l.unsigned = false
	for _, line := range lines {
		l.write("  " + line + "\n")
	}
}

// write — the single place where the recording touches the disk. A failure
// does not break the turn: a game that crashes because of its superstructure
// is worse than a game without one. But it does not stay silent: silently
// falling back, the recording looks operational while the file is empty.
func (l *GameLog) write(s string) {
	if l.broken {
		return
	}
	if _, err := io.WriteString(l.w, s); err != nil {
		l.broken = true
		if l.note != nil {
			l.note("запись игры: " + err.Error())
		}
	}
}
