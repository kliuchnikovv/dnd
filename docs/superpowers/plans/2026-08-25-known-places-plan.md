# Knowledge of places. Implementation plan

> **For the implementer:** REQUIRED SUB-SKILL — `superpowers:subagent-driven-development`
> (recommended) or `superpowers:executing-plans`. Steps are tracked with checkboxes.

**Goal:** move the movement gate from "permitted to enter" to "the place is
known" — so that a road told by a character opens the place through the mutation
boundary.

**Approach:** a new table `known_places` in the store (separate from
`party_knowledge`); `ReachableNodes` starts to mean "the known places of the
case"; `nodeLocked` disappears; `fact_unlocks` of kind `node` changes its
meaning to "the place became known"; the character declares what was told with
a response field, it passes the capability gate and the core invariant.

**Stack:** Go 1.26, `go test ./...`, no new dependencies.

**Spec:** `docs/superpowers/specs/2026-08-25-known-places-design.md` — read
together with the plan, the plan argues from it.

## Global constraints

- State changes only through `core.Apply` or `core.ProposeMutation`.
  There is no third door; `e2e/border_test.go` guards it.
- `core` does not import `llm`. Capabilities live in `propose`.
- Place knowledge is a table, separate from `party_knowledge`. The untrusted
  path does not touch case facts, tokens or truth.
- A character makes known only a place **adjacent to the current node**.
- `go test ./...`, `go vet ./...`, `gofmt -l .` are clean after each task.
- A commit on green, one per task.
- Tests and comments in Russian, like the whole repository.

**Important about the working tree:** it holds uncommitted work in `actor/`,
`cli/`, `tui/`, `core/turn.go`, `intent/`, `docs/status.md`. Before a task
that touches such a file, build the commit only from your own hunks (check
`git diff --stat <файл>` before and after).

---

### Task 1: store — the known_places table

**Files:**
- Create: `store/places.go`
- Modify: `store/db.go:7-40` (field), `store/db.go:42-58` (`NewDB`)
- Test: `store/places_test.go`

**Interfaces:**
- Produces: `store.PlaceKey{PartyID string, CaseID CaseID, NodeID NodeID}`;
  `(*DB).KnowsPlace(party string, c CaseID, n NodeID) bool`;
  `(*DB).KnowPlace(party string, c CaseID, n NodeID)`;
  `(*DB).PlacesOf(party string, c CaseID) []NodeID` — in ascending id order.

- [ ] **Step 1: write the failing test**

```go
package store

import "testing"

// Знание места — таблица, а не флаг у локации: одно и то же место известно
// одной парти и неизвестно другой, и в общем мире это станет обычным делом.
func TestKnownPlaceIsPerPartyAndCase(t *testing.T) {
	db := NewDB()
	db.KnowPlace("party", "harbour", "n_warehouse")

	if !db.KnowsPlace("party", "harbour", "n_warehouse") {
		t.Error("записанное место не читается")
	}
	if db.KnowsPlace("other", "harbour", "n_warehouse") {
		t.Error("знание одной парти видно другой")
	}
	if db.KnowsPlace("party", "forte_merlo", "n_warehouse") {
		t.Error("знание одного дела видно в другом")
	}
}

// Повтор — не ошибка: реплей и второй рассказ обязаны сходиться.
func TestKnowPlaceIsIdempotent(t *testing.T) {
	db := NewDB()
	db.KnowPlace("party", "harbour", "n_quay")
	db.KnowPlace("party", "harbour", "n_quay")
	if got := db.PlacesOf("party", "harbour"); len(got) != 1 {
		t.Errorf("повтор удвоил запись: %v", got)
	}
}

// Порядок стабилен: список мест печатается игроку и уезжает в промпт, а
// итерация по map случайна.
func TestPlacesReadInStableOrder(t *testing.T) {
	db := NewDB()
	for _, n := range []NodeID{"n_quay", "n_forge", "n_warehouse"} {
		db.KnowPlace("party", "harbour", n)
	}
	got := db.PlacesOf("party", "harbour")
	want := []NodeID{"n_forge", "n_quay", "n_warehouse"}
	if len(got) != len(want) {
		t.Fatalf("мест %d, ожидалось %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("порядок нестабилен: %v", got)
		}
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./store/ -run "KnownPlace|KnowPlace|PlacesRead"`
Expected: does not compile — `db.KnowPlace undefined`.

- [ ] **Step 3: implement**

`store/places.go`:

```go
package store

import "sort"

// PlaceKey — ключ таблицы known_places: чья парти, какое дело, какое место.
// Дело в ключе потому же, что и у канона: место, известное в одном деле, не
// становится известным в другом.
type PlaceKey struct {
	PartyID string
	CaseID  CaseID
	NodeID  NodeID
}

// Знание мест — ОТДЕЛЬНАЯ таблица от party_knowledge, и это конструктивно.
// Место — публичная география: оно ничего не доказывает, токенов не открывает
// и в речь обвинения не входит. Держать его среди фактов дела значило бы
// стереть эту разницу и открыть недоверенному слою дверь к уликам.
func (db *DB) KnowsPlace(party string, c CaseID, n NodeID) bool {
	return db.KnownPlaces[PlaceKey{PartyID: party, CaseID: c, NodeID: n}]
}

// KnowPlace помечает место известным. Повтор — no-op: реплей и второй рассказ
// обязаны сходиться.
func (db *DB) KnowPlace(party string, c CaseID, n NodeID) {
	db.KnownPlaces[PlaceKey{PartyID: party, CaseID: c, NodeID: n}] = true
}

// PlacesOf — известные места в стабильном порядке. Итерация по map случайна, а
// список печатается игроку и уезжает в промпт парсера.
func (db *DB) PlacesOf(party string, c CaseID) []NodeID {
	var out []NodeID
	for k := range db.KnownPlaces {
		if k.PartyID == party && k.CaseID == c {
			out = append(out, k.NodeID)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
```

In `store/db.go` in the `DB` struct next to `Canon`:

```go
	// KnownPlaces — места, о которых парти знает. Отдельно от party_knowledge:
	// место не улика (см. store/places.go).
	KnownPlaces map[PlaceKey]bool
```

and in `NewDB()` next to `Canon: map[CanonKey]CanonFact{},`:

```go
		KnownPlaces: map[PlaceKey]bool{},
```

- [ ] **Step 4: tests green**

Run: `go test ./store/`
Expected: PASS.

- [ ] **Step 5: close the third door**

`KnowPlace` is an exported mutating method of the store, that is, exactly the
third door that `e2e/border_test.go` guards. Enter it in `worldWrites`:

```go
	"KnowPlace":       "выдача знания о месте",
```

Run: `go test ./e2e/ -run TestStateIsWrittenOnlyThroughTheBorder`
Expected: PASS — outside the domain nobody has called it yet.

- [ ] **Step 6: commit**

```bash
git add store/places.go store/places_test.go store/db.go e2e/border_test.go
git commit -m "feat(store): таблица known_places — знание мест отдельно от улик"
```

---

### Task 2: core — knownness and its authored sources

**Files:**
- Create: `core/places.go`
- Modify: `core/game.go:25-50` (`Config`), `core/game.go:118-135` (`NewGame`),
  `core/unlocks.go:11-19` (`applyUnlocksFor`)
- Test: `core/places_test.go`

**Interfaces:**
- Consumes: `store.DB.KnowsPlace/KnowPlace/PlacesOf` from task 1.
- Produces: `(*Game).KnowsPlace(n store.NodeID) bool`;
  `(*Game).knowPlace(n store.NodeID) bool` — an unexported writer, returns
  "became known for the first time";
  `(*Game).KnownPlaces() []store.NodeID`;
  field `Config.StartPlaces []store.NodeID`.

- [ ] **Step 1: write the failing test**

```go
package core

import (
	"testing"

	"github.com/kliuchnikovv/dnd/store"
)

func placesGame(start ...store.NodeID) *Game {
	db := store.NewDB()
	db.Locations["n_quay"] = store.Location{ID: "n_quay",
		Adjacent: []store.NodeID{"n_warehouse", "n_forge"}}
	db.Locations["n_warehouse"] = store.Location{ID: "n_warehouse",
		Adjacent: []store.NodeID{"n_quay"}}
	db.Locations["n_forge"] = store.Location{ID: "n_forge",
		Adjacent: []store.NodeID{"n_quay", "n_tavern"}}
	db.Locations["n_tavern"] = store.Location{ID: "n_tavern",
		Adjacent: []store.NodeID{"n_forge"}}
	db.Facts["f_ledger"] = store.Fact{ID: "f_ledger", Key: "подчистка в гроссбухе"}
	db.Unlocks["f_ledger"] = []store.FactUnlock{
		{FactID: "f_ledger", UnlocksKind: "node", UnlocksID: "n_tavern"},
	}
	return NewGame(Config{DB: db, CaseID: "harbour", Start: "n_quay",
		StartPlaces: start})
}

// Место, где игрок стоит, известно всегда: иначе он не знает, где он.
func TestStartNodeIsKnown(t *testing.T) {
	g := placesGame()
	if !g.KnowsPlace("n_quay") {
		t.Error("стартовый узел неизвестен")
	}
	if g.KnowsPlace("n_warehouse") {
		t.Error("смежное место известно само по себе — тогда знание ничего не гейтит")
	}
}

// Автор вправе объявить место известным с начала: брифинг «Гавани» называет
// склад первой строкой, и не знать о нём игрок не может.
func TestStartPlacesAreKnown(t *testing.T) {
	g := placesGame("n_warehouse")
	if !g.KnowsPlace("n_warehouse") {
		t.Error("объявленное автором место неизвестно")
	}
}

// fact_unlocks вида node в новом смысле: узнал факт — узнал о месте.
func TestLearnedFactMakesPlaceKnown(t *testing.T) {
	g := placesGame()
	if g.KnowsPlace("n_tavern") {
		t.Fatal("место известно до факта")
	}
	g.applyUnlocksFor("f_ledger")
	if !g.KnowsPlace("n_tavern") {
		t.Error("факт не открыл место")
	}
}

// Повтор возвращает «уже знали»: на этом стоит идемпотентность мутации.
func TestKnowPlaceReportsFirstTimeOnly(t *testing.T) {
	g := placesGame()
	if !g.knowPlace("n_forge") {
		t.Error("первый рассказ не считается новым")
	}
	if g.knowPlace("n_forge") {
		t.Error("повтор объявлен новым")
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./core/ -run "StartNodeIsKnown|StartPlaces|LearnedFactMakes|KnowPlaceReports"`
Expected: does not compile — `unknown field StartPlaces`, `g.KnowsPlace undefined`.

- [ ] **Step 3: implement**

`core/places.go`:

```go
package core

import "github.com/kliuchnikovv/dnd/store"

// Знание мест. Гейт перемещения стоит здесь, и он один: место известно или
// неизвестно, «разрешено» как понятие не существует.
//
// Почему знание, а не разрешение: игрок, которому только что объяснили дорогу,
// не должен получать отказ. Пока гейт стоял на разрешении, рассказ персонажа
// не менял мира — импровизация оставалась украшением.

// KnowsPlace — знает ли парти это место.
func (g *Game) KnowsPlace(n store.NodeID) bool {
	return g.DB.KnowsPlace(g.party, g.CaseID, n)
}

// knowPlace помечает место известным и отвечает, случилось ли это впервые.
//
// Неэкспортирован намеренно: снаружи домена место делает известным только
// ProposeMutation, где проверяется смежность. Экспортированный писатель был бы
// второй дверью — без проверки.
func (g *Game) knowPlace(n store.NodeID) bool {
	if g.KnowsPlace(n) {
		return false
	}
	g.DB.KnowPlace(g.party, g.CaseID, n)
	return true
}

// KnownPlaces — известные места этого дела в стабильном порядке.
func (g *Game) KnownPlaces() []store.NodeID {
	return g.DB.PlacesOf(g.party, g.CaseID)
}
```

In `Config` (`core/game.go`) after `Start`:

```go
	// StartPlaces — места, о которых игрок знает с начала: их назвал брифинг.
	// Поле явное, а не выведенное из его текста: связь прозы с узлом
	// машиночитаемой не бывает, а догадка по подстроке — это второй парсер.
	StartPlaces []store.NodeID
```

In `NewGame` after creating `g` (you will need to introduce a variable instead of
returning a literal — the node and the places are marked on the assembled game):

```go
	g := &Game{ /* существующий литерал без изменений */ }
	// Где стоишь — то знаешь. Дальше добавляется только объявленное автором:
	// смежность сама по себе места не открывает, иначе рассказ персонажа
	// ничего бы не решал.
	g.knowPlace(cfg.Start)
	for _, n := range cfg.StartPlaces {
		g.knowPlace(n)
	}
	return g
```

In `applyUnlocksFor` (`core/unlocks.go`) — the kind `node` no longer writes into
`g.unlocked`:

```go
	for _, u := range g.DB.Unlocks[f] {
		if u.UnlocksKind == "node" {
			// Новый смысл: факт не «разрешает войти», а рассказывает о месте.
			g.knowPlace(store.NodeID(u.UnlocksID))
			continue
		}
		g.unlocked[u.UnlocksKind+":"+u.UnlocksID] = true
	}
```

- [ ] **Step 4: tests green**

Run: `go test ./core/ -run "Place|Unlock"`
Expected: new PASSes. `TestLearningUnlocksTopicAndNode` and
`TestReachableNodesRespectLocks` in `core/unlocks_test.go` will fail — that is
expected, task 3 rewrites them.

- [ ] **Step 5: commit**

```bash
git add core/places.go core/places_test.go core/game.go core/unlocks.go
git commit -m "feat(core): известность мест и её источники — старт, автор, факт"
```

---

### Task 3: core — movement by knowledge, `nodeLocked` goes away

**Files:**
- Modify: `core/unlocks.go:23-45` (`ReachableNodes`, remove `nodeLocked`),
  `core/turn.go:183-190` (the node branch in `validate`)
- Test: `core/unlocks_test.go:44-90` (rewrite two tests), `core/places_test.go`

**Interfaces:**
- Consumes: `(*Game).KnowsPlace`, `(*Game).KnownPlaces` from task 2.
- Produces: `ReachableNodes()` in the new sense — the known places of the case
  minus the current one.

- [ ] **Step 1: write the failing test**

In `core/places_test.go` add:

```go
// Идти можно в любое известное место, смежное или нет: посёлок маленький, ноги
// есть. Граф остаётся для прозы дороги и для того, о чём вправе рассказать
// персонаж, — но стеной быть перестаёт.
func TestMoveGoesToAnyKnownPlace(t *testing.T) {
	g := placesGame()
	g.applyUnlocksFor("f_ledger") // таверна известна, но не смежна пристани

	got := g.Apply(Intent{Verb: "move_zone", Args: Args{Node: "n_tavern"}})
	if got.Refused {
		t.Errorf("несмежное известное место отвергнуто: %s", got.Refusal)
	}
}

// Неизвестное место недоступно незнанием, а не запретом. Отказ не подсказывает,
// чем открыть, — как и все отказы гейтов.
func TestMoveToUnknownPlaceIsRefused(t *testing.T) {
	g := placesGame()
	got := g.Apply(Intent{Verb: "move_zone", Args: Args{Node: "n_warehouse"}})
	if !got.Refused {
		t.Fatal("неизвестное место пропущено")
	}
	for _, leak := range []string{"f_ledger", "узна", "спрос"} {
		if strings.Contains(got.Refusal, leak) {
			t.Errorf("отказ подсказывает, чем открыть: %q", got.Refusal)
		}
	}
}

// Список доступного — известные места дела без того, где игрок стоит.
func TestReachableIsKnownPlacesWithoutCurrent(t *testing.T) {
	g := placesGame("n_warehouse")
	got := g.ReachableNodes()
	if len(got) != 1 || got[0] != "n_warehouse" {
		t.Errorf("список доступного = %v, ожидалось [n_warehouse]", got)
	}
}
```

Add the import `"strings"` to `core/places_test.go`.

In `core/unlocks_test.go` replace `TestLearningUnlocksTopicAndNode` and
`TestReachableNodesRespectLocks` with:

```go
// Факт открывает тему через unlocked и место через known_places: два разных
// хранилища, потому что тема — про дело, а место — про географию.
func TestLearningUnlocksTopicAndOpensPlace(t *testing.T) {
	g := unlocksGame() // существующий хелпер файла
	if g.KnowsPlace("n_cellar") {
		t.Fatal("место известно до факта")
	}
	g.applyUnlocksFor("f_deep")
	if !g.Unlocked("topic", "f_deep") {
		t.Error("тема не открыта")
	}
	if !g.KnowsPlace("n_cellar") {
		t.Error("место не стало известным")
	}
}
```

(Take the helper and the fact names from the current `core/unlocks_test.go:1-45`;
if `unlocksGame` is named differently there — use the existing name.)

- [ ] **Step 2: make sure the test fails**

Run: `go test ./core/`
Expected: FAIL — `move_zone` to a non-adjacent place is refused, `ReachableNodes`
returns adjacent ones.

- [ ] **Step 3: implement**

`core/unlocks.go` — replace `ReachableNodes` and remove `nodeLocked`:

```go
// ReachableNodes — места, куда можно пойти: известные парти, кроме того, где
// игрок стоит. Смежность здесь не при чём — гейт стоит на знании (core/places.go).
func (g *Game) ReachableNodes() []store.NodeID {
	var out []store.NodeID
	for _, n := range g.KnownPlaces() {
		if n != g.Node {
			out = append(out, n)
		}
	}
	return out
}
```

Remove the `sort` import from `core/unlocks.go`: the order comes from
`PlacesOf`.

`core/turn.go`, the node branch in `validate` — instead of adjacency and lock:

```go
	if in.Args.Node != "" && !g.KnowsPlace(in.Args.Node) {
		return refuse("ты не знаешь, где это"), true
	}
```

- [ ] **Step 4: tests green**

Run: `go test ./core/`
Expected: PASS. Then `go test ./...`.

`cli/render.go` (the scene outputs) and `intent/hint.go` (`SceneHint.Reachable`,
the enumeration of nodes in the schema) read `ReachableNodes()` and follow the
new value themselves — no changes needed in them, and that is exactly the
invariant §8.5 of the spec: one list of what is available for the whole game.
Their tests, if they fail, fail on the expectations (they expected adjacent
ones) — fix the tests. Failures in `e2e` are closed by task 9.
Write the list of failed tests into the commit message, so that the next task
knows what it is fixing.

- [ ] **Step 5: commit**

```bash
git add core/unlocks.go core/turn.go core/places_test.go core/unlocks_test.go
git commit -m "feat(core): перемещение по знанию места — nodeLocked уходит"
```

---

### Task 4: `MutPlaceKnown` on the untrusted path

**Files:**
- Modify: `core/resolution.go:65-90` (the kind), `core/mutate.go:118-160`
  (`ProposeMutation`, a new validator)
- Test: `core/mutate_test.go`

**Interfaces:**
- Consumes: `(*Game).knowPlace` from task 2.
- Produces: `core.MutPlaceKnown MutationKind = "place_known"`; on success in
  `Applied`, `Kind = MutPlaceKnown`, `Target` = the node.

- [ ] **Step 1: write the failing test**

```go
// Место, о котором рассказали, становится известным через границу — и только
// смежное текущему узлу. Иначе одна болтливая реплика раскрыла бы карту, и
// разведка перестала бы быть занятием.
func TestProposedPlaceMustBeAdjacent(t *testing.T) {
	g := placesGame() // из core/places_test.go, игрок на n_quay
	app, ref := g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_warehouse"})
	if ref.Refused() {
		t.Fatalf("смежное место отвергнуто: %q", ref.Reason)
	}
	if app.Kind != MutPlaceKnown || app.Target != "n_warehouse" {
		t.Errorf("применено не то: %+v", app)
	}
	if !g.KnowsPlace("n_warehouse") {
		t.Error("место не стало известным")
	}

	// Таверна смежна кузнице, а не пристани: отсюда о ней рассказать нельзя.
	if _, ref := g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_tavern"}); !ref.Refused() {
		t.Error("несмежное место прошло")
	}
	// Несуществующего места не бывает даже в рассказе.
	if _, ref := g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_нет"}); !ref.Refused() {
		t.Error("несуществующий узел прошёл")
	}
}

// Знание места не касается улик. Инвариант §4 спеки: место — публичная
// география, и попасть в таблицу фактов оно не вправе даже случайно.
func TestProposedPlaceTouchesNoKnowledge(t *testing.T) {
	g := placesGame()
	before := len(g.DB.Knowledge)
	g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_warehouse"})
	if len(g.DB.Knowledge) != before {
		t.Errorf("рассказ о месте написал в party_knowledge: %+v", g.DB.Knowledge)
	}
	if len(g.K.TopicBank()) != 0 {
		t.Errorf("место появилось в банке тем: %v", g.K.TopicBank())
	}
}

// Повтор — идемпотентность, а не ошибка: персонаж вправе рассказать дорогу
// второй раз, и это не отказ.
func TestProposedPlaceRepeatIsApplied(t *testing.T) {
	g := placesGame()
	g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_forge"})
	app, ref := g.ProposeMutation(Mutation{Kind: MutPlaceKnown, Target: "n_forge"})
	if ref.Refused() || app.Kind != MutPlaceKnown {
		t.Errorf("повтор отвергнут: %q / %+v", ref.Reason, app)
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./core/ -run "ProposedPlace"`
Expected: does not compile — `undefined: MutPlaceKnown`.

- [ ] **Step 3: implement**

In the `MutationKind` constants block (`core/resolution.go`), among the
untrusted kinds:

```go
	// MutPlaceKnown — место, о котором персонаж рассказал игроку. Target это
	// узел, Text не используется. Пишет в known_places и никогда в факты дела:
	// место — публичная география, оно ничего не доказывает.
	MutPlaceKnown MutationKind = "place_known"
```

In `ProposeMutation` (`core/mutate.go`) a new case before the numeric ones:

```go
	case MutPlaceKnown:
		return g.proposePlace(m)
```

and a validator next to `proposeCanon`:

```go
// proposePlace делает место известным по рассказу персонажа.
//
// Смежность текущему узлу — единственное, что здесь стережёт карту: рассказать
// можно про то, куда отсюда ведёт дорога. Перепрыгнуть через полкарты одной
// репликой нельзя, и разведка остаётся занятием.
func (g *Game) proposePlace(m Mutation) (Applied, Refusal) {
	n := store.NodeID(m.Target)
	if _, ok := g.DB.Locations[n]; !ok {
		return refuseMutation(m, "такого места в деле нет")
	}
	if !g.DB.Adjacent(g.Node, n) {
		return refuseMutation(m, "отсюда дорога туда не ведёт")
	}
	// Повтор идемпотентен: рассказать дорогу второй раз не ошибка.
	g.knowPlace(n)
	return Applied{Kind: MutPlaceKnown, Target: string(n)}, Refusal{}
}
```

- [ ] **Step 4: tests green**

Run: `go test ./core/ -run "Propose"`
Expected: PASS, including the existing canon and refusal tests.

- [ ] **Step 5: commit**

```bash
git add core/resolution.go core/mutate.go core/mutate_test.go
git commit -m "feat(core): MutPlaceKnown — рассказанная дорога через границу мутаций"
```

---

### Task 5: the actor role's capability

**Files:**
- Modify: `llm/capability.go:44-56` (`ProposalKind`), `llm/capability.go:83-120`
  (`Capabilities[RoleActor]`), `propose/propose.go:27-31` (`needs`)
- Test: `propose/propose_test.go`, `llm/capability_test.go`

**Interfaces:**
- Consumes: `core.MutPlaceKnown` from task 4.
- Produces: `llm.ProposePlaceKnown ProposalKind = "place_known"`; the entry
  `core.MutPlaceKnown → llm.ProposePlaceKnown` in `propose.needs`.

- [ ] **Step 1: write the failing test**

In `propose/propose_test.go`:

```go
// Рассказать дорогу вправе тот, кто говорит, — актёр. Это осознанное
// расширение его полномочий: до сих пор Proposes у него был пуст.
func TestActorMayTellThePlace(t *testing.T) {
	g := game() // n_quay, дело harbour
	g.DB.Locations["n_warehouse"] = store.Location{ID: "n_warehouse"}
	g.DB.Locations["n_quay"] = store.Location{ID: "n_quay",
		Adjacent: []store.NodeID{"n_warehouse"}}

	if _, ref := Mutation(g, llm.RoleActor,
		core.Mutation{Kind: core.MutPlaceKnown, Target: "n_warehouse"}); ref.Refused() {
		t.Errorf("актёр не смог рассказать дорогу: %q", ref.Reason)
	}
	if !g.KnowsPlace("n_warehouse") {
		t.Error("место не стало известным")
	}
}

// Место вправе рассказать ровно одна роль. Список закрыт нарочно: судья и
// модерация состояния не касаются вовсе, а Мастер говорит не за персонажа.
func TestOnlyActorMayTellPlaces(t *testing.T) {
	allowed := map[llm.Role]bool{llm.RoleActor: true}
	for _, role := range llm.AllRoles() {
		if got := Allowed(role, core.MutPlaceKnown); got != allowed[role] {
			t.Errorf("роль %q: место разрешено=%v, ждали %v", role, got, allowed[role])
		}
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./propose/`
Expected: FAIL — `Allowed(RoleActor, MutPlaceKnown)` returns false.

- [ ] **Step 3: implement**

In `llm/capability.go` next to the `ProposalKind` constants:

```go
	// ProposePlaceKnown — рассказать игроку о месте, куда отсюда ведёт дорога.
	// Не решение о мире: место в деле уже есть, персонаж лишь говорит, что оно
	// существует и где.
	ProposePlaceKnown ProposalKind = "place_known"
```

In `Capabilities[RoleActor]` add a `Proposes` entry, replacing the comment
"the actor proposes nothing" with:

```go
	// Актёр предлагает ровно одно: место, о котором рассказал. Фактов дела и
	// решений о мире он по-прежнему не предлагает — чего не знает, спрашивает у
	// Мастера. Вид узкий, и выдумать место нельзя: набор узлов закрыт делом.
	RoleActor: {
		Reads: []ReadScope{ /* без изменений */ },
		Proposes: []ProposalKind{ProposePlaceKnown},
	},
```

In `propose/propose.go` in `needs`:

```go
	core.MutPlaceKnown: llm.ProposePlaceKnown,
```

- [ ] **Step 4: tests green**

Run: `go test ./propose/ ./llm/`
Expected: PASS. If `llm/capability_test.go` has a test "the actor proposes
nothing" — rewrite it as "the actor proposes only a place", keeping the check
that he proposes neither facts nor the world.

- [ ] **Step 5: commit**

```bash
git add llm/capability.go propose/propose.go propose/propose_test.go llm/capability_test.go
git commit -m "feat(propose): полномочие актёра рассказать о месте"
```

---

### Task 6: the actor declares the told place

**Files:**
- Modify: `actor/actor.go` — `Situation` (field `Roads`), `Reply` (field
  `TellPlace`), `schemaFor`, parsing of the reply in `speak`, `renderPrompt`,
  `GameVoicer.Voice`
- Test: `actor/actor_test.go`

**Interfaces:**
- Consumes: `propose.Mutation`, `core.MutPlaceKnown`, `llm.RoleActor`.
- Produces: `Situation.Roads []Known` — adjacent nodes (id and name);
  `Reply.TellPlace string`.

- [ ] **Step 1: write the failing test**

```go
// Персонаж, рассказавший дорогу, делает место известным — через границу, а не
// сам. Живой прогон: Нильс подробно объяснил путь до склада, а игра туда не
// пустила, потому что рассказ ничего не менял.
func TestToldPlaceBecomesKnown(t *testing.T) {
	g := harbour(t)
	v, f := voicer(t, g, `{"line":"Прямо по настилу до второй тумбы.","told_place":"n_warehouse"}`)

	if _, err := v.Voice(context.Background(), core.Intent{Verb: "ask_about",
		Args: core.Args{Target: "e_nils", Text: "как дойти до склада?"}},
		core.TurnResult{}); err != nil {
		t.Fatal(err)
	}
	if !g.KnowsPlace("n_warehouse") {
		t.Error("рассказанное место не стало известным")
	}
	// Перечисление в схеме — смежные узлы: назвать несмежное персонаж не может
	// физически, а не по обещанию в промпте.
	if in := f.Calls()[0].Schema; !strings.Contains(in, "n_warehouse") {
		t.Errorf("смежные места не попали в схему ответа:\n%s", in)
	}
}

// Несмежное место ядро отвергает, и ход от этого не рушится: реплика
// произносится, просто мир не меняется.
func TestToldPlaceOutsideReachIsRefusedQuietly(t *testing.T) {
	g := harbour(t)
	v, _ := voicer(t, g, `{"line":"За кузницей таверна.","told_place":"n_tavern"}`)

	got, err := v.Voice(context.Background(), core.Intent{Verb: "ask_about",
		Args: core.Args{Target: "e_nils", Text: "а где выпить?"}}, core.TurnResult{})
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("реплика потерялась из-за отвергнутого места")
	}
	if g.KnowsPlace("n_tavern") {
		t.Error("несмежное место стало известным")
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./actor/ -run ToldPlace`
Expected: FAIL — the place does not become known, `told_place` is not in the
schema.

- [ ] **Step 3: implement**

`Situation` — a new field next to `Scene`:

```go
	// Roads — места, куда отсюда ведёт дорога: ID и название. Материал не про
	// дело, а про географию, и она у всех на виду. Из него собирается
	// перечисление told_place: назвать несмежное место персонаж не может
	// физически.
	Roads []Known
```

`Reply` — a new field:

```go
	// TellPlace — место, о котором персонаж рассказал. Схема, а не разбор
	// текста: догадываться по реплике, упомянул ли он склад, значит завести
	// второй ненадёжный парсер.
	TellPlace string
```

`schemaFor` receives `roads []Known` and adds a property:

```go
			"told_place": enumOrEmptyPlaces(roads),
```

where next to `topicField`:

```go
// enumOrEmptyPlaces — перечисление мест, о которых персонаж вправе рассказать,
// плюс пустая строка. Пустая — обычный случай: дорогу объясняют не каждый ход.
func enumOrEmptyPlaces(roads []Known) map[string]any {
	ids := []string{""}
	for _, r := range roads {
		ids = append(ids, r.ID)
	}
	return map[string]any{"type": "string", "enum": ids,
		"description": "место, о котором ты рассказал, как туда попасть; пусто, если не рассказывал"}
}
```

Parsing in `speak` — add `TellPlace string \`json:"told_place"\`` to the
anonymous struct and carry it over into `Reply`.

`renderPrompt` — after the surroundings block:

```go
	if len(sit.Roads) > 0 {
		b.WriteString("Куда отсюда ведёт дорога — об этом можно рассказывать:\n")
		for _, r := range sit.Roads {
			b.WriteString("  " + r.ID + " — " + r.Text + "\n")
		}
		b.WriteString("Рассказал, как туда попасть — поставь told_place.\n")
	}
```

`schemaFor` is called from `speak` via `schemaJSON` — update both signatures:
`schemaJSON(sit.Talks, sit.Roads)` and `schemaFor(talks []Topic, roads []Known)`.

The declared place has to be brought out of `Reply` to the outside: `talk`
returns only the string, and `GameVoicer` does not look into `Reply`. The seam
is an optional callback on `Actor`, exactly like the already made `notify`. The
field `told func(string)` into the `Actor` struct next to `notify`, and:

```go
// WithTold включает сообщение о том, какое место персонаж назвал. Необязателен:
// без него рассказ дорогу не открывает, и игра работает как раньше.
func (a *Actor) WithTold(f func(place string)) *Actor {
	a.told = f
	return a
}
```

The call — in `finish`, right after parsing the topic and BEFORE the checks of
the reply: the place named by the character is independent of whether the reply
survives.

```go
	if out.TellPlace != "" && a.told != nil {
		a.told(out.TellPlace)
	}
```

`GameVoicer` sets the callback in the same place where it fills the situation:

```go
	sit.Roads = roadsFrom(v.Game)
	v.Actor = v.Actor.WithTold(func(place string) {
		// Предложение, а не запись: ядро проверит, что место существует и что
		// отсюда туда ведёт дорога. Отказ ход не рушит — реплика уже сказана.
		propose.Mutation(v.Game, llm.RoleActor, core.Mutation{
			Kind: core.MutPlaceKnown, Target: place,
		})
	})
```

and `roadsFrom`:

```go
// roadsFrom — куда отсюда ведёт дорога. Смежность здесь и остаётся: она решает
// не то, куда можно пойти, а то, о чём персонаж вправе рассказать.
func roadsFrom(g *core.Game) []Known {
	var out []Known
	for _, n := range g.DB.Locations[g.Node].Adjacent {
		out = append(out, Known{ID: string(n), Text: g.DB.Locations[n].Name})
	}
	return out
}
```

- [ ] **Step 4: tests green**

Run: `go test ./actor/`
Expected: PASS, including the existing reply and stub tests.

- [ ] **Step 5: commit**

```bash
git add actor/actor.go actor/actor_test.go
git commit -m "feat(actor): told_place — рассказанная дорога предлагается ядру"
```

---

### Task 7: parsing — the topic for `examine`/`search`

**Files:**
- Modify: `intent/parser.go:372-380` (`takesTopic`), `intent/parser.go:56-70`
  (the prompt rule)
- Test: `intent/parser_test.go`

**Interfaces:** nothing new is produced.

- [ ] **Step 1: write the failing test**

```go
// «Искать конкретное» обязано быть выразимо: правило «назвал — знай» в ядре
// есть (validate отказывает на неизвестной теме), но парсер тему для осмотра
// не ставил, и свободным текстом такой ход не выражался вовсе.
func TestExamineTakesTopic(t *testing.T) {
	p, _ := parserWith(t, `{"outcome":"intent","verb":"examine","target":"e_body",`+
		`"topic":"f_seal_cord","item":""}`)
	hint := harbourHint(t)
	hint.Topics = []Named{{ID: "f_seal_cord", Name: "гильдейский шнур"}}

	res, err := p.Parse(context.Background(), "осмотреть шнур на теле", hint, llm.Request{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Intent == nil || res.Intent.Args.Topic != "f_seal_cord" {
		t.Errorf("тема осмотра потерялась: %+v", res.Intent)
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./intent/ -run TestExamineTakesTopic`
Expected: FAIL — the topic is dropped by the rule "an argument the verb does not
take".

- [ ] **Step 3: implement**

`takesTopic` (`intent/parser.go`):

```go
	case "question", "cross_reference", "examine", "search":
		return true
```

In the comment of the function add: `examine` and `search` do take the topic,
because "searching for something specific" is a lawful move, and the knowledge
gate stands in the core and fires on its own. `ask_about` still does not: a
question about the world has no topic of the case.

In rule 3 of the prompt add a line:

```
   - examine и search тему тоже принимают: «осмотреть шнур на теле» — это
     examine с темой. Тема только из списка известных; не знаешь — общий осмотр.
```

- [ ] **Step 4: tests green**

Run: `go test ./intent/`
Expected: PASS.

- [ ] **Step 5: commit**

```bash
git add intent/parser.go intent/parser_test.go
git commit -m "feat(intent): тема у examine и search — «искать конкретное» выразимо"
```

---

### Task 8: the case — the `start_places` field

**Files:**
- Modify: `cases/schema.go:70-82` (field), `cases/load.go:30-60` (transfer into
  `Config`), `cases/validate.go:211-232` (check), `cases/harbour/case.json`
- Test: `cases/validate_test.go` (the `mutate` helper already exists), `cases/load_test.go`

**Interfaces:**
- Consumes: `core.Config.StartPlaces` from task 2.
- Produces: the case field `"start_places": ["n_warehouse"]`.

- [ ] **Step 1: write the failing test**

```go
// Место, названное брифингом, обязано быть известно с начала: иначе игрок
// читает про склад в первой строке и не может туда пойти.
func TestStartPlacesReachTheGame(t *testing.T) {
	cfg, err := Load("harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range cfg.StartPlaces {
		if n == "n_warehouse" {
			found = true
		}
	}
	if !found {
		t.Error("склад не объявлен известным с начала")
	}
}

// Опечатка в start_places — это место, которого нет: валидатор обязан сказать
// об этом при загрузке, а не оставить игрока без выхода.
func TestValidateRejectsUnknownStartPlace(t *testing.T) {
	err := mutate(t, func(f *File) {
		f.StartPlaces = []store.NodeID{"n_нет"}
	})
	if err == nil {
		t.Error("несуществующее стартовое место принято")
	}
}
```

- [ ] **Step 2: make sure the test fails**

Run: `go test ./cases/ -run "StartPlaces|UnknownStartPlace"`
Expected: does not compile — `unknown field StartPlaces`.

- [ ] **Step 3: implement**

`cases/schema.go` next to `StartFacts`:

```go
	// StartPlaces — места, о которых игрок знает с начала: их назвал брифинг.
	// Без этого поля место, названное прозой, остаётся недостижимым, потому что
	// связь прозы с узлом машиночитаемой не бывает.
	StartPlaces []store.NodeID `json:"start_places"`
```

`cases/load.go` — into the assembled `core.Config`: `StartPlaces: f.StartPlaces`.

`cases/validate.go` after the `FactUnlocks` block:

```go
	for _, n := range f.StartPlaces {
		if !hasLocation(f, n) {
			add("стартовое место %s не существует", n)
		}
	}
```

`cases/harbour/case.json` — next to `"start_facts"`:

```json
  "start_places": ["n_warehouse"],
```

- [ ] **Step 4: tests green**

Run: `go test ./cases/`
Expected: PASS.

- [ ] **Step 5: commit**

```bash
git add cases/schema.go cases/load.go cases/validate.go cases/harbour/case.json cases/validate_test.go cases/load_test.go
git commit -m "feat(cases): start_places — места, названные брифингом"
```

---

### Task 9: e2e — solvability on knowledge

**Files:**
- Modify: `e2e/reachability_test.go:50-58` (`moveRandomly`), if necessary
  `e2e/walkthrough_test.go`
- Test: there

**Interfaces:** nothing new.

- [ ] **Step 1: run and collect facts**

Run: `go test ./e2e/ -run "Reachability|Walkthrough|Solvable" -v`
Write down what failed and on which case. `moveRandomly` already walks
`ReachableNodes()`, so mechanically it works — a failure will mean that the case
has become impassable, and that is exactly the signal the test exists for.

- [ ] **Step 2: add a test for the knowledge invariant**

```go
// Каждое место дела обязано становиться известным: место, о котором нельзя
// узнать ни из брифинга, ни из факта, ни от соседа, не существует для игрока.
func TestEveryPlaceCanBecomeKnown(t *testing.T) {
	for name, path := range caseFiles {
		t.Run(name, func(t *testing.T) {
			cfg, err := cases.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			known := map[store.NodeID]bool{cfg.Start: true}
			for _, n := range cfg.StartPlaces {
				known[n] = true
			}
			for _, us := range cfg.DB.Unlocks {
				for _, u := range us {
					if u.UnlocksKind == "node" {
						known[store.NodeID(u.UnlocksID)] = true
					}
				}
			}
			// Смежное известному место рассказывает сосед — до тех пор, пока
			// множество растёт.
			for grew := true; grew; {
				grew = false
				for n := range known {
					for _, a := range cfg.DB.Locations[n].Adjacent {
						if !known[a] {
							known[a] = true
							grew = true
						}
					}
				}
			}
			for id := range cfg.DB.Locations {
				if !known[id] {
					t.Errorf("место %s недостижимо: о нём нельзя узнать никак", id)
				}
			}
		})
	}
}
```

- [ ] **Step 3: fix what failed**

Edits only in the tests or in the case data. If "Forte Merlo" has become
impassable — look at which place was left without a path to knowledge, and
declare it in `start_places` of that case. Do not change the mechanic under the
test: the invariant §8.6 of the spec speaks exactly about the solvability of
the data.

- [ ] **Step 4: full run**

Run: `go test ./... && go vet ./... && gofmt -l .`
Expected: green, the output of `gofmt` is empty.

- [ ] **Step 5: commit**

```bash
git add e2e/
git commit -m "test(e2e): решаемость дел на знании мест"
```

---

### Task 10: remove the meaningless warehouse unlock

**Files:**
- Modify: `cases/harbour/case.json` (`fact_unlocks`)

**Interfaces:** nothing.

- [ ] **Step 1: remove the entry**

From `fact_unlocks` remove:

```json
    { "fact_id": "f_ledger_erasure", "unlocks_kind": "node", "unlocks_id": "n_warehouse" }
```

The warehouse is known from the start (task 8), so the entry is harmless, but
it lies about the design: it reads as "the ledger tells about the warehouse",
while the warehouse is named by the briefing.

- [ ] **Step 2: run**

Run: `go test ./...`
Expected: green. If something failed — something was hanging on this entry;
restore it and write in the report exactly what.

- [ ] **Step 3: commit**

```bash
git add cases/harbour/case.json
git commit -m "fix(harbour): убрать анлок склада — он известен из брифинга"
```

---

## Verification after all tasks

- `go test ./...`, `go vet ./...`, `gofmt -l .` — clean.
- A live test (a key is needed; ~$0.05):

```bash
printf 'Обращаюсь к Нильсу и спрашиваю как дойти до склада\nИду к складу\nquit\n' > /tmp/p.txt
go run ./cmd/dnd --case cases/harbour/case.json --chat --plain --script /tmp/p.txt --journal /tmp/j.jsonl --provider openrouter --model anthropic/claude-sonnet-5 --model-cheap anthropic/claude-haiku-4.5 --price-in 2 --price-out 10 --price-in-cheap 1 --price-out-cheap 5 --cap-day 0.20
```

Expected: the second turn is applied, not refused, and the player ends up at the
warehouse. In the journal both turns have `core_verdict: applied`.

- Update `docs/status.md`: §1 — knowledge of places instead of permission; §2 —
  the new invariants (§8 of the spec); §4 — guarded places deferred
  deliberately.

## Further on (not in this work)

Guarded places ("you know the road, but they don't let you in"); distance and
travel time; place knowledge between parties in a shared world; `needs` into
the audit stream, so that "did not ask" differs from "asked, the Master
refused".
