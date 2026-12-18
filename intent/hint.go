package intent

import (
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/scope"
	"github.com/kliuchnikovv/dnd/store"
)

type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SceneHint — всё, что парсер знает о мире, и его read scope целиком
// (llm.Capabilities[llm.RoleIntentParser].Reads): сцена, party_knowledge,
// носимое. Строится ИСКЛЮЧИТЕЛЬНО из того,
// что игрок и так видит: сущности текущего узла, темы из банка знаний парти,
// открытые смежные узлы. Правды дела здесь нет и быть не может — как и в
// SceneView, который получает система правил.
type SceneHint struct {
	Node      string  `json:"node"`
	NodeName  string  `json:"node_name"`
	Entities  []Named `json:"entities"`
	Topics    []Named `json:"topics"`
	Reachable []Named `json:"reachable"`
	// Props — интерактивные детали узла. Целями движок их считает с самого
	// начала («осмотреть бочки» — законный ход), но в подсказке их не было, и
	// свободный текст о них не знал: живой игрок первым же ходом получил
	// «никаких бочек здесь не видно» при бочках в списке над строкой ввода.
	//
	// Отдельно от Entities, потому что разница несущая: к людям обращаются, к
	// пропам нет. Адресата социального хода подставлять из бочек нельзя.
	Props []Named `json:"props"`
	// Tools — пропы текущего узла, которыми можно воспользоваться. Без них
	// use_item — тупик: обязательный аргумент есть, а взять его негде, и игра
	// спрашивает «чем именно?», не имея ответа.
	Tools []Named `json:"tools"`
	// Carried — что парти несёт. Отдельно от Tools, и это не педантизм:
	// use_item резолвится только по пропам узла с меткой tool, поэтому
	// носимая бумага, влитая в Tools, вернула бы этот глагол в грамматику — и
	// модель уехала бы в бросок по пропу, которого в узле нет.
	Carried []Named `json:"carried"`
	// Talk — идущий разговор. Часть сцены: фраза игрока чаще всего продолжает
	// разговор, а не начинает ход с нуля.
	Talk Talk `json:"talk"`
}

// Talk — состояние разговора, в котором произнесена фраза.
//
// Без него разбор не понимает ответа на свой же вопрос: «достаю из кармана»
// после просьбы предъявить предписание читается как загадка, а «рукой» после
// вопроса «чем именно?» — как новое действие. Игрок при этом уверен, что
// продолжает один разговор, и он прав.
type Talk struct {
	// With — с кем идёт разговор.
	With store.EntityID `json:"with"`
	// Recent — последние круги, от старого к новому.
	Recent []store.Exchange `json:"recent"`
	// Pending — вопрос, который игре задала сама игра и на который сейчас
	// отвечает игрок.
	Pending string `json:"pending"`
}

// empty сообщает, что разговора нет и печатать в промпт нечего: пустая секция
// это шум, за который платят токенами каждый ход.
func (t Talk) empty() bool {
	return t.With == "" && len(t.Recent) == 0 && strings.TrimSpace(t.Pending) == ""
}

// render — разговор в виде, который уходит в промпт.
func (t Talk) render() string {
	if t.empty() {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nA conversation is underway")
	if t.With != "" {
		b.WriteString(" with " + string(t.With))
	}
	b.WriteString(":\n")
	for _, e := range t.Recent {
		if e.Player != "" {
			b.WriteString("  player: " + e.Player + "\n")
		}
		if e.Reply != "" {
			b.WriteString("  them: " + e.Reply + "\n")
		}
	}
	if q := strings.TrimSpace(t.Pending); q != "" {
		b.WriteString("You asked the player: " + q + "\n" +
			"The phrase below answers that question and does not start a new action. " +
			"If the answer still fits no verb — unsupported, not clarify " +
			"with the same question: asking the same thing twice means looping the game.\n")
	}
	return b.String()
}

// BuildHint собирает подсказку из игры. Единственный источник тем —
// TopicBank, то есть party_knowledge: защита от угадывания сохраняется на
// входе, а не только при резолве.
func BuildHint(g *core.Game) SceneHint {
	h := SceneHint{Node: string(g.Node), NodeName: g.DB.Locations[g.Node].Name}
	for _, e := range g.DB.EntitiesAt(g.Node) {
		if g.IsActor(e.ID) {
			continue
		}
		h.Entities = append(h.Entities, Named{string(e.ID), e.Name})
	}
	for _, f := range g.K.TopicBank() {
		h.Topics = append(h.Topics, Named{string(f), g.DB.Facts[f].Key})
	}
	for _, n := range g.ReachableNodes() {
		h.Reachable = append(h.Reachable, Named{string(n), g.DB.Locations[n].Name})
	}
	// Инструмент — вещь вида tool: проп этого узла или носимый предмет. Ровно
	// то, что примет движок: разойдись эти списки, игрок «применял» бы бочки.
	for _, p := range g.DB.Props[g.Node] {
		h.Props = append(h.Props, Named{string(p.ID), p.Name})
		if p.Kind == store.ToolKind {
			h.Tools = append(h.Tools, Named{string(p.ID), p.Name})
		}
	}
	for _, item := range g.Carried() {
		if item.Kind == store.ToolKind {
			h.Tools = append(h.Tools, Named{string(item.ID), item.Name})
		}
	}
	sort.Slice(h.Tools, func(i, j int) bool { return h.Tools[i].ID < h.Tools[j].ID })
	// Инвентарь читается из ядра в стабильном порядке — подсказка обязана
	// собираться одинаково, иначе кэш префикса у провайдера обнуляется каждый
	// ход.
	for _, item := range g.Carried() {
		h.Carried = append(h.Carried, Named{string(item.ID), item.Name})
	}
	sort.Slice(h.Entities, func(i, j int) bool { return h.Entities[i].ID < h.Entities[j].ID })
	sort.Slice(h.Props, func(i, j int) bool { return h.Props[i].ID < h.Props[j].ID })
	return h
}

// hasEntity — есть ли такая цель в сцене. Люди и пропы вместе: целью бывает и
// то и другое, и проверка допустимости об этом обязана знать.
func (h SceneHint) hasEntity(id string) bool {
	return contains(h.Entities, id) || contains(h.Props, id)
}

// targets — всё, на что можно указать: люди и детали узла.
func (h SceneHint) targets() []Named {
	out := make([]Named, 0, len(h.Entities)+len(h.Props))
	out = append(out, h.Entities...)
	return append(out, h.Props...)
}
func (h SceneHint) hasTopic(id string) bool { return contains(h.Topics, id) }
func (h SceneHint) hasNode(id string) bool  { return contains(h.Reachable, id) }

func contains(list []Named, id string) bool {
	for _, n := range list {
		if n.ID == id {
			return true
		}
	}
	return false
}

// Render — подсказка в виде, который уходит в промпт. Компактно и стабильно:
// нестабильный порядок обнулял бы кэш префикса.
//
// Каждая секция помечена своим скоупом и отдаётся только если
// llm.Capabilities[llm.RoleIntentParser].Reads его разрешает. Раньше это
// было дисциплиной: секции перечислялись по памяти, и секция, добавленная
// без спроса, попадала в промпт роли, которой она не полагалась.
//
// Правды дела здесь нет и быть не может: для неё нет скоупа.
func (h SceneHint) Render() string {
	var b strings.Builder
	role := llm.RoleIntentParser

	section := func(s llm.ReadScope, header string, lines []string) {
		if !scope.Has(role, s) {
			return
		}
		b.WriteString(header)
		for _, l := range lines {
			b.WriteString(l)
		}
	}

	section(llm.ReadScenePublic, "Node: "+h.Node+" ("+h.NodeName+")\n", nil)
	section(llm.ReadScenePublic, "Present:\n", namedLines(h.Entities))
	if len(h.Topics) == 0 {
		section(llm.ReadPartyKnowledge, "Known topics: none\n", nil)
	} else {
		section(llm.ReadPartyKnowledge, "Known topics:\n", namedLines(h.Topics))
	}
	section(llm.ReadScenePublic, "Details of the place — they can be examined and searched:\n", namedLines(h.Props))
	// Заголовок был «Проходы» — со смежностью, отменённой этой веткой: список
	// теперь про знание места, а не про то, куда ведёт граф.
	section(llm.ReadScenePublic, "Known places:\n", namedLines(h.Reachable))
	section(llm.ReadCarriedItems, "Can be applied:\n", namedLines(h.Tools))
	section(llm.ReadCarriedItems, "Carried (this can be presented):\n", namedLines(h.Carried))
	b.WriteString(h.Talk.render())
	return b.String()
}

// namedLines — строки списка «id — имя», по одной на элемент.
func namedLines(items []Named) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, "  "+it.ID+" — "+it.Name+"\n")
	}
	return out
}
