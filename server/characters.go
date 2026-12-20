package server

import (
	"sync"

	"github.com/kliuchnikovv/dnd/store"
)

// StoredCharacter — персонаж из хранилища вместе с метаданными (имя, архетип,
// владелец). Для GET /characters: ядро хранит только лист, клиент — имя.
type StoredCharacter struct {
	Character *store.Character
	UserID    string
	Name      string
	Archetype string
}

// CharacterStore — хранилище персонажей уровня сервера. Две реализации:
// memCharacterStore (тесты, запуск без БД) и pgCharacterStore (прод).
type CharacterStore interface {
	// Save сохраняет лист персонажа (без имени/архетипа — для обратной совместимости).
	Save(c *store.Character)
	// SaveFull сохраняет персонажа с полными метаданными (имя, архетип, владелец).
	SaveFull(userID, name, archetype string, c *store.Character)
	ByID(id string) (*store.Character, bool)
	// ByUser возвращает всех персонажей пользователя с метаданными.
	ByUser(userID string) []StoredCharacter
	// OwnedBy возвращает персонажа с метаданными, только если он принадлежит
	// указанному владельцу. Владелец — part of the resource: чужим персонажем
	// (или персонажем сессии без владельца) читать нельзя.
	OwnedBy(id, userID string) (StoredCharacter, bool)
}

// memCharacterStore — in-memory реализация (тесты, локальный запуск без БД).
type memCharacterStore struct {
	mu      sync.Mutex
	byID    map[string]*store.Character
	meta    map[string]StoredCharacter
	perUser map[string][]string // userID → []characterID
}

// NewCharacterStore — пустое in-memory хранилище персонажей.
func NewCharacterStore() CharacterStore {
	return &memCharacterStore{
		byID:    make(map[string]*store.Character),
		meta:    make(map[string]StoredCharacter),
		perUser: make(map[string][]string),
	}
}

func (cs *memCharacterStore) Save(c *store.Character) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.byID[string(c.ID)] = c
}

func (cs *memCharacterStore) SaveFull(userID, name, archetype string, c *store.Character) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.byID[string(c.ID)] = c
	cs.meta[string(c.ID)] = StoredCharacter{Character: c, UserID: userID, Name: name, Archetype: archetype}
	if userID != "" {
		cs.perUser[userID] = append(cs.perUser[userID], string(c.ID))
	}
}

func (cs *memCharacterStore) ByID(id string) (*store.Character, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	c, ok := cs.byID[id]
	return c, ok
}

func (cs *memCharacterStore) ByUser(userID string) []StoredCharacter {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	ids := cs.perUser[userID]
	out := make([]StoredCharacter, 0, len(ids))
	for _, id := range ids {
		if sc, ok := cs.meta[id]; ok {
			out = append(out, sc)
		}
	}
	return out
}

// OwnedBy — персонаж с метаданными, если он принадлежит владельцу.
//
// Владелец сверяется строго: персонаж без владельца (userID == "") не
// принадлежит никому, даже анонимному читателю. Иначе анонимный режим
// прочитал бы чужой персонаж.
func (cs *memCharacterStore) OwnedBy(id, userID string) (StoredCharacter, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	sc, ok := cs.meta[id]
	if !ok {
		return StoredCharacter{}, false
	}
	if sc.UserID == "" || userID == "" || sc.UserID != userID {
		return StoredCharacter{}, false
	}
	return sc, true
}
