package server

import (
	"context"

	"github.com/kliuchnikovv/dnd/cli"
	"github.com/kliuchnikovv/dnd/master"
)

// liveSession — общий контракт живой сессии для WS-слоя: и M1a (sessionRuntime),
// и виньетка (vignetteRuntime) его удовлетворяют, поэтому handleWS/readLoop
// работают против интерфейса, не зная, какой под ним движок. Методы совпадают с
// уже существующими у sessionRuntime — интерфейс лишь даёт им общее имя; сам
// sessionRuntime (server/runtime.go) не меняется.
type liveSession interface {
	attach() *subscriber
	unsubscribe(*subscriber)
	applyInput(ctx context.Context, frameID int, in inputPayload) (bool, string)
	stopProse()
	ChatID() string
	UserID() string
	nextOutID() int // берёт свой мьютекс сам
	// masterContext — мир для прямой беседы с Мастером и сам Мастер. Второй
	// результат false — сессия без Мастера (виньетка, сервер без LLM).
	masterContext() (master.World, *master.Master, bool)
}

// ── адаптеры sessionRuntime (M1a) под liveSession. Живут ЗДЕСЬ, а не в
//    runtime.go, чтобы измерительная поверхность M1a осталась побайтово равна
//    pivot (ADR-0009). Семантика ровно та же, что у существующих методов. ──

func (rt *sessionRuntime) ChatID() string { return rt.chatID }
func (rt *sessionRuntime) UserID() string { return rt.userID }
func (rt *sessionRuntime) nextOutID() int {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return rt.nextOutIDLocked()
}

func (rt *sessionRuntime) masterContext() (master.World, *master.Master, bool) {
	if rt.narrator == nil {
		return master.World{}, nil, false
	}
	rt.mu.Lock()
	setting := rt.game.Setting
	scene := cli.SceneOf(rt.game)
	rt.mu.Unlock()
	// Сцена обязательна: без неё Мастер в прямой беседе не знает, где стоит
	// игрок, и отвечает про место, которого на карте нет.
	return master.World{Setting: setting, Scene: scene}, rt.narrator, true
}

// ── адаптеры vignetteRuntime под liveSession. ──

func (rt *vignetteRuntime) ChatID() string { return rt.chatID }
func (rt *vignetteRuntime) UserID() string { return rt.userID }
func (rt *vignetteRuntime) nextOutID() int {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return rt.nextOutIDLocked()
}

// vignetteRuntime не имеет Мастера в MVP: мастер-канал вернёт 404.
func (rt *vignetteRuntime) masterContext() (master.World, *master.Master, bool) {
	return master.World{}, nil, false
}

// GetLive возвращает живую сессию любого трека по chat_id: сперва M1a-сессии,
// затем виньетка-сессии. Для WS-слоя, которому движок под сессией безразличен.
func (m *Manager) GetLive(chatID string) (liveSession, bool) {
	if rt, ok := m.Get(chatID); ok {
		return rt, true
	}
	if rt, ok := m.GetVignette(chatID); ok {
		return rt, true
	}
	return nil, false
}
