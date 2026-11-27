package cli

import (
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/store"
)

// accusation4 — a set of four accusation slots. State, not a nested input
// loop: the driver hands one line at a time and cannot wait for the next
// inside a turn, while accusation is the only way to end the case.
type accusation4 struct {
	form accusation.Form
	idx  int
}

var accusationSlots = []struct {
	name string
	dst  func(*accusation.Form) *store.Token
}{
	{"who", func(f *accusation.Form) *store.Token { return &f.Who }},
	{"how", func(f *accusation.Form) *store.Token { return &f.How }},
	{"when", func(f *accusation.Form) *store.Token { return &f.When }},
	{"why", func(f *accusation.Form) *store.Token { return &f.Why }},
}

func (s *Session) awaitingAccusation() bool { return s.accusing != nil }

// startAccusation opens the form and prints the prompt for the first slot.
func (s *Session) startAccusation() {
	s.accusing = &accusation4{}
	s.promptSlot()
}

// promptSlot prints the prompt for the current slot, or closes the form if
// the slot is empty: there is nothing to suggest, and waiting for input the
// player cannot provide would hang the game.
func (s *Session) promptSlot() {
	slot := accusationSlots[s.accusing.idx]
	avail := s.Game.AvailableTokens(slot.name)
	if len(avail) == 0 {
		s.emit(EventSystem, "slot %s is empty: the needed facts are not known yet\n", slot.name)
		s.accusing = nil
		return
	}
	parts := make([]string, len(avail))
	for i, a := range avail {
		parts[i] = string(a)
	}
	s.emit(EventPrompt, "%s: %s\n> ", slot.name, strings.Join(parts, " | "))
}

// feedAccusation fills the current slot and advances the form.
func (s *Session) feedAccusation(line string) {
	slot := accusationSlots[s.accusing.idx]
	*slot.dst(&s.accusing.form) = store.Token(strings.TrimSpace(line))
	s.accusing.idx++
	if s.accusing.idx < len(accusationSlots) {
		s.promptSlot()
		return
	}
	form := s.accusing.form
	s.accusing = nil
	s.resolveAccusation(form)
}

// resolveAccusation — accusation outcome. A wrong form does not reveal which
// slot is incorrect: otherwise slots could be brute-forced one by one.
func (s *Session) resolveAccusation(form accusation.Form) {
	g := s.Game
	// Accusation ends the case and goes to the journal together with the form:
	// it cannot be expressed as a single verb, and without the form replay
	// cannot reproduce it.
	entry := s.journalBeginForm(core.Intent{Verb: "accuse"}, &form)
	s.auditSeq = entry.Seq
	res := g.Accuse(form)
	s.journalApplied(entry)
	s.journalAudit(accusationVerdict(res))
	switch {
	case res.Refused:
		s.emit(EventRefusal, "cannot: %s\n", res.Refusal)
	case res.Correct:
		s.emit(EventSystem, "Accusation correct. Attempts: %d.\n\n", res.Attempt)
		for _, clause := range res.Summation {
			// Summation clauses are the player's speech: they pronounce the
			// accusation aloud. EventSpeech requires a speaker (spec §3), and
			// TextSink only prints Text — line-by-line output is byte-identical.
			s.emitSpeech(PlayerName, "  — %s\n", clause)
		}
		if after := g.Aftermath(); after != "" {
			s.emit(EventSystem, "\n%s\n", after)
		}
	default:
		s.emit(EventSystem, "The accusation has errors. Attempts: %d.\n", res.Attempt)
	}
	for _, c := range res.Fired {
		s.emit(EventSystem, "  ⏱ %s\n", g.Flavour(c.FlavourKey))
	}
}

// accusationVerdict — accusation verdict in data terms. A wrong accusation and
// a refused form are different: the first costs an attempt, the second does not.
func accusationVerdict(res core.AccusationResult) string {
	switch {
	case res.Refused:
		return "refused"
	case res.Correct:
		return "correct"
	default:
		return "wrong"
	}
}
