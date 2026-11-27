package dnd5e

// skillAbility — which ability backs a skill in 5e. The table is closed:
// an unknown skill returns "", not "something close" — that means "no check",
// and the caller falls back to the generic ability.
var skillAbility = map[string]string{
	// Str
	"athletics": "str",
	// Dex
	"acrobatics": "dex", "stealth": "dex", "sleight_of_hand": "dex",
	"thieves_tools": "dex",
	// Wis
	"perception": "wis", "insight": "wis", "medicine": "wis",
	"survival": "wis", "animal_handling": "wis",
	// Int
	"arcana": "int", "history": "int", "investigation": "int",
	"nature": "int", "religion": "int",
	// Cha
	"persuasion": "cha", "deception": "cha", "intimidation": "cha",
	"performance": "cha",
}

// SkillAbility returns the ability linked to the given skill.
// For an unknown skill it returns an empty string.
func SkillAbility(skill string) string {
	return skillAbility[skill]
}
