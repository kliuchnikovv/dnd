package cli

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/core"
	_ "github.com/kliuchnikovv/dnd/core/scenarios/adventure"
	"github.com/kliuchnikovv/dnd/dice"
	"github.com/kliuchnikovv/dnd/rules/cyberpunk"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

// This test covers §3.5 of the handoff: a cyberpunk session must return
// Humanity/HP/Heat, not Threshold meters. The view ruleset registry (ADR-0010)
// wires up registrations via side-effect imports; here we just call
// view.LookupRuleset(cyberpunk) and verify that the labels are RED ones.
func TestCyberpunkViewMetersFromRegistry(t *testing.T) {
	rs, ok := view.LookupRuleset(core.RulesetCyberpunk)
	if !ok {
		t.Fatalf("view.LookupRuleset(cyberpunk) not found — does importing cli not trigger registration?")
	}

	// Build a minimal game from the ready-made neon-noir case with a cyberpunk
	// sheet on the actor. The case lives in cases/neon_noir relative to the repo;
	// the test runs from the cli directory, so the path is relative to it.
	cfg, err := cases.Load(filepath.Join("..", "cases", "neon_noir", "case.json"))
	if err != nil {
		t.Fatalf("load neon-noir: %v", err)
	}
	sys, ok := core.LookupRuleset(core.RulesetCyberpunk)
	if !ok {
		t.Fatalf("core.LookupRuleset(cyberpunk) not found — did rules/cyberpunk registration not fire?")
	}
	cfg.Rules = sys
	cfg.Dice = dice.NewSource(1).Stream("resolve")

	// Attach a cyberpunk sheet to the actor. cases does not populate the sheet —
	// that is the job of a server-level CharacterStore (or manual substitution here).
	sh := cyberpunk.Sheet{
		BODY: 6, WILL: 6, EMP: 7, REF: 6, TECH: 5,
		Skills:    map[string]int{"handgun": 4, "interface": 5, "stealth": 3},
		Cyberware: []cyberpunk.Cyberware{{Name: "Neural Link", HL: 2}},
		SP:        11,
		Weapons:   []cyberpunk.Weapon{{Name: "Medium Pistol", Skill: "handgun", Damage: "2d6"}},
	}
	raw, _ := json.Marshal(sh)
	cfg.DB.SaveCharacter(&store.Character{ID: cfg.Actor, Sheet: raw, Ruleset: string(core.RulesetCyberpunk)})

	g := core.NewGame(*cfg)
	meters := rs.Meters(g)

	kinds := map[string]bool{}
	for _, m := range meters {
		kinds[m.Kind] = true
	}
	// Humanity, HP, Heat — RED signature meters (Heat is a house-rule; the clock
	// is defined in case.json). Their presence proves the view axis has been
	// extended with the new meter set.
	for _, want := range []string{"humanity", "hp", "heat"} {
		if !kinds[want] {
			t.Errorf("meter %q missing in meters: %+v", want, meters)
		}
	}
	// Isolation regression: no Threshold meters — "harm"/"grit"/"clock" — must
	// appear (we also do not surface clock under its own name; "heat" is its own
	// label).
	for _, forbidden := range []string{"harm", "grit"} {
		if kinds[forbidden] {
			t.Errorf("cyberpunk-view must not expose Threshold meter %q", forbidden)
		}
	}
}

// Regression for §3.2 of the handoff: core.LookupRuleset(cyberpunk) is true after import.
func TestCoreLookupRulesetCyberpunk(t *testing.T) {
	if _, ok := core.LookupRuleset(core.RulesetCyberpunk); !ok {
		t.Fatalf("core.LookupRuleset(cyberpunk) must be true: is rules/cyberpunk imported?")
	}
}

// Regression for §3.3 of the handoff: cyberpunk verbs are registered in core.Verbs.
func TestCyberpunkVerbsInCoreRegistry(t *testing.T) {
	for _, name := range []string{"hack", "jack_in", "netrun"} {
		if _, ok := core.Verbs[core.Verb(name)]; !ok {
			t.Errorf("verb %q not in core.Verbs after importing rules/cyberpunk", name)
		}
	}
}
