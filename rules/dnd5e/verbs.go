package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// Verbs — D&D verbs, handed to the adventure scenario via ExtraVerbs().
// The shared verbs (talk_to, examine, sneak, flee, ...) are not duplicated.
func Verbs() []core.VerbDef {
	return []core.VerbDef{
		{Verb: "attack", Class: core.ClassAttack, Rolls: true, Hard: false, Spends: false},
		{Verb: "hide", Class: core.ClassCheck, Rolls: true, Hard: false, Spends: false},
		{Verb: "disarm_trap", Class: core.ClassCheck, Rolls: true, Hard: false, Spends: false},
		{Verb: "detect_trap", Class: core.ClassCheck, Rolls: true, Hard: false, Spends: false},
		{Verb: "pick_lock", Class: core.ClassCheck, Rolls: true, Hard: false, Spends: false},
		{Verb: "rest_short", Class: core.ClassRecover, Rolls: false, Hard: false, Spends: false},
		{Verb: "rest_long", Class: core.ClassRecover, Rolls: false, Hard: false, Spends: false},
	}
}

// DefaultDC — the standard difficulty for D&D checks.
const DefaultDC = 12
