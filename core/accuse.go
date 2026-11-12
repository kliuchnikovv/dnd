package core

import (
	"sort"

	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/store"
)

type AccusationResult struct {
	Refused bool
	Refusal string
	Correct bool
	Attempt int
	Fired   []store.Consequence
	// Summation — denouement: clauses of facts whose tokens the player placed in
	// slots, ordered who → how → when → why. Empty on a wrong accusation.
	Summation []string
}

// AvailableTokens returns the tokens for the slot that are backed by collected facts.
func (g *Game) AvailableTokens(slot string) []store.Token {
	var out []store.Token
	seen := map[store.Token]bool{}
	for _, t := range g.tokens {
		if t.Slot != slot || seen[t.Token] || !g.K.Knows(t.Fact) {
			continue
		}
		seen[t.Token] = true
		out = append(out, t.Token)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Accuse validates the form in full. A wrong form does not reveal which slot
// is incorrect and costs a clock tick — otherwise slots would be brute-forced one by one.
func (g *Game) Accuse(f accusation.Form) AccusationResult {
	if !f.Complete() {
		return AccusationResult{Refused: true, Refusal: "form is not fully filled in"}
	}
	slots := map[string]store.Token{"who": f.Who, "how": f.How, "when": f.When, "why": f.Why}
	for slot, tok := range slots {
		if !g.tokenAvailable(slot, tok) {
			return AccusationResult{Refused: true,
				Refusal: "token «" + string(tok) + "» is not backed by a collected fact"}
		}
	}

	g.Attempts++
	res := AccusationResult{Attempt: g.Attempts, Correct: g.truth.Check(f)}
	if res.Correct {
		res.Summation = g.summation(slots)
		g.solved = true
	}
	fired := g.C.TickAll(1)
	g.applyConsequences(fired)
	res.Fired = fired
	return res
}

// summation assembles the denouement speech from clauses of the facts behind
// the placed tokens. Slot order is fixed: who → how → when → why. The clause
// comes only from the fact the player actually placed in the slot — so two
// players who reached the correct answer by different paths read different denouements.
func (g *Game) summation(slots map[string]store.Token) []string {
	var out []string
	said := map[string]bool{}
	for _, slot := range []string{"who", "how", "when", "why"} {
		fact, ok := g.factBehind(slot, slots[slot])
		if !ok {
			continue
		}
		// A single fact may cover multiple slots; a repeated clause reads as a
		// glitch rather than a conclusion.
		clause := g.DB.Facts[fact].SummationClause
		if clause == "" || said[clause] {
			continue
		}
		said[clause] = true
		out = append(out, clause)
	}
	return out
}

// factBehind finds the fact that unlocked the token in this slot. The first
// collected one is used: a token may be backed by multiple facts, but the
// speech uses the one the party actually has.
func (g *Game) factBehind(slot string, tok store.Token) (store.FactID, bool) {
	for _, t := range g.tokens {
		if t.Slot == slot && t.Token == tok && g.K.Knows(t.Fact) {
			return t.Fact, true
		}
	}
	return "", false
}

func (g *Game) tokenAvailable(slot string, tok store.Token) bool {
	for _, t := range g.AvailableTokens(slot) {
		if t == tok {
			return true
		}
	}
	return false
}
