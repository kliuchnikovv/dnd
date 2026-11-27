package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// save — d20 + ability(+ prof, if the save is a trained one) against a DC.
// Unlike check, the ability here is not derived from a skill — it comes
// straight from the effect that triggered the save (poison hits con, a spell
// — wis, and so on).
func save(s Sheet, ability string, dc int, roll int) core.Resolution {
	total := roll + s.Mod(ability)
	if s.SaveProficient(ability) {
		total += s.Prof
	}
	if total >= dc {
		return core.Resolution{Class: core.OutcomeSuccess, Margin: total - dc}
	}
	return core.Resolution{Class: core.OutcomeFail, Margin: dc - total}
}
