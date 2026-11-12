package cases

import (
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	// import sub-package so deduction registers itself.
	_ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
)

func TestLoadDefaultsToDeductionScenario(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Scenario == nil {
		t.Fatal("Scenario must not be nil after Load")
	}
	if cfg.Scenario.Kind() != core.ScenarioDeduction {
		t.Fatalf("default should be deduction, got %q", cfg.Scenario.Kind())
	}
}

func TestLoadRespectsExplicitAdventure(t *testing.T) {
	_, err := parseWithScenario(t, "adventure")
	if err == nil {
		t.Fatal("Load must fail when adventure is not registered")
	}
}

func parseWithScenario(t *testing.T, kind string) (*core.Config, error) {
	t.Helper()
	raw := []byte(`{"id":"c_x","start":"n_x","actor":"chr_x",
      "character":{"id":"chr_x","sheet":{}},
      "locations":[{"id":"n_x","name":"X"}],
      "scenario":"` + kind + `"}`)
	return Parse(raw)
}
