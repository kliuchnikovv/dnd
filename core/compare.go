package core

import "github.com/kliuchnikovv/dnd/store"

// Compare cross-references two known facts. There is no roll here and there
// never will be: a contradiction between two facts either exists or does not —
// it is a property of the data. The player compared — the player noticed.
func (g *Game) Compare(a, b store.FactID) TurnResult {
	if a == b {
		return refuse("nothing to compare a fact against itself")
	}
	if !g.K.Knows(a) || !g.K.Knows(b) {
		return refuse("both facts must be known to the party")
	}
	for _, c := range g.DB.Contradictions {
		if (c.A == a && c.B == b) || (c.A == b && c.B == a) {
			out := TurnResult{FlavourKey: c.FlavourKey}
			// A deduction is not testimony: the source is the fact pair itself,
			// so the record is attributed to the reasoning service entity.
			if g.learn(c.Reveals, ReasoningSource) {
				out.Learned = append(out.Learned, Learned{c.Reveals, ReasoningSource})
			}
			g.applyUnlocksFor(c.Reveals)
			return out
		}
	}
	return TurnResult{FlavourKey: "compare.nothing"}
}

// ReasoningSource — the source of facts obtained through deduction, not
// testimony. It has no edges in relations, so it does not interfere with
// corroboration and is not counted as an independent witness twice.
const ReasoningSource store.EntityID = "e_reasoning"
