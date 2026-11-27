package cli

import (
	"fmt"
	"io"
)

// EventKind — what kind of output line this is. Without kind and speaker, the
// speaker label would have to be recovered by parsing the printed text —
// i.e., parsing the game's own output.
type EventKind string

const (
	EventScene   EventKind = "scene"   // location description
	EventProse   EventKind = "prose"   // Master's prose about the turn outcome
	EventSpeech  EventKind = "speech"  // direct speech: NPC or player
	EventSystem  EventKind = "system"  // help, facts, clocks, state
	EventRefusal EventKind = "refusal" // "cannot: …"
	EventPrompt  EventKind = "prompt"  // game asked: accusation slot, clarification
	// EventOptions — a set of move options. A separate kind for the same reason
	// as EventPrompt: it is not a transcript line but a panel that replaces
	// itself each turn. In a stream it would accumulate dozens of stale copies.
	EventOptions EventKind = "options"
	EventNote    EventKind = "note" // superstructure failure: "Master was silent"
	// EventHunch — a hunch hint: the player's own thought, not anyone's speech.
	// A separate kind because none of the existing speakers fit it: it is
	// neither the world (Master), nor a character, nor system output.
	EventHunch EventKind = "hunch"
)

// Event — a unit of output. Text is already rendered: the receiver does not
// assemble or parse it, it displays it. This keeps line-by-line mode
// byte-identical.
type Event struct {
	Kind    EventKind
	Speaker string // "Берн, стражник" or "You"; only on EventSpeech
	Text    string
}

// Sink — where session output goes. The interface exists so that full-screen
// mode can be a second receiver, not a second output format.
type Sink interface{ Emit(Event) }

// TextSink prints the event as-is. This is the entire current game behavior:
// it needs neither kind nor speaker because the text is already assembled.
type TextSink struct{ W io.Writer }

func (t TextSink) Emit(e Event) { fmt.Fprint(t.W, e.Text) }

// SpeakerOf — who authored the event. Empty for system output: attributing a
// command list to someone is lying about authorship.
//
// Lives in cli, not in the receiver, because authorship is a property of the
// event. When this function belonged to the full-screen mode, the line-by-line
// recorder had to duplicate it, and two answers to one question diverge silently.
func SpeakerOf(e Event) string {
	switch e.Kind {
	case EventSpeech:
		return e.Speaker
	case EventProse, EventScene:
		return MasterName
	case EventHunch:
		// A hunch has a speaker (in Speaker), but the block label is not printed:
		// the label is already in the line itself, because line-by-line mode
		// does not print speaker labels and the thought would otherwise merge
		// with prose. A second label on top would be the same name-doubling that
		// plagued a partner's hints.
		return ""
	case EventRefusal:
		// A world refusal is spoken by the Master and attributed to them in data.
		// A system refusal — "not understood", "translator unavailable" — carries
		// no author: it is about the tool, not the world, and attributing it to
		// the Master means lying to the player about the cause.
		return e.Speaker
	default:
		return ""
	}
}
