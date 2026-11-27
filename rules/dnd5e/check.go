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
	total := roll + s.Mod(ability)
	if s.Proficient(skill) {
		total += s.Prof
	}
	if total >= dc {
		return core.Resolution{Class: core.OutcomeSuccess, Margin: total - dc}
	}
	return core.Resolution{Class: core.OutcomeFail, Margin: dc - total}
}
