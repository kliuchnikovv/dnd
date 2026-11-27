package cli

import (
	"context"
	"strconv"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/store"
)

// turnContext tags the context with the turn number. The model call budget
// per turn is counted by it: translating and voicing one input line is one
// turn.
func (s *Session) turnContext() context.Context {
	return llm.WithTurnID(context.Background(), "turn-"+strconv.Itoa(s.turn))
}

// Turn — the current turn number. Needed by superstructures that maintain
// conversation memory: the transcript is read as a conversation, not a list.
func (s *Session) Turn() int { return s.turn }

// PlayerName — how the player's speech is labelled. One place for the whole
// game: the label takes part in full-screen mode layout, and a divergence in
// labels is immediately visible there.
const PlayerName = "You"

// HunchName — how the hunch is labelled. It belongs to the player, not to a
// character: the hint is chosen by the engine, and the only place where
// engine-chosen knowledge is legitimate is inside the player's own head. A
// partner who spoke it before was held responsible for words they did not
// choose.
const HunchName = "Hunch"

// HunchMark — how the hunch is marked IN THE LINE. The mark lives in the text,
// not only in the event's author, because line-by-line mode does not print
// author labels at all: without it the thought would merge with the Master's
// prose and the player would read an engine hint as a world description.
const HunchMark = HunchName + ": "

// MasterName — how the Master is labelled. The Master is a voice just like a
// character, and the player must see who exactly is speaking to them. One place
// for the whole game, same reason as PlayerName: a divergence in labels is
// immediately visible.
const MasterName = "Master"

// Voicer — optional NPC voice. Without it the game works as before on authored
// prose: voicing is a superstructure, not a prerequisite for operation.
type Voicer interface {
	// Voice returns a direct-speech line, or an empty string if the character
	// has nothing to say right now.
	Voice(ctx context.Context, in core.Intent, res core.TurnResult) (string, error)
}

// WithVoicer enables NPC lines.
func (s *Session) WithVoicer(v Voicer) *Session {
	s.voicer = v
	return s
}

// Spoken formats direct speech. One place for the whole game: an NPC's line
// and the player's line must look the same.
func Spoken(line string) string {
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}
	return "— " + line
}

// speak prints a character's line if the character spoke. A channel failure
// must not interrupt the turn: voicing is optional, and the turn is already
// committed.
func (s *Session) speak(in core.Intent, res core.TurnResult) {
	if s.voicer == nil || res.Refused {
		return
	}
	line, err := s.voicer.Voice(s.turnContext(), in, res)
	if err != nil {
		s.emit(EventNote, "(the character stayed silent: %v)\n", err)
		return
	}
	if line != "" {
		// A character's line is also model output on untrusted input, and it
		// accounts for itself separately from the parse: its own audit row under
		// the same command.
		s.journal.audit(store.AuditEntry{
			Seq:         s.auditSeq,
			RawInput:    s.raw,
			LLMRole:     string(llm.RoleActor),
			LLMProposal: llmProposal{Line: line}.encode(),
		})
		s.emitSpeech(s.speakerName(in.Args.Target), "%s\n", Spoken(line))
	}
}

// speakerName — the entity's name for the speech label. An empty name means
// it is not a person speaking, and no label is needed.
func (s *Session) speakerName(id store.EntityID) string {
	return s.Game.DB.Entities[id].Name
}

// Narrator — optional Master's prose. The Master describes the scene and the
// outcome instead of static authored text, but the authored text remains the
// frame: the Master animates it, not replaces it.
//
// Mechanical lines — roll, "learned", cost — do not belong to the Master:
// they are printed by code, otherwise prose would start lying about mechanics.
type Narrator interface {
	// kind distinguishes a place description from a turn outcome. Inferring it
	// from an empty outcome is not possible: a social turn has no mechanics at
	// all, and "greet" looked like "the player looks around".
	Narrate(ctx context.Context, p Prose) (string, error)
}

// WithNarrator enables the Master's prose.
func (s *Session) WithNarrator(n Narrator) *Session {
	s.narrator = n
	s.r.Narrate = func(p Prose) string {
		// A superstructure failure does not break the turn: the authored text is
		// printed, as without -nl. Prose is optional, and the turn has already
		// been played.
		//
		// But a failure must not go unnoticed. Silently falling back, the game
		// looks operational with the Master switched off: the code is there, the
		// call never reaches the model, the player sees pale text and does not
		// know it is a failure. This is exactly how an unvoiced role lived
		// through a whole session.
		out, err := n.Narrate(s.turnContext(), p)
		if err != nil {
			s.noteOnce("The Master stayed silent: " + err.Error())
			return p.Frame
		}
		if strings.TrimSpace(out) == "" {
			return p.Frame
		}
		return out
	}
	return s
}

// Refuser — optional Master's voice for world refusals. The wording is not
// the Master's to decide: the refusal text comes from the core, and the Master
// only dresses it in speech.
type Refuser interface {
	Refuse(ctx context.Context, refusal string) (string, error)
}

// WithRefuser hands world refusals to the Master, taking on exactly the same
// responsibility as WithNarrator: a superstructure failure does not break the
// turn — the old "cannot: …" is printed — but it also does not go unnoticed.
// Silently falling back, the game looks operational with the Master switched
// off.
func (s *Session) WithRefuser(r Refuser) *Session {
	return s.WithRefusalVoice(func(refusal string) string {
		out, err := r.Refuse(s.turnContext(), refusal)
		if err != nil {
			s.noteOnce("The Master stayed silent: " + err.Error())
			return ""
		}
		return out
	})
}

// noteOnce reports a superstructure failure once per run. Each prose line
// would complain separately, and noise is worse to read than silence.
func (s *Session) noteOnce(text string) {
	if s.noted == nil {
		s.noted = map[string]bool{}
	}
	if s.noted[text] {
		return
	}
	s.noted[text] = true
	s.emit(EventNote, "(%s)\n", text)
}
