// Package view5e — the presentation axis of the dnd5e ruleset (spec 2/3,
// ADR-0010).
//
// A separate package rather than a file in rules/dnd5e: rules/dnd5e pulls the
// core without importing view (that lets cases.Load, via
// core/scenarios/adventure, hook up the dnd5e mechanics from the view
// package's tests without a cycle). Importing the "mechanics + meters" pair
// is what the application entry points do: cmd/server and cmd/dnd
// blank-import both rules/dnd5e (init registers core.RuleSystem) and this
// package (init registers view.Ruleset).
package view5e

import (
	"sort"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

func init() {
	view.RegisterRuleset(core.RulesetDND5e, func() view.Ruleset { return Ruleset{} })
}

// Ruleset — the view axis of the dnd5e ruleset. Meters are assembled from the
// data model of d20 combat: the actor's HP/MaxHP as an entity (the single
// source of truth for health in the D&D mechanics — the same table that
// adventure.Defeat reads) and combat conditions from store.DB.Conditions.
// The full sheet, map, inventory and initiative are the adventure's
// objective panel (core.Scenario.Panel → view.panelFromCore), not meters:
// meters are what should be "on display".
type Ruleset struct{}

// The view.Ruleset signature has to hold on this type: if the two drift
// apart, the view build stops compiling here rather than failing silently at
// the call site.
var _ view.Ruleset = Ruleset{}

// Meters — the dnd5e meters: HP and active conditions. HP surfaces on any
// wound (HP < MaxHP): full health does not take up screen space, minimalism
// is the ruleset's job, not the client's. Conditions always surface (a
// condition ticks by rounds and is by definition current right now); the
// meter value is the remaining rounds.
//
// In the HP model the actor is addressed as an entity (store.EntityID(g.Actor))
// — the same addressing as the core mutation MutHPDelta and as
// adventure.Defeat: there is no other HP table in the d20 mechanics.
func (Ruleset) Meters(g *core.Game) []view.Meter {
	actor := store.EntityID(g.Actor)
	ent := g.DB.Entities[actor]

	var out []view.Meter
	if ent.MaxHP > 0 {
		max := ent.MaxHP
		out = append(out, view.Meter{
			Label:   "HP",
			Kind:    "hp",
			Value:   ent.HP,
			Max:     &max,
			Surface: ent.HP < ent.MaxHP,
		})
	}

	conds := g.DB.Conditions[actor]
	if len(conds) == 0 {
		return out
	}
	keys := make([]string, 0, len(conds))
	for k := range conds {
		keys = append(keys, k)
	}
	// The order is stable: without sorting the client would see meters in a
	// different order from frame to frame, and the turn-view diff would
	// become noisy.
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, view.Meter{
			Label:   k,
			Kind:    "condition",
			Value:   conds[k],
			Surface: true,
		})
	}
	return out
}
