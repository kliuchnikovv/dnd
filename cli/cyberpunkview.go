package cli

import (
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/rules/cyberpunk"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

// Reference view configuration for the Cyberpunk RED ruleset.
//
// The cyberpunk ruleset vocabulary lives here and only here: Humanity, HP,
// Seriously Wounded, Heat meters. The view package does not know them (it is a
// ruleset-agnostic axis), and rules/cyberpunk must not know about view — that
// would pollute the seam. This configuration is a thin adapter: it reads the
// character sheet, calls the ruleset formulas (MaxHP, Humanity), and returns
// the ready meters.

var _ view.Ruleset = CyberpunkRuleset{}

func init() {
	view.RegisterRuleset(core.RulesetCyberpunk, func() view.Ruleset { return CyberpunkRuleset{} })
}

// CyberpunkRuleset — the RED RULESET axis. Names the meters and decides from
// state which ones to surface. Surface thresholds: Humanity always (signature
// meter); HP always (combat is the central track); Seriously Wounded when
// HP ≤ ½ (penalty already active); Heat when ≥ 1 (manhunt has started).
type CyberpunkRuleset struct{}

// Meters — four RED meters read from the actor's state. Heat is a house-rule
// (our extension for the MMO world-link, not standard RED). Humanity and Heat,
// which Threshold and dnd5e do not have, prove the view axis has been extended
// (see §3.5 of the cyberpunk handoff).
func (CyberpunkRuleset) Meters(g *core.Game) []view.Meter {
	sheet, _ := cyberpunk.ParseSheet(activeSheet(g))
	maxHP := sheet.MaxHP()
	// store.Character.Harm holds the filled damage slots; for cyberpunk that is
	// the number of HP subtracted from the maximum. hp = max − harm.
	ch := g.DB.Characters[g.Actor]
	harm := 0
	if ch != nil {
		harm = ch.Harm
	}
	hp := maxHP - harm
	if hp < 0 {
		hp = 0
	}

	humanity := sheet.Humanity()
	humanityMax := sheet.EMP * 10

	out := []view.Meter{
		{Label: "Humanity", Kind: "humanity", Value: humanity, Max: &humanityMax, Surface: true},
		{Label: "HP", Kind: "hp", Value: hp, Max: &maxHP, Surface: true},
	}
	if cyberpunk.SeriouslyWounded(hp, maxHP) {
		full := 1
		out = append(out, view.Meter{
			Label: "Seriously Wounded", Kind: "wounded",
			Value: 1, Max: &full, Surface: true,
		})
	}
	// Heat — manhunt level. Not stored on the character in phase A: the value
	// comes from the case clock with the known ID "heat" (if the case author
	// defined one). No clock → meter does not surface — screen stays clean until
	// the manhunt starts (see §3.5: our house-rule, noted above).
	if heat, ok := heatValue(g); ok {
		heatMax := heatMaxValue(g)
		out = append(out, view.Meter{
			Label: "Heat", Kind: "heat", Value: heat, Max: &heatMax, Surface: true,
		})
	}
	return out
}

// activeSheet — raw actor sheet from the database. Empty if the character is
// not found: a zero sheet is safe for the RED formulas.
func activeSheet(g *core.Game) []byte {
	ch, ok := g.DB.CharacterByID(g.Actor)
	if !ok || ch == nil {
		return nil
	}
	return ch.Sheet
}

// heatValue — manhunt level from the case clock with ID "heat"; ok=false if no
// such clock exists. Knowing about clocks is not an isolation violation: clocks
// are a shared core primitive, and "heat" as a name is a cyberpunk-case
// convention (house-rule), not something invented on the client.
func heatValue(g *core.Game) (int, bool) {
	for _, c := range g.C.Snapshot() {
		if c.ID == store.ClockID("heat") {
			return c.Filled, true
		}
	}
	return 0, false
}

func heatMaxValue(g *core.Game) int {
	for _, c := range g.C.Snapshot() {
		if c.ID == store.ClockID("heat") {
			return c.Segments
		}
	}
	return 0
}
