// Package cases loads a hand-authored case from JSON and validates its invariants.
package cases

import (
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// File is the JSON form of a case. Fields mirror database tables: the file is
// read as a data dump, not a separate format with its own logic.
type File struct {
	ID        store.CaseID `json:"id"`
	Archetype string       `json:"archetype"`
	Start     store.NodeID `json:"start"`
	Actor     string       `json:"actor"`

	// Scenario — which archetype holds the goal and win condition. Absent means
	// "deduction" (backwards compatibility with M1a cases).
	Scenario core.ScenarioKind `json:"scenario"`

	// Victory — win condition for the adventure archetype: "return to a node
	// with an item". For other archetypes this field is ignored — they have their
	// own win conditions (deduction resolves via Truth/Accuse).
	Victory struct {
		Type string       `json:"type"`
		Item store.ItemID `json:"item"`
		Node store.NodeID `json:"node"`
	} `json:"victory"`

	Locations      []store.Location      `json:"locations"`
	Entities       []store.Entity        `json:"entities"`
	Relations      []store.Relation      `json:"relations"`
	Facts          []store.Fact          `json:"facts"`
	FactHolders    []store.FactHolder    `json:"fact_holders"`
	FactUnlocks    []store.FactUnlock    `json:"fact_unlocks"`
	Contradictions []store.Contradiction `json:"contradictions"`
	Clocks         []store.Clock         `json:"clocks"`
	Props          []store.SceneProp     `json:"scene_props"`

	// Items — items in the case. Each item's effect is authored: which gate it
	// opens and how much it shifts disposition are determined by data, not code.
	Items []store.Item `json:"items"`
	// StartInventory — what the party carries from turn one. Optional: a case
	// without items plays as before.
	StartInventory []store.ItemID `json:"start_inventory"`

	// Dossiers — character dossiers. In the case file they are written as a
	// single entry per entity; the loader splits each into two layers, because
	// voice and world knowledge are objective, while disposition and open threads
	// are party-specific.
	Dossiers []struct {
		Entity      store.EntityID `json:"entity"`
		Voice       string         `json:"voice"`
		Disposition int            `json:"disposition"`
		KnowsAbout  []store.FactID `json:"knows_about"`
		OpenThreads []string       `json:"open_threads"`
		Wants       []string       `json:"wants"`
		TalksAbout  []string       `json:"talks_about"`
		Summary     string         `json:"summary"`
		// Life — the character's daily routine: shift, habits, gripes. World layer:
		// routine is objective, unlike impressions of the party.
		//
		// Written in SECOND PERSON, addressing the character directly ("you stand
		// under the awning"): the actor prompt speaks to them in first person, and
		// "he" in this text would read as some third party nearby.
		Life string `json:"life"`
	} `json:"dossiers"`

	Tokens []struct {
		Slot  string       `json:"slot"`
		Token store.Token  `json:"token"`
		Fact  store.FactID `json:"fact"`
	} `json:"accusation_tokens"`

	Truth struct {
		Who  store.Token `json:"who"`
		How  store.Token `json:"how"`
		When store.Token `json:"when"`
		Why  store.Token `json:"why"`
	} `json:"truth"`

	StartFacts []struct {
		Fact store.FactID   `json:"fact"`
		From store.EntityID `json:"from"`
	} `json:"start_facts"`

	// StartPlaces — locations the player knows from the start: named in the briefing.
	// Without this field a place named in prose remains unreachable, because the
	// link between prose and a node is not machine-readable.
	StartPlaces []store.NodeID `json:"start_places"`

	Hints map[store.FactID]string `json:"hints"`

	// Briefing — what the player was sent with: who they are, what happened, what
	// is expected of them, and what everyone in the settlement already knows.
	// Required: without it the game starts with the player not knowing why they are here.
	Briefing string `json:"briefing"`

	// Aftermath — what happened to the culprit, the settlement, and those nearby.
	// Printed after the player's speech. ColdCase — the cold-case text: time ran
	// out, no correct accusation was made.
	Aftermath string `json:"aftermath"`
	ColdCase  string `json:"cold_case_text"`

	// Setting — the case's setting bible: place, time, customs, weather, things
	// "everyone already knows". A frame for conversation: something to hold onto
	// without inventing details. Optional — a case without it plays as before.
	Setting string `json:"setting"`

	Flavour map[string]string `json:"flavour"`
}
