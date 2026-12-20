package server

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/kliuchnikovv/dnd/store"
)

// pgCharacterStoreForTest подключается к Postgres из DATABASE_URL и создаёт
// стор персонажей на том же DSN. Без него интеграция пропускается.
func pgCharacterStoreForTest(t *testing.T) CharacterStore {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL не задан — пропускаем интеграцию Postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cs, err := NewPgCharacterStoreFromStore(ctx, dsn)
	if err != nil {
		t.Fatalf("подключение character store к Postgres: %v", err)
	}
	return cs
}

// Персонаж, сохранённый в Postgres, переживает переподключение: новый стор на
// том же DSN видит того же персонажа с тем же именем и архетипом. Это ровно
// то обещание, ради которого в Railway поднят Postgres: после рестарта инстанса
// герой не исчезает.
func TestPgCharacterStoreSurvivesReconnect(t *testing.T) {
	st := pgStoreForTest(t)
	defer st.Close(context.Background())
	cs := pgCharacterStoreForTest(t)
	userID := "pg-user-" + randToken()
	// Пользователь должен существовать: на characters.user_id стоит внешний
	// ключ на users(id), а строка пользователя создаётся при входе.
	if err := st.UpsertUser(context.Background(), UserRecord{ID: userID, Email: userID + "@test.local"}); err != nil {
		t.Fatalf("создание пользователя: %v", err)
	}
	ch := &store.Character{
		ID:      store.CharacterID("pg-char-" + randToken()),
		Ruleset: "dnd5e",
		Sheet:   []byte(`{"hp":10}`),
		Harm:    1,
		Grit:    2,
	}
	cs.SaveFull(userID, "Берн", "guard", ch)

	// Новый стор на том же DSN — как после рестарта процесса.
	dsn := os.Getenv("DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cs2, err := NewPgCharacterStoreFromStore(ctx, dsn)
	if err != nil {
		t.Fatalf("повторное подключение: %v", err)
	}

	found := false
	for _, sc := range cs2.ByUser(userID) {
		if sc.Character.ID == ch.ID {
			found = true
			if sc.Name != "Берн" {
				t.Fatalf("имя = %q, ждали %q", sc.Name, "Берн")
			}
			if sc.Archetype != "guard" {
				t.Fatalf("архетип = %q, ждали %q", sc.Archetype, "guard")
			}
			if sc.Character.Ruleset != "dnd5e" {
				t.Fatalf("ruleset = %q, ждали %q", sc.Character.Ruleset, "dnd5e")
			}
			// JSONB нормализует пробелы — сравниваем по смыслу.
			if got := string(sc.Character.Sheet); got != `{"hp": 10}` && got != `{"hp":10}` {
				t.Fatalf("лист = %q", got)
			}
			if sc.Character.Harm != 1 || sc.Character.Grit != 2 {
				t.Fatalf("harm/grit = %d/%d, ждали 1/2", sc.Character.Harm, sc.Character.Grit)
			}
		}
	}
	if !found {
		t.Fatalf("персонаж %s не найден после переподключения", ch.ID)
	}

	// По ID тоже находится — этим путём сессия достаёт лист героя.
	got, ok := cs2.ByID(string(ch.ID))
	if !ok {
		t.Fatalf("ByID(%s) не нашёл персонажа", ch.ID)
	}
	if got.Ruleset != "dnd5e" {
		t.Fatalf("ByID ruleset = %q", got.Ruleset)
	}
}
