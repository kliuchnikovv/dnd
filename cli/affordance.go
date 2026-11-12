package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// Words for the option set. The core says what can be done; what it is called
// in Russian lives here.
//
// The separation is not pedantry: the wording can be animated by a model
// without touching the set — and therefore without touching its determinism
// or its leak-safety.

// classWords — a check's class in the player's words. The class is printed,
// NOT the threshold: the number lives in the holder's gate, i.e. in case data,
// and printing it would reveal which targets have authored content (ADR-0003, T2).
var classWords = map[core.VerbClass]string{
	core.ClassInvestigate: "расследование",
	core.ClassReason:      "рассуждение",
	core.ClassSocial:      "общение",
	core.ClassMove:        "перемещение",
	core.ClassAttack:      "схватка",
	core.ClassSupport:     "помощь",
	core.ClassResource:    "ресурс",
	core.ClassSkill:       "ловкость",
}

// affordancePrompt — the line below the list. Free input is a first-class
// option, and the player must see it: a list without this line reads as a
// closed menu — exactly the dead end this branch was trying to escape.
const affordancePrompt = "  или напиши своими словами\n"

// Affordances prints the option set as a numbered list.
//
// words — the Master's words; empty or the wrong length means code labels.
// Length is checked here too, even though the session already checked it:
// printing is the last place where a string can slip to the wrong intent,
// and checking twice is cheaper than missing it once.
//
// Numbers are an input method, not layout: the same path applies a numbered
// choice and a player's own words. The leading dash is intentionally absent —
// a line starting with a dash is parsed as direct speech.
func (r Render) Affordances(g *core.Game, list []core.Affordance, words []string) string {
	if len(list) == 0 {
		return ""
	}
	if len(words) != len(list) {
		words = nil
	}
	var b strings.Builder
	b.WriteString("Что можно:\n")
	for i, a := range list {
		label := AffordanceLabel(g, a)
		if words != nil {
			label = words[i]
		}
		if a.Reply {
			label = Quoted(label)
		}
		fmt.Fprintf(&b, "  %d. %s\n", i+1, label)
	}
	b.WriteString(affordancePrompt)
	return b.String()
}

// Quoted wraps a reply line in guillemets. It does not double-wrap an already
// quoted line: the Master was asked to write without quotes, but that is a
// request not a guarantee, and two pairs in a row would be seen by the player,
// not the test.
//
// Exported for the same reason as AffordanceLabel: full-screen mode renders
// the set in its own panel, and it must produce the same output, not a second
// format of it — so quoting happens here, in one function for both receivers.
func Quoted(line string) string {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "«") && strings.HasSuffix(line, "»") {
		return line
	}
	return "«" + line + "»"
}

// AffordanceLabel — an option in words. Names come from the same tables as the
// target list: if they diverged, the player would see "e_bern" in the same
// place the target list prints "Берн, стражник".
//
// Exported for full-screen mode: it renders lines itself because it highlights
// the selected one. Numbering and the list frame come from Affordances —
// two places printing the same thing would drift.
func AffordanceLabel(g *core.Game, a core.Affordance) string {
	label := affordanceAction(g, a)
	if word, ok := classWords[a.Check]; ok {
		label += " [" + word + "]"
	}
	return label
}

func affordanceAction(g *core.Game, a core.Affordance) string {
	args := a.Intent.Args
	switch a.Intent.Verb {
	case "talk_to":
		return "заговорить с " + entityName(g, args.Target)
	case "question":
		// Open question, no topic: the person will tell what they are willing to.
		// A named topic does not appear in the set — see core.
		return "расспросить " + entityName(g, args.Target)
	case "examine":
		return "осмотреть " + entityName(g, args.Target)
	case "move_zone":
		return "перейти: " + g.DB.Locations[args.Node].Name
	case "present":
		return "предъявить " + itemName(g, args.Item) + " — " + entityName(g, args.Target)
	default:
		// An unknown verb is printed as-is. Silently skipping an option would
		// show the player a shorter list than the core offered.
		return string(a.Intent.Verb) + " " + string(args.Target)
	}
}

// entityName — the target's name. People and scene details together: a target
// can be either, and looking up names from two different places would produce
// "e_bern" in exactly the place the target list prints "Берн, стражник".
func entityName(g *core.Game, id store.EntityID) string {
	if e, ok := g.DB.Entities[id]; ok {
		return shortName(e.Name)
	}
	if p, ok := g.DB.PropAt(g.Node, store.PropID(id)); ok {
		return shortName(p.Name)
	}
	return string(id)
}

// shortName — the name without the qualifier after the comma. In a target list
// "Берн, стражник" reads fine, but in a phrase it becomes "заговорить с Берн,
// стражник": the qualifier is in the nominative and doesn't agree with the
// phrase. Only the qualifier is stripped, not any comma — and only here:
// the qualifier is useful in the list.
func shortName(name string) string {
	if i := strings.Index(name, ","); i > 0 {
		return strings.TrimSpace(name[:i])
	}
	return name
}

func itemName(g *core.Game, id string) string {
	if item, ok := g.Item(store.ItemID(id)); ok {
		return item.Name
	}
	return id
}

// Option — an option that needs words. A copy of the form, not a master
// structure: cli does not import superstructures, otherwise the layer
// direction would reverse.
type Option struct {
	Text  string
	Reply bool
}

// OptionVoicer — optional words for the option set. Without it code labels are
// printed: a game without models must work as it did before.
type OptionVoicer interface {
	VoiceOptions(ctx context.Context, opts []Option) ([]string, error)
}

// optionsFor — the set as a word-request form.
func optionsFor(g *core.Game, list []core.Affordance) []Option {
	out := make([]Option, 0, len(list))
	for _, a := range list {
		out = append(out, Option{Text: AffordanceLabel(g, a), Reply: a.Reply})
	}
	return out
}

// optionsKey — fingerprint of the option set. Words are requested only when
// the set has changed: it often repeats from turn to turn, and repetition
// should not incur a cost.
func optionsKey(list []core.Affordance) string {
	var b strings.Builder
	for _, a := range list {
		fmt.Fprintf(&b, "%s|%s|%s|%s|%s;", a.Intent.Verb, a.Intent.Args.Target,
			a.Intent.Args.Topic, a.Intent.Args.Node, a.Intent.Args.Item)
	}
	return b.String()
}
