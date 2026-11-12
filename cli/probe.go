package cli

import "github.com/kliuchnikovv/dnd/core"

// Free probe: input that the verb vocabulary cannot express.
//
// Previously this returned a refusal — "that won't work: the vocabulary
// doesn't cover it". That protected state but paid for it by blocking
// exploration: the player tried, and the world answered in system language
// that it was forbidden (ADR-0003, T1).
//
// A probe always lands. Its worst outcome is "you try — nothing comes of it"
// in the world's voice, and that is a fiction outcome, not a message about
// the game's internals.

// probeFallback — the probe response when there is no authored text and no Master.
// A game without models must work as it did before; the player reads silence as a bug.
const probeFallback = "Вы пробуете — и ничего из этого не выходит."

// resolveProbe resolves a free probe.
//
// A probe does not cost a turn: observation is free, like look. No clock tick,
// no idle-turn counter, no command journal entry — there was no command.
func (s *Session) resolveProbe(probe core.Probe) {
	// First try authored content. The player may have named in their own words
	// the same target the author put something behind; if so, this is a normal
	// turn and canon changes validatably, through the core. This makes authored
	// content reachable by words, not only by command.
	if in, ok := s.Game.MatchProbeAs(probe); ok {
		s.applyIntent(in)
		return
	}
	// Otherwise — pure narration. Canon does not change; the probe costs no turn:
	// observation is free, like look. No clock tick, no idle-turn counter,
	// no command journal entry — there was no command.
	s.emitText(EventProse, s.r.Probe(s.Game, probe.Text))
	// But the model has already spoken on untrusted input, and injection lives
	// exactly here. The audit line is written without a command and without a
	// verdict: the core never received this input.
	s.journalAudit("")
}
