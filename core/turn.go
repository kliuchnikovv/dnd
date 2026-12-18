package core

import (
	"sort"

	"github.com/kliuchnikovv/dnd/store"
)

type Learned struct {
	Fact store.FactID
	From store.EntityID
}

// TurnResult — the outcome of a turn. A refusal and a failure are told apart
// on purpose: a refusal costs neither the turn nor the clocks, and the player
// has to see the difference instantly.
type TurnResult struct {
	Refused    bool
	Refusal    string
	FlavourKey string
	Learned    []Learned
	Res        *Resolution
	Costs      []CostKind
	Fired      []store.Consequence
	FalseLead  bool
	HalfEffect bool
	// SpokenBy — who says the granted fact out loud. Empty when there is
	// nobody to say it: the fact came from a thing, from someone absent, or
	// not at all.
	//
	// The CORE decides this, and there is no other place that decides it.
	// Once two layers above the domain each picked "who speaks" by the sign
	// "the turn has Learned": the presentation layer dropped the signature,
	// the actor layer silenced itself. The sign is too coarse — a corpse does
	// not speak, a guard does — and two places of truth about one thing drift
	// apart in silence.
	SpokenBy store.EntityID
}

// Check answers the question "will the world take this?", changing NOTHING.
//
// The chat mode needs it: there the Master's line is shown BEFORE the turn
// is executed, and showing it on an action the core will not let through means
// lying to the player in the voice of the world. Apply cannot be asked
// instead — it spends a turn: it ticks clocks and counts wasted turns, and the
// turn would be counted twice.
//
// Check refuses exactly where Apply refuses, in exactly the same words, because
// Apply goes through it: a second place of truth about what the world allows
// never appears. The test runs every refusal through both doors, in case one
// ever shows up.
func (g *Game) Check(in Intent) TurnResult {
	def, ok := Verbs[in.Verb]
	if !ok {
		return refuse("unknown action")
	}
	// theorize is not checked by the world: it is a note by the player, not an
	// action in it. It is never empty — there is nothing to write down.
	if in.Verb == "theorize" {
		if in.Args.Text == "" {
			return refuse("a hypothesis cannot be empty")
		}
		return TurnResult{}
	}
	if def.Hard && g.Incapacitated() {
		return refuse("the character is incapacitated — rest first")
	}
	if r, bad := g.validate(in, def); bad {
		return r
	}
	return TurnResult{}
}

// Apply — the turn's entry point from outside. Around the five-step body
// (applyOne) sit two combat hooks: a refusal when it is not this actor's
// beat, and the ticking of NPC beats after applyOne — before the turn returns
// to the player.
//
// The hooks live in Apply, not in applyOne, for one reason: applyOne calls
// itself for NPC turns (through Scenario.NPCTurn), and a hook inside would
// make every NPC beat refuse itself ("not your turn") or recurse forever,
// chasing the same NPCs in circles.
func (g *Game) Apply(in Intent) TurnResult {
	// Hook 1: off its own beat, the turn does not pass at all — not one step
	// of applyOne may see someone else's claim.
	if g.Encounter != nil && in.Actor != "" {
		if store.EntityID(in.Actor) != g.Encounter.Current() {
			return TurnResult{Refused: true, Refusal: "not your turn"}
		}
	}

	res := g.applyOne(in)

	// Hook 2: the beat ends regardless of applyOne's outcome (a refusal ends
	// the beat too — in combat you cannot keep trying until you get lucky).
	// Then we run the NPCs until the turn comes back to the player.
	if g.Encounter != nil {
		g.Encounter.Advance()
		// Roll the NPC beats until the turn returns to the player. The bound
		// is len(Order)+1, because over one round the turn must come back.
		guard := len(g.Encounter.Order) + 1
		for guard > 0 && g.Encounter != nil &&
			g.Encounter.Current() != store.EntityID(g.Actor) {
			npc := g.Encounter.Current()
			if g.Scenario == nil {
				break
			}
			npcIntent, ok := g.Scenario.NPCTurn(g, npc)
			if !ok {
				g.Encounter.Advance()
				guard--
				continue
			}
			npcIntent.Actor = store.CharacterID(npc)
			_ = g.applyOne(npcIntent) // no recursion into Apply — applyOne knows nothing of the hooks
			g.Encounter.Advance()
			guard--
		}
	}

	return res
}

// applyOne — the five-step turn: validation, the branch without a roll, the
// assembly of SceneView, Resolve, application. The core never sees dice: they
// go inside Resolve.
func (g *Game) applyOne(in Intent) TurnResult {
	def, ok := Verbs[in.Verb]
	if !ok {
		return refuse("unknown action")
	}

	// Step 1: validation. It all lives in Check, and Apply goes through it:
	// otherwise there would be two places of truth about what the world
	// allows, and the chat mode would start showing the Master's line on a
	// turn the core will not let through.
	if r := g.Check(in); r.Refused {
		// A refusal is the cleanest sign that the player got stuck: they
		// tried, and the world did not take it. The turn is not spent and the
		// clocks do not tick — but the wasted-turn counter has to see the
		// refusal, otherwise the hunch goes quiet exactly when it is needed.
		// A stuck player produces refusals by the dozen: a live playtest
		// sailed past every hint that way.
		g.noteTurn(def, 0)
		return r
	}

	// theorize — a note by the player, not an action in the world: it rolls
	// no die and ticks no clock. It is never empty — Check already filtered
	// that out.
	if in.Verb == "theorize" {
		g.Theories = append(g.Theories, in.Args.Text)
		return TurnResult{FlavourKey: "theorize.recorded"}
	}

	// Taking a tool — a separate turn without a roll. The tool gives
	// nothing while it lies there or sits in a pocket: the price of calling
	// off the environment's penalty is a spent action.
	if in.Verb == "use_item" {
		if key, ok := g.readyTool(in.Args.Item); ok {
			return TurnResult{FlavourKey: key}
		}
	}

	// Presenting — a visible action, and its trace must land BEFORE the
	// search for a holder: otherwise the gate on the item would not see what
	// was just shown, and the fact would open only on the second try.
	if in.Verb == "present" {
		if r, bad := g.present(in); bad {
			return r
		}
	}

	holder, found := g.holderFor(in)

	// Шаг 2: ветка без броска.
	if !def.Rolls || (found && holder.Mandatory) {
		res := TurnResult{FlavourKey: g.flavourKeyFor(in, holder, found)}
		if found {
			if g.learn(holder.FactID, holder.HolderID) {
				res.Learned = append(res.Learned, Learned{holder.FactID, holder.HolderID})
				res.SpokenBy = g.spokenBy(holder.HolderID)
				g.applyUnlocksFor(holder.FactID)
			}
		}
		spent := g.spendTime(def)
		g.applyConsequences(spent)
		res.Fired = append(res.Fired, spent...)
		g.noteTurn(def, len(res.Learned))
		return res
	}

	// Шаг 3: сборка SceneView.
	view := g.SceneView(in)

	// Шаг 4: бросок в системе правил.
	resolution := g.Rules.Resolve(in, view, g.Dice)

	// Шаг 5: применение.
	out := TurnResult{Res: &resolution, Costs: resolution.Costs, FlavourKey: g.flavourKeyFor(in, holder, found)}
	g.applyMutations(resolution.Mutations)
	out.Fired = g.executeCosts(resolution.Costs, in)
	g.applyConsequences(out.Fired)

	for _, c := range resolution.Costs {
		switch c {
		case CostFalseLead:
			out.FalseLead = true
		case CostHalfEffect:
			out.HalfEffect = true
		}
	}

	if found && resolution.Class >= OutcomeSuccess {
		if g.learn(holder.FactID, holder.HolderID) {
			out.Learned = append(out.Learned, Learned{holder.FactID, holder.HolderID})
			out.SpokenBy = g.spokenBy(holder.HolderID)
			g.applyUnlocksFor(holder.FactID)
		}
	}
	// Применяется только то, что сработало ИМЕННО СЕЙЧАС: HostileTo не
	// идемпотентен, и повторный проход по уже применённому списку удвоил бы
	// сдвиг расположения молча.
	spent := g.spendTime(def)
	g.applyConsequences(spent)
	out.Fired = append(out.Fired, spent...)
	g.noteTurn(def, len(out.Learned))
	return out
}

func (g *Game) validate(in Intent, def VerbDef) (TurnResult, bool) {
	if in.Args.Target != "" && !g.isProp(in.Args.Target) {
		e, ok := g.DB.Entities[in.Args.Target]
		if !ok {
			return refuse("there is no such entity in the case"), true
		}
		if e.Node != g.Node {
			return refuse("that is not in the current location"), true
		}
	}
	if in.Args.Node != "" && !g.KnowsPlace(in.Args.Node) {
		return refuse("you do not know where that is"), true
	}
	for _, f := range in.Args.Facts {
		if !g.K.Knows(f) {
			return refuse("the party does not know this fact"), true
		}
	}
	if in.Args.Topic != "" {
		holder, held := g.holderFor(in)
		// Отсутствие держателя — НЕ отказ: человек просто не знает, и сказать
		// ему об этом — обычный ход разговора. Раньше здесь стояла стена, и
		// живой плейтест бился в неё десятками ходов подряд.
		//
		// Бросок при этом остаётся (его делает Apply): отсутствие броска метило
		// бы незнающих — та же логика, по которой осмотр инертной детали
		// бросает кость наравне с настоящей целью.
		//
		// Банк тем строится из party_knowledge: спросить о неизвестном нельзя —
		// кроме mandatory-фактов, которые выдаются независимо от того, знает
		// ли парти об их существовании заранее.
		if !g.K.Knows(in.Args.Topic) && !(held && holder.Mandatory) {
			return refuse("the party knows nothing about this — there is nothing to ask about"), true
		}
	}
	return TurnResult{}, false
}

// spokenBy — кто из держателей вправе произнести факт вслух. Человек в этой же
// сцене; вещь и отсутствующий молчат.
//
// Отсутствующий молчит не из вредности: факт от него законен (его мог назвать
// кто угодно, кто держит ту же строку), но реплика из пустого места читается
// как голос ниоткуда.
func (g *Game) spokenBy(id store.EntityID) store.EntityID {
	if g.IsActor(id) {
		return ""
	}
	e, ok := g.DB.Entities[id]
	if !ok || e.Kind != store.EntityNPC || e.Node != g.Node {
		return ""
	}
	return id
}

// holderFor находит держателя, который может выдать запрошенный факт именно
// этим глаголом при выполненных требованиях.
//
// Если тема задана (question/ask_about/cross_reference), путь topic-driven
// не меняется: это единственная защита от угадывания — спросить можно
// только о том, что уже в party_knowledge (проверяется в validate).
//
// Если темы нет (examine/search/stake_out/tail), глагол не спрашивает о
// заранее известном — он ОБНАРУЖИВАЕТ факты у цели: перебираются все holders
// в базе, чей HolderID совпадает с целью, и берётся первый, для которого
// разрешён глагол, выполнены requires, снят латентный запрет и факт ещё не
// известен парти. Порядок перебора детерминирован (сортировка по FactID),
// поэтому повторные examine выдают факты в стабильной, предсказуемой
// последовательности.
func (g *Game) holderFor(in Intent) (store.FactHolder, bool) {
	if in.Args.Topic != "" {
		for _, h := range g.DB.HoldersOf(in.Args.Topic) {
			if h.HolderID != in.Args.Target {
				continue
			}
			if !gateAllows(h.Gate, in.Verb) {
				continue
			}
			if !g.requirementsMet(h.Gate) {
				continue
			}
			if !g.itemsPresented(h) {
				continue
			}
			if h.Latent && !g.Unlocked("topic", string(h.FactID)) {
				continue
			}
			return h, true
		}
		return store.FactHolder{}, false
	}

	if in.Args.Target == "" {
		return store.FactHolder{}, false
	}

	factIDs := make([]store.FactID, 0, len(g.DB.Holders))
	for fid := range g.DB.Holders {
		factIDs = append(factIDs, fid)
	}
	sort.Slice(factIDs, func(i, j int) bool { return factIDs[i] < factIDs[j] })

	for _, fid := range factIDs {
		for _, h := range g.DB.Holders[fid] {
			if h.HolderID != in.Args.Target {
				continue
			}
			if !gateAllows(h.Gate, in.Verb) {
				continue
			}
			if !g.requirementsMet(h.Gate) {
				continue
			}
			if !g.itemsPresented(h) {
				continue
			}
			if h.Latent && !g.Unlocked("topic", string(h.FactID)) {
				continue
			}
			if g.K.Knows(h.FactID) {
				continue
			}
			return h, true
		}
	}
	return store.FactHolder{}, false
}

func gateAllows(gate store.Gate, v Verb) bool {
	for _, gv := range gate.Verbs {
		if Verb(gv) == v {
			return true
		}
	}
	return false
}

func (g *Game) requirementsMet(gate store.Gate) bool {
	return gate.Requires.Satisfied(func(f store.FactID) bool { return g.K.Knows(f) })
}

// itemsPresented — предъявлены ли этому держателю все предметы, которых требует
// гейт. Проверяется предъявление, а не владение: показать бумагу — видимое
// действие с реакцией, а бумага в кармане открывала бы двери молча.
func (g *Game) itemsPresented(h store.FactHolder) bool {
	for _, id := range h.Gate.RequiresItems {
		if !g.D.Presented(h.HolderID, id) {
			return false
		}
	}
	return true
}

// SceneView собирает срез сцены для правил. Здесь нет и не может быть графа
// фактов и truth: типа SceneView для них просто нет полей.
func (g *Game) SceneView(in Intent) SceneView {
	ch := g.DB.Characters[g.Actor]
	view := SceneView{
		Node:       g.Node,
		NodeTags:   g.nodeTags(g.Node),
		Allies:     1,
		Foes:       g.hostileCount(),
		Undetected: !g.Detected,
		ActorTier:  1,
		TargetTier: 1,
	}
	if ch != nil {
		view.Harm, view.Grit, view.Sheet = ch.Harm, ch.Grit, ch.Sheet
	}
	if g.tool != "" && g.toolNode == g.Node {
		view.Tools = []string{string(g.tool)}
	}
	if h, ok := g.holderFor(in); ok {
		view.GateThreshold = h.Gate.Threshold
	}
	// TargetAC — класс доспеха цели attack-резолва. Ставится из сущности:
	// без этого dnd5e.resolveAttack всегда бил бы по AC=0, и бой на Apply
	// не отличался бы от гарантированного попадания.
	if e, ok := g.DB.Entities[in.Args.Target]; ok {
		view.TargetAC = e.AC
	}
	view.Opposed = g.opposes(in.Args.Target)
	// Exposed остаётся false: состояния, выражающего беспомощность цели
	// (оглушена, связана, не защищается), в M1a ещё нет — боя нет. Канал
	// заведён здесь, чтобы, когда такое состояние появится, порог читал его
	// из состояния, а не из прозы Мастера.
	return view
}

// opposes сообщает, есть ли у цели воля и намерение мешать. Воля — свойство
// сущности: у пропа, записи и отсутствующего её нет по типу, а не по
// расположению. Соседи по узлу сюда не входят: численное превосходство уже
// учтено ситуативным слагаемым, и второй раз считать его нельзя.
func (g *Game) opposes(target store.EntityID) bool {
	if target == "" {
		return false
	}
	e, ok := g.DB.Entities[target]
	if !ok || e.Kind != store.EntityNPC || e.Node != g.Node {
		return false
	}
	return g.D.Disposition(target) <= hostileDisposition
}

// isProp сообщает, что цель — инертная деталь текущего узла. Проп законная
// цель любой пробы и никогда не держит факта: холдера у него нет по типу.
func (g *Game) isProp(target store.EntityID) bool {
	_, ok := g.DB.PropAt(g.Node, store.PropID(target))
	return ok
}

// spendTime списывает игровое время у глаголов, которые его тратят по своей
// природе. Отказ сюда не доходит: ход не состоялся, значит и время не ушло.
// Свободные пробы не помечены и остаются бесплатными всегда — игра,
// наказывающая за то, что игрок смотрит по сторонам, измеряет не то.
func (g *Game) spendTime(def VerbDef) []store.Consequence {
	if !def.Spends {
		return nil
	}
	return g.C.TickAll(1)
}

func (g *Game) nodeTags(n store.NodeID) []string {
	return g.DB.Locations[n].Tags
}

// hostileDisposition — расположение, с которого сущность считается
// враждебной. Одно место правды: и подсчёт противников, и признак
// противодействия обязаны проводить границу по одной черте.
const hostileDisposition = -2

func (g *Game) hostileCount() int {
	n := 0
	for _, e := range g.DB.EntitiesAt(g.Node) {
		if g.D.Disposition(e.ID) <= hostileDisposition {
			n++
		}
	}
	return n
}

// flavourKeyFor выбирает ключ флейвора для результата хода. Если держатель
// найден и участвует в выдаче факта, ключ строится из фактического
// держателя и факта — так у каждого выданного факта своя проза, даже когда
// глагол не задавал тему явно (examine/search/stake_out/tail). Если
// держателя нет (look, move_zone, theorize и т.п.), используется прежний
// откат на verb.target/verb.node.
func (g *Game) flavourKeyFor(in Intent, holder store.FactHolder, found bool) string {
	verb := string(in.Verb)
	// У пропа один текст на все пробы. Так и задумано: проп инертен, и разная
	// проза на look и examine намекала бы, что в нём что-то есть.
	if g.isProp(in.Args.Target) {
		return "prop." + string(in.Args.Target)
	}
	if found {
		return g.resolveFlavour(
			verb+"."+string(holder.HolderID)+"."+string(holder.FactID),
			verb+"."+string(holder.FactID),
			verb+"."+string(holder.HolderID),
			verb,
		)
	}
	return g.flavourKey(in)
}

// flavourKey подбирает ключ по цепочке от частного к общему. Общий ключ на
// глагол позволяет написать текст для talk_to один раз, а не на каждую пару
// глагол-сущность: soft-глаголы фактов не выдают, и частная проза им нужна
// не всегда. Без цепочки такой глагол показывал игроку [ключ].
func (g *Game) flavourKey(in Intent) string {
	verb := string(in.Verb)
	switch {
	case in.Args.Topic != "":
		return g.resolveFlavour(
			verb+"."+string(in.Args.Target)+"."+string(in.Args.Topic),
			verb+"."+string(in.Args.Topic),
			verb+"."+string(in.Args.Target),
			verb,
		)
	case in.Args.Target != "":
		return g.resolveFlavour(verb+"."+string(in.Args.Target), verb)
	case in.Args.Node != "":
		// Цель перемещения важнее места, откуда уходят.
		return g.resolveFlavour(verb+"."+string(in.Args.Node), verb+"."+string(g.Node), verb)
	default:
		return g.resolveFlavour(verb+"."+string(g.Node), verb)
	}
}

// resolveFlavour возвращает первый ключ, для которого есть текст. Если текста
// нет ни для одного, возвращается САМЫЙ ЧАСТНЫЙ — тогда в выводе появляется
// именно тот [ключ], который автору дела и надо написать.
func (g *Game) resolveFlavour(candidates ...string) string {
	for _, k := range candidates {
		if _, ok := g.flavour[k]; ok {
			return k
		}
	}
	return candidates[0]
}

func refuse(msg string) TurnResult { return TurnResult{Refused: true, Refusal: msg} }
