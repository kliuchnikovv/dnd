package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// save — d20 + ability(+ prof, if the save is a trained one) against a DC.
// Unlike check, the ability here is not derived from a skill — it comes
// straight from the effect that triggered the save (poison hits con, a spell
// — wis, and so on).
func save(s Sheet, ability string, dc int, roll int) core.Resolution {
	mod := s.Mod(ability)
	total := roll + mod
	var terms []core.RollTerm
	if ability != "" {
		terms = append(terms, core.RollTerm{Name: ability, Value: mod})
	}
	if s.SaveProficient(ability) {
		total += s.Prof
		terms = append(terms, core.RollTerm{Name: "prof", Value: s.Prof})
	}
	log := core.RollLog{
		Die:       roll,
		Terms:     terms,
		Total:     total,
		Threshold: dc,
	}
	class := core.OutcomeFail
	if total >= dc {
		class = core.OutcomeSuccess
	}
	return core.Resolution{Class: class, Margin: total - dc, Log: log}
}
