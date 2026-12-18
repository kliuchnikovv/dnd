package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// attack — d20 + ability + prof against the target's AC. A natural 20 is a
// crit: the hit counts regardless of AC, and damage is doubled per die
// (rollDmg itself decides what crit=true means for a given DiceSpec).
//
// weaponAbility — the weapon's attack ability ("str" for melee, "dex" for
// ranged/finesse); damage — the weapon's already parsed DiceSpec; rollDmg —
// an external function summing damage per die, so that attack stays pure and
// testable without touching a live die.
func attack(s Sheet, weaponAbility string, ac int, roll int,
	damage DiceSpec, rollDmg func(spec DiceSpec, crit bool) int) core.Resolution {

	mod := s.Mod(weaponAbility)
	total := roll + mod + s.Prof
	var terms []core.RollTerm
	if weaponAbility != "" {
		terms = append(terms, core.RollTerm{Name: weaponAbility, Value: mod})
	}
	terms = append(terms, core.RollTerm{Name: "prof", Value: s.Prof})
	log := core.RollLog{
		Die:       roll,
		Terms:     terms,
		Total:     total,
		Threshold: ac,
	}
	crit := roll == 20
	if !crit && total < ac {
		return core.Resolution{Class: core.OutcomeFail, Margin: total - ac, Log: log}
	}
	dmg := rollDmg(damage, crit)
	class := core.OutcomeSuccess
	if crit {
		class = core.OutcomeCrit
	}
	return core.Resolution{Class: class, Margin: total - ac, Damage: dmg, Log: log}
}
