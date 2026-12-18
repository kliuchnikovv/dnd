package cli

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/master"
	"github.com/kliuchnikovv/dnd/store"
	"github.com/kliuchnikovv/dnd/view"
)

// resolveRuleset — a thin shim over view.LookupRuleset for the CLI: an empty
// ruleset name (no rules on the case / low-level path without a
// character-owned ruleset) silently falls back to Threshold; a known name is
// looked up in the registry; an unknown name also falls back to Threshold but
// with a warning (that is a configuration failure, not legacy). This keeps the
// presentation from referencing RefRuleset directly in the turn path.
func resolveRuleset(k core.RulesetKind) view.Ruleset {
	if k != "" {
		if rs, ok := view.LookupRuleset(k); ok {
			return rs
		}
		log.Printf("view: unknown ruleset %q — falling back to %q", k, core.RulesetThreshold)
	}
	rs, _ := view.LookupRuleset(core.RulesetThreshold)
	return rs
}

// surfacedMeters prints ONLY surfaced meters, "Label: value[/max]".
// A hidden meter does not go to the screen: what to show now was decided by
// the ruleset's Surface flag, not by the print. The format with and without a
// ceiling depends on the presence of Max: a wound has one, grit does not.
func surfacedMeters(ms []view.Meter) string {
	var b strings.Builder
	for _, m := range ms {
		if !m.Surface {
			continue
		}
		if m.Max != nil {
			fmt.Fprintf(&b, "%s: %d/%d\n", m.Label, m.Value, *m.Max)
		} else {
			fmt.Fprintf(&b, "%s: %d\n", m.Label, m.Value)
		}
	}
	return b.String()
}

// ProseKind — what the prose describes: the scene or a turn outcome.
type ProseKind string

const (
	ProsePlace   ProseKind = "place"
	ProseOutcome ProseKind = "outcome"
	// ProseBriefing — what the player was sent with. Its own kind, not place
	// and not outcome: it is not what the player sees around them, and not what
	// they just did — it is what they were told before they arrived.
	ProseBriefing ProseKind = "briefing"
	// ProseProbe — the response to a free probe. Not an outcome: there was none,
	// the core did not count a turn, and there is nothing to describe "how it
	// ended". The Master shows what the player saw and felt — nothing more.
	ProseProbe ProseKind = "probe"
	// ProseReply — an NPC's direct speech in response to the player's address.
	// Comes after the framing outcome: the outcome showed the scene, the reply
	// gives the actual words.
	ProseReply ProseKind = "reply"
	// ProseClarify — a diegetic response to an unclear address: the world did
	// not understand whom/what the player meant and waits for them to say more
	// clearly. The turn did not happen.
	ProseClarify ProseKind = "clarify"
)

// Prose — a prose request to the Master.
type Prose struct {
	Kind  ProseKind
	Frame string
	Scene []string
	// Outcome — what happened, in words without mechanics.
	Outcome []string
	// Probe — what the player tries when the vocabulary cannot express it. Only
	// on ProseProbe: for other kinds the turn was declared as a verb, and there
	// is no probe.
	Probe string
	// Speaking — who will reply with their own line. The Master must neither
	// speak for them nor describe their behaviour: the line comes on the next
	// row, and prose was able to contradict it — first "he answers more readily
	// than expected", then a dry "What do you need?".
	Speaking  string
	SpeakerID store.EntityID
	// PlayerText — what the player just did or said, in their own words.
	PlayerText string
	// Speaker — the responding NPC's card for KindReply: voice, background,
	// disposition, open business, desires, conversation memory. Not to be
	// confused with Speaking (that is only the name, it goes even in non-reply
	// to keep the Master from speaking on the character's behalf). For prose
	// other than reply the field is nil: no character is responding there.
	Speaker *master.Speaker
	// State — a trusted state digest (core.StateDigest). Empty means prose is
	// not checked for contradictions with state. Empty on a briefing by design:
	// it is the one place where the player may legitimately be told case facts,
	// and guarding it with state is wrong.
	State []string
}

type Render struct {
	// Narrate rewrites authored text as the Master's prose. Nil means the
	// authored text is printed: a game without models must work as before.
	//
	// The structure remains in code: heading, targets, exits, roll and "learned"
	// are printed by the presentation, not the model.
	Narrate func(Prose) string
	// Ruleset — the ruleset name for this session (matches the case's
	// core.RulesetKind). Empty means the low-level path (tests, legacy without
	// a character-owned ruleset): State falls back to Threshold through
	// resolveRuleset without a warning.
	Ruleset core.RulesetKind
}

// prose — authored text or its animated version.
func (r Render) prose(p Prose) string {
	if r.Narrate == nil || strings.TrimSpace(p.Frame) == "" {
		return p.Frame
	}
	return r.Narrate(p)
}

// Briefing — the authored case introduction, animated by the Master.
// Mechanics do not go here: the known-facts list is printed by Known, for the
// same reason the roll is printed by code — prose cannot be trusted for
// accuracy.
func (r Render) Briefing(g *core.Game) string {
	if strings.TrimSpace(g.Briefing) == "" {
		return ""
	}
	return r.prose(Prose{Kind: ProseBriefing, Frame: g.Briefing}) + "\n"
}

// Known — what the player knows and carries, at the start. Facts are named in
// their own words, not as identifiers: the facts screen shows f_-keys because
// they are needed there for compare, and the briefing is read as text.
func (Render) Known(g *core.Game) string {
	var b strings.Builder
	if bank := g.K.TopicBank(); len(bank) > 0 {
		b.WriteString("What is known:\n")
		for _, f := range bank {
			fmt.Fprintf(&b, "  · %s\n", g.DB.Facts[f].Key)
		}
	}
	if carried := g.Carried(); len(carried) > 0 {
		b.WriteString("Carried:\n")
		for _, item := range carried {
			fmt.Fprintf(&b, "  · %s\n", item.Name)
		}
	}
	return b.String()
}

// sceneOf — what can be seen around. The Master needs it to avoid
// contradicting the setting.
func sceneOf(g *core.Game) []string {
	loc := g.DB.Locations[g.Node]
	out := []string{"Place: " + loc.Name}
	if text := g.Flavour("look." + string(g.Node)); text != "" && !strings.HasPrefix(text, "[") {
		out = append(out, "Around: "+text)
	}
	if len(loc.Tags) > 0 {
		out = append(out, "Surroundings: "+strings.Join(loc.Tags, ", "))
	}
	var npcs []string
	for _, e := range g.DB.EntitiesAt(g.Node) {
		if e.Kind == store.EntityNPC && !g.IsActor(e.ID) {
			npcs = append(npcs, e.Name)
		}
	}
	if len(npcs) > 0 {
		sort.Strings(npcs)
		out = append(out, "Present: "+strings.Join(npcs, ", "))
	}
	var props []string
	for _, p := range g.DB.Props[g.Node] {
		props = append(props, p.Name)
	}
	if len(props) > 0 {
		sort.Strings(props)
		out = append(out, "Details: "+strings.Join(props, ", "))
	}
	var paths []string
	for _, n := range g.ReachableNodes() {
		if name := g.DB.Locations[n].Name; name != "" {
			paths = append(paths, name)
		}
	}
	if len(paths) > 0 {
		out = append(out, "Known paths: "+strings.Join(paths, ", "))
	}
	return out
}

// SceneOf — что видно вокруг, в виде, пригодном для master.World.Scene.
// Экспортированная обёртка над sceneOf: сервер отдаёт Мастеру сцену в прямой
// беседе (канал master), и там её надо взять из игры, а не сочинить заново.
func SceneOf(g *core.Game) []string { return sceneOf(g) }

func (r Render) Scene(g *core.Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== %s ==\n", g.DB.Locations[g.Node].Name)
	fmt.Fprintf(&b, "%s\n", r.prose(Prose{Kind: ProsePlace,
		Frame: g.Flavour("look." + string(g.Node)), Scene: sceneOf(g),
		State: core.StateDigest(g, core.TurnResult{}).Lines()}))
	b.WriteString(targetList(g))
	if reach := g.ReachableNodes(); len(reach) > 0 {
		parts := make([]string, len(reach))
		for i, n := range reach {
			parts[i] = string(n)
		}
		fmt.Fprintf(&b, "  → %s\n", strings.Join(parts, ", "))
	}
	return b.String()
}

// Probe — a response to a free probe.
//
// The frame is code, not authored, and that is a choice. An empty frame on the
// Master means silence — nothing to describe — and silence reads as a crash.
// Creating a case key for a probe would create a hole: an unfilled key prints
// as [probe.n_quay] and stays that way until the demo. The flavour of the
// response is carried by the scene and the probe words themselves, not by an
// authored line that no case has yet.
func (r Render) Probe(g *core.Game, probe string) string {
	return r.prose(Prose{Kind: ProseProbe, Frame: probeFallback, Probe: probe,
		Scene: sceneOf(g), State: core.StateDigest(g, core.TurnResult{}).Lines()}) + "\n"
}

// Turn prints the turn outcome. A refusal and a failure are formatted
// differently on purpose: a refusal did not spend a turn, and the player must
// see this without thinking.
func (r Render) Turn(g *core.Game, in core.Intent, t core.TurnResult) string {
	if t.Refused {
		return "cannot: " + t.Refusal + "\n"
	}
	var b strings.Builder
	if t.FlavourKey != "" {
		fmt.Fprintf(&b, "%s\n", r.prose(Prose{Kind: ProseOutcome,
			Frame: g.Flavour(t.FlavourKey), Scene: sceneOf(g),
			Outcome: outcomeOf(g, t), Speaking: speakerName(g, in, t),
			State: core.StateDigest(g, t).Lines()}))
	}
	// The roll is printed only if there was one: a safe action does not touch
	// the die, and Log.Die stays zero.
	if t.Res != nil && t.Res.Log.Die != 0 {
		b.WriteString(r.roll(*t.Res))
	}
	for _, l := range t.Learned {
		fmt.Fprintf(&b, "  + learned: %s (from %s)\n", g.DB.Facts[l.Fact].Key, l.From)
	}
	if names := costNames(t.Costs); names != "" {
		fmt.Fprintf(&b, "  cost: %s\n", names)
	}
	if t.FalseLead {
		b.WriteString("  ! the trail turned out to be false\n")
	}
	if t.HalfEffect {
		b.WriteString("  ~ it only helped halfway\n")
	}
	for _, c := range t.Fired {
		fmt.Fprintf(&b, "  ⏱ %s\n", g.Flavour(c.FlavourKey))
	}
	return b.String()
}

// speakerName — the name of whoever will reply with their own line. Empty if
// nobody will reply: then the Master remains the only voice and there is
// nothing to restrict.
//
// On a turn that produced a fact, the core decides (TurnResult.SpokenBy) and
// the presentation reads it. No separate rule lives here anymore: the old
// "if there's a Learned, nobody replies" silenced both the guard who had
// something to say and the corpse who had nothing — and the Master, left
// without a restriction, spoke on the character's behalf.
func speakerName(g *core.Game, in core.Intent, t core.TurnResult) string {
	if id := speakerID(g, in, t); id != "" {
		return g.DB.Entities[id].Name
	}
	return ""
}

// speakerID — the same speaker choice, as an identifier. Needed to pull their
// dossier into the reply card: the name is just a label, and the card requires
// a key for the join in Dossiers.
func speakerID(g *core.Game, in core.Intent, t core.TurnResult) store.EntityID {
	// The turn produced a fact: who pronounces it was decided by the core.
	// SpokenBy is empty if nobody can speak it (fact from an object), and the
	// Master remains the only voice — no speaker for the reply then.
	if len(t.Learned) > 0 {
		return t.SpokenBy
	}
	if g.IsActor(in.Args.Target) {
		return ""
	}
	if def, ok := core.Verbs[in.Verb]; !ok || (def.Class != core.ClassSocial && in.Verb != "question") {
		return ""
	}
	e, ok := g.DB.Entities[in.Args.Target]
	if !ok || e.Kind != store.EntityNPC {
		return ""
	}
	return e.ID
}

// outcomeOf — what just happened, in words without mechanics. The Master
// describes the outcome, so the outcome must reach them; a fact key is
// legitimate here — the party already knows it, and no case truth is in it.
func outcomeOf(g *core.Game, t core.TurnResult) []string {
	var out []string
	if t.Res != nil {
		out = append(out, "outcome: "+t.Res.Class.String())
	}
	// A fact that a character will pronounce is not handed to the Master.
	// Forbidding "don't speak for them" is not enough: the Master must show
	// how the turn ended, and it ended with a fact — a live run got the fact
	// in Nils's quotes, then the same from Nils himself. Same approach as
	// with the gate refusal: nothing to hint with structurally, because there
	// is no content in the prompt.
	if t.SpokenBy == "" {
		for _, l := range t.Learned {
			out = append(out, "learned: "+g.DB.Facts[l.Fact].Key)
		}
	}
	if names := costNames(t.Costs); names != "" {
		out = append(out, "cost: "+names)
	}
	if t.FalseLead {
		out = append(out, "the trail turned out to be false")
	}
	if t.HalfEffect {
		out = append(out, "it only helped halfway")
	}
	return out
}

func (Render) roll(res core.Resolution) string {
	var terms []string
	for _, t := range res.Log.Terms {
		if t.Value != 0 {
			terms = append(terms, fmt.Sprintf("%s %+d", t.Name, t.Value))
		}
	}
	return fmt.Sprintf("  [d20=%d %s against %d] %s, margin %+d\n",
		res.Log.Die, strings.Join(terms, " "), res.Log.Threshold, res.Class, res.Margin)
}

// Items — what the party is carrying. The player must see this: they will need
// to present items by name, and guessing the contents of their own pockets is
// not the game.
func (Render) Items(g *core.Game) string {
	carried := g.Carried()
	if len(carried) == 0 {
		return "you carry nothing\n"
	}
	var b strings.Builder
	for _, item := range carried {
		fmt.Fprintf(&b, "  %-10s %s\n", item.ID, item.Name)
		if item.Text != "" {
			fmt.Fprintf(&b, "             %s\n", item.Text)
		}
	}
	return b.String()
}

// Facts — the single interface to corroboration. It makes clear why a third
// independent source is needed.
func (Render) Facts(g *core.Game) string {
	bank := g.K.TopicBank()
	if len(bank) == 0 {
		return "the party knows nothing yet\n"
	}
	var b strings.Builder
	for _, f := range bank {
		srcs := g.K.Sources(f)
		names := make([]string, len(srcs))
		for i, s := range srcs {
			names[i] = string(s)
		}
		sort.Strings(names)
		mark := " "
		if g.K.Corroborated(f) {
			mark = "*"
		}
		fmt.Fprintf(&b, "%s %-24s %.3f  ← %s\n",
			mark, f, g.K.Confidence(f), strings.Join(names, ", "))
	}
	// The legend must say not only what the star means but also what it does
	// NOT mean. Playtesting read it as the accusation condition and stopped
	// with everything needed: the accusation slot is opened by knowing the
	// fact, and corroboration makes the case strong.
	b.WriteString("(* — corroborated by three independent sources; " +
		"you can accuse without the star — it is about the strength of the case, not about the right to accuse)\n")
	return b.String()
}

func (r Render) State(g *core.Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "node: %s\n", g.Node)
	// Meters are printed from the ruleset's descriptors and ONLY when surfaced:
	// a healthy character does not see a wound line. Minimalism is held by the
	// Surface flag in the rule, not by the presentation's discretion — the same
	// surfacing will go to the client too.
	// Meters come from the view registry by the case's ruleset: for a threshold
	// session that is Threshold, for dnd5e — its own meters (spec 2). A direct
	// reference to RefRuleset{} would hardcode Threshold in the CLI too, so we
	// go through LookupRuleset and fall back to Threshold only as a fallback
	// (with a warning).
	b.WriteString(surfacedMeters(resolveRuleset(r.Ruleset).Meters(g)))
	fmt.Fprintf(&b, "accusation attempts: %d\n", g.Attempts)
	if g.Incapacitated() {
		b.WriteString("you are out of action: only examining and resting are available\n")
	}
	if len(g.Theories) > 0 {
		fmt.Fprintf(&b, "hypotheses:\n")
		for i, th := range g.Theories {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, th)
		}
	}
	return b.String()
}

func (Render) Clocks(g *core.Game) string {
	var b strings.Builder
	for _, c := range g.C.Snapshot() {
		fmt.Fprintf(&b, "%-20s [%s%s] %d/%d\n", c.Name,
			strings.Repeat("#", c.Filled), strings.Repeat(".", c.Segments-c.Filled),
			c.Filled, c.Segments)
	}
	return b.String()
}

func (Render) Help() string {
	return `1..4                            выбрать вариант из списка «Что можно»
survey                          что здесь можно трогать
push <действие>                 потратить очко grit: +2 к этому броску
question <источник> [тема]      расспросить: без темы — что человек готов сказать
examine <цель>                  осмотреть
search <цель>                   обыскать
compare <факт> <факт>           сопоставить
cross_reference <запись> <факт> сверить запись с известным фактом
stake_out <цель>                наблюдать
theorize <текст>                зафиксировать гипотезу
«реплика» или — реплика        сказать вслух: прямая речь персонажа
move_zone <узел>                перейти
rest short|long                 короткий или длинный отдых
present <вещь> [кому]           предъявить носимое: бумагу, улику
items                           что несёшь
accuse                          открыть форму обвинения
facts                           известные факты с источниками и confidence
state                           узел, часы, ранения, grit, попытки
clocks                          часы давления
help                            этот список
quit                            выйти
`
}

// Survey prints the interactive targets at the current node: holders and props
// in one list, without markup, in a stable order by name.
//
// Markup here would be a solution map: a player who sees which four targets are
// "real" is not investigating, they are iterating. Half the list is inert, and
// the only way to find out which half is to touch it.
func (Render) Survey(g *core.Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== %s ==\n", g.DB.Locations[g.Node].Name)
	b.WriteString(targetList(g))
	return b.String()
}

// targetList — holders and props in one sorted-by-name list.
// The single place where the target list is built: Scene and Survey must print
// the same thing; otherwise one of the two commands would start producing the
// graph.
func targetList(g *core.Game) string {
	type target struct{ name, id string }
	var all []target
	for _, e := range g.DB.EntitiesAt(g.Node) {
		all = append(all, target{e.Name, string(e.ID)})
	}
	for _, p := range g.DB.Props[g.Node] {
		all = append(all, target{p.Name, string(p.ID)})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].name != all[j].name {
			return all[i].name < all[j].name
		}
		return all[i].id < all[j].id
	})

	var b strings.Builder
	for _, t := range all {
		fmt.Fprintf(&b, "  · %s (%s)\n", t.name, t.id)
	}
	return b.String()
}

// costWords translates core cost taxonomy into player language. False leads
// and half-effect are not in here: they have their own, more visible line, and
// duplicating them in the cost list is unnecessary. A cost visible only when
// the clock fills is not a cost — it is a surprise twenty minutes later.
var costWords = map[core.CostKind]string{
	core.CostTickClock:       "the clocks moved",
	core.CostDebt:            "you owe them now",
	core.CostDispositionDown: "the disposition is spoiled",
	core.CostPositionWorse:   "you were noticed",
	core.CostHarmSelf:        "wound",
	core.CostResourceSpent:   "the resource was spent for nothing",
}

func costNames(cs []core.CostKind) string {
	seen := map[core.CostKind]bool{}
	var out []string
	for _, c := range cs {
		if seen[c] {
			continue
		}
		seen[c] = true
		if w, ok := costWords[c]; ok {
			out = append(out, w)
		}
	}
	return strings.Join(out, ", ")
}
