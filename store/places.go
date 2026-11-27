package store

import "sort"

// PlaceKey — the key of the known_places table: whose party, which case,
// which place. The case is in the key for the same reason it is in the canon
// key: a place known in one case does not become known in another.
type PlaceKey struct {
	PartyID string
	CaseID  CaseID
	NodeID  NodeID
}

// Knowledge of places is a SEPARATE table from party_knowledge, and that is
// by design. A place is public geography: it proves nothing, opens no tokens
// and is not part of the accusation speech. Keeping it among the case facts
// would erase that difference and open the door from the untrusted layer to
// the evidence.
func (db *DB) KnowsPlace(party string, c CaseID, n NodeID) bool {
	return db.KnownPlaces[PlaceKey{PartyID: party, CaseID: c, NodeID: n}]
}

// KnowPlace marks a place as known. A repeat is a no-op: the replay and the
// second telling have to agree.
func (db *DB) KnowPlace(party string, c CaseID, n NodeID) {
	db.KnownPlaces[PlaceKey{PartyID: party, CaseID: c, NodeID: n}] = true
}

// PlacesOf — the known places in a stable order. Map iteration is random, and
// the list is printed to the player and goes into the parser's prompt.
func (db *DB) PlacesOf(party string, c CaseID) []NodeID {
	var out []NodeID
	for k := range db.KnownPlaces {
		if k.PartyID == party && k.CaseID == c {
			out = append(out, k.NodeID)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
