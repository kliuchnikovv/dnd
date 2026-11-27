// Package dnd5e — a simplified subset of D&D 5e behind the core.RuleSystem
// seam. The sheet stores ability scores (not modifiers) — 5e thinking, and
// the path to levelling stays open (see §5 of the spec, the growth points).
package dnd5e

import "encoding/json"

// Sheet — a character sheet with ability scores and other data.
type Sheet struct {
	Str  int `json:"str"`
	Dex  int `json:"dex"`
	Con  int `json:"con"`
	Int  int `json:"int"`
	Wis  int `json:"wis"`
	Cha  int `json:"cha"`
	Prof int `json:"prof"`

	Skills []string `json:"skills"`
	Saves  []string `json:"saves"`

	MaxHP int `json:"max_hp"`
	AC    int `json:"ac"`
	Speed int `json:"speed"`

	Weapons []Weapon `json:"weapons"`
}

// Weapon — a single weapon in the character's arsenal.
type Weapon struct {
	Name   string
	Reach  string // "melee" | "ranged"
	Attack string // "str" | "dex"
	Damage string // "1d8+str", "1d6+dex", ...
}

// ParseSheet parses the JSON representation of a character sheet.
func ParseSheet(raw json.RawMessage) (Sheet, error) {
	var s Sheet
	if len(raw) == 0 {
		return s, nil
	}
	return s, json.Unmarshal(raw, &s)
}

// Mod returns the ability modifier for a name ("str"|"dex"|...).
func (s Sheet) Mod(ability string) int {
	score := s.abilityScore(ability)
	return (score - 10) / 2
}

func (s Sheet) abilityScore(ability string) int {
	switch ability {
	case "str":
		return s.Str
	case "dex":
		return s.Dex
	case "con":
		return s.Con
	case "int":
		return s.Int
	case "wis":
		return s.Wis
	case "cha":
		return s.Cha
	}
	return 10
}

// Proficient reports whether a skill is on the list of trained ones.
func (s Sheet) Proficient(skill string) bool {
	for _, x := range s.Skills {
		if x == skill {
			return true
		}
	}
	return false
}

// SaveProficient reports whether a save is on the list of trained ones.
func (s Sheet) SaveProficient(ability string) bool {
	for _, x := range s.Saves {
		if x == ability {
			return true
		}
	}
	return false
}
