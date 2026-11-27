package store

import "sort"

// CanonKey — the key of an ambient canon entry: case plus topic. Canon grows
// during a run, but it is read deterministically — by exact topic match, not
// by vector search.
type CanonKey struct {
	CaseID CaseID
	Topic  string
}

// CanonFact — an ambient detail of the world that was not in the author's
// seed. It has exactly one author — the GM; characters only voice it.
//
// A separate table from the case facts, and that is essential: a case fact is
// gated by fact_holders and is never canonicalised by improvisation, while an
// ambient detail is decided on the spot and remembered. Ask a second time and
// the same thing comes back, not a new invention.
//
// This is also the substrate of the shared world: canon that one run extended
// is visible to the next one. The shape lives in store/future.go: a WorldEvent
// with this payload.
type CanonFact struct {
	CaseID CaseID `json:"case_id"`
	Topic  string `json:"topic"`
	Text   string `json:"text"`
	// Turn — the turn on which the detail became canon.
	Turn int `json:"turn"`
}

func (c CanonFact) Key() CanonKey {
	return CanonKey{CaseID: c.CaseID, Topic: c.Topic}
}

// CanonOf returns the canon of a case in a stable order by topic. Map
// iteration is random, and the prompt must be assembled identically every
// time.
func (db *DB) CanonOf(c CaseID) []CanonFact {
	var out []CanonFact
	for _, f := range db.Canon {
		if f.CaseID == c {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Topic < out[j].Topic })
	return out
}
