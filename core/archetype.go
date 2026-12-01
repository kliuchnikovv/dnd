package core

import (
	"encoding/json"
)

// Archetype — a starting character of a ruleset.
//
// The catalogue lives with the ruleset, not in the client. The sheet is the
// ruleset's own language — fivee's ability scores, the threshold's four
// characteristics — and a client that built one would be computing a rule
// the server then has to parse. The client picks an archetype by id and shows
// what the server says about it.
//
// The sheet is opaque here: the core does not read it. It is carried to the
// rules system, which is the only thing that knows what "str" means.
type Archetype struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Blurb string `json:"blurb"`
	// Stats — the descriptors shown to the player: the labels come from the
	// rule, not from the client. "внимание" for the threshold, "Str" for
	// fivee.
	Stats []Stat `json:"stats"`
	// Tags — the descriptors of the archetype, as short words.
	Tags []string `json:"tags"`
	// Sheet — the character sheet this archetype starts from. Opaque to the
	// core and to everyone above it.
	Sheet json.RawMessage `json:"sheet"`
}

// Stat — one descriptor of a starting character.
type Stat struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

// ArchetypeCatalogue — the archetypes of a ruleset, and how it names itself.
//
// The catalogue is what the creation screen shows and what the server
// resolves an archetype id against. It is empty by default: a ruleset that
// does not publish one has no characters to create, and the server says so
// rather than inventing a sheet.
type ArchetypeCatalogue struct {
	// RuleName — the name of the rule as the player sees it.
	RuleName string `json:"rule_name"`
	// StatBudget — the sum of the descriptors, for the creation screen to
	// show. Zero means the rule does not use a budget.
	StatBudget int `json:"stat_budget"`
	// StatMax — the largest single descriptor.
	StatMax int `json:"stat_max"`
	// Archetypes — the starting characters.
	Archetypes []Archetype `json:"archetypes"`
}

// archetypeCatalogue — the catalogue of a ruleset, by ruleset kind.
//
// A separate map from the ruleset registry, because the registry holds
// factories and this holds data, and a ruleset may be registered without
// publishing a catalogue (the vignette track has no sheet).
var archetypeCatalogue = map[RulesetKind]ArchetypeCatalogue{}

// RegisterArchetypes — publish the starting characters of a ruleset.
//
// Registration is one per process, like the ruleset factory itself.
func RegisterArchetypes(k RulesetKind, c ArchetypeCatalogue) {
	archetypeCatalogue[k] = c
}

// Catalogue — the archetypes of a ruleset. The second result is false when the
// ruleset publishes none.
func Catalogue(k RulesetKind) (ArchetypeCatalogue, bool) {
	c, ok := archetypeCatalogue[k]
	return c, ok
}

// ArchetypeByID — the archetype of a ruleset by its id.
//
// An unknown id is not found, and not a default: a sheet invented for a
// character nobody chose is a character the player did not create.
func ArchetypeByID(k RulesetKind, id string) (Archetype, bool) {
	c, ok := archetypeCatalogue[k]
	if !ok {
		return Archetype{}, false
	}
	for _, a := range c.Archetypes {
		if a.ID == id {
			return a, true
		}
	}
	return Archetype{}, false
}
