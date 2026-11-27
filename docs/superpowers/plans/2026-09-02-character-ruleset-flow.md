# Character-owned ruleset flow. Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The ruleset becomes a property of the hero, not of the case. The player creates a hero under the rules (Threshold | D&D 5e), at the start of a session picks a compatible case. The author's `character:` from case.json goes away entirely.

**Architecture:**

- **Server**: a character-store on top of the existing `store.DB` — heroes are stored by the user, not by the case. `GET /cases` returns the list of loaded cases with their `{id, name, rules, scenario, blurb}`. Session-start accepts `{case_id, character_id}` and checks `case.rules == character.ruleset`.
- **Client**: `CharacterCreateScreen` — two-step: first the ruleset, then the archetype. The character is saved in `state/characters` (zustand + async-storage) with the field `ruleset`. `SessionSelectScreen` — first the choice of the character, then the list of cases filtered by ruleset.
- **Data**: the `character:` section is removed from harbour/lighthouse/forte_merlo and mini_adventure. The tests that waited for the author's character are restructured: they build the character programmatically and pass it into `NewGame`.

**Tech Stack:** Go 1.22+, React Native (Expo SDK 57), zustand.

**Spec:** there is no separate document — the design was fixed by the dialogue in the previous session; the summary is in this header.

## Global Constraints

- **Regression at every step:** `go test ./...` and `npm test --prefix client` (if possible) stay green.
- **No backward compatibility with case.json:** a planned breaking change. All three existing cases (`harbour`, `forte_merlo`, `lighthouse`) are edited together with the server; the author's `character:` goes away from the JSON entirely, not behind a deprecation flag.
- **Comments in the style of the repository:** Russian, in the tone of `core/game.go`, `server/runtime.go`.
- **Commit-conventions:** the prefixes `feat:`/`fix:`/`refactor:`/`test:`/`docs:`, each commit — from the body of a single plan task.
- **We do not do clean-room refactoring:** we only fix what the plan names.

---

## Phase overview

| Phase | Topic | Tasks |
|---|---|---|
| 1 | Character-store and the schema on the server | 1-3 |
| 2 | `GET /cases` and the session-start contract | 4-5 |
| 3 | Migration of the cases (removal of `character:` from the JSON) | 6 |
| 4 | Client: character-state and the D&D mock archetypes | 7-8 |
| 5 | Client: two-step create + case-picker | 9-10 |
| 6 | E2E: we play both modes, gate | 11 |

---

## Phase 1. Character-store and the schema on the server

### Task 1: `store.Character` is extended with the `Ruleset` field

**Files:**
- Modify: `store/rows.go` — add the field `Ruleset string` to `type Character`.
- Modify: `cases/schema.go` — synchronize the character section when reading the JSON (for now with a fallback to "threshold").
- Create: `store/character_ruleset_test.go` — a test for marshal/unmarshal with the new field.

**Interfaces:**
- Produces: `store.Character.Ruleset string` — valid values `"threshold"`, `"dnd5e"`, an empty string is read as `"threshold"` (backwards compat).

- [ ] **Step 1: The test**

```go
// store/character_ruleset_test.go
package store

import (
    "encoding/json"
    "testing"
)

func TestCharacterJSONCarriesRuleset(t *testing.T) {
    raw := `{"id":"chr_kay","ruleset":"dnd5e","sheet":{}}`
    var c Character
    if err := json.Unmarshal([]byte(raw), &c); err != nil { t.Fatal(err) }
    if c.Ruleset != "dnd5e" { t.Fatalf("ruleset: %q", c.Ruleset) }
}

func TestCharacterWithoutRulesetIsEmpty(t *testing.T) {
    raw := `{"id":"chr_x","sheet":{}}`
    var c Character
    if err := json.Unmarshal([]byte(raw), &c); err != nil { t.Fatal(err) }
    if c.Ruleset != "" {
        t.Fatalf("должно быть пусто, получено: %q", c.Ruleset)
    }
}
```

- [ ] **Step 2: It will fail** — there is no field.

- [ ] **Step 3: The implementation**

In `store/rows.go`, in `type Character struct`:

```go
    // Ruleset — правила, в которых создан герой ("threshold" | "dnd5e").
    // Пустая строка при загрузке читается как "threshold" — обратная
    // совместимость с прогонами до character-owned ruleset.
    Ruleset string `json:"ruleset,omitempty"`
```

- [ ] **Step 4: The tests pass.**

- [ ] **Step 5: Regression** `go test ./...` — green.

- [ ] **Step 6: Commit**

```
feat(store): Character.Ruleset — правила у героя, не у дела
```

---

### Task 2: The `Ruleset` registry in `core`

**Files:**
- Create: `core/ruleset.go` — constants + a registry by name (an analogue of `Scenario`).
- Modify: `rules/threshold/resolve.go` — `init()` registers `"threshold"`.
- Modify: `rules/dnd5e/resolve.go` — `init()` registers `"dnd5e"`.
- Create: `core/ruleset_test.go`.

**Interfaces:**
- Produces:
  ```go
  type RulesetKind string
  const RulesetThreshold RulesetKind = "threshold"
  const RulesetDND5e    RulesetKind = "dnd5e"

  func RegisterRuleset(k RulesetKind, factory func() RuleSystem)
  func LookupRuleset(k RulesetKind) (RuleSystem, bool)
  ```

- [ ] **Step 1: The test**

```go
// core/ruleset_test.go
package core

import "testing"

func TestRulesetRegistryUnknownIsFalse(t *testing.T) {
    if _, ok := LookupRuleset("no-such"); ok {
        t.Fatal("registry соврал про незнакомый ruleset")
    }
}

func TestRulesetRegistryReturnsRegistered(t *testing.T) {
    stub := stubRules{}
    RegisterRuleset("test-ruleset", func() RuleSystem { return stub })
    got, ok := LookupRuleset("test-ruleset")
    if !ok || got == nil { t.Fatal("не вернул зарегистрированный") }
}

type stubRules struct{}
func (stubRules) Resolve(Intent, SceneView, Dice) Resolution { return Resolution{} }
```

- [ ] **Step 2: It will fail.**

- [ ] **Step 3: The implementation**

```go
// core/ruleset.go
package core

type RulesetKind string

const (
    RulesetThreshold RulesetKind = "threshold"
    RulesetDND5e     RulesetKind = "dnd5e"
)

var rulesetRegistry = map[RulesetKind]func() RuleSystem{}

func RegisterRuleset(k RulesetKind, factory func() RuleSystem) {
    rulesetRegistry[k] = factory
}

func LookupRuleset(k RulesetKind) (RuleSystem, bool) {
    f, ok := rulesetRegistry[k]
    if !ok {
        return nil, false
    }
    return f(), true
}
```

In `rules/threshold/resolve.go` — add `init()`:

```go
func init() {
    core.RegisterRuleset(core.RulesetThreshold, func() core.RuleSystem { return New() })
}
```

In `rules/dnd5e/resolve.go` — analogously for `RulesetDND5e`.

Also add the blank-imports to `cmd/dnd/main.go` and `cmd/server/main.go`:

```go
_ "github.com/kliuchnikovv/dnd/rules/threshold"
_ "github.com/kliuchnikovv/dnd/rules/dnd5e"
```

- [ ] **Step 4: The tests + regression.**

- [ ] **Step 5: Commit**

```
feat(core): реестр Ruleset — threshold/dnd5e регистрируются самостоятельно
```

---

### Task 3: The Character storage in `store.DB`

**Files:**
- Modify: `store/db.go` — guarantee that `DB.Characters` works as a store of the players; add the methods `SaveCharacter`, `Characters()`, `Character(id)`.
- Create: `store/characters_test.go`.

**Interfaces:**
- Produces:
  ```go
  func (db *DB) SaveCharacter(c *Character)
  func (db *DB) Characters() []*Character  // стабильно отсортировано по ID
  func (db *DB) CharacterByID(id CharacterID) (*Character, bool)
  ```

- [ ] **Step 1: Read `store/db.go`** — understand the current shape of `DB.Characters` (there is already a `map[CharacterID]*Character`).

- [ ] **Step 2: The tests**

```go
package store

import "testing"

func TestSaveCharacterAndList(t *testing.T) {
    db := NewDB()
    db.SaveCharacter(&Character{ID: "chr_a", Ruleset: "threshold"})
    db.SaveCharacter(&Character{ID: "chr_b", Ruleset: "dnd5e"})
    got := db.Characters()
    if len(got) != 2 { t.Fatalf("Characters len=%d", len(got)) }
    if got[0].ID != "chr_a" { t.Fatalf("order: %v", got) }
}

func TestCharacterByIDMissing(t *testing.T) {
    db := NewDB()
    if _, ok := db.CharacterByID("no"); ok {
        t.Fatal("несуществующий персонаж не должен возвращаться")
    }
}
```

- [ ] **Step 3: The implementation** — add the methods over the existing `Characters` map. The sorting is stable by ID.

- [ ] **Step 4: The tests + regression.**

- [ ] **Step 5: Commit**

```
feat(store): методы Character store (Save/Get/List)
```

---

## Phase 2. `GET /cases` and the session-start contract

### Task 4: The `GET /cases` endpoint

**Files:**
- Modify: `server/runtime.go` (or wherever the HTTP handlers are) — add the handler `/cases`.
- Create: `server/cases_handler_test.go`.
- Modify: `cmd/server/main.go` — load all the cases at startup, put them into the new `CaseCatalog`.
- Create: `server/catalog.go` — the `CaseCatalog` type.

**Interfaces:**
- Produces:
  ```go
  GET /cases  →  200 [{"id":"c_harbour","name":"Пристань","rules":"threshold","scenario":"deduction","blurb":"…"}, …]
  ```

- [ ] **Step 1: Find the existing HTTP router** — grep `mux.HandleFunc\|http.Handle`. Understand the pattern for adding a new endpoint.

- [ ] **Step 2: The test**

```go
func TestGetCasesReturnsCatalog(t *testing.T) {
    cat := &CaseCatalog{
        entries: []CaseSummary{
            {ID: "c_harbour", Name: "Пристань", Rules: "threshold", Scenario: "deduction"},
            {ID: "c_lighthouse", Name: "Ночной маяк", Rules: "dnd5e", Scenario: "adventure"},
        },
    }
    req := httptest.NewRequest("GET", "/cases", nil)
    rec := httptest.NewRecorder()
    cat.HandleList(rec, req)
    if rec.Code != 200 { t.Fatalf("code: %d", rec.Code) }
    var got []CaseSummary
    if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
    if len(got) != 2 || got[0].ID != "c_harbour" { t.Fatalf("got: %+v", got) }
}
```

- [ ] **Step 3: The implementation** `CaseCatalog`, `CaseSummary`, `HandleList`. Registration in the router.

- [ ] **Step 4: `cmd/server/main.go`** — at startup load all the cases from the `cases/` directory via `filepath.Walk`, parse them, collect the catalog. Pass it into the server constructor.

Blurb — right now `case.json` does not carry this field. First pass: we return the first sentence of `briefing` (trimmed to 200 characters). It does not require a change to the schema.

- [ ] **Step 5: Regression** `go test ./...` — green.

- [ ] **Step 6: Commit**

```
feat(server): GET /cases — каталог загруженных дел
```

---

### Task 5: Session-start accepts `{case_id, character_id}`

**Files:**
- Modify: `server/runtime.go` (or the corresponding handler) — extend the session-start contract.
- Modify: `cases/load.go` — take out of `Parse` the requirement of the `character:` section, now it is **optional** (a transitional step; in Task 6 we remove it entirely).
- Create: tests for a ruleset mismatch — `server/session_start_test.go`.

**Interfaces:**
- Produces:
  ```go
  POST /sessions  { "case_id": "c_lighthouse", "character_id": "chr_kay" }
  → 200 { "chat_id": "..." }
  → 400 если ruleset несовместим или character не найден.
  ```

- [ ] **Step 1: Scout the current session-start contract** — grep `POST /sessions|createSession|/sessions"`.

- [ ] **Step 2: The test** on the happy path and on a mismatch.

- [ ] **Step 3: The implementation** — accept `character_id`, fetch the `Character` from the global character-store (for now — directly in the CaseCatalog or in a separate in-memory store; persistence — a separate task, outside this plan; for now storage in memory). Check `character.Ruleset == case.Rules`. Use `core.LookupRuleset(character.Ruleset)` to get the `RuleSystem`.

**Storage of the character**: MVP — an in-memory character-store, living next to the CaseCatalog. Persistence comes later (when we add the login-flow — outside the scope of this plan).

- [ ] **Step 4: The tests + regression.**

- [ ] **Step 5: Commit**

```
feat(server): session-start принимает character_id, проверяет совместимость ruleset
```

---

## Phase 3. Migration of the cases

### Task 6: Removal of `character:` from case.json

**Files:**
- Modify: `cases/harbour/case.json` — delete the section `character:`.
- Modify: `cases/forte_merlo/case.json` — delete the section `character:` (if there is one).
- Modify: `cases/lighthouse/case.json` — delete the section `character:`.
- Modify: `cases/testdata/mini_adventure.json` — delete the section `character:`.
- Modify: `cases/schema.go` — delete the field `Character` from `type File`.
- Modify: `cases/load.go` — remove the code that puts the character into the DB.
- Modify: the tests that relied on the author's character — fix them, building the character programmatically.

**Interfaces:** breaks the public contract of `cases.File` — it removes the field `Character`. All the consumers of `cfg.Actor` (the default actor) remain valid: `Actor` — a separate field in File.

- [ ] **Step 1: Grep reconnoissance** — where `f.Character` is read / used. `grep -rn "Character.Sheet\|Character.Grit\|Character.Harm\|character.id" cases/ core/`.

- [ ] **Step 2: Remove the field** from `cases/schema.go`, `cases/load.go`. Everything that read the character from File — rewrite: either the character is loaded from outside (the server passes it), or in the tests it is built programmatically.

- [ ] **Step 3: The case tests** (`cases/harbour/`, `cases/forte_merlo/`, `cases/lighthouse/`) — fix: do not wait for `cfg.DB.Characters[...]` from case.json, but create the character manually before `NewGame`.

- [ ] **Step 4: The E2E tests** (`e2e/*_test.go`, `core/scenarios/adventure/mini_e2e_test.go`) — adjust: the character is created by the test and manually put into `db.SaveCharacter(...)`.

- [ ] **Step 5: `go test ./...` — green.**

- [ ] **Step 6: Commit**

```
refactor(cases): character вне case.json — ruleset у героя, не у дела
```

---

## Phase 4. Client: character-state and the D&D mock archetypes

### Task 7: The character-store on the client (zustand + async-storage)

**Files:**
- Create: `client/src/state/characters.ts` — a zustand store with `characters: Character[]`, `addCharacter`, `getById`, `hydrate` (loading from async-storage).
- Create: `client/src/state/__tests__/characters.test.ts`.

**Interfaces:**
- Produces:
  ```ts
  type Ruleset = 'threshold' | 'dnd5e';
  type CharacterRecord = { id: string; name: string; ruleset: Ruleset; archetypeId: string };
  useCharacters(): { characters, add, getById, hydrate };
  ```

- [ ] **Step 1: Study the existing state pattern** — `client/src/state/` — which zustand stores already exist, how persistence is handled.

- [ ] **Step 2: The test** on add + rehydrate.

- [ ] **Step 3: The implementation.** Use `@react-native-async-storage/async-storage` (already in the deps). Generate the ID via `expo-crypto`.

- [ ] **Step 4: The tests + `npm test`.**

- [ ] **Step 5: Commit**

```
feat(client): state — character store с persistence
```

---

### Task 8: The D&D mock archetypes

**Files:**
- Modify: `client/src/mocks/app.ts` — add `dnd5eCreation: RulesetCreation` with 4 archetypes: fighter / rogue / ranger / cleric.

**Interfaces:**
- Produces: `dnd5eCreation: RulesetCreation`, `rulesets: [thresholdCreation, dnd5eCreation]`.

- [ ] **Step 1: Read `thresholdCreation`** — understand the shape of `Archetype`.

- [ ] **Step 2: Finish `dnd5eCreation`** with 4 cards. The stats (Str/Dex/…) and tags for each one. Example:

```ts
export const dnd5eCreation: RulesetCreation = {
  id: 'dnd5e', name: 'D&D 5e',
  archetypes: [
    { id: 'fighter', name: 'Файтер', blurb: '…', stats: [{ label: 'Str', value: 14 }, …], tags: ['броня','меч'], token: 'archetype_fighter' },
    { id: 'rogue', name: 'Рог', … },
    { id: 'ranger', name: 'Рейнджер', … },
    { id: 'cleric', name: 'Клерик', … },
  ],
};

export const rulesets = [thresholdCreation, dnd5eCreation];
```

- [ ] **Step 3: The test** on the shape — both rulesets are valid, each archetype has a non-empty name.

- [ ] **Step 4: `npm test`.**

- [ ] **Step 5: Commit**

```
feat(client): моки — D&D 5e ruleset и 4 стартовых архетипа
```

---

## Phase 5. Client: two-step create + case-picker

### Task 9: `CharacterCreateScreen` — the two-step ruleset → archetype

**Files:**
- Modify: `client/src/screens/CharacterCreateScreen.tsx` — rewrite: first the step "Rules", then "Archetype", then "Name".
- Modify: `client/src/mocks/app.ts` — export `rulesets` (already done in Task 8).

- [ ] **Step 1: Read the current CharacterCreateScreen.**

- [ ] **Step 2: The test** (`__tests__/CharacterCreateScreen.test.tsx`) — renders two cards of rulesets, a click on "D&D 5e" shows the D&D archetypes, a click on "Threshold" — the threshold archetypes.

- [ ] **Step 3: The implementation.** Local state `pickedRuleset: Ruleset | null`. While no ruleset is chosen — show the list of rulesets. Then — the screen as before, but with the archetypes of the chosen ruleset. On the final commit — call `useCharacters().add({...ruleset, ...archetype, name})`.

- [ ] **Step 4: `npm test`.**

- [ ] **Step 5: Commit**

```
feat(client): CharacterCreateScreen — сначала правила, потом архетип
```

---

### Task 10: `SessionSelectScreen` — the case-picker with a filter

**Files:**
- Modify: `client/src/screens/session/SessionSelectScreen.tsx` — rewrite the session start: (1) the choice of the character from the local store, (2) `GET /cases` → the list, (3) the filter by `character.ruleset === case.rules`, (4) the start of the session with `character_id`.
- Modify: `client/src/net/` — add the `listCases()` API client.

- [ ] **Step 1: Read the current SessionSelectScreen.**

- [ ] **Step 2: `net/cases.ts`** — `listCases(token: string): Promise<CaseSummary[]>`.

- [ ] **Step 3: The screen test:** renders the characters from the store, upon selecting a character does `listCases`, shows only the compatible ones.

- [ ] **Step 4: The implementation.** UI: two columns / two steps — "Who is going?" → "Where to?". The "Start" button is active when both are chosen.

- [ ] **Step 5: Remove the `createSession(token, 'harbour')` hardcode** — now `createSession(token, caseId, characterId)`.

- [ ] **Step 6: `npm test`.**

- [ ] **Step 7: Commit**

```
feat(client): SessionSelectScreen — герой + совместимое дело
```

---

## Phase 6. The gate

### Task 11: E2E — both modes are playable

**Files:**
- Modify: the e2e test that plays harbour from the start to victory, using a programmatically created threshold hero.
- Modify: the e2e test of lighthouse analogously with a D&D hero.
- Verify: `go test ./e2e/...` — green.

- [ ] **Step 1: Find the existing e2e** — `ls e2e/`. Understand the pattern.

- [ ] **Step 2: Update/add the tests** — main-line for both cases with programmatic character creation.

- [ ] **Step 3: `go test ./...` — everything is green.**

- [ ] **Step 4: Commit**

```
test(e2e): оба режима играются с character-owned ruleset
```

---

## Self-review

**Spec coverage:** the design is fixed by the header of the plan. Each of its points got a task:
- The ruleset as a property of the hero → Task 1 (schema), Task 2 (registry), Task 7 (client state).
- `GET /cases` → Task 4.
- Session-start `{case_id, character_id}` → Task 5.
- Removal of `character:` from case.json → Task 6.
- The client's two-step create → Task 9.
- The client's case-picker with a filter → Task 10.
- E2E both modes → Task 11.

**Placeholders:** no TODO/TBD; the blurb trimming is explained; the in-memory storage of the character-store is marked as an MVP choice.

**Type consistency:** the `Ruleset` type in TS — `'threshold' | 'dnd5e'`; in Go — `core.RulesetKind` (the same values). `CharacterRecord` on the client uses the same fields that the server expects (`ruleset`, `archetype_id`).

**Left for the executor to scout:**
- The exact form of the HTTP router — Task 4 Step 1.
- The exact zustand pattern of this project — Task 7 Step 1.
- The existing CharacterCreateScreen UI — Task 9 Step 1.
