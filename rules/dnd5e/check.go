package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// check — d20 + ability(+ prof, if the check is a trained one) against a DC.
// The ability comes from the SkillAbility table by skill; an empty skill
// yields "" — then no ability is found, Mod("") is read as modifier 10 (0),
// and Proficient("") is always false, i.e. a plain roll without bonuses.
//
// roll — an already rolled d20 (1..20), passed as a parameter rather than
// read from a die here: that makes check a pure function, testable without a
// mock random generator.
func check(s Sheet, skill string, dc int, roll int) core.Resolution {
	ability := SkillAbility(skill)
	mod := s.Mod(ability)
	total := roll + mod
	var terms []core.RollTerm
	if ability != "" {
		terms = append(terms, core.RollTerm{Name: ability, Value: mod})
	}
	if s.Proficient(skill) {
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
