package cli

import (
	"context"
	"strings"
	"unicode"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/store"
)

// Interpreter — optional translator of free text into an intent.
// Structured input remains primary: it is deterministic, and the
// reproducibility of a run from a (seed, script) pair rests on that.
// The interpreter is attached only where the structured parser rejected
// input — it negotiates at the vocabulary boundary instead of refusing.
type Interpreter interface {
	// Interpret returns an intent, a free probe, or a question to the player.
	// An error means a channel failure, not unrecognised input: the
	// unrecognised case is a question, and the inexpressible case is a probe
	// (ADR-0003, T1). There is no dead-end outcome.
	//
	// with — whom the player is talking to; pending — the question the game
	// asked them on the previous turn. Without these, parsing cannot understand
	// the answer to its own question: "by hand" after "with what exactly?" reads
	// as a new action and the game keeps asking in a loop.
	Interpret(ctx context.Context, text string, with store.EntityID,
		pending string) (in *core.Intent, probe core.Probe, clarify string, err error)
}

// ChatInterpreter — a chat-mode translator: the same call that parsed the
// phrase also gives the player the Master's line. The line is non-committal —
// it does not know the outcome because the roll has not been made yet, and
// the core decides it.
//
// The method returns five values rather than a struct for the same reason
// Interpreter returns four: so that intent implements the interface
// structurally, without importing the presentation layer. The struct would
// live in intent — and then cli would have to import it, reversing the layer
// direction. Layer order matters more than a short signature, and this is the
// declared cost, not an oversight.
type ChatInterpreter interface {
	// InterpretChat returns an intent, a non-committal Master's line, a free
	// probe, and a question to the player. An error means a channel failure,
	// not unrecognised input.
	InterpretChat(ctx context.Context, text string, with store.EntityID,
		pending string) (in *core.Intent, reply string, probe core.Probe, clarify string, err error)
}

// WithChat enables chat mode. It goes INSTEAD of free-text translation, not
// alongside it: two translators for one input would mean two different parses
// of the same phrase.
func (s *Session) WithChat(c ChatInterpreter) *Session {
	s.chat = c
	return s
}

// WithInterpreter enables free-text translation.
func (s *Session) WithInterpreter(i Interpreter) *Session {
	s.interp = i
	return s
}

// interpret handles input that the structured parser rejected.
// Returns true if the input could be turned into something.
// meaningless — input that is not worth a model call: punctuation,
// a single letter, emptiness. The model responds to that with "the player
// did not enter an action", and that knowledge is not worth its cost.
func meaningless(text string) bool {
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters++
		}
	}
	return letters < 2
}

// inventoryQuestions — how the player asks about what they are carrying.
// The list is deliberately narrow: "I take from my pocket" is an action,
// not a question about pockets, and a wide vocabulary would answer it with
// a list instead of acting.
//
// Inventory queries are intercepted before the translator: the game already
// has the answer, and paying a model call for it is unnecessary. The player
// does not need to know that one thing is asked as a phrase and another as
// a command.
var inventoryQuestions = []string{
	"инвентар", "что у меня", "что при себе", "что несу", "что я несу",
	"мои вещи", "в карманах", "в сумке",
}

func asksAboutInventory(text string) bool {
	lower := strings.ToLower(text)
	for _, q := range inventoryQuestions {
		if strings.Contains(lower, q) {
			return true
		}
	}
	return false
}

func (s *Session) interpret(text string, parseErr error) bool {
	if asksAboutInventory(text) {
		s.emitText(EventSystem, s.r.Items(s.Game))
		return true
	}
	if meaningless(text) {
		s.emit(EventRefusal, "not understood — write what you are doing, or say something in quotes\n")
		return true
	}
	if s.chat != nil {
		return s.interpretChat(text, parseErr)
	}
	if s.interp == nil {
		s.emit(EventRefusal, "cannot: %v\n", parseErr)
		return false
	}
	in, probe, clarify, err := s.interp.Interpret(s.turnContext(), text, s.spokenTo, s.pending)
	// The question was asked once: its answer has arrived, and carrying it
	// further would impose stale context on the model.
	s.pending = ""
	switch {
	case err != nil:
		// A channel failure must not look like a world refusal: the player
		// must understand it is the tool, not their intent.
		s.emit(EventRefusal, "translator unavailable: %v\ncannot: %v\n", err, parseErr)
		return false
	case in != nil:
		s.noteProposal(llm.RoleIntentParser, llmProposal{Intent: in})
		s.applyIntent(*in)
		return true
	case probe.Text != "":
		s.resolveProbe(probe)
		return true
	default:
		question := fallbackClarify(clarify)
		// Remember what was asked: the player's next phrase is the answer.
		s.pending = question
		s.emit(EventPrompt, "%s\n", question)
		// The turn did not happen, but the model already spoke on untrusted
		// input — injection lives exactly here. The audit line is written
		// without a command and without a verdict: the core never received
		// this input.
		s.noteProposal(llm.RoleIntentParser, llmProposal{Clarify: question})
		s.journalAudit("")
		return true
	}
}

// interpretChat — chat mode: one call gives both a parse and a line; the
// core decides whether the turn happens. The order is exactly this: the
// line is shown AFTER the core approved it. Showing a lead-up to an action
// that will not happen is lying to the player — the core outranks the Master,
// not the other way around.
func (s *Session) interpretChat(text string, parseErr error) bool {
	in, reply, probe, clarify, err := s.chat.InterpretChat(s.turnContext(), text, s.spokenTo, s.pending)
	// The question was asked once: its answer has arrived.
	s.pending = ""
	switch {
	case err != nil:
		// A channel failure must not look like a world refusal: the player
		// must understand it is the tool, not their intent.
		s.emit(EventRefusal, "translator unavailable: %v\ncannot: %v\n", err, parseErr)
		return false
	case probe.Text != "":
		// A chat-mode line cannot be a lead-up to a probe: a lead-up precedes
		// an action, but a probe's response is the whole of its text. Showing
		// both would describe one event twice.
		s.noteProposal(llm.RoleChatMaster, llmProposal{Probe: probe.Text})
		s.resolveProbe(probe)
		return true
	case in == nil:
		question := fallbackClarify(clarify)
		s.pending = question
		s.emit(EventPrompt, "%s\n", question)
		s.noteProposal(llm.RoleChatMaster, llmProposal{Reply: reply, Clarify: question})
		s.journalAudit("")
		return true
	}

	s.noteProposal(llm.RoleChatMaster, llmProposal{Intent: in, Reply: reply})
	ready, ok := s.prepare(*in, "")
	if !ok {
		// The game asked who the turn is addressed to: it will not happen,
		// and the line has nothing to lead up to.
		return true
	}
	// The core is the sole authority over "allowed", and it is asked BEFORE
	// the line is shown. A refusal swallows the line; the refusal itself is
	// printed by execute, which also counts the idle turn — without which the
	// hunch stays silent exactly when it is needed.
	if reply != "" {
		if s.Game.Check(ready).Refused {
			s.chatEaten++
		} else {
			s.chatShown++
			s.emitSpeech(MasterName, "%s\n", reply)
		}
	}
	s.execute(ready)
	return true
}

func fallbackClarify(s string) string {
	if s == "" {
		return "say what exactly you are doing"
	}
	return s
}
