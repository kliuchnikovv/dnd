package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	_ "github.com/kliuchnikovv/dnd/core/scenarios/adventure"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
	_ "github.com/kliuchnikovv/dnd/rules/dnd5e"
	"github.com/kliuchnikovv/dnd/store"
)

// fakeInterp — детерминированный разбор свободного ввода для тестов ветвления
// interpretFreeLocked (реальный разбор — LLM, тестируется в пакете intent).
type fakeInterp struct {
	intent  *core.Intent
	reply   string
	probe   core.Probe
	clarify string
	err     error
}

func (f fakeInterp) InterpretChat(_ context.Context, _ string, _ store.EntityID, _ string) (*core.Intent, string, core.Probe, string, error) {
	return f.intent, f.reply, f.probe, f.clarify, f.err
}

// freeSession поднимает сессию с прозой и подставным разбором свободного ввода.
func freeSession(t *testing.T, fi chatInterpreter) (*sessionRuntime, string) {
	t.Helper()
	m := narratorManager(t, "проза")
	id, _ := m.Create("harbour", 1, "u")
	rt, _ := m.Get(id)
	waitOpeningDone(t, rt) // отделяем опенинг
	rt.mu.Lock()
	rt.interp = fi
	rt.mu.Unlock()
	return rt, id
}

func transcriptRoles(t *testing.T, rt *sessionRuntime, id string) []TranscriptEntry {
	t.Helper()
	e, _ := rt.store.Transcript(context.Background(), store.SessionID(id))
	return e
}

// Свободный текст, разобранный в интент → обычный ход: session_state + проза,
// эхо действия в ленте — сам текст игрока.
func TestFreeInputIntentApplies(t *testing.T) {
	rt, _ := freeSession(t, nil)
	// Берём валидный интент из показанного набора.
	rt.mu.Lock()
	valid := rt.game.Affordances(rt.spokenTo)[0].Intent
	rt.interp = fakeInterp{intent: &valid}
	rt.mu.Unlock()

	sub := rt.subscribe()
	ok, msg := rt.applyInput(context.Background(), 1, inputPayload{Text: "осмотреться внимательно"})
	if !ok {
		t.Fatalf("свободный ход не применился: %s", msg)
	}
	frames := collectUntilDone(t, sub)
	var sawState bool
	for _, f := range frames {
		if f.Op == OpSessionState {
			sawState = true
		}
	}
	if !sawState {
		t.Fatal("интент-ход не прислал session_state")
	}
	e := transcriptRoles(t, rt, rt.chatID)
	var echoed bool
	for _, x := range e {
		if x.Role == RolePlayer && x.Text == "осмотреться внимательно" {
			echoed = true
		}
	}
	if !echoed {
		t.Fatalf("эхо свободного действия не в ленте: %+v", e)
	}
}

// Свободный разговорный ход: в чат-UI реплика NPC самодостаточна — подводки
// Мастера (chat-reply) в ленте нет (см. 4368dbd «drop leadIn segment before
// NPC reply in chat UI»). В ленте [player, npc].
//
// Подводка остаётся параметром для CLI-пути, поэтому интерпретатор её всё
// ещё возвращает — в ленту она не попадает.
func TestFreeInputTalkReplyWithoutLeadIn(t *testing.T) {
	rt, id := freeSession(t, nil)
	rt.mu.Lock()
	talk := rt.game.Affordances(rt.spokenTo)[0].Intent // разговорный ход к NPC
	rt.interp = fakeInterp{intent: &talk, reply: "Вы поворачиваетесь к Берну."}
	rt.mu.Unlock()

	sub := rt.subscribe()
	rt.applyInput(context.Background(), 1, inputPayload{Text: "как дела?"})
	frames := collectUntilDone(t, sub)

	var roles []string
	for _, f := range frames {
		if f.Op == OpStart {
			var ps proseStart
			_ = json.Unmarshal(f.Payload, &ps)
			roles = append(roles, ps.Role)
		}
	}
	// Первый OpStart — лоадер перед разбором (роль gm, но это не проза);
	// значимый сегмент — реплика npc, и он последний по порядку.
	if n := len(roles); n < 1 || roles[n-1] != RoleNPC {
		t.Fatalf("ждали ...[npc] в OpStart, получили %v", roles)
	}
	// Сегментов прозы ровно один — реплика NPC. Подводки Мастера быть не
	// должно: она выглядела бы вторым, несвязанным ответом. (Первый gm в
	// списке — лоадер разбора, он не в ленту.)
	if n := len(roles); n < 2 || roles[n-2] != RoleGM {
		t.Fatalf("ждали лоадер+одну прозу, получили %v", roles)
	}
	e := transcriptRoles(t, rt, id)
	if n := len(e); n < 2 || e[n-2].Role != RolePlayer || e[n-1].Role != RoleNPC {
		t.Fatalf("лента = %+v, ждали ...[player, npc]", e)
	}
	if e[len(e)-1].Role != RoleNPC {
		t.Fatalf("последняя реплика не NPC: %+v", e[len(e)-1])
	}
}

// Свободный текст, не давший интента и не задевший цель → проба: мир отвечает
// прозой, ход не тратится (журнала нет), в ленте — эхо + отклик.
func TestFreeInputProbeNarrates(t *testing.T) {
	rt, id := freeSession(t, fakeInterp{probe: core.Probe{Text: "поковырять зыбкую пустоту"}})

	sub := rt.subscribe()
	ok, _ := rt.applyInput(context.Background(), 1, inputPayload{Text: "поковырять зыбкую пустоту"})
	if !ok {
		t.Fatal("проба должна пройти как валидный ввод")
	}
	collectUntilDone(t, sub)

	e := transcriptRoles(t, rt, id)
	if n := len(e); n < 2 || e[n-2].Role != RolePlayer || e[n-1].Role != RoleGM {
		t.Fatalf("проба не дала [player, gm] в ленте: %+v", e)
	}
	// Хода проба не тратит: команд в журнале нет.
	cmds, _ := rt.store.Commands(context.Background(), store.SessionID(id))
	if len(cmds) != 0 {
		t.Fatalf("проба записала команду в журнал (%d) — ход не должен тратиться", len(cmds))
	}
}

// Неоднозначный текст → уточнение: игроку идёт диегетическая проза (не служебный
// вопрос), подсказка интерпретатора держится во внутреннем pending, ход не
// состоялся (журнал пуст), в ленте — эхо игрока + прозаический отклик.
func TestFreeInputClarifyAsks(t *testing.T) {
	rt, id := freeSession(t, fakeInterp{clarify: "К кому вы обращаетесь?"})

	sub := rt.subscribe()
	rt.applyInput(context.Background(), 1, inputPayload{Text: "спросить"})
	frames := collectUntilDone(t, sub)

	var prose string
	for _, f := range frames {
		if f.Op == OpMessage && f.Kind == KindData {
			var d textDelta
			_ = json.Unmarshal(f.Payload, &d)
			prose += d.Delta
		}
	}
	if prose == "" {
		t.Fatal("уточнение не дало прозы игроку")
	}
	rt.mu.Lock()
	pending := rt.pending
	rt.mu.Unlock()
	if pending != "К кому вы обращаетесь?" {
		t.Fatalf("подсказка интерпретатора не легла во внутренний pending: %q", pending)
	}
	e := transcriptRoles(t, rt, id)
	if n := len(e); n < 2 || e[n-2].Role != RolePlayer || e[n-1].Role != RoleGM {
		t.Fatalf("уточнение не дало [player, gm] в ленте: %+v", e)
	}
	cmds, _ := rt.store.Commands(context.Background(), store.SessionID(id))
	if len(cmds) != 0 {
		t.Fatalf("уточнение записало команду — хода не было")
	}
}

// Сбой переводчика → error-кадр, лоадер снят (не молчим и не виснем).
func TestFreeInputErrorSurfaces(t *testing.T) {
	rt, _ := freeSession(t, fakeInterp{err: context.DeadlineExceeded})

	sub := rt.subscribe()
	rt.applyInput(context.Background(), 1, inputPayload{Text: "что-нибудь"})
	frames := drainReady(sub)

	var sawErr bool
	for _, f := range frames {
		if f.Kind == KindError {
			sawErr = true
		}
	}
	if !sawErr {
		t.Fatal("сбой переводчика не дал error-кадра")
	}
	rt.mu.Lock()
	narrating := rt.narrating
	rt.mu.Unlock()
	if narrating {
		t.Fatal("после ошибки лоадер завис (narrating не снят)")
	}
}

func lighthouseSession(t *testing.T, reply string) (*sessionRuntime, *llm.Fake) {
	t.Helper()
	f := llm.NewFake("fake", true).ReplyWith(func(llm.Request) string { return reply })
	gw := llm.NewGateway(
		llm.NewRouter().Route(llm.RoleNarrator, llm.Target{Provider: f, Model: "claude-haiku-4-5"}),
		llm.NewLedger(llm.Caps{}))
	m := NewManager(casesRoot).WithNarrator(master.New(gw))
	id, err := m.Create("lighthouse", 1, "u")
	if err != nil {
		t.Fatalf("create lighthouse: %v", err)
	}
	rt, _ := m.Get(id)
	waitOpeningDone(t, rt)
	return rt, f
}

func TestLighthouseExcludesActorAndLookUsesPlaceProse(t *testing.T) {
	rt, f := lighthouseSession(t, "Вокруг штормит причал.")
	snap := decodeView(t, rt.snapshotView())

	for _, w := range snap.Participants {
		if w.ID == "chr_kay" {
			t.Fatalf("игрок Кей не должен быть в участниках: %+v", snap.Participants)
		}
	}
	for _, opt := range snap.Options {
		if strings.Contains(opt.Token, "chr_kay") || strings.Contains(opt.Label, "Кей") {
			t.Fatalf("игрок Кей попал в опции: %+v", opt)
		}
	}

	look := core.Intent{Verb: "look"}
	rt.mu.Lock()
	rt.interp = fakeInterp{intent: &look}
	rt.mu.Unlock()

	sub := rt.subscribe()
	ok, msg := rt.applyInput(context.Background(), 1, inputPayload{Text: "осматриваюсь вокруг"})
	if !ok {
		t.Fatalf("look не применился: %s", msg)
	}
	frames := collectUntilDone(t, sub)

	var roles []string
	for _, fr := range frames {
		if fr.Op == OpStart {
			var ps proseStart
			_ = json.Unmarshal(fr.Payload, &ps)
			roles = append(roles, ps.Role)
		}
	}
	if len(roles) == 0 || roles[0] != RoleGM {
		t.Fatalf("ждали OpStart с role=gm, получили %v", roles)
	}
	calls := f.Calls()
	last := calls[len(calls)-1]
	if !strings.Contains(last.Input, "DESCRIPTION OF THE PLACE") {
		t.Fatalf("look не пошёл в KindPlace:\n%s", last.Input)
	}
	if !strings.Contains(last.Input, "осматриваюсь вокруг") {
		t.Fatalf("PlayerAction не дошёл до Мастера:\n%s", last.Input)
	}
}

func TestFreeInputRefusalFinishesWithOpDone(t *testing.T) {
	rt, _ := lighthouseSession(t, "Сюда пока не пройти.")
	bad := core.Intent{Verb: "move_zone", Args: core.Args{Node: "n_lantern"}}
	rt.mu.Lock()
	rt.interp = fakeInterp{intent: &bad}
	rt.mu.Unlock()

	sub := rt.subscribe()
	ok, _ := rt.applyInput(context.Background(), 1, inputPayload{Text: "иду в комнату фонаря"})
	if !ok {
		t.Fatal("свободный ввод с отказом не должен рвать сокет")
	}
	frames := collectUntilDone(t, sub)

	var text string
	for _, fr := range frames {
		if fr.Op == OpMessage && fr.Kind == KindData {
			var d textDelta
			_ = json.Unmarshal(fr.Payload, &d)
			text += d.Delta
		}
	}
	if strings.TrimSpace(text) == "" {
		t.Fatal("отказ ядра не дал текста игроку")
	}
	rt.mu.Lock()
	narrating := rt.narrating
	rt.mu.Unlock()
	if narrating {
		t.Fatal("после отказа лоадер завис (narrating не снят)")
	}
}

func TestNPCReplyRecordsDossierMemory(t *testing.T) {
	rt, f := lighthouseSession(t, "Море шумит, ключ не отдам за просто так.")
	talk := core.Intent{Verb: "talk_to", Args: core.Args{Target: "e_fisher"}}
	rt.mu.Lock()
	rt.interp = fakeInterp{intent: &talk}
	rt.mu.Unlock()

	sub := rt.subscribe()
	rt.applyInput(context.Background(), 1, inputPayload{Text: "что слышно про маяк?"})
	collectUntilDone(t, sub)

	rt.mu.Lock()
	recent := rt.game.D.Recent("e_fisher")
	spokenTo := rt.spokenTo
	rt.mu.Unlock()
	if spokenTo != "e_fisher" {
		t.Fatalf("spokenTo = %q, want e_fisher", spokenTo)
	}
	if len(recent) != 1 || recent[0].Player != "что слышно про маяк?" || !strings.Contains(recent[0].Reply, "ключ не отдам") {
		t.Fatalf("память диалога не записалась в досье: %+v", recent)
	}

	// Второй ход: карточка спикера в промпте Мастера видит прошлую реплику.
	ask := core.Intent{Verb: "ask_about", Args: core.Args{Target: "e_fisher"}}
	rt.mu.Lock()
	rt.interp = fakeInterp{intent: &ask}
	rt.mu.Unlock()
	sub2 := rt.subscribe()
	rt.applyInput(context.Background(), 2, inputPayload{Text: "а про Талана знаешь?"})
	collectUntilDone(t, sub2)

	calls := f.Calls()
	last := calls[len(calls)-1]
	if !strings.Contains(last.Input, "что слышно про маяк?") {
		t.Fatalf("второй ход не получил историю разговора из D.Recent:\n%s", last.Input)
	}
}
