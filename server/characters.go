package server

import (
	"sync"

	"github.com/kliuchnikovv/dnd/store"
)

// CharacterStore — хранилище персонажей уровня сервера. Две реализации:
// memCharacterStore (тесты, запуск без БД) и pgCharacterStore (прод).
type CharacterStore interface {
	Save(c *store.Character)
	ByID(id string) (*store.Character, bool)
}

// memCharacterStore — in-memory реализация (тесты, локальный запуск без БД).
type memCharacterStore struct {
	mu   sync.Mutex
	byID map[string]*store.Character
}

// NewCharacterStore — пустое in-memory хранилище персонажей.
func NewCharacterStore() CharacterStore {
	return &memCharacterStore{byID: make(map[string]*store.Character)}
}

func (cs *memCharacterStore) Save(c *store.Character) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.byID[string(c.ID)] = c
}

func (cs *memCharacterStore) ByID(id string) (*store.Character, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	c, ok := cs.byID[id]
	return c, ok
}
