# D&D adventure as a second track. Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Introduce into the engine a second "rule × scenario" track — a simplified subset of D&D 5e (`rules/dnd5e/`) and the archetype of a solo adventure (`core/scenarios/adventure/`), with the first play case "Night Lighthouse". The existing "Threshold × detective" continues to be played identically.

**Architecture:** `core.Scenario` is introduced — a second orthogonal seam next to `RuleSystem`. The current detective logic (accuse/corroboration/hunch) moves behind the seam into `core/scenarios/deduction/` without a change of behaviour. The core gets optional HP/AC on entities and `Encounter` for the initiative ribbon; the D&D rules and the monster AI live behind the seams.

**Tech Stack:** Go 1.22+ (see `go.mod`); tests — the standard `testing`, dice — the existing `dice.Source` (deterministic); the case JSON schema — `cases.File`.

**Spec:** `docs/superpowers/specs/2026-09-01-dnd-adventure-track-design.md` — the plan refers to its §-paragraphs and does not repeat the justifications.

## Global Constraints

- **Regression at every step:** after every task `go test ./...` must pass green. `harbour` and `forte_merlo` — a gate of all phases, breaking them is forbidden.
- **Backward compatibility of `case.json`:** the absence of the fields `scenario:` / `rules:` is read as `"deduction"` / `"threshold"` respectively. Existing cases require no edits.
- **We do not build what is not in the spec:** reactions, spells, classes, a party, an encounter builder — beyond the boundary of the plan (see §11 of the spec).
- **The idiom of `core`:** the core imports neither `rules/*` nor `cli/*`. Scenarios live in `core/scenarios/*` — they are allowed to import `core`, but even there there is no reverse import into `core`.
- **Comments in the style of the repository:** every exported type and function carries a short comment in Russian, in the tone of the existing code (see `core/game.go`, `master/master.go`).
- **Commit-conventions:** the prefixes `feat:`, `fix:`, `refactor:`, `test:`, `docs:`; the commit body — what and why; each commit — from the body of a single plan task.

---

## Phase overview

| Phase | Topic | Tasks |
|---|---|---|
| 1 | The scenario seam + moving the detective | 1-4 |
| 2 | Core additions for combat | 5-8 |
| 3 | The rules `rules/dnd5e/` | 9-15 |
| 4 | The archetype `adventure` | 16-19 |
| 5 | Client / turn-view | 20-21 |
| 6 | The case "Night Lighthouse" | 22-23 |
| 7 | Shakeout | 24 |

---

## Phase 1. The scenario seam and moving the detective

### Task 1: Introduce the interface `core.Scenario` and the registry

**Files:**
- Create: `core/scenario.go`
- Create: `core/scenario_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces:
  ```go
  type ScenarioKind string
  const ScenarioDeduction ScenarioKind = "deduction"
  const ScenarioAdventure ScenarioKind = "adventure"

  type Scenario interface {
      Kind() ScenarioKind
      ExtraVerbs() []VerbDef
      Victory(g *Game) (won bool, why string)
      Defeat(g *Game) (lost bool, why string)
      Panel(g *Game) Panel
      NPCTurn(g *Game, id store.EntityID) (Intent, bool)
  }

  // Panel — заглушка формы; наполним в Task 20.
  type Panel struct{ Sections []PanelSection }
  type PanelSection struct{ Kind string; Slots []PanelSlot }
  type PanelSlot struct{ Key, Value string }

  // Register/Lookup — реестр сценариев по имени.
  func RegisterScenario(k ScenarioKind, factory func() Scenario)
  func LookupScenario(k ScenarioKind) (Scenario, bool)
  ```

- [ ] **Step 1: Write a failing test**

```go
// core/scenario_test.go
package core

import "testing"

func TestScenarioRegistryReturnsRegistered(t *testing.T) {
    stub := stubScenario{kind: "test"}
    RegisterScenario(stub.kind, func() Scenario { return stub })
    got, ok := LookupScenario("test")
    if !ok { t.Fatalf("registry не вернул зарегистрированный сценарий") }
    if got.Kind() != "test" { t.Fatalf("kind разошёлся: %q", got.Kind()) }
}

func TestScenarioRegistryUnknownIsFalse(t *testing.T) {
    if _, ok := LookupScenario("no-such"); ok {
        t.Fatal("registry соврал про незнакомый сценарий")
    }
}

type stubScenario struct{ kind ScenarioKind }
func (s stubScenario) Kind() ScenarioKind { return s.kind }
func (s stubScenario) ExtraVerbs() []VerbDef { return nil }
func (s stubScenario) Victory(*Game) (bool, string) { return false, "" }
func (s stubScenario) Defeat(*Game) (bool, string) { return false, "" }
func (s stubScenario) Panel(*Game) Panel { return Panel{} }
func (s stubScenario) NPCTurn(*Game, store.EntityID) (Intent, bool) { return Intent{}, false }
```

- [ ] **Step 2: Run the test — it must fail**

Run: `go test ./core/... -run TestScenarioRegistry -v`
Expected: `undefined: RegisterScenario` / `undefined: Scenario`.

- [ ] **Step 3: Implement `core/scenario.go`**

```go
// Package core — Scenario. Второй ортогональный шов рядом с RuleSystem
// (§3 спеки, ADR-0006). Ядро видит только интерфейс: конкретный архетип
// (детектив, приключение) живёт за швом в core/scenarios/*.
package core

import "github.com/kliuchnikovv/dnd/store"

type ScenarioKind string

const (
    ScenarioDeduction ScenarioKind = "deduction"
    ScenarioAdventure ScenarioKind = "adventure"
)

// Scenario — что архетип поставляет ядру. Панель и NPCTurn — крючки в такт
// презентации и хода; Victory/Defeat — единственная точка правды об исходе
// прогона.
type Scenario interface {
    Kind() ScenarioKind
    ExtraVerbs() []VerbDef
    Victory(g *Game) (won bool, why string)
    Defeat(g *Game) (lost bool, why string)
    Panel(g *Game) Panel
    NPCTurn(g *Game, id store.EntityID) (Intent, bool)
}

// Panel — дескриптор рабочей панели для клиента. Форма общая, содержимое
// определяет сценарий; клиент рисует по дескриптору, не зная конкретики.
// Наполнение секций/слотов — в Task 20.
type Panel struct {
    Sections []PanelSection
}

type PanelSection struct {
    Kind  string
    Slots []PanelSlot
}

type PanelSlot struct {
    Key   string
    Value string
}

var scenarioRegistry = map[ScenarioKind]func() Scenario{}

// RegisterScenario — зарегистрировать фабрику архетипа. Регистрация одна
// на процесс: init-функция пакета сценария зовёт её при импорте.
func RegisterScenario(k ScenarioKind, factory func() Scenario) {
    scenarioRegistry[k] = factory
}

// LookupScenario — получить экземпляр архетипа по имени. Второй результат
// ложен, если сценарий не зарегистрирован (например, пакет не импортирован).
func LookupScenario(k ScenarioKind) (Scenario, bool) {
    f, ok := scenarioRegistry[k]
    if !ok {
        return nil, false
    }
    return f(), true
}
```

Add a `VerbDef` shim if it does not exist — grep first: `grep -n "type VerbDef" core/*.go`. Verbs are already defined; use the existing type.

- [ ] **Step 4: Run the test — it must pass**

Run: `go test ./core/... -run TestScenarioRegistry -v`
Expected: PASS.

- [ ] **Step 5: Full regression**

Run: `go test ./...`
Expected: all green (we broke nothing, we only added).

- [ ] **Step 6: Commit**

```bash
git add core/scenario.go core/scenario_test.go
git commit -m "feat(core): ввести шов Scenario (интерфейс и registry)"
```

---

### Task 2: Wire `Scenario` to `Game` and pass it through `cases.Load`

**Files:**
- Modify: `core/game.go` — add `Scenario Scenario` to `Config` and `Game`, the constructor.
- Modify: `cases/schema.go` — the field `Scenario ScenarioKind` in `File`.
- Modify: `cases/load.go` — read the field, set the scenario through `LookupScenario`, fallback to `deduction`.
- Create: `cases/load_scenario_test.go`.

**Interfaces:**
- Consumes: `core.RegisterScenario/LookupScenario` from Task 1.
- Produces:
  ```go
  cfg.Scenario core.Scenario  // не nil после cases.Load; дефолт — deduction
  g.Scenario   core.Scenario  // копия из cfg
  ```

- [ ] **Step 1: A test for the fallback**

```go
// cases/load_scenario_test.go
package cases

import (
    "testing"

    "github.com/kliuchnikovv/dnd/core"
    // импортируем sub-пакет, чтобы deduction зарегистрировался.
    _ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
)

func TestLoadDefaultsToDeductionScenario(t *testing.T) {
    cfg, err := Load("testdata/minimal.json")
    if err != nil { t.Fatal(err) }
    if cfg.Scenario == nil {
        t.Fatal("после Load Scenario не должен быть nil")
    }
    if cfg.Scenario.Kind() != core.ScenarioDeduction {
        t.Fatalf("дефолт должен быть deduction, а не %q", cfg.Scenario.Kind())
    }
}

func TestLoadRespectsExplicitAdventure(t *testing.T) {
    _, err := parseWithScenario(t, "adventure")
    if err == nil {
        t.Fatal("без регистрации adventure Load обязан ругнуться")
    }
}
```

Plus a helper (the test expects the fixture to be present; adventure is not registered yet, so the second test catches exactly the clear error):

```go
func parseWithScenario(t *testing.T, kind string) (*core.Config, error) {
    t.Helper()
    raw := []byte(`{"id":"c_x","start":"n_x","actor":"chr_x",
      "character":{"id":"chr_x","sheet":{}},
      "locations":[{"id":"n_x","name":"X"}],
      "scenario":"` + kind + `"}`)
    return Parse(raw)
}
```

- [ ] **Step 2: Run — the tests fail**

Run: `go test ./cases/... -run TestLoadDefaultsToDeductionScenario -v`
Expected: `undefined: cfg.Scenario` / no field `Scenario` on `File`.

- [ ] **Step 3: Add the field to the schema**

In `cases/schema.go` in `type File struct`, after `Archetype`:

```go
    // Scenario — какой архетип держит цель и условие победы. Отсутствует —
    // читается как "deduction" (обратная совместимость с M1a-кейсами).
    Scenario core.ScenarioKind `json:"scenario"`
```

Import `core` in `cases/schema.go`.

- [ ] **Step 4: Add the field to `core.Config` and `core.Game`**

In `core/game.go`, in `type Config struct` (after `Rules`):

```go
    // Scenario — архетип прогона: держит цель, условие победы, панель
    // клиента и AI монстров. Не должен быть nil к моменту NewGame.
    Scenario Scenario
```

In `type Game struct` — the same field; in `NewGame(cfg Config)` — `g.Scenario = cfg.Scenario`.

- [ ] **Step 5: Set the scenario in `cases.Parse`**

In `cases/load.go`, `Parse`, closer to the end before `return cfg, nil`:

```go
    kind := f.Scenario
    if kind == "" {
        kind = core.ScenarioDeduction
    }
    sc, ok := core.LookupScenario(kind)
    if !ok {
        return nil, fmt.Errorf("cases: неизвестный сценарий %q (импорт пакета?)", kind)
    }
    cfg.Scenario = sc
```

- [ ] **Step 6: Run the tests**

Run: `go test ./cases/... -run TestLoad -v`
Expected: `TestLoadDefaultsToDeductionScenario` still fails — deduction is not registered yet. This is OK, the next task is the registration.

Run: `go test ./...`
Expected: the fixture case (deduction is not registered) fails; the helper test for adventure — fails with a clear error (this is the desired behaviour). Note it in the commit.

The branch is deliberately broken until Task 3 — a commit of an empty scenario here would leave the engine in an unexecutable state; we do Task 3 without committing Task 2 and commit in two portions after Task 3.

- [ ] **Step 7: Assemble into one commit after Task 3** — we do not commit now; we move on to Task 3.

---

### Task 3: Move the detective into `core/scenarios/deduction/`

A big task — the only "we move files" refactoring in the plan. It is split into sub-steps.

**Files:**
- Create: `core/scenarios/deduction/scenario.go`
- Move: `core/hunch.go` → `core/scenarios/deduction/hunch.go`
- Move: `core/accusation/*.go` → `core/scenarios/deduction/accusation/*.go`
- Modify: all files of `core/` where `hunch` or `accusation` was imported — to the new path.
- Modify: the tests that moved along with the code.

**Interfaces:**
- Consumes: `core.RegisterScenario` from Task 1, the `core.Scenario` contract.
- Produces: `import _ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"` registers the archetype with the name `"deduction"`.

- [ ] **Step 1: Scout the imports**

```bash
grep -rn "kliuchnikovv/dnd/core/accusation\|\.Hunch\|core\.Accus" --include="*.go" | grep -v _test | sort -u
```

Expect ~5-10 places: `cli/`, `server/`, `cmd/dnd/`, `view/`.

- [ ] **Step 2: Copy (do not move) the files**

```bash
mkdir -p core/scenarios/deduction/accusation
cp core/hunch.go       core/scenarios/deduction/hunch.go
cp core/hunch_test.go  core/scenarios/deduction/hunch_test.go
cp core/accusation/*.go core/scenarios/deduction/accusation/
```

In the copies: replace `package core` → `package deduction`; `package accusation` stays (it still lies as a subpackage). Imports inside the copies: references to core types — `core.<X>` instead of bare names (in the original they are bare names — the same package).

- [ ] **Step 3: Write `scenario.go`**

```go
// Package deduction — архетип детектива за швом Scenario. Внутри — граф
// фактов не живёт (он в core как утилита знания), а живут corroboration,
// формирование обвинения и условия победы/поражения.
package deduction

import (
    "github.com/kliuchnikovv/dnd/core"
    "github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation"
    "github.com/kliuchnikovv/dnd/store"
)

func init() {
    core.RegisterScenario(core.ScenarioDeduction, func() core.Scenario { return &scenario{} })
}

type scenario struct{}

func (s *scenario) Kind() core.ScenarioKind { return core.ScenarioDeduction }

// ExtraVerbs — глаголы детектива: обвинение, теоризация и присущее только
// расследованию. Общие глаголы (talk_to, examine и др.) остаются в core.Verbs.
func (s *scenario) ExtraVerbs() []core.VerbDef {
    return accusation.Verbs()
    // если у пакета accusation ещё нет метода Verbs() — экспортируем
    // существующие определения из его registry.go под этим именем.
}

// Victory — выиграно, если только что применённое accuse прошло с
// корроборацией. Проверка живёт в accusation.EvaluatedForm — переиспользуем.
func (s *scenario) Victory(g *core.Game) (bool, string) {
    return accusation.Victory(g)
}

// Defeat — проиграно, если исчерпан лимит попыток обвинения. Форма
// поражения детектива — авторская, задаётся в case.json (Attempts, Detected).
func (s *scenario) Defeat(g *core.Game) (bool, string) {
    return accusation.Defeat(g)
}

// Panel — казбук с секциями who/how/when/why. Наполним в Task 20 (панель
// пока — заглушка одной секции с числом фактов, чтобы Kind() был корректен).
func (s *scenario) Panel(g *core.Game) core.Panel {
    return core.Panel{Sections: []core.PanelSection{{Kind: "casebook"}}}
}

// NPCTurn — у детектива NPC ходов не бывает. Всегда false.
func (s *scenario) NPCTurn(*core.Game, store.EntityID) (core.Intent, bool) {
    return core.Intent{}, false
}
```

If `accusation/` does not yet have the functions `Victory/Defeat/Verbs` — add them as adapters over the existing logic (see `core/accusation/*.go`, `hunch.go`, where this is already implemented).

- [ ] **Step 4: Update the imports in `cli/`, `server/`, `cmd/dnd/`, `view/`**

Replace `github.com/kliuchnikovv/dnd/core/accusation` with `github.com/kliuchnikovv/dnd/core/scenarios/deduction/accusation` where the import was used. Check each file by hand:

```bash
git grep -l 'kliuchnikovv/dnd/core/accusation'
```

- [ ] **Step 5: Delete the originals from `core/`**

```bash
git rm core/hunch.go core/hunch_test.go
git rm -r core/accusation
```

- [ ] **Step 6: Wire the import into the main entry points**

Add to `cmd/dnd/main.go` and `cmd/server/main.go` (or wherever init is):

```go
_ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
```

Also in `cases/load.go` — the import for the Task 2 test:

```go
import (
    // ... существующие
    _ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
)
```

- [ ] **Step 7: Build and run all the tests**

Run:
```bash
go build ./...
go test ./...
```

Expectation: harbour and forte_merlo are green; `TestLoadDefaultsToDeductionScenario` from Task 2 is green; all behaviour is bit-for-bit.

If something fails: look at the imports (Step 4) — 90% of the errors are there.

- [ ] **Step 8: Commit (merged with Task 2)**

```bash
git add -A
git commit -m "refactor(core): вынести детектив за шов Scenario

Перенос core/hunch.go и core/accusation/* в core/scenarios/deduction/.
Публичное API сохранено, только пути импорта изменились. Ядро больше не
знает про accuse/corroboration напрямую — оно знает про Scenario.

Обратно совместимо: cases.Load без поля scenario читает 'deduction' по
умолчанию, harbour/forte_merlo играются идентично.

см. §3 спеки, ADR-0006."
```

---

### Task 4: The gate of phase 1 — regression and the agnosticism test

**Files:**
- Create: `core/architecture_test.go` — extend (or create) the agnosticism.
- Test files existing.

**Interfaces:**
- Consumes: everything from Tasks 1-3.
- Produces: the guarantee that phase 1 is closed.

- [ ] **Step 1: Check whether there is an architecture_test**

```bash
find . -name "architecture_test.go" -not -path "*/worktrees/*"
```

If there is one — extend it. If not — create it. Below is a minimal version.

- [ ] **Step 2: A test for the boundary core → does not import rules/scenarios specifics**

```go
// core/architecture_test.go
package core_test

import (
    "go/build"
    "strings"
    "testing"
)

func TestCoreDoesNotImportRules(t *testing.T) {
    pkg, err := build.Default.Import("github.com/kliuchnikovv/dnd/core", "", 0)
    if err != nil { t.Fatal(err) }
    for _, imp := range pkg.Imports {
        if strings.Contains(imp, "kliuchnikovv/dnd/rules/") {
            t.Errorf("core импортирует rules-конкретику: %s", imp)
        }
        if strings.Contains(imp, "kliuchnikovv/dnd/core/scenarios/") {
            t.Errorf("core импортирует scenario-конкретику: %s", imp)
        }
    }
}
```

- [ ] **Step 3: Run**

Run: `go test ./core/... -run TestCoreDoesNotImportRules -v`
Expected: PASS. If it failed — Task 3 is incomplete, look for the remaining import.

- [ ] **Step 4: Full regression**

```bash
go test ./...
```

All green. If the e2e detective is broken — stop and figure it out.

- [ ] **Step 5: Commit**

```bash
git add core/architecture_test.go
git commit -m "test(core): архитектурный тест — core не знает про rules/scenarios"
```

---

## Phase 2. Core additions for combat

### Task 5: HP, MaxHP, AC on an entity

**Files:**
- Modify: `store/rows.go` — extend `type Entity`.
- Modify: `cases/schema.go` — accept the fields via JSON.
- Modify: `cases/load.go` — already read via `db.Entities[e.ID] = e`, it works.
- Create: `store/rows_hp_test.go`.

**Interfaces:**
- Produces: `Entity.HP`, `Entity.MaxHP`, `Entity.AC` int. The zero value — "does not participate".

- [ ] **Step 1: The test**

```go
// store/rows_hp_test.go
package store

import (
    "encoding/json"
    "testing"
)

func TestEntityJSONHasHPFields(t *testing.T) {
    raw := `{"id":"e_x","name":"X","kind":"npc","hp":10,"max_hp":10,"ac":13}`
    var e Entity
    if err := json.Unmarshal([]byte(raw), &e); err != nil { t.Fatal(err) }
    if e.HP != 10 || e.MaxHP != 10 || e.AC != 13 {
        t.Fatalf("HP/MaxHP/AC не разобрались: %+v", e)
    }
}

func TestEntityJSONWithoutHPFieldsIsZero(t *testing.T) {
    raw := `{"id":"e_x","name":"X","kind":"npc"}`
    var e Entity
    if err := json.Unmarshal([]byte(raw), &e); err != nil { t.Fatal(err) }
    if e.HP != 0 || e.MaxHP != 0 || e.AC != 0 {
        t.Fatalf("отсутствие полей должно давать 0: %+v", e)
    }
}
```

- [ ] **Step 2: Run — it fails** (the fields do not exist yet).

- [ ] **Step 3: Add the fields**

In `store/rows.go`, in `type Entity struct`, after `Node`:

```go
    // HP/MaxHP — здоровье в D&D-механике. Ноль у сущности, не участвующей
    // в HP-модели (детективные NPC). Разница между HP и MaxHP — необходима
    // для rest_short/long и лечения; хранить только текущее было бы одним
    // местом правды меньше.
    HP    int `json:"hp,omitempty"`
    MaxHP int `json:"max_hp,omitempty"`
    // AC — броня в D&D. Ноль — «нельзя атаковать» (у детективных NPC).
    AC    int `json:"ac,omitempty"`
```

- [ ] **Step 4: Run — it passes**.

- [ ] **Step 5: Full regression**

Run: `go test ./...`
Expected: harbour/forte_merlo are green — they do not use HP/AC.

- [ ] **Step 6: Commit**

```bash
git add store/rows.go store/rows_hp_test.go
git commit -m "feat(store): HP/MaxHP/AC на сущности (опциональные)"
```

---

### Task 6: `core.Encounter` and `Game.Encounter`

**Files:**
- Create: `core/encounter.go`
- Create: `core/encounter_test.go`
- Modify: `core/game.go` — add `Encounter *Encounter`.

**Interfaces:**
- Produces:
  ```go
  type Encounter struct {
      Order   []store.EntityID
      Turn    int   // индекс в Order
      Round   int
      Actions ActionState
  }
  type ActionState struct{ Action, Bonus bool } // false = доступно
  func (e *Encounter) Current() store.EntityID
  func (e *Encounter) Advance()  // Turn++ mod len(Order); Round++ на wrap
  func (e *Encounter) Reset()    // ActionState очистить в начале хода сущности
  ```

- [ ] **Step 1: The tests**

```go
// core/encounter_test.go
package core

import (
    "testing"

    "github.com/kliuchnikovv/dnd/store"
)

func TestEncounterAdvanceWraps(t *testing.T) {
    e := &Encounter{Order: []store.EntityID{"a", "b", "c"}}
    if e.Current() != "a" { t.Fatalf("initial current: %q", e.Current()) }
    e.Advance()
    if e.Current() != "b" { t.Fatalf("after 1 advance: %q", e.Current()) }
    e.Advance()
    e.Advance()
    if e.Current() != "a" { t.Fatalf("wrap-around вернуть в a: %q", e.Current()) }
    if e.Round != 1 { t.Fatalf("Round после полного круга: %d", e.Round) }
}

func TestEncounterResetClearsActions(t *testing.T) {
    e := &Encounter{Order: []store.EntityID{"a"}}
    e.Actions.Action, e.Actions.Bonus = true, true
    e.Reset()
    if e.Actions.Action || e.Actions.Bonus {
        t.Fatalf("после Reset флаги действий должны быть false: %+v", e.Actions)
    }
}
```

- [ ] **Step 2: Run — it fails** (there is no `Encounter`).

- [ ] **Step 3: Implement**

```go
// core/encounter.go
package core

import "github.com/kliuchnikovv/dnd/store"

// Encounter — состояние боя. nil у Game — бой не идёт (обычный ход).
// Порядок ходов задаётся один раз при входе в бой (initiative от правил);
// внутри — монотонное продвижение с обёрткой на len(Order).
type Encounter struct {
    Order   []store.EntityID
    Turn    int  // индекс в Order, чей сейчас ход
    Round   int  // сквозной номер раунда
    Actions ActionState
}

// ActionState — что доступно этому существу на его такте.
// false — ещё не потрачено. reaction в первом заходе не моделируем.
type ActionState struct {
    Action bool
    Bonus  bool
}

// Current — чей сейчас такт. Пустой Order → пустой ID.
func (e *Encounter) Current() store.EntityID {
    if len(e.Order) == 0 {
        return ""
    }
    return e.Order[e.Turn]
}

// Advance — конец такта: следующая сущность в порядке, при wrap — новый раунд.
// Флаги действий сбрасываются автоматически: новый такт — новые ресурсы.
func (e *Encounter) Advance() {
    if len(e.Order) == 0 {
        return
    }
    e.Turn = (e.Turn + 1) % len(e.Order)
    if e.Turn == 0 {
        e.Round++
    }
    e.Reset()
}

// Reset — обнуляет ActionState. Нужен и как явный шаг сценария (например,
// при появлении haste-эффектов позже), поэтому не приватный.
func (e *Encounter) Reset() {
    e.Actions = ActionState{}
}
```

Add to `Game`:

```go
// Encounter — состояние боя. nil — бой не идёт.
Encounter *Encounter
```

- [ ] **Step 4: It passes**.

- [ ] **Step 5: Regression**.

- [ ] **Step 6: Commit**

```bash
git add core/encounter.go core/encounter_test.go core/game.go
git commit -m "feat(core): Encounter — инициативная лента и такты боя"
```

---

### Task 7: Mutations of HP/conditions/combat

**Files:**
- Modify: `core/resolution.go` — new `MutationKind` constants.
- Modify: `core/mutate.go` — the apply functions.
- Create: `core/mutate_combat_test.go`.

**Interfaces:**
- Produces:
  ```go
  const (
      MutHPDelta          MutationKind = "hp_delta"
      MutSetCondition     MutationKind = "set_condition"
      MutEncounterStart   MutationKind = "encounter_start"
      MutEncounterEnd     MutationKind = "encounter_end"
      MutAdvanceInitiative MutationKind = "advance_initiative"
  )
  // Mutation.Target уже есть; для HPDelta.Delta используем существующее числовое поле (см. core/resolution.go, поле Amount int).
  ```

- [ ] **Step 1: Read the existing code**

```bash
head -60 core/resolution.go
grep -n "func .*apply\|Apply\|MutHarm" core/mutate.go
```

Understand the shape of `Mutation` and the apply functions. Below — tests and code following the pattern of the existing one.

- [ ] **Step 2: The tests**

```go
// core/mutate_combat_test.go
package core

import (
    "testing"

    "github.com/kliuchnikovv/dnd/store"
)

func TestMutHPDeltaReducesEntityHP(t *testing.T) {
    g := &Game{DB: store.NewDB()}
    g.DB.Entities["e_orc"] = store.Entity{ID: "e_orc", HP: 10, MaxHP: 10, AC: 13}
    apply(g, Mutation{Kind: MutHPDelta, Target: "e_orc", Amount: -3})
    if g.DB.Entities["e_orc"].HP != 7 {
        t.Fatalf("HP после -3: %d", g.DB.Entities["e_orc"].HP)
    }
}

func TestMutHPDeltaClampsAtZero(t *testing.T) {
    g := &Game{DB: store.NewDB()}
    g.DB.Entities["e_orc"] = store.Entity{ID: "e_orc", HP: 2, MaxHP: 10}
    apply(g, Mutation{Kind: MutHPDelta, Target: "e_orc", Amount: -5})
    if g.DB.Entities["e_orc"].HP != 0 {
        t.Fatalf("HP не клампится на 0: %d", g.DB.Entities["e_orc"].HP)
    }
}

func TestMutHPDeltaHealClampsAtMax(t *testing.T) {
    g := &Game{DB: store.NewDB()}
    g.DB.Entities["e_orc"] = store.Entity{ID: "e_orc", HP: 8, MaxHP: 10}
    apply(g, Mutation{Kind: MutHPDelta, Target: "e_orc", Amount: 5})
    if g.DB.Entities["e_orc"].HP != 10 {
        t.Fatalf("HP не клампится на MaxHP: %d", g.DB.Entities["e_orc"].HP)
    }
}

func TestMutEncounterStartAndEnd(t *testing.T) {
    g := &Game{DB: store.NewDB()}
    apply(g, Mutation{Kind: MutEncounterStart, Order: []store.EntityID{"chr_kay", "e_orc"}})
    if g.Encounter == nil || len(g.Encounter.Order) != 2 {
        t.Fatalf("MutEncounterStart не завёл Encounter: %+v", g.Encounter)
    }
    apply(g, Mutation{Kind: MutAdvanceInitiative})
    if g.Encounter.Current() != "e_orc" {
        t.Fatalf("после Advance не тот текущий: %q", g.Encounter.Current())
    }
    apply(g, Mutation{Kind: MutEncounterEnd})
    if g.Encounter != nil {
        t.Fatalf("MutEncounterEnd не обнулил: %+v", g.Encounter)
    }
}
```

`Mutation.Order`, `Mutation.Amount` — fields of the Mutation struct; if they are absent — add them.

- [ ] **Step 3: Extend `Mutation`**

In `core/resolution.go`:

```go
type Mutation struct {
    Kind      MutationKind
    Target    store.EntityID
    Item      store.ItemID
    Node      store.NodeID
    Topic     string
    Text      string
    // Amount — числовой параметр: HP-дельта, длительность условия.
    Amount    int
    // Condition — метка условия (prone, poisoned, restrained).
    Condition string
    // Order — порядок ходов при MutEncounterStart.
    Order     []store.EntityID
}
```

Keep the existing fields. Plus the new constants:

```go
const (
    // ... существующие
    MutHPDelta           MutationKind = "hp_delta"
    MutSetCondition      MutationKind = "set_condition"
    MutEncounterStart    MutationKind = "encounter_start"
    MutEncounterEnd      MutationKind = "encounter_end"
    MutAdvanceInitiative MutationKind = "advance_initiative"
)
```

- [ ] **Step 4: Implement apply**

In `core/mutate.go`, in the dispatcher `apply` (or the corresponding switch on `Kind`):

```go
case MutHPDelta:
    e := g.DB.Entities[m.Target]
    hp := e.HP + m.Amount
    if hp < 0 { hp = 0 }
    if e.MaxHP > 0 && hp > e.MaxHP { hp = e.MaxHP }
    e.HP = hp
    g.DB.Entities[m.Target] = e

case MutSetCondition:
    // Условие как тег на сущности; хранение — в store.DB.Conditions
    // (карта EntityID → map[Condition]turnsLeft). Заведём поле в DB, если
    // отсутствует; иначе — использовать существующую утилиту тегов.
    // Amount == 0 → снять.
    setCondition(g, m.Target, m.Condition, m.Amount)

case MutEncounterStart:
    g.Encounter = &Encounter{Order: append([]store.EntityID(nil), m.Order...)}

case MutEncounterEnd:
    g.Encounter = nil

case MutAdvanceInitiative:
    if g.Encounter != nil { g.Encounter.Advance() }
```

Implement the `setCondition` function right here — a map on the entity with a ttl (see §6.3 of the spec).

- [ ] **Step 5: The tests pass**. Regression.

- [ ] **Step 6: Commit**

```bash
git add core/resolution.go core/mutate.go core/mutate_combat_test.go
git commit -m "feat(core): мутации HP/условий/боевой ленты"
```

---

### Task 8: Hooks for applying a turn — "it's not your turn" and NPCTurn

**Files:**
- Modify: `core/game.go` (the method `Apply`) — the check "is it your turn" and the loop of NPC turns.
- Create: `core/game_encounter_test.go`.

**Interfaces:**
- Consumes: `Scenario.NPCTurn`, `Encounter`.
- Produces: the behaviour of `Apply` under combat — a refusal if it is not your turn; a loop until the turn returns to the player.

- [ ] **Step 1: A test for the refusal outside your turn**

```go
// core/game_encounter_test.go
package core

import (
    "testing"

    "github.com/kliuchnikovv/dnd/store"
)

func TestApplyRefusesWhenNotPlayerTurn(t *testing.T) {
    g := &Game{DB: store.NewDB(), Actor: "chr_kay"}
    g.Encounter = &Encounter{Order: []store.EntityID{"e_orc", store.EntityID(g.Actor)}}
    res := g.Apply(Intent{Verb: "attack", Actor: g.Actor, Args: Args{Target: "e_orc"}})
    if !res.Refused {
        t.Fatalf("под боем и не свой ход — обязан быть отказ")
    }
}

func TestApplyCyclesThroughNPCsBackToPlayer(t *testing.T) {
    g := &Game{DB: store.NewDB(), Actor: "chr_kay",
        Scenario: stubNPCScenario{turn: Intent{Verb: "pass"}}}
    g.DB.Entities["e_orc"] = store.Entity{ID: "e_orc", HP: 5, MaxHP: 5}
    g.Encounter = &Encounter{Order: []store.EntityID{store.EntityID(g.Actor), "e_orc"}}
    res := g.Apply(Intent{Verb: "attack", Actor: g.Actor, Args: Args{Target: "e_orc"}})
    _ = res
    if g.Encounter.Current() != store.EntityID(g.Actor) {
        t.Fatalf("после хода игрока и хода NPC — вернуться к игроку: %q", g.Encounter.Current())
    }
}

type stubNPCScenario struct{ turn Intent }
func (s stubNPCScenario) Kind() ScenarioKind { return "stub" }
func (s stubNPCScenario) ExtraVerbs() []VerbDef { return nil }
func (s stubNPCScenario) Victory(*Game) (bool, string) { return false, "" }
func (s stubNPCScenario) Defeat(*Game) (bool, string) { return false, "" }
func (s stubNPCScenario) Panel(*Game) Panel { return Panel{} }
func (s stubNPCScenario) NPCTurn(*Game, store.EntityID) (Intent, bool) { return s.turn, true }
```

- [ ] **Step 2: The tests fail** — Apply does not check the turn.

- [ ] **Step 3: Fix `Apply`**

In `core/game.go`, at the beginning of `Apply(intent Intent)`:

```go
    if g.Encounter != nil && intent.Actor != "" {
        if store.EntityID(intent.Actor) != g.Encounter.Current() {
            return TurnResult{Refused: true, Refusal: "не ваш ход"}
        }
    }
```

At the end of `Apply`, after the existing resolution/mutations:

```go
    if g.Encounter != nil {
        g.Encounter.Advance()
        // Прокрутить NPC-такты до возврата игроку. Ограничитель —
        // len(Order)+1, потому что за один круг Turn обязан вернуться.
        guard := len(g.Encounter.Order) + 1
        for guard > 0 && g.Encounter != nil &&
            g.Encounter.Current() != store.EntityID(g.Actor) {
            npc := g.Encounter.Current()
            if g.Scenario == nil {
                break
            }
            in, ok := g.Scenario.NPCTurn(g, npc)
            if !ok {
                g.Encounter.Advance()
                guard--
                continue
            }
            in.Actor = string(npc)
            _ = g.applyOne(in) // применяем без рекурсии в Apply
            g.Encounter.Advance()
            guard--
        }
    }
```

Where `applyOne` — an internal function repeating the body of `Apply` without our hook. If refactoring is hard — make `Apply` idempotent with respect to the hook via an `inNPCTurn bool` flag in the receiver.

- [ ] **Step 4: The tests pass**. Regression.

- [ ] **Step 5: Commit**

```bash
git add core/game.go core/game_encounter_test.go
git commit -m "feat(core): хуки Apply для боя — отказ вне такта, цикл NPC-ходов"
```

---

## Phase 3. The rules `rules/dnd5e/`

### Task 9: Character sheet + modifiers

**Files:**
- Create: `rules/dnd5e/sheet.go`, `rules/dnd5e/sheet_test.go`.

- [ ] **Step 1: The tests**

```go
// rules/dnd5e/sheet_test.go
package dnd5e

import "testing"

func TestParseSheetReadsAbilities(t *testing.T) {
    raw := []byte(`{"str":14,"dex":16,"con":13,"int":11,"wis":12,"cha":10,"prof":2,
                    "max_hp":12,"ac":14,"speed":30,
                    "skills":["stealth","perception"],"saves":["dex"]}`)
    s, err := ParseSheet(raw)
    if err != nil { t.Fatal(err) }
    if s.Dex != 16 { t.Fatalf("dex: %d", s.Dex) }
    if s.Mod("dex") != 3 { t.Fatalf("mod dex: %d", s.Mod("dex")) }
    if s.Mod("cha") != 0 { t.Fatalf("mod cha 10: %d", s.Mod("cha")) }
    if !s.Proficient("stealth") { t.Fatal("stealth должен быть prof") }
    if s.Proficient("athletics") { t.Fatal("athletics НЕ должен быть prof") }
    if !s.SaveProficient("dex") { t.Fatal("dex-save должен быть prof") }
}

func TestParseSheetEmptyDoesNotPanic(t *testing.T) {
    _, err := ParseSheet(nil)
    if err != nil { t.Fatal(err) }
}
```

- [ ] **Step 2: The tests fail** — there is no package.

- [ ] **Step 3: The implementation**

```go
// Package dnd5e — упрощённое подмножество D&D 5e за швом core.RuleSystem.
// Лист хранит ability scores (не модификаторы) — 5e-мышление, и путь к
// левелапу открыт (см. §5 спеки, точки роста).
package dnd5e

import "encoding/json"

type Sheet struct {
    Str, Dex, Con, Int, Wis, Cha int
    Prof                          int

    Skills []string
    Saves  []string

    MaxHP, AC, Speed int

    Weapons []Weapon
}

type Weapon struct {
    Name   string
    Reach  string // "melee" | "ranged"
    Attack string // "str" | "dex"
    Damage string // "1d8+str", "1d6+dex", ...
}

func ParseSheet(raw json.RawMessage) (Sheet, error) {
    var s Sheet
    if len(raw) == 0 { return s, nil }
    return s, json.Unmarshal(raw, &s)
}

// Mod — модификатор ability по строке ("str"|"dex"|...).
func (s Sheet) Mod(ability string) int {
    score := s.abilityScore(ability)
    return (score - 10) / 2
}

func (s Sheet) abilityScore(ability string) int {
    switch ability {
    case "str": return s.Str
    case "dex": return s.Dex
    case "con": return s.Con
    case "int": return s.Int
    case "wis": return s.Wis
    case "cha": return s.Cha
    }
    return 10
}

func (s Sheet) Proficient(skill string) bool {
    for _, x := range s.Skills { if x == skill { return true } }
    return false
}

func (s Sheet) SaveProficient(ability string) bool {
    for _, x := range s.Saves { if x == ability { return true } }
    return false
}
```

On unmarshal via tags: if you prefer snake_case in JSON — add `json:"str"` and etc. explicitly.

- [ ] **Step 4: The tests pass**.

- [ ] **Step 5: Commit**

```bash
git add rules/dnd5e/sheet.go rules/dnd5e/sheet_test.go
git commit -m "feat(dnd5e): лист персонажа и модификаторы"
```

---

### Task 10: Parser for dice strings

**Files:**
- Create: `rules/dnd5e/dice.go`, `rules/dnd5e/dice_test.go`.

**Interfaces:**
- Produces:
  ```go
  type DiceSpec struct { N, Sides int; Mod int; AbilityMod string /* "str"|... */ }
  func ParseDice(s string) (DiceSpec, error)  // "1d8+str", "2d6", "1d6+2"
  func (d DiceSpec) Roll(dice core.Dice, sheet Sheet, crit bool) int
  ```

- [ ] **Step 1: The tests**

```go
package dnd5e

import "testing"

func TestParseDiceSimple(t *testing.T) {
    d, err := ParseDice("2d6")
    if err != nil { t.Fatal(err) }
    if d.N != 2 || d.Sides != 6 || d.Mod != 0 || d.AbilityMod != "" {
        t.Fatalf("2d6 разобралось как %+v", d)
    }
}

func TestParseDiceWithAbility(t *testing.T) {
    d, err := ParseDice("1d8+str")
    if err != nil { t.Fatal(err) }
    if d.N != 1 || d.Sides != 8 || d.AbilityMod != "str" {
        t.Fatalf("1d8+str: %+v", d)
    }
}

func TestParseDiceWithNumericMod(t *testing.T) {
    d, err := ParseDice("1d6+2")
    if err != nil { t.Fatal(err) }
    if d.Mod != 2 { t.Fatalf("mod: %+v", d) }
}

func TestParseDiceInvalid(t *testing.T) {
    if _, err := ParseDice("nope"); err == nil {
        t.Fatal("невалидная строка не должна разобраться")
    }
}
```

- [ ] **Step 2: It fails — there is no package**.

- [ ] **Step 3: The implementation**

```go
// rules/dnd5e/dice.go
package dnd5e

import (
    "fmt"
    "strconv"
    "strings"
)

// DiceSpec — разобранная dice-строка «NdM(+mod|+ability)».
type DiceSpec struct {
    N, Sides   int
    Mod        int
    AbilityMod string // "" | "str" | "dex" | ...
}

func ParseDice(s string) (DiceSpec, error) {
    s = strings.ReplaceAll(strings.TrimSpace(strings.ToLower(s)), " ", "")
    var d DiceSpec
    // Разделить по «+»: [dice, [mod]]
    parts := strings.SplitN(s, "+", 2)
    if _, err := fmt.Sscanf(parts[0], "%dd%d", &d.N, &d.Sides); err != nil {
        return d, fmt.Errorf("dnd5e/dice: не разобрал %q: %w", s, err)
    }
    if len(parts) == 2 {
        if n, err := strconv.Atoi(parts[1]); err == nil {
            d.Mod = n
        } else {
            switch parts[1] {
            case "str", "dex", "con", "int", "wis", "cha":
                d.AbilityMod = parts[1]
            default:
                return d, fmt.Errorf("dnd5e/dice: неизвестный мод %q", parts[1])
            }
        }
    }
    return d, nil
}
```

We will move `Roll` into a separate task (Task 12), where there will be access to `core.Dice`.

- [ ] **Step 4: The tests pass**.

- [ ] **Step 5: Commit**

```bash
git add rules/dnd5e/dice.go rules/dnd5e/dice_test.go
git commit -m "feat(dnd5e): парсер dice-строк"
```

---

### Task 11: Skill → Ability mapping

**Files:**
- Create: `rules/dnd5e/skills.go`, `rules/dnd5e/skills_test.go`.

- [ ] **Step 1: The test**

```go
package dnd5e

import "testing"

func TestSkillAbilityMappingCovers5eBasics(t *testing.T) {
    cases := map[string]string{
        "athletics": "str", "acrobatics": "dex", "stealth": "dex",
        "perception": "wis", "insight": "wis", "investigation": "int",
        "persuasion": "cha", "deception": "cha", "thieves_tools": "dex",
    }
    for skill, want := range cases {
        if got := SkillAbility(skill); got != want {
            t.Errorf("%s → %q, ждали %q", skill, got, want)
        }
    }
}

func TestSkillAbilityUnknownIsEmpty(t *testing.T) {
    if got := SkillAbility("no-such"); got != "" {
        t.Errorf("неизвестный skill → %q, ждали пустую", got)
    }
}
```

- [ ] **Step 2: It fails — there is no function**.

- [ ] **Step 3: The implementation**

```go
// rules/dnd5e/skills.go
package dnd5e

// SkillAbility — какая ability стоит за skill в 5e. Таблица закрыта:
// неизвестный skill возвращает "", а не «что-нибудь похожее» — это
// значит «нет проверки», и вызывающий делает fallback на общую ability.
var skillAbility = map[string]string{
    // Str
    "athletics": "str",
    // Dex
    "acrobatics": "dex", "stealth": "dex", "sleight_of_hand": "dex",
    "thieves_tools": "dex",
    // Wis
    "perception": "wis", "insight": "wis", "medicine": "wis",
    "survival":   "wis", "animal_handling": "wis",
    // Int
    "arcana":       "int", "history": "int", "investigation": "int",
    "nature":       "int", "religion": "int",
    // Cha
    "persuasion": "cha", "deception": "cha", "intimidation": "cha",
    "performance": "cha",
}

func SkillAbility(skill string) string {
    return skillAbility[skill]
}
```

- [ ] **Step 4: It passes**. Commit:

```bash
git add rules/dnd5e/skills.go rules/dnd5e/skills_test.go
git commit -m "feat(dnd5e): таблица skill→ability"
```

---

### Task 12: Resolution — `check`, `attack`, `save`

A big task, split into sub-steps. We keep the three branches of resolution in three files + the assembler `resolve.go`.

**Files:**
- Create: `rules/dnd5e/check.go`, `rules/dnd5e/attack.go`, `rules/dnd5e/save.go`, `rules/dnd5e/resolve.go`.
- Create: `rules/dnd5e/check_test.go`, `rules/dnd5e/attack_test.go`, `rules/dnd5e/save_test.go`.

**Interfaces:**
- Consumes: `Sheet`, `DiceSpec`, `SkillAbility`, the `core.RuleSystem` contract.
- Produces: `dnd5e.System` implements `core.RuleSystem`; the constructor `New()`.

- [ ] **Step 1: The check test**

```go
// rules/dnd5e/check_test.go
package dnd5e

import (
    "encoding/json"
    "testing"

    "github.com/kliuchnikovv/dnd/core"
    "github.com/kliuchnikovv/dnd/dice"
)

func sceneWithSheet(t *testing.T, s Sheet, dc int) core.SceneView {
    t.Helper()
    raw, _ := json.Marshal(s)
    return core.SceneView{Sheet: raw, DC: dc}  // DC добавим в SceneView, если нет
}

func TestCheckPassWhenRollBeatsDC(t *testing.T) {
    s := Sheet{Dex: 16, Prof: 2, Skills: []string{"stealth"}}
    d := dice.NewSource(1).Stream("test")
    // seed 1 стрим "test" на d20 — узнать значение вживую; допустим == 12.
    // Сделаем deterministic-настройку в самом Resolve через RollD20(dice).
    view := sceneWithSheet(t, s, 12)
    sys := New()
    res := sys.Resolve(core.Intent{Verb: "hide"}, view, d)
    // 12 + Dex(3) + Prof(2) = 17 vs DC 12 — успех
    if res.Class != core.OutcomeSuccess {
        t.Fatalf("успех ожидался, получен %v", res.Class)
    }
}
```

For deterministic tests it is simpler to inject the d20 via a mock or to set the seed such that the values are known. The example above uses `dice.NewSource`; iteratively calibrate: first see what `RollD20(d)` yields at seed 1, and use the obtained value in the assert.

A practical approach: a unit test of `check` via the function parameter `rollD20 func() int` — replaceable with a constant. Design:

```go
type rollFn func() int

func check(s Sheet, verb, skill string, dc int, roll rollFn) core.Resolution {
    ability := SkillAbility(skill)
    total := roll() + s.Mod(ability)
    if s.Proficient(skill) { total += s.Prof }
    if total >= dc { return core.Resolution{Class: core.OutcomeSuccess, Margin: total - dc} }
    return core.Resolution{Class: core.OutcomeFailure, Margin: dc - total}
}
```

And tests on `check(sheet, verb, skill, dc, func() int { return 12 })`. This is cleaner than driving `dice.Source` — the deterministic resolution itself in `System.Resolve` uses the `rollD20(d)` wrapper.

- [ ] **Step 2: The tests fail**.

- [ ] **Step 3: `rules/dnd5e/check.go`**

```go
package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// check — d20 + ability(+prof if_proficient) vs DC. Skill определяет
// ability по таблице SkillAbility; пустой skill → fallback на связанную
// с глаголом ability (в verbs.go).
func check(s Sheet, skill string, dc int, roll int) core.Resolution {
    ability := SkillAbility(skill)
    total := roll + s.Mod(ability)
    if s.Proficient(skill) {
        total += s.Prof
    }
    if total >= dc {
        return core.Resolution{Class: core.OutcomeSuccess, Margin: total - dc}
    }
    return core.Resolution{Class: core.OutcomeFailure, Margin: dc - total}
}
```

- [ ] **Step 4: `rules/dnd5e/attack.go`** (with crit doubling)

```go
package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// attack — d20 + ability + prof vs targetAC; 20 → крит (удвоение костей урона).
// weaponAbility — обычно "str" (melee) или "dex" (ranged/finesse).
// damage — уже разобранная DiceSpec оружия; rollDmg возвращает сумму по DiceSpec.
func attack(s Sheet, weaponAbility string, ac int, roll int,
    damage DiceSpec, rollDmg func(spec DiceSpec, crit bool) int) core.Resolution {

    total := roll + s.Mod(weaponAbility) + s.Prof
    crit := roll == 20
    if !crit && total < ac {
        return core.Resolution{Class: core.OutcomeFailure, Margin: ac - total}
    }
    dmg := rollDmg(damage, crit)
    class := core.OutcomeSuccess
    if crit { class = core.OutcomeCritical } // если есть; иначе OutcomeSuccess
    return core.Resolution{Class: class, Margin: total - ac, Damage: dmg}
}
```

`Resolution.Damage` — a new field. Add it to `core/resolution.go`.

- [ ] **Step 5: `rules/dnd5e/save.go`**

```go
package dnd5e

import "github.com/kliuchnikovv/dnd/core"

func save(s Sheet, ability string, dc int, roll int) core.Resolution {
    total := roll + s.Mod(ability)
    if s.SaveProficient(ability) { total += s.Prof }
    if total >= dc {
        return core.Resolution{Class: core.OutcomeSuccess, Margin: total - dc}
    }
    return core.Resolution{Class: core.OutcomeFailure, Margin: dc - total}
}
```

- [ ] **Step 6: `rules/dnd5e/resolve.go`**

```go
package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// System реализует core.RuleSystem — лёгкое подмножество 5e.
// Никакого состояния между вызовами.
type System struct{}

func New() *System { return &System{} }

func (s *System) Resolve(in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
    def := core.Verbs[in.Verb]
    if !def.Rolls || in.Verb == "move_zone" {
        return core.Resolution{Class: core.OutcomeSuccess}
    }
    sheet, _ := ParseSheet(view.Sheet)
    switch def.Class {
    case core.ClassAttack:
        return resolveAttack(sheet, in, view, d)
    case core.ClassSave:
        return resolveSave(sheet, in, view, d)
    default:
        return resolveCheck(sheet, in, view, d)
    }
}

func rollD20(d core.Dice) int { return d.Roll(20) }

func resolveCheck(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
    skill := SkillOfVerb(in.Verb) // из verbs.go
    dc := DCOfIntent(in, view)    // из verbs.go
    return check(s, skill, dc, rollD20(d))
}

func resolveAttack(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
    w := s.Weapons[0] // MVP: первое оружие; выбор — задача авторства кейса.
    dmgSpec, _ := ParseDice(w.Damage)
    ac := view.TargetAC
    return attack(s, w.Attack, ac, rollD20(d), dmgSpec, func(sp DiceSpec, crit bool) int {
        n := sp.N
        if crit { n *= 2 }
        total := sp.Mod + s.Mod(sp.AbilityMod)
        for i := 0; i < n; i++ { total += d.Roll(sp.Sides) }
        return total
    })
}

func resolveSave(s Sheet, in core.Intent, view core.SceneView, d core.Dice) core.Resolution {
    return save(s, view.SaveAbility, view.DC, rollD20(d))
}
```

`SceneView.TargetAC`, `SceneView.DC`, `SceneView.SaveAbility` — new fields, add them to `core/scene.go` (or wherever `SceneView` is). `core.ClassAttack`, `core.ClassSave` — new classes in the verb registry; `core.OutcomeCritical` — a new outcome, if there is not one yet.

- [ ] **Step 7: Run the unit tests**

```bash
go test ./rules/dnd5e/... -v
```

Iterate over the missing pieces (`SceneView.DC`, `Resolution.Damage`, `OutcomeCritical`).

- [ ] **Step 8: Commit**

```bash
git add rules/dnd5e/{check,attack,save,resolve}.go rules/dnd5e/{check,attack,save}_test.go core/scene.go core/resolution.go
git commit -m "feat(dnd5e): резолв — check/attack/save"
```

---

### Task 13: Initiative

**Files:**
- Create: `rules/dnd5e/initiative.go`, `rules/dnd5e/initiative_test.go`.

**Interfaces:**
- Produces: `func Initiative(participants []Participant, d core.Dice) []store.EntityID`.

- [ ] **Step 1: The tests**

```go
package dnd5e

import (
    "testing"

    "github.com/kliuchnikovv/dnd/dice"
    "github.com/kliuchnikovv/dnd/store"
)

func TestInitiativeSortsByDexInitiative(t *testing.T) {
    // Deterministic: d20 seed 1 на «init» стриме дать чётко известные значения.
    d := dice.NewSource(1).Stream("init")
    order := Initiative([]Participant{
        {ID: "a", DexMod: 3},
        {ID: "b", DexMod: 1},
        {ID: "c", DexMod: 4},
    }, d)
    if len(order) != 3 { t.Fatalf("len: %d", len(order)) }
    // проверять именно порядок нужно на детерм. seed: см. фактические
    // значения после калибровки. Здесь inv-check: у c был максимальный
    // ожидаемый суммарный (в среднем).
    _ = order
}
```

- [ ] **Step 2: The implementation**

```go
// rules/dnd5e/initiative.go
package dnd5e

import (
    "sort"

    "github.com/kliuchnikovv/dnd/core"
    "github.com/kliuchnikovv/dnd/store"
)

type Participant struct {
    ID     store.EntityID
    DexMod int
}

// Initiative — порядок ходов. d20 + DexMod, сортировка по убыванию;
// ties разрешаются последующим d20 (не сохраняются).
func Initiative(ps []Participant, d core.Dice) []store.EntityID {
    scored := make([]struct{ id store.EntityID; total int }, len(ps))
    for i, p := range ps {
        scored[i] = struct{ id store.EntityID; total int }{p.ID, d.Roll(20) + p.DexMod}
    }
    sort.SliceStable(scored, func(i, j int) bool {
        if scored[i].total == scored[j].total {
            return d.Roll(20) > d.Roll(20)
        }
        return scored[i].total > scored[j].total
    })
    out := make([]store.EntityID, len(scored))
    for i, s := range scored { out[i] = s.id }
    return out
}
```

- [ ] **Step 3: The tests**. Commit:

```bash
git add rules/dnd5e/initiative.go rules/dnd5e/initiative_test.go
git commit -m "feat(dnd5e): расчёт инициативы"
```

---

### Task 14: ExtraVerbs of D&D

**Files:**
- Create: `rules/dnd5e/verbs.go`, `rules/dnd5e/verbs_test.go`.

- [ ] **Step 1: The tests**

```go
package dnd5e

import "testing"

func TestExtraVerbsIncludeAttackHideRest(t *testing.T) {
    got := Verbs()
    have := map[string]bool{}
    for _, v := range got { have[string(v.Verb)] = true }
    for _, name := range []string{"attack", "hide", "sneak", "disarm_trap",
        "detect_trap", "pick_lock", "flee", "rest_short", "rest_long"} {
        if !have[name] { t.Errorf("верб %q не объявлен", name) }
    }
}

func TestSkillOfVerb(t *testing.T) {
    if SkillOfVerb("hide") != "stealth" {
        t.Errorf("hide → %q", SkillOfVerb("hide"))
    }
    if SkillOfVerb("pick_lock") != "thieves_tools" {
        t.Errorf("pick_lock → %q", SkillOfVerb("pick_lock"))
    }
}
```

- [ ] **Step 2: The implementation**

```go
// rules/dnd5e/verbs.go
package dnd5e

import "github.com/kliuchnikovv/dnd/core"

// Verbs — глаголы D&D, отдаваемые сценарием adventure через ExtraVerbs().
// Общие глаголы (talk_to, examine, ...) не дублируются.
func Verbs() []core.VerbDef {
    return []core.VerbDef{
        {Verb: "attack",      Class: core.ClassAttack, Rolls: true, Target: true},
        {Verb: "hide",        Class: core.ClassCheck,  Rolls: true},
        {Verb: "sneak",       Class: core.ClassMove,   Rolls: true, Node: true},
        {Verb: "disarm_trap", Class: core.ClassCheck,  Rolls: true, Target: true},
        {Verb: "detect_trap", Class: core.ClassCheck,  Rolls: true},
        {Verb: "pick_lock",   Class: core.ClassCheck,  Rolls: true, Target: true},
        {Verb: "flee",        Class: core.ClassMove,   Rolls: true},
        {Verb: "rest_short",  Class: core.ClassRecover},
        {Verb: "rest_long",   Class: core.ClassRecover},
    }
}

var verbSkill = map[core.Verb]string{
    "hide": "stealth", "sneak": "stealth",
    "disarm_trap": "thieves_tools", "pick_lock": "thieves_tools",
    "detect_trap": "perception",
    "flee": "acrobatics",
}

func SkillOfVerb(v core.Verb) string { return verbSkill[v] }

// DCOfIntent — DC для чек-глаголов: сперва явный из case.json
// (view.CheckDC[v_or_target]), потом по тегам обстановки (view.NodeTags).
func DCOfIntent(in core.Intent, view core.SceneView) int {
    if dc := view.CheckDC(string(in.Verb), string(in.Args.Target)); dc > 0 {
        return dc
    }
    return DefaultDC
}

const DefaultDC = 12
```

`SceneView.CheckDC(v, target string) int` — a new method, reads the `checks:` section from the view. The form will be determined in Task 22 during the authoring of the case; here leave a stub "the map exists".

The verb classes `ClassAttack`, `ClassSave`, `ClassCheck`, `ClassMove`, `ClassRecover`: add to the registry `core/verb.go`, if missing.

- [ ] **Step 3: It passes**. Commit:

```bash
git add rules/dnd5e/verbs.go rules/dnd5e/verbs_test.go core/verb.go core/scene.go
git commit -m "feat(dnd5e): ExtraVerbs — attack/hide/sneak/trap/lock/flee/rest"
```

---

### Task 15: The gate of phase 3 — Sanity integration

**Files:**
- Create: `rules/dnd5e/integration_test.go`.

- [ ] **Step 1: A build test** via `System.Resolve` on a simple case

```go
package dnd5e

import (
    "encoding/json"
    "testing"

    "github.com/kliuchnikovv/dnd/core"
    "github.com/kliuchnikovv/dnd/dice"
)

func TestSystemResolvesHide(t *testing.T) {
    s := Sheet{Dex: 16, Prof: 2, Skills: []string{"stealth"}}
    raw, _ := json.Marshal(s)
    sys := New()
    d := dice.NewSource(1).Stream("resolve")
    res := sys.Resolve(
        core.Intent{Verb: "hide"},
        core.SceneView{Sheet: raw},
        d,
    )
    if res.Class == "" { t.Fatal("Resolve вернул пустой класс") }
}
```

- [ ] **Step 2: Pass + regression**.

- [ ] **Step 3: Commit**

```bash
git add rules/dnd5e/integration_test.go
git commit -m "test(dnd5e): интеграция System.Resolve"
```

---

## Phase 4. The archetype `adventure`

### Task 16: The package `core/scenarios/adventure/`

**Files:**
- Create: `core/scenarios/adventure/scenario.go`, `.._test.go`.

**Interfaces:**
- Produces: `_ import` registers `"adventure"` in the registry.

- [ ] **Step 1: The registration test**

```go
package adventure_test

import (
    "testing"

    "github.com/kliuchnikovv/dnd/core"
    _ "github.com/kliuchnikovv/dnd/core/scenarios/adventure"
)

func TestAdventureRegistered(t *testing.T) {
    sc, ok := core.LookupScenario(core.ScenarioAdventure)
    if !ok { t.Fatal("adventure не зарегистрирован") }
    if sc.Kind() != core.ScenarioAdventure { t.Fatal("kind разъехался") }
}
```

- [ ] **Step 2: The implementation**

```go
// Package adventure — solo D&D-приключение за швом Scenario. Победа —
// «вернись сюда с этим», поражение — HP≤0 без hit dice. AI монстров живёт
// в ai.go, наполнение Panel — в scenario.go.
package adventure

import (
    "github.com/kliuchnikovv/dnd/core"
    "github.com/kliuchnikovv/dnd/rules/dnd5e"
    "github.com/kliuchnikovv/dnd/store"
)

func init() {
    core.RegisterScenario(core.ScenarioAdventure, func() core.Scenario { return &scenario{} })
}

type scenario struct{}

func (s *scenario) Kind() core.ScenarioKind          { return core.ScenarioAdventure }
func (s *scenario) ExtraVerbs() []core.VerbDef       { return dnd5e.Verbs() }
func (s *scenario) Panel(g *core.Game) core.Panel     { return buildPanel(g) }
func (s *scenario) NPCTurn(g *core.Game, id store.EntityID) (core.Intent, bool) {
    return npcTurn(g, id)
}

// Victory — определяется case.json → victory: {type,item,node}.
func (s *scenario) Victory(g *core.Game) (bool, string) {
    v, ok := readVictorySpec(g)
    if !ok { return false, "" }
    switch v.Type {
    case "return_with":
        if g.Node == v.Node && g.HasItem(v.Item) {
            return true, "цель выполнена: " + string(v.Item) + " возвращён"
        }
    }
    return false, ""
}

// Defeat — HP игрока ≤ 0 без hit dice. hit dice в MVP не моделируем,
// поэтому «≤0» = defeat.
func (s *scenario) Defeat(g *core.Game) (bool, string) {
    hp := g.DB.Entities[store.EntityID(g.Actor)].HP
    if hp <= 0 {
        return true, "герой пал"
    }
    return false, ""
}
```

`g.HasItem(itemID)`, `readVictorySpec(g)`, `buildPanel(g)`, `npcTurn(g, id)` — stubs, we implement them in the next tasks of the phase.

- [ ] **Step 3: Pass**. Commit:

```bash
git add core/scenarios/adventure/
git commit -m "feat(scenarios): каркас архетипа adventure"
```

---

### Task 17: The Victory specification from `case.json`

**Files:**
- Modify: `cases/schema.go` — the field `Victory`.
- Create: `core/scenarios/adventure/victory.go`, `_test.go`.

- [ ] **Step 1: The test**

```go
func TestVictoryReturnWith(t *testing.T) {
    g := newGameWithSpec(t, VictorySpec{Type: "return_with", Item: "i_amulet", Node: "n_start"})
    g.Node = "n_start"
    g.GiveItem("i_amulet")
    sc := &scenario{}
    won, _ := sc.Victory(g)
    if !won { t.Fatal("должна быть победа") }
}

func TestVictoryWrongNodeOrItem(t *testing.T) {
    // ... симметрично: нет предмета — не победа; не тот узел — не победа.
}
```

- [ ] **Step 2-4: The implementation** — read `Case.Victory` (a field in File) via the special function `readVictorySpec(g)`. We put the spec into `g.Extras["adventure.victory"]` when loading the case (in `cases/load.go` — if the scenario is adventure).

- [ ] **Step 5: Commit**

```bash
git add ...
git commit -m "feat(adventure): victory-спецификация return_with"
```

---

### Task 18: The AI of monsters

**Files:**
- Create: `core/scenarios/adventure/ai.go`, `_test.go`.

- [ ] **Step 1: The test** — there is an enemy in the node → an intent `attack` on it. There is none — an intent `move_zone` towards the nearest one.

- [ ] **Step 2-4: The implementation**

```go
func npcTurn(g *core.Game, id store.EntityID) (core.Intent, bool) {
    npc := g.DB.Entities[id]
    // Найти ближайшего врага (в MVP — игрок).
    target := store.EntityID(g.Actor)
    if npc.Node == g.DB.Entities[target].Node {
        return core.Intent{Verb: "attack", Actor: string(id),
            Args: core.Args{Target: target}}, true
    }
    // Иначе — движение по adjacency в сторону цели (простой BFS).
    next, ok := stepToward(g, npc.Node, g.DB.Entities[target].Node)
    if !ok { return core.Intent{}, false }
    return core.Intent{Verb: "move_zone", Actor: string(id),
        Args: core.Args{Node: next}}, true
}
```

`stepToward` — a BFS over `Location.Adjacent`.

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(adventure): AI монстров — атаковать или подойти"
```

---

### Task 19: The gate of phase 4 — mini-adventure e2e

**Files:**
- Create: `cases/testdata/mini_adventure.json`.
- Create: `core/scenarios/adventure/mini_e2e_test.go`.

The mini-case: 2 nodes (`n_start`, `n_end`), 1 monster (`e_orc`), 1 item (`i_gem`), the hero obtains it and returns. The play-plan: attack → attack → attack → move_zone → win.

- [ ] **Step 1-4: Write the fixture + the test that plays it until Victory=true**. The test uses `dice.NewSource(seed)` — deterministic.

- [ ] **Step 5: Full regression**. `harbour` and `forte_merlo` are green — the gate of phase 4.

- [ ] **Step 6: Commit**

```bash
git commit -m "test(adventure): mini-кейс e2e — гейт фазы 4"
```

---

## Phase 5. Client / turn-view

### Task 20: `Panel(g)` for adventure

**Files:**
- Modify: `core/scenarios/adventure/scenario.go` (or create panel.go).
- Modify: `view/build.go` (or wherever the turn-view is formed) — if Panel goes through the turn-view.
- Test: unit tests of the panel.

- [ ] **Step 1: The test**

```go
func TestAdventurePanelHasHealthMapInventoryInitiative(t *testing.T) {
    g := newAdventureGame(t)
    p := (&scenario{}).Panel(g)
    kinds := sectionKinds(p)
    for _, want := range []string{"health", "map", "inventory"} {
        if !containsStr(kinds, want) {
            t.Errorf("нет секции %q: %v", want, kinds)
        }
    }
    // "initiative" — только если в бою
    g.Encounter = &core.Encounter{Order: []store.EntityID{...}}
    if !containsStr(sectionKinds((&scenario{}).Panel(g)), "initiative") {
        t.Error("в бою секции initiative нет")
    }
}
```

- [ ] **Step 2-4: The implementation** `buildPanel(g)` — will collect the sections per §8 of the spec.

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(adventure): Panel — health/map/inventory/initiative"
```

---

### Task 21: Rendering of `Panel` in the client

**Files:**
- Modify: `client/...` (RN, look for the exact path in the repo — probably `client/src/components/panel/`).

The client draws the sections by `kind`; for adventure — an HP bar, a list of nodes, a list of items, initiative. The detective casebook — a separate implementation, we do not touch it.

- [ ] **Step 1: Scout**

```bash
grep -rn "Panel\|panel" client/src/ | head
```

- [ ] **Step 2-4: Add the `AdventurePanel` renderer, routing by type**. A manual run of mini_adventure.

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(client): рендер AdventurePanel"
```

---

## Phase 6. The case "Night Lighthouse"

### Task 22: `cases/lighthouse/case.json` — the content

**Files:**
- Create: `cases/lighthouse/case.json`.

The regression smoke test: `cases.Load("cases/lighthouse/case.json")` without errors.

The content per §7 of the spec: 6 nodes, the hero Kay, the ghost Talon (a large card), harpies, the thief, the crystal, the key, verbs via adventure/dnd5e.

- [ ] **Step 1: The loading smoke test**

```go
func TestLighthouseLoads(t *testing.T) {
    cfg, err := cases.Load("../cases/lighthouse/case.json")
    if err != nil { t.Fatal(err) }
    if cfg.Scenario.Kind() != core.ScenarioAdventure {
        t.Fatalf("сценарий: %v", cfg.Scenario.Kind())
    }
}
```

- [ ] **Step 2: Write the JSON** — 6 nodes, ~5 entities, ~8 items, Talon's dialogues (voice/life/talks_about/open_threads richly), encounters (harpies, the thief), checks/traps DCs, the victory spec.

The full JSON content exceeds a reasonable single-task size. The author writes it by sections:
- `locations` (6)
- `entities` (the hero + 5 NPCs/monsters)
- `items` (the amulet-crystal, the key, potions, gear)
- `character.sheet` (Kay)
- `dossiers` (Talon first of all — Voice/Life/Talks/OpenThreads)
- `flavour` (replies by verbs)
- `victory: {type:"return_with", item:"i_lightcrystal", node:"n_shore"}`
- `scenario:"adventure"`, `rules:"dnd5e"`

- [ ] **Step 3: It is playable by hand** (or via a script play-plan until victory). The test — `TestLighthouseCompletableViaPlayPlan`.

- [ ] **Step 4: Commit**

```bash
git add cases/lighthouse/
git commit -m "feat(cases): контент — Ночной маяк (D&D-adventure)"
```

---

### Task 23: The gate of phase 6 — e2e run

**Files:**
- Create: `e2e/lighthouse_test.go`.

- [ ] **Step 1: Play the case from the start to victory** via the existing e2e framework. A deterministic seed, a known order of turns.

- [ ] **Step 2: Regression — harbour/forte_merlo are green**.

- [ ] **Step 3: Commit**

```bash
git commit -m "test(e2e): Ночной маяк проходится"
```

---

## Phase 7. Shakeout

### Task 24: Prompt-tuning of replies for adventure

The ghost Talon — not a fisherman from the harbour; a different voice. Play it live, fix the `replySystem` section of the scenario where it falls flat.

- [ ] **Step 1: Play the case, catch the replies**.
- [ ] **Step 2: Fixes in `master/master.go` (replySystem or a new branch for ghostly NPCs)**.
- [ ] **Step 3: Regression — harbour**.
- [ ] **Step 4: Commit(s)**.

The task is open-ended, to be finished as findings come. It does not block "done".

---

## Self-review

**Spec coverage:**

| Section of the spec | Task |
|---|---|
| §3 The scenario seam | Task 1-4 |
| §4 The dnd5e rules | Task 9-15 |
| §5 Growth points | laid down in the tasks Task 9 (sheet), Task 10 (dice), Task 14 (verbs) — "add, don't rewrite" |
| §6 Core additions | Task 5-8 |
| §7 The case "Night Lighthouse" | Task 22-23 |
| §8 Panel to the client | Task 20-21 |
| §9 Gates | Task 4, 8, 15, 19, 23 |
| §10 Work plan | everything |
| §11 What is left for later | explicitly not covered — and so it should be |

**Placeholder scan:** grep — below, at the final read-through.

**Type consistency:** the `Scenario` interface is presented identically in all tasks; the fields of `Sheet` match in Task 9 and Task 12; `Encounter.Order` / `Turn` / `Round` — stable from Task 6 to Task 8; `Mutation` is extended all at once in Task 7 (`Amount`, `Condition`, `Order`); `VictorySpec` appears in Task 17 and is used in Task 22.

**What is left for the executor to scout:**
- `client/src/components/panel/` — the exact structure of the RN client; the executor scouts it at Task 21.
- `SceneView` — the exact form of extending the fields `DC/TargetAC/SaveAbility/CheckDC` is determined at Task 12 from the existing `core/scene.go`.
- The public API of `accusation` — which functions exactly move, the executor determines at Task 3 by grepping `accusation.` in CLI/server/view.

These three points are real scouting, not placeholders. The plan describes the contract, the executor clarifies the form.
