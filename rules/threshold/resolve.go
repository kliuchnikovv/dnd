package threshold

import "github.com/kliuchnikovv/dnd/core"

// System implements core.RuleSystem. Resolve is a pure function of
// (Intent, SceneView, Dice): no state between calls.
type System struct{}

func New() *System { return &System{} }

func (s *System) Resolve(in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
	def := core.Verbs[in.Verb]

	// A verb without a roll simply succeeds. The die is left alone: shifting
	// the stream here would break the reproducibility of a seeded run.
	//
	// The move lands here too. "You never reached the neighbouring house" is
	// neither a choice nor a price, but a failure: the player stays where
	// they did not mean to be, and everything they had planned further on
	// falls apart.
	//
	// An unfriendly witness is not opposition. In M1a there is nobody to
	// physically obstruct a move: no combat, no chase. Getting out from under
	// danger is flee, and it is rolled as before.
	if !def.Rolls || in.Verb == "move_zone" {
		return core.Resolution{Class: core.OutcomeSuccess, Margin: 0}
	}

	sheet, _ := ParseSheet(view.Sheet)
	attr := sheet.Attr(in.Verb)
	tag := sheet.TagBonus(in.Verb, view)
	sit := Situational(in, view)
	th := ThresholdFor(DifficultyFor(in, view))

	// push — a player request: one point of grit for +2. The decision is made
	// before the roll, and that is the whole of its cost.
	push := 0
	if in.Push && view.Grit > 0 {
		push = PushValue
	}

	die := d.Roll(1, 20)
	total := die + attr + tag + sit + push
	margin := total - th
	class := classify(margin)

	switch die {
	case 20:
		class = class.Up()
	case 1:
		class = class.Down()
	}

	res := core.Resolution{
		Class:  class,
		Margin: margin,
		Log: core.RollLog{
			Die: die, Total: total, Threshold: th,
			Terms: []core.RollTerm{
				{Name: "attribute", Value: attr},
				{Name: "tag", Value: tag},
				{Name: "situation", Value: sit},
				{Name: "push", Value: push},
			},
		},
	}

	if push > 0 {
		res.Mutations = append(res.Mutations,
			core.Mutation{Kind: core.MutResource, Target: "grit", Delta: -1})
	}

	res.Costs = costFor(def.Class, res.Class, res.Margin)
	return res
}

func classify(margin int) core.Outcome {
	switch {
	case margin >= 5:
		return core.OutcomeCrit
	case margin >= 0:
		return core.OutcomeSuccess
	case margin >= -4:
		return core.OutcomePartial
	default:
		return core.OutcomeFail
	}
}

func init() {
	core.RegisterRuleset(core.RulesetThreshold, func() core.RuleSystem { return New() })
}
