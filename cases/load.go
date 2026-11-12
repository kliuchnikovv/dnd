package cases

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/core/scenarios/adventure"
	"github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
	"github.com/kliuchnikovv/dnd/store"

	// Default scenario is "deduction". The loader guarantees its presence
	// in the registry regardless of who called cases.Load: without this import
	// any case without an explicit "scenario" field would refuse to load.
	_ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
)

// defaultParty — same string the core uses for single-player games.
// The party key is established from day one so co-op requires no migration.
const defaultParty = "party"

func Load(path string) (*core.Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("loading case %s: %w", path, err)
	}
	cfg, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parsing case %s: %w", path, err)
	}
	return cfg, nil
}

func Parse(raw []byte) (*core.Config, error) {
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, err
	}

	db := store.NewDB()
	for _, l := range f.Locations {
		db.Locations[l.ID] = l
	}
	for _, e := range f.Entities {
		db.Entities[e.ID] = e
	}
	db.Relations = append(db.Relations, f.Relations...)
	for _, fact := range f.Facts {
		fact.CaseID = f.ID
		db.Facts[fact.ID] = fact
	}
	for _, h := range f.FactHolders {
		db.Holders[h.FactID] = append(db.Holders[h.FactID], h)
	}
	for _, u := range f.FactUnlocks {
		db.Unlocks[u.FactID] = append(db.Unlocks[u.FactID], u)
	}
	db.Contradictions = append(db.Contradictions, f.Contradictions...)
	for _, item := range f.Items {
		item.CaseID = f.ID
		db.Items[item.ID] = item
	}
	for _, id := range f.StartInventory {
		// An item absent from the case is an author typo; catch it at load time.
		// Silently adding it to inventory would open a gate for a non-existent item.
		if _, ok := db.Items[id]; !ok {
			return nil, fmt.Errorf("cases: start_inventory references item %q which is not in items", id)
		}
		db.AddItem(defaultParty, id)
	}
	for _, p := range f.Props {
		db.Props[p.Node] = append(db.Props[p.Node], p)
		f.Flavour["prop."+string(p.ID)] = p.Text
	}
	for i := range f.Clocks {
		c := f.Clocks[i]
		db.Clocks[c.ID] = &c
	}
	// Starting facts are written directly into party_knowledge: the investigation
	// does not begin from a blank slate — otherwise there's nowhere to make the first move.
	for i, s := range f.StartFacts {
		db.Knowledge = append(db.Knowledge, store.Knowledge{
			FactID: s.Fact, LearnedFrom: s.From,
			Confidence: core.SourceConfidence, LearnedAt: i + 1,
		})
	}

	// Whoever holds a fact knows it. This is derived, not written by hand:
	// a mismatch between fact_holders and the dossier would be a bug that
	// only surfaces during conversation.
	for _, h := range f.FactHolders {
		world := db.DossierFor(h.HolderID, "")
		world.Kind = "npc"
		world.KnowsAbout = append(world.KnowsAbout, h.FactID)
	}

	// The dossier splits into two layers: objective facts in the world layer,
	// party relations in the relational layer. The split is required; otherwise
	// knowledge from different parties would merge in co-op.
	for _, d := range f.Dossiers {
		world := db.DossierFor(d.Entity, "")
		world.Kind = "npc"
		world.Voice = d.Voice
		world.Life = d.Life
		world.KnowsAbout = append(world.KnowsAbout, d.KnowsAbout...)
		world.TalksAbout = append(world.TalksAbout, d.TalksAbout...)
		world.Wants = append(world.Wants, d.Wants...)

		rel := db.DossierFor(d.Entity, defaultParty)
		rel.Kind = "npc"
		rel.Disposition = d.Disposition
		rel.OpenThreads = append(rel.OpenThreads, d.OpenThreads...)
		rel.Summary = d.Summary
	}

	var tokens []core.TokenGrant
	for _, t := range f.Tokens {
		tokens = append(tokens, core.TokenGrant{Slot: t.Slot, Token: t.Token, Fact: t.Fact})
	}

	if err := validateFile(f); err != nil {
		return nil, err
	}

	kind := f.Scenario
	if kind == "" {
		kind = core.ScenarioDeduction
	}
	sc, ok := core.LookupScenario(kind)
	if !ok {
		return nil, fmt.Errorf("cases: unknown scenario %q (missing package import?)", kind)
	}
	// victory: in case.json only applies to adventure — deduction has its own
	// win condition via Truth/Accuse. An empty Type in File.Victory (field absent
	// from JSON) is passed through as-is: VictorySpec.check without a type does not declare victory.
	if kind == core.ScenarioAdventure {
		spec := adventure.VictorySpec{Type: f.Victory.Type, Item: f.Victory.Item, Node: f.Victory.Node}
		if err := adventure.SetVictoryOn(sc, spec); err != nil {
			return nil, fmt.Errorf("cases: %w", err)
		}
	}

	return &core.Config{
		Scenario:    sc,
		DB:          db,
		Truth:       accusation.NewTruth(f.Truth.Who, f.Truth.How, f.Truth.When, f.Truth.Why),
		Flavour:     f.Flavour,
		Setting:     f.Setting,
		CaseID:      f.ID,
		Tokens:      tokens,
		Start:       f.Start,
		Aftermath:   f.Aftermath,
		ColdCase:    f.ColdCase,
		Briefing:    f.Briefing,
		Hints:       f.Hints,
		Actor:       store.CharacterID(f.Actor),
		StartPlaces: f.StartPlaces,
	}, nil
}

// dossierKeyFor returns the relational-layer key for the default party.
// Needed by tests and callers that would otherwise have to know the loader's party name.
func dossierKeyFor(e store.EntityID) store.DossierKey {
	return store.DossierKey{EntityID: e, PartyID: defaultParty}
}
