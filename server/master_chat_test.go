package server

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
)

// readUntilOp читает кадры до кадра с указанной операцией и возвращает его.
// Кадры, пришедшие раньше, пропускаются.
func readUntilOp(t *testing.T, ctx context.Context, conn *websocket.Conn, op string) Frame {
	t.Helper()
	for {
		var f Frame
		if err := wsjson.Read(ctx, conn, &f); err != nil {
			t.Fatalf("read: %v", err)
		}
		if f.Op == op {
			return f
		}
	}
}

// masterDial поднимает httptest-сервер и подключается к каналу master.
// Канал отдельный от игрового chat: у него своя история и своя очередь кадров.
func masterDial(t *testing.T, srv *Server, chatID, token string) (*websocket.Conn, func()) {
	t.Helper()
	hs := httptest.NewServer(srv.Handler())
	url := "ws" + strings.TrimPrefix(hs.URL, "http") +
		"/chat/ws?token=" + token + "&chat_id=" + chatID + "&channel=" + ChannelMaster
	conn, _, err := websocket.Dial(context.Background(), url, nil)
	if err != nil {
		hs.Close()
		t.Fatalf("dial master: %v", err)
	}
	return conn, func() {
		conn.Close(websocket.StatusNormalClosure, "")
		hs.Close()
	}
}

// Мастер отвечает стримом: start (meta) → message (data) → done (meta).
func TestMasterChatStreamsReply(t *testing.T) {
	m := narratorManager(t, "На пристани пахнет солью и рыбой.")
	srv := New(m)
	id, err := m.Create("harbour", 1, "test-user")
	if err != nil {
		t.Fatal(err)
	}
	conn, done := masterDial(t, srv, id, "dev")
	defer done()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = wsjson.Write(ctx, conn, Frame{
		ID: 1, ChatID: id, Channel: ChannelMaster, Kind: KindData, Op: OpMessage,
		Payload: json.RawMessage(`{"text":"что видно на пристани?"}`),
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	var roles []string
	var text strings.Builder
	var sawStart, sawDone bool
	for {
		var f Frame
		if err := wsjson.Read(ctx, conn, &f); err != nil {
			t.Fatalf("read: %v", err)
		}
		if f.Channel != ChannelMaster {
			t.Fatalf("кадр в чужом канале: %q", f.Channel)
		}
		switch f.Op {
		case OpStart:
			sawStart = true
			var ps proseStart
			_ = json.Unmarshal(f.Payload, &ps)
			roles = append(roles, ps.Role)
		case OpMessage:
			var td textDelta
			_ = json.Unmarshal(f.Payload, &td)
			text.WriteString(td.Delta)
		case OpDone:
			sawDone = true
		}
		if sawDone {
			break
		}
	}
	if !sawStart {
		t.Fatal("нет кадра start — клиент не поднимет лоадер")
	}
	if len(roles) != 1 || roles[0] != RoleGM {
		t.Fatalf("роли start = %v, ждали [%s]", roles, RoleGM)
	}
	if !strings.Contains(text.String(), "рыбой") {
		t.Fatalf("текст ответа = %q, ждали прозу Мастера", text.String())
	}
}

// Пустое сообщение и сообщение длиннее лимита (2000 символов) не должны
// доходить до Мастера: сервер молча игнорирует их (continue), не рвёт сокет.
func TestMasterChatRejectsEmptyAndOversized(t *testing.T) {
	m := narratorManager(t, "ответ")
	srv := New(m)
	id, _ := m.Create("harbour", 1, "test-user")
	conn, done := masterDial(t, srv, id, "dev")
	defer done()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Пустое.
	if err := wsjson.Write(ctx, conn, Frame{
		ID: 1, ChatID: id, Channel: ChannelMaster, Kind: KindData, Op: OpMessage,
		Payload: json.RawMessage(`{"text":"   "}`),
	}); err != nil {
		t.Fatalf("write: %v", err)
	}
	// Слишком длинное (2001 символ).
	long, _ := json.Marshal(inputPayload{Text: strings.Repeat("я", 2001)})
	if err := wsjson.Write(ctx, conn, Frame{
		ID: 2, ChatID: id, Channel: ChannelMaster, Kind: KindData, Op: OpMessage,
		Payload: long,
	}); err != nil {
		t.Fatalf("write: %v", err)
	}
	// Сокет должен остаться живым: ping → pong.
	if err := wsjson.Write(ctx, conn, Frame{
		ID: 3, ChatID: id, Channel: ChannelMaster, Kind: KindSignal, Op: OpPing,
	}); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	for {
		var f Frame
		if err := wsjson.Read(ctx, conn, &f); err != nil {
			t.Fatalf("после отклонённых сообщений сокет должен работать: %v", err)
		}
		if f.Op == OpPing {
			return
		}
	}
}

// Мастер должен знать, где стоит игрок: сцена (место и окружение) обязана
// попасть в запрос. Без неё прямой чат отвечает про место, которого на карте
// нет (см. masterContext).
func TestMasterChatKnowsTheScene(t *testing.T) {
	f := llm.NewFake("fake", true).ReplyWith(func(r llm.Request) string {
		return "на пристани"
	})
	gw := llm.NewGateway(
		llm.NewRouter().Route(llm.RoleNarrator, llm.Target{Provider: f, Model: "claude-haiku-4-5"}),
		llm.NewLedger(llm.Caps{}))
	m := NewManager(casesRoot).WithNarrator(master.New(gw))
	srv := New(m)
	id, _ := m.Create("harbour", 1, "test-user")
	conn, done := masterDial(t, srv, id, "dev")
	defer done()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, conn, Frame{
		ID: 1, ChatID: id, Channel: ChannelMaster, Kind: KindData, Op: OpMessage,
		Payload: json.RawMessage(`{"text":"где я?"}`),
	}); err != nil {
		t.Fatalf("write: %v", err)
	}
	readUntilOp(t, ctx, conn, OpDone)

	if len(f.Calls()) == 0 {
		t.Fatal("Мастеру не ушёл запрос")
	}
	// Последний вызов — тот, что относится к прямой беседе (перед ним мог
	// быть вступительный брифинг при рождении сессии).
	got := f.Calls()[len(f.Calls())-1].Input
	if !strings.Contains(got, "Scene:") {
		t.Fatalf("в запросе Мастеру нет блока сцены:\n%s", got)
	}
	if !strings.Contains(got, "Place:") {
		t.Fatalf("в запросе Мастеру нет места:\n%s", got)
	}
}

// Канал master отдаёт 404 для сессии, которой нет: рукопожатие WS не проходит.
func TestMasterChatUnknownSession404(t *testing.T) {
	m := narratorManager(t, "ответ")
	srv := New(m)

	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	url := "ws" + strings.TrimPrefix(hs.URL, "http") +
		"/chat/ws?token=dev&chat_id=no-such-chat&channel=" + ChannelMaster
	_, resp, err := websocket.Dial(context.Background(), url, nil)
	if err == nil {
		t.Fatal("рукопожатие для несуществующей сессии не должно проходить")
	}
	if resp == nil || resp.StatusCode != 404 {
		t.Fatalf("статус = %v, ждали 404", resp)
	}
}

// Бюджет на пользователя применяется к мастер-чату: когда дневной лимит
// исчерпан, канал отдаёт error-кадр, а не текст. Это главное обещание
// коммита «enforce per-user LLM budget ... in master chat» — без UserID в
// llm.Request лимит считался бы в ничей счёт и не срабатывал бы.
func TestMasterChatEnforcesPerUserBudget(t *testing.T) {
	// Цена фиксирована: 1 микро за токен, чтобы лимит считался предсказуемо.
	llm.SetPrice("budget-model", llm.Price{InputMicroPerMTok: 1_000_000, OutputMicroPerMTok: 1_000_000})
	// Ответ из одного слова — цена за ответ фиксирована и предсказуема.
	f := llm.NewFake("fake", true).ReplyWith(func(llm.Request) string { return "ок" })
	gw := llm.NewGateway(
		llm.NewRouter().Route(llm.RoleNarrator, llm.Target{Provider: f, Model: "budget-model"}),
		llm.NewLedger(llm.Caps{PerUserDailyMicro: 1}))
	m := NewManager(casesRoot).WithNarrator(master.New(gw))
	srv := New(m)
	id, _ := m.Create("harbour", 1, "test-user")
	conn, done := masterDial(t, srv, id, "dev")
	defer done()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ask := func(n int) {
		if err := wsjson.Write(ctx, conn, Frame{
			ID: n, ChatID: id, Channel: ChannelMaster, Kind: KindData, Op: OpMessage,
			Payload: json.RawMessage(`{"text":"вопрос?"}`),
		}); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	// Первый запрос уходит в Мастера и укладывается в лимит.
	ask(1)
	f1 := readUntilOp(t, ctx, conn, OpDone)
	if f1.Kind == KindError {
		t.Fatalf("первый запрос не должен упираться в лимит: %+v", f1)
	}
	// Второй — уже за лимитом: error-кадр вместо прозы. Сервер шлёт ошибку
	// без кадра done: done означал бы «прозы будет», а её не будет.
	ask(2)
	var errFrame Frame
	for {
		var f Frame
		if err := wsjson.Read(ctx, conn, &f); err != nil {
			t.Fatalf("read: %v", err)
		}
		if f.Kind == KindError {
			errFrame = f
			break
		}
	}
	if errFrame.Error == nil {
		t.Fatalf("error-кадр без текста ошибки: %+v", errFrame)
	}
}
