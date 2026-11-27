package store

import "sort"

// DB — a set of tables in memory. Not a single pointer between entities:
// the links are expressed by identifiers, as in a relational schema.
type DB struct {
	Facts      map[FactID]Fact
	Holders    map[FactID][]FactHolder
	Unlocks    map[FactID][]FactUnlock
	Entities   map[EntityID]Entity
	Locations  map[NodeID]Location
	Relations  []Relation
	Clocks     map[ClockID]*Clock
	Characters map[CharacterID]*Character
	Knowledge  []Knowledge
	Dossiers   map[DossierKey]*Dossier
	Props      map[NodeID][]SceneProp
	Items      map[ItemID]Item
	// Inventory — what the party carries. A set, not a counter: an item is
	// either there or not, and weight with capacity is deliberately not
	// introduced in M1a.
	Inventory map[InventoryKey]bool
	// Canon — ambient details of the world decided by the GM during play.
	// Separate from the case facts: a case fact is never canonicalised by
	// improvisation.
	Canon map[CanonKey]CanonFact
	// KnownPlaces — the places the party knows about. Separate from
	// party_knowledge: a place is not evidence (see store/places.go).
	KnownPlaces map[PlaceKey]bool

	// Conditions — combat state tags on entities: EntityID → (condition tag
	// → how many rounds are left). A missing key or a zero value means the
	// condition is gone or never was. The calling layer counts the TTL down
	// (a round of combat); the domain here stores the fact rather than
	// ticking it itself.
	Conditions map[EntityID]map[string]int

	// Empty until M2. See store/future.go: an empty table costs nothing, a
	// migration later costs a lot.
	Cases       map[CaseID]*Case
	Regions     map[RegionID]Region
	WorldEvents []WorldEvent
	Outbox      []OutboxMessage
	// Worlds — the shared, authoritative world layer (ADR-0001). Filled by the
	// world worker, read by the sessions that project it. See store/world.go.
	Worlds map[WorldID]World

	// Action journal (ADR-0002). Append-only: the incoming command journal
	// mirrors the outgoing Outbox, the audit is the trace of untrusted input.
	// See store/journal.go.
	CommandLog []CommandLogEntry
	Audit      []AuditEntry

	Contradictions []Contradiction
}

func NewDB() *DB {
	return &DB{
		Facts:       map[FactID]Fact{},
		Holders:     map[FactID][]FactHolder{},
		Unlocks:     map[FactID][]FactUnlock{},
		Entities:    map[EntityID]Entity{},
		Locations:   map[NodeID]Location{},
		Clocks:      map[ClockID]*Clock{},
		Characters:  map[CharacterID]*Character{},
		Dossiers:    map[DossierKey]*Dossier{},
		Props:       map[NodeID][]SceneProp{},
		Items:       map[ItemID]Item{},
		Inventory:   map[InventoryKey]bool{},
		Canon:       map[CanonKey]CanonFact{},
		KnownPlaces: map[PlaceKey]bool{},
		Conditions:  map[EntityID]map[string]int{},
		Cases:       map[CaseID]*Case{},
		Regions:     map[RegionID]Region{},
		Worlds:      map[WorldID]World{},
	}
}

func (db *DB) HoldersOf(f FactID) []FactHolder { return db.Holders[f] }

// HasItem — whether this party carries this item.
func (db *DB) HasItem(party string, id ItemID) bool {
	return db.Inventory[InventoryKey{PartyID: party, ItemID: id}]
}

// AddItem puts an item into the party's inventory. Idempotent: an item has
// no count, it is either there or not.
func (db *DB) AddItem(party string, id ItemID) {
	db.Inventory[InventoryKey{PartyID: party, ItemID: id}] = true
}

// ItemsOf — what the party carries, in a stable order by identifier. Map
// iteration in Go is random, and the "what are you carrying" list has to be
// reproducible.
func (db *DB) ItemsOf(party string) []Item {
	var out []Item
	for key := range db.Inventory {
		if key.PartyID != party {
			continue
		}
		if item, ok := db.Items[key.ItemID]; ok {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Related reports whether there is an edge between two entities. The edge is
// undirected: two people who talked to each other do not count as two
// independent sources, no matter which of them is on the left in the JSON.
func (db *DB) Related(a, b EntityID) bool {
	for _, r := range db.Relations {
		if (r.From == a && r.To == b) || (r.From == b && r.To == a) {
			return true
		}
	}
	return false
}

func (db *DB) Adjacent(from, to NodeID) bool {
	for _, n := range db.Locations[from].Adjacent {
		if n == to {
			return true
		}
	}
	return false
}

// EntitiesAt returns the entities of a node in a stable order by ID. Map
// iteration in Go is random, and the scene output has to be reproducible.
func (db *DB) EntitiesAt(n NodeID) []Entity {
	var out []Entity
	for _, e := range db.Entities {
		if e.Node == n {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// DossierFor returns the dossier of an entity for a party, creating it on
// first access. The world layer (empty party) and the relational one are
// different rows.
func (db *DB) DossierFor(e EntityID, party string) *Dossier {
	key := DossierKey{EntityID: e, PartyID: party}
	if d, ok := db.Dossiers[key]; ok {
		return d
	}
	d := &Dossier{EntityID: e, PartyID: party, Kind: "npc"}
	db.Dossiers[key] = d
	return d
}

// WorldDossier returns the world layer if there is one.
func (db *DB) WorldDossier(e EntityID) (*Dossier, bool) {
	d, ok := db.Dossiers[DossierKey{EntityID: e}]
	return d, ok
}

// PropAt looks a prop up by identifier within a specific node. Props do not
// move, so the node is part of the lookup key rather than a filter after it.
func (db *DB) PropAt(n NodeID, id PropID) (SceneProp, bool) {
	for _, p := range db.Props[n] {
		if p.ID == id {
			return p, true
		}
	}
	return SceneProp{}, false
}

// SaveCharacter stores a character under its ID.
func (db *DB) SaveCharacter(c *Character) {
	db.Characters[c.ID] = c
}

// AllCharacters returns all characters in a stable order by ID. Map
// iteration in Go is random, and the character list has to be reproducible.
func (db *DB) AllCharacters() []*Character {
	var out []*Character
	for _, c := range db.Characters {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// CharacterByID returns a character by ID. A safe lookup with a success
// indicator.
func (db *DB) CharacterByID(id CharacterID) (*Character, bool) {
	c, ok := db.Characters[id]
	return c, ok
}
