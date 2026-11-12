package lighthouse_test

import (
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	_ "github.com/kliuchnikovv/dnd/core/scenarios/adventure"
	"github.com/kliuchnikovv/dnd/rules/dnd5e"
	"github.com/kliuchnikovv/dnd/store"
)

// TestLighthouseLoads — smoke/regression test: the case loads without errors,
// and the scenario and ruleset are a D&D adventure, not the default investigation.
//
// cases.Parse cannot parse the "rules" field (the schema has no such field) —
// the only ruleset the loader understands is supplied by the caller after Load
// (see core/scenarios/adventure/mini_e2e_test.go).
func TestLighthouseLoads(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatalf("case failed validation:\n%v", err)
	}
	if cfg.Scenario == nil {
		t.Fatal("Scenario must not be nil")
	}
	if cfg.Scenario.Kind() != core.ScenarioAdventure {
		t.Fatalf("scenario: %v, expected adventure", cfg.Scenario.Kind())
	}

	cfg.Rules = dnd5e.New()
	if cfg.Rules == nil {
		t.Fatal("Rules must not be nil after injecting dnd5e")
	}

	// Character is no longer in case.json: the hero's sheet is the caller's
	// responsibility (server or test), not the case's. We place it here to
	// verify the rest of the config assembly.
	cfg.DB.SaveCharacter(&store.Character{
		ID:      store.CharacterID(cfg.Actor),
		Ruleset: "dnd5e",
		Sheet:   []byte(`{"str":12,"dex":16,"con":13,"int":11,"wis":12,"cha":10,"prof":2,"max_hp":12,"ac":14,"speed":30}`),
		Grit:    3,
	})
	if _, ok := cfg.DB.Characters[store.CharacterID(cfg.Actor)]; !ok {
		t.Fatalf("actor character %q not found", cfg.Actor)
	}

	for _, n := range []store.NodeID{
		"n_shore", "n_path", "n_ruins", "n_gate", "n_stairs", "n_lantern",
	} {
		if _, ok := cfg.DB.Locations[n]; !ok {
			t.Errorf("node %s is missing", n)
		}
	}

	for _, e := range []store.EntityID{
		"chr_kay", "e_fisher", "e_talan", "e_thief", "e_harpy1", "e_harpy2", "e_harpy3",
	} {
		if _, ok := cfg.DB.Entities[e]; !ok {
			t.Errorf("entity %s is missing", e)
		}
	}
}
