package threshold

import (
	"encoding/json"

	"github.com/kliuchnikovv/dnd/core"
)

// The starting characters of the threshold. The sheet is the threshold's own
// language — four attributes and the tags that apply to them — and the core
// never reads it.
//
// The catalogue is the same one the client used to keep as a mock fixture:
// moving it here means the sheet that decides a check is built where the
// rules are, and the client picks an archetype by id.

const (
	inspectorSheet = `{"archetype":"inspector",` +
		`"attrs":{"body":1,"edge":2,"mind":3,"will":1},` +
		`"tags":[{"name":"records","verbs":["search","examine"],` +
		`"node_tags":["indoors","archive"]}],` +
		`"abilities":["read","deduce"]}`

	enforcerSheet = `{"archetype":"enforcer",` +
		`"attrs":{"body":2,"edge":1,"mind":2,"will":2},` +
		`"tags":[{"name":"press","verbs":["persuade","intimidate"],` +
		`"node_tags":["crowd","outdoors"]}],` +
		`"abilities":["command","threaten"]}`

	trackerSheet = `{"archetype":"tracker",` +
		`"attrs":{"body":2,"edge":2,"mind":2,"will":1},` +
		`"tags":[{"name":"trail","verbs":["tail","stake_out"],` +
		`"node_tags":["outdoors","night"]}],` +
		`"abilities":["track","wait"]}`

	fixerSheet = `{"archetype":"fixer",` +
		`"attrs":{"body":1,"edge":1,"mind":2,"will":3},` +
		`"tags":[{"name":"connections","verbs":["persuade","ask_about"],` +
		`"node_tags":["crowd","indoors"]}],` +
		`"abilities":["mediate","debt"]}`
)

// init — публикует каталог архетипов вместе с фабрикой правил.
func init() {
	core.RegisterArchetypes(core.RulesetThreshold, core.ArchetypeCatalogue{
		RuleName:   "Порог",
		StatBudget: 4,
		StatMax:    3,
		Archetypes: []core.Archetype{
			{
				ID: "a.inspector", Name: "Инспектор",
				Blurb: "Читает бумаги и людей. Там, где другие видят беспорядок, вы видите пропущенную строку.",
				Stats: []core.Stat{
					{Label: "внимание", Value: 3}, {Label: "убеждение", Value: 1},
				},
				Tags:  []string{"архив", "протокол"},
				Sheet: json.RawMessage(inspectorSheet),
			},
			{
				ID: "a.enforcer", Name: "Пристав",
				Blurb: "Ваше слово тяжелее засова. Разговор идёт быстрее, когда за ним стоит закон.",
				Stats: []core.Stat{
					{Label: "убеждение", Value: 2}, {Label: "напор", Value: 2},
				},
				Tags:  []string{"магистрат", "нажим"},
				Sheet: json.RawMessage(enforcerSheet),
			},
			{
				ID: "a.tracker", Name: "Следопыт",
				Blurb: "Порт врёт словами, но не следами. Вы идёте туда, куда ведёт грязь на сапогах.",
				Stats: []core.Stat{
					{Label: "внимание", Value: 2}, {Label: "выносливость", Value: 2},
				},
				Tags:  []string{"улицы", "слежка"},
				Sheet: json.RawMessage(trackerSheet),
			},
			{
				ID: "a.fixer", Name: "Посредник",
				Blurb: "У вас везде есть должник. Дверь, закрытая для закона, открыта для вас.",
				Stats: []core.Stat{
					{Label: "убеждение", Value: 3}, {Label: "внимание", Value: 1},
				},
				Tags:  []string{"связи", "долги"},
				Sheet: json.RawMessage(fixerSheet),
			},
		},
	})
}
