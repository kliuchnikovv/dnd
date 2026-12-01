package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// System implements core.RuleSystem — a light subset of 5e: check, attack,
// save. No state between calls.
type System struct{}

func New() *System { return &System{} }

func (s *System) Resolve(in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
	def := core.Verbs[in.Verb]

	// A verb without a roll simply succeeds — as in threshold.System.Resolve:
	// that is a property of the verb, not of the ruleset.
	if !def.Rolls || in.Verb == "move_zone" {
		return core.Resolution{Class: core.OutcomeSuccess}
	}

	sheet, _ := ParseSheet(view.Sheet)
	switch def.Class {
	case core.ClassAttack:
		return resolveAttack(sheet, in, view, d)
	case core.ClassSave:
		return resolveSave(sheet, in, view, d)
	default:
		return resolveCheck(sheet, in, view, d)
	}
}

// rollD20 rolls 1d20 through the core.Dice seam: Roll(n, sides) with n=1.
func rollD20(d core.Dice) int { return d.Roll(1, 20) }

func resolveCheck(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
	skill := SkillOfVerb(in.Verb)
	dc := DCOfIntent(in, view)
	return check(s, skill, dc, rollD20(d))
}

func resolveAttack(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
	if len(s.Weapons) == 0 {
		// No weapon on the sheet — the attack misses on its own, without a roll.
		// Picking one of several weapons is the case author's job (MVP: the first).
		return core.Resolution{Class: core.OutcomeFail}
	}
	w := s.Weapons[0]
	dmgSpec, _ := ParseDice(w.Damage)
	ac := view.TargetAC
	res := attack(s, w.Attack, ac, rollD20(d), dmgSpec, func(sp DiceSpec, crit bool) int {
		n := sp.N
		if crit {
			n *= 2
		}
		total := sp.Mod + s.Mod(sp.AbilityMod)
		total += d.Roll(n, sp.Sides)
		return total
	})
	// Damage does not apply itself: Damage is a display surface, while the
	// actual HP change goes through a mutation on the shared trusted path
	// (applyMutations), as does all other combat state. Without it,
	// Apply(attack) would never touch the target's HP.
	if res.Damage > 0 && in.Args.Target != "" {
		res.Mutations = append(res.Mutations, core.Mutation{
			Kind: core.MutHPDelta, Target: string(in.Args.Target), Amount: -res.Damage,
		})
	}
	return res
}

func resolveSave(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
	return save(s, view.SaveAbility, view.DC, rollD20(d))
}

// verbSkill — which skill a verb checks by default when the intent does not
// name one explicitly. The table is closed and deliberately small: extending
// it is the job of case data (case.json), not of the resolver.
var verbSkill = map[core.Verb]string{
	"sneak":       "stealth",
	"hide":        "stealth",
	"pick":        "sleight_of_hand",
	"pick_lock":   "thieves_tools",
	"disarm_trap": "thieves_tools",
	"detect_trap": "perception",
	"flee":        "acrobatics",
	"recall":      "history",
	"persuade":    "persuasion",
	"intimidate":  "intimidation",
	"command":     "intimidation",
	"search":      "investigation",
	"examine":     "investigation",
	"question":    "insight",
}

// SkillOfVerb returns the skill linked to a verb by default.
// For an unknown verb — an empty string: check then rolls a bare d20
// without an ability bonus and without proficiency.
func SkillOfVerb(v core.Verb) string {
	return verbSkill[v]
}

// DCOfIntent — the check difficulty for a given intent. An explicit
// SceneView.DC takes priority: that is what the case author already decided.
// Otherwise — CheckDC (the "checks:" data from case.json), then DefaultDC.
func DCOfIntent(in core.Intent, view core.SceneView) int {
	if view.DC != 0 {
		return view.DC
	}
	if dc := view.CheckDC(string(in.Verb), string(in.Args.Target)); dc > 0 {
		return dc
	}
	return DefaultDC
}

func init() {
	core.RegisterRuleset(core.RulesetDND5e, func() core.RuleSystem { return New() })
	// The archetype catalogue is registered alongside the factory — see
	// archetypes.go.
}
