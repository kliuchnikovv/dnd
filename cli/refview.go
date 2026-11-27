package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

// Reference view configuration: one canonical pair (Threshold ruleset ×
// detective scenario).
//
// The core vocabulary lives here and only here — "wounds"/"grit" labels,
// who/how/when/why accusation slots, "Dossier". The view package does not know
// them: it holds descriptors, and this configuration fills them (view.Ruleset
// and view.Scenario). A second ruleset or scenario would mean a second such
// file; the view interface would not change.

// The reference configuration must satisfy the view's core interfaces: a
// signature divergence would cause the view build to fail here, not silently
// at the call site.
var (
	_ view.Ruleset  = RefRuleset{}
	_ view.Scenario = Detective{}
)

// init registers the Threshold view factory in the shared view registry. The
// registry is the point where a view ruleset is chosen by session name
// (server/CLI); the implementation stays here, in the presentation layer.
// Importing cli pulls the registration as a side effect, so "the ruleset is
// known" equals "the presentation package is in the dependency graph".
func init() {
	view.RegisterRuleset(core.RulesetThreshold, func() view.Ruleset { return RefRuleset{} })
}

// RefRuleset — the Threshold RULESET axis. Names its meters and decides from
// state which ones to surface now.
type RefRuleset struct{}

// harmMax is a variable, not a constant: the harm meter needs a POINTER to
// its ceiling, and taking the address of a named constant is not allowed.
var harmMax = core.HarmMax

// Meters — Threshold meters: wounds, grit, and one meter per clock. Surface
// is driven by state: a wound surfaces when the character is wounded; grit
// surfaces while there is any to spend; a clock surfaces when it is near
// triggering. A healthy character with full grit and distant clocks sees no
// meters at all — minimalism set by the ruleset, not by client heuristics.
func (RefRuleset) Meters(g *core.Game) []view.Meter {
	ch := g.DB.Characters[g.Actor]
	out := []view.Meter{
		{Label: "wounds", Kind: "harm", Value: ch.Harm, Max: &harmMax, Surface: ch.Harm > 0},
		{Label: "grit", Kind: "grit", Value: ch.Grit, Surface: ch.Grit > 0},
	}
	for _, c := range g.C.Snapshot() {
		max := c.Segments
		out = append(out, view.Meter{
			Label: c.Name, Kind: "clock", Value: c.Filled, Max: &max,
			Surface: clockNearFull(c),
		})
	}
	return out
}

// clockNearFull — the clock is one tick from triggering. "Near" is a
// threshold, not any movement: a clock that ticked once out of six is not
// yet worth taking up screen space.
func clockNearFull(c store.Clock) bool {
	return c.Filled > 0 && c.Filled >= c.Segments-1
}

// Detective — the SCENARIO axis: detective. Provides the dossier panel as an
// instance of the deduction archetype.
type Detective struct{}

// accusationSlotLabels — accusation slot labels. Order is fixed: who → how →
// when → why, as in the resolution.
var accusationSlotLabels = []struct{ name, label string }{
	{"who", "Who"}, {"how", "How"}, {"when", "When"}, {"why", "Why"},
}

// Objective — the detective's goal panel: facts with sources and confidence,
// accusation slots, registered theories. Hidden by default: the workspace is
// opened by gesture, not left on screen (Surface is decided by whoever shows
// the view, not this assembly — the panel is handed over hidden).
func (Detective) Objective(g *core.Game) *view.Panel {
	p := &view.Panel{Kind: "deduction", Title: "Dossier", Surface: false}

	if facts := factItems(g); len(facts) > 0 {
		p.Sections = append(p.Sections, view.Section{Label: "Facts", Items: facts})
	}
	p.Sections = append(p.Sections, view.Section{Label: "Accusation", Slots: accusationSlots4(g)})
	if len(g.Theories) > 0 {
		items := make([]view.PanelItem, len(g.Theories))
		for i, th := range g.Theories {
			items[i] = view.PanelItem{Label: th}
		}
		p.Sections = append(p.Sections, view.Section{Label: "Hypotheses", Items: items})
	}
	return p
}

// factItems — known facts in their own words. Sub carries the source and
// confidence: it makes clear why a third independent source is needed.
func factItems(g *core.Game) []view.PanelItem {
	bank := g.K.TopicBank()
	out := make([]view.PanelItem, 0, len(bank))
	for _, f := range bank {
		out = append(out, view.PanelItem{
			ID:    string(f),
			Label: g.DB.Facts[f].Key,
			Sub:   factSub(g, f),
		})
	}
	return out
}

// factSub — fact sources and confidence, with a star on a corroborated one.
// The star is about case strength, not the right to accuse: accusation is
// possible without it (see the facts screen legend).
func factSub(g *core.Game, f store.FactID) string {
	srcs := g.K.Sources(f)
	names := make([]string, len(srcs))
	for i, s := range srcs {
		names[i] = string(s)
	}
	sort.Strings(names)
	mark := ""
	if g.K.Corroborated(f) {
		mark = "* "
	}
	return fmt.Sprintf("%s%.3f ← %s", mark, g.K.Confidence(f), strings.Join(names, ", "))
}

// accusationSlots4 — four accusation slots with their options from known facts.
func accusationSlots4(g *core.Game) []view.Slot {
	out := make([]view.Slot, 0, len(accusationSlotLabels))
	for _, s := range accusationSlotLabels {
		var opts []view.PanelItem
		for _, tok := range g.AvailableTokens(s.name) {
			opts = append(opts, view.PanelItem{ID: string(tok), Label: string(tok)})
		}
		out = append(out, view.Slot{Name: s.name, Label: s.label, Options: opts})
	}
	return out
}
