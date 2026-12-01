package dnd5e

import (
	"encoding/json"

	"github.com/kliuchnikovv/dnd/core"
)

// The starting characters of fivee. The sheet is fivee's own language —
// ability scores, proficiency, HP, AC — and the core never reads it.
//
// The catalogue is the same one the client used to keep as a mock fixture:
// moving it here means the sheet that decides a fight is built where the
// rules are, and the client picks an archetype by id.

const (
	fighterSheet = `{"str":16,"dex":12,"con":14,"int":8,"wis":10,"cha":10,"prof":3,` +
		`"skills":["athletics","intimidation"],"saves":["str","con"],` +
		`"max_hp":12,"ac":16,"speed":30,` +
		`"weapons":[{"name":"longsword","reach":"melee","attack":"str","damage":"1d8+str"}]}`

	rogueSheet = `{"str":10,"dex":16,"con":12,"int":12,"wis":10,"cha":8,"prof":3,` +
		`"skills":["stealth","sleight of hand","perception"],"saves":["dex","int"],` +
		`"max_hp":9,"ac":13,"speed":30,` +
		`"weapons":[{"name":"dagger","reach":"melee","attack":"dex","damage":"1d4+dex"}]}`

	rangerSheet = `{"str":10,"dex":15,"con":12,"int":10,"wis":14,"cha":8,"prof":3,` +
		`"skills":["survival","perception","stealth"],"saves":["str","dex"],` +
		`"max_hp":11,"ac":13,"speed":30,` +
		`"weapons":[{"name":"longbow","reach":"ranged","attack":"dex","damage":"1d8+dex"}]}`

	clericSheet = `{"str":12,"dex":8,"con":14,"int":10,"wis":16,"cha":12,"prof":3,` +
		`"skills":["insight","religion","medicine"],"saves":["wis","cha"],` +
		`"max_hp":11,"ac":16,"speed":30,` +
		`"weapons":[{"name":"mace","reach":"melee","attack":"str","damage":"1d6+str"}]}`
)

// init — публикует каталог архетипов вместе с фабрикой правил.
func init() {
	core.RegisterArchetypes(core.RulesetDND5e, core.ArchetypeCatalogue{
		RuleName:   "D&D 5e",
		StatBudget: 72,
		StatMax:    16,
		Archetypes: []core.Archetype{
			{
				ID: "fighter", Name: "Файтер",
				Blurb: "Heavy armour and a steady hand. Where the plan breaks, you hold the line.",
				Stats: []core.Stat{
					{Label: "Str", Value: 16}, {Label: "Dex", Value: 12},
					{Label: "Con", Value: 14}, {Label: "Int", Value: 8},
					{Label: "Wis", Value: 10}, {Label: "Cha", Value: 10},
				},
				Tags:  []string{"armour", "sword"},
				Sheet: json.RawMessage(fighterSheet),
			},
			{
				ID: "rogue", Name: "Рог",
				Blurb: "A shadow between shadows. The dagger settles what the conversation did not.",
				Stats: []core.Stat{
					{Label: "Str", Value: 10}, {Label: "Dex", Value: 16},
					{Label: "Con", Value: 12}, {Label: "Int", Value: 12},
					{Label: "Wis", Value: 10}, {Label: "Cha", Value: 8},
				},
				Tags:  []string{"stealth", "dagger"},
				Sheet: json.RawMessage(rogueSheet),
			},
			{
				ID: "ranger", Name: "Рейнджер",
				Blurb: "Wild trails read like someone else's letters. The bow strikes before you are seen.",
				Stats: []core.Stat{
					{Label: "Str", Value: 10}, {Label: "Dex", Value: 15},
					{Label: "Con", Value: 12}, {Label: "Int", Value: 10},
					{Label: "Wis", Value: 14}, {Label: "Cha", Value: 8},
				},
				Tags:  []string{"bow", "tracker"},
				Sheet: json.RawMessage(rangerSheet),
			},
			{
				ID: "cleric", Name: "Клерик",
				Blurb: "The word of a god weighs more than a mace. The shield holds the blow, the prayer decides.",
				Stats: []core.Stat{
					{Label: "Str", Value: 12}, {Label: "Dex", Value: 8},
					{Label: "Con", Value: 14}, {Label: "Int", Value: 10},
					{Label: "Wis", Value: 16}, {Label: "Cha", Value: 12},
				},
				Tags:  []string{"divine", "shield"},
				Sheet: json.RawMessage(clericSheet),
			},
		},
	})
}
