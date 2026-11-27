# D&D adventure as a second track. Design

Date: 2026-09-01
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: ADR-0006 (two axes of plasticity), ADR-0001 (trusted core, `RuleSystem` seam), ADR-0004 (turn-view, descriptor-based presentation)

## 1. Motivation and boundaries

The existing engine is "Threshold × detective": one "rule × scenario" pair, built richly and first. The task is a **parallel track**: a second `RuleSystem` (a lightweight subset of D&D 5e) and a second scenario archetype (`adventure`, dungeon/hex-crawl), playable on the same core with the first play case "Night Lighthouse".

We deliberately **violate action item №5 of ADR-0006** ("don't build a second implementation until the seams are debugged"): this very work is the test of the seams. Another goal stands behind the decision — not "double the content", but to understand what D&D mechanics give on an engine where power has already been shown in free conversation with NPCs. The answer the experiment is started for: **does world exploration and free dialogue live on when a real combat system sits right next to it**.

**What is in scope:**

- A new seam `core.Scenario`; the current detective logic moves behind it (`accuse`, `corroboration`, `hunch`, the casebook panel).
- A new package `rules/dnd5e/` — a simplified subset of 5e: d20 checks, saving throws, attacks, HP, initiative, three conditions.
- A new package `core/scenarios/adventure/` — goal/victory/defeat/panel/monster AI for a solo adventure.
- Minimal additions to `core`: HP/AC/conditions on entities, `Encounter` (initiative ribbon + action flags).
- The first case `cases/lighthouse/case.json` — "Night Lighthouse", 6 nodes, three ways to interact (conversation/skill/combat).

**What is out of scope:**

- Spells, slots, cantrips, classes, level-up, feats.
- Party and NPC allies. A solo hero, as now.
- Encounter builder (auto-picking monsters by CR/XP). The author places encounters by hand.
- Reactions, attacks of opportunity, area damage.
- Client fixes on top of the minimal one. Rich-UI maps and a combat journal — a second-phase task.

## 2. Key decisions

**2.1. A parallel track, not a replacement.** "Threshold" + detective stay in production; the harbour and forte_merlo tests must be green at every step. The second track is added through a choice in `case.json` (`scenario:` and `rules:`), with fallback to the existing behaviour.

**2.2. The scenario seam is introduced immediately, not after the experiment.** ADR-0006 says "move the detective behind the seam", and we do that in phase 1. Without the seam, the second archetype would have to be implemented as a "branch living in parallel" with a large debt. With the seam, both implementations are first-class.

**2.3. Extensibility to full 5e — a mandatory property.** The sheet stores ability scores (not modifiers), `Weapon.Damage` is a full dice-grammar, `Verbs` are extended through `Scenario.ExtraVerbs()`, resolve is a switch by class. Full 5e (spells, classes, conditions, reactions) is completed **by addition, not by rewriting**. The growth points are listed in §5.

**2.4. Freedom of conversation — on equal footing with mechanics.** The adventure case is designed so that an NPC with a large card (voice, life, `talks_about`, `open_threads`) can be freely questioned, and that this would be just as weighty a part of the game as combat and skill. The ghost Talon on the lighthouse staircase is the focus NPC for testing this side.

## 3. The scenario seam

### 3.1. Interface

```go
package core

type ScenarioKind string // "deduction" | "adventure"

type Scenario interface {
    Kind() ScenarioKind

    // ExtraVerbs — глаголы, которых нет в общем реестре. Общие глаголы
    // (talk_to, examine, question, ask_about, search, move_zone, take, drop,
    // use, present) остаются в едином core.Verbs.
    ExtraVerbs() []VerbDef

    // Victory/Defeat — одна точка правды на архетип. Читают состояние
    // игры и авторские условия из case.json; ядро не знает конкретики.
    Victory(g *Game) (won bool, why string)
    Defeat(g *Game) (lost bool, why string)

    // Panel — дескриптор рабочей панели клиента. Форма — общая
    // (Panel/Section/Slot из ADR-0006 ред.2), содержимое — от сценария.
    Panel(g *Game) Panel

    // NPCTurn — единственный крючок сценария в такт игры. Вызывается ядром
    // после того, как инициативная лента продвинулась на NPC.
    // deduction возвращает nil (у него NPC ходов не бывает).
    NPCTurn(g *Game, id EntityID) (Intent, bool)
}
```

### 3.2. Scenario selection at load time

`cases/*/case.json` gets an optional field `scenario:` (`"deduction"` | `"adventure"`). The absence of the field is read as `"deduction"` — backward compatibility. `rules:` is analogous: `"threshold"` (default) | `"dnd5e"`. `cases.Load` substitutes the corresponding implementations into `Game.Scenario` and `Game.Rules`.

### 3.3. Moving the detective behind the seam

Package `core/scenarios/deduction/`:
- `hunch.go`, `accusation/`, part of `knowledge.go` (corroboration, has-fact-gates) move out of `core/`.
- The public API that the CLI and client read (for example, `HunchOptions`, `AccuseForm`) is preserved along the import paths via re-export or moves — decided in the plan.
- Tests move along with the code.

**Guarantee:** after the move, the behaviour of harbour and forte_merlo is bit-for-bit the same. The e2e test runs are green.

### 3.4. What does NOT go into the seam

The fact graph (`Facts`, `FactID`, `Knowledge`, `TopicBank`), dossiers, fact-issuance gates — **stay in `core`**. These are entity knowledge utilities, not archetype-specific. The adventure case will also be able to use them (for example, "a map of the known passages of the dungeon"). Moving them behind deduction would be artificial.

## 4. The rules `rules/dnd5e/`

### 4.1. Character sheet

```go
type Sheet struct {
    // Ability scores 8..20. Модификатор = (score-10)/2.
    Str, Dex, Con, Int, Wis, Cha int

    // Фиксированный +2 для уровня 1-4. Уровень не храним — solo-приключение
    // это одно погружение. При переходе к кампании: level + prof-таблица.
    Prof int

    // Списки навыков, спасбросков — proficiency-биты по имени. Расширяемо.
    Skills []string  // "athletics", "stealth", "perception", ...
    Saves  []string  // "str", "dex", "con", "int", "wis", "cha"

    MaxHP int
    AC    int
    Speed int

    Weapons []Weapon

    // Точки роста (пока не читаем, поле опциональное в JSON):
    // Classes []ClassLevel, Features []FeatureID, Spellbook, Slots.
}

type Weapon struct {
    Name   string
    Reach  string // "melee" | "ranged"
    Attack string // "str" | "dex"
    Damage string // "1d8+str" | "1d6+dex" | "1d10 versatile 1d12"
}
```

Stored in `case.json → character.sheet` as `json.RawMessage`. The core does not read the sheet.

### 4.2. Resolution

```go
func (s *System) Resolve(in Intent, view SceneView, d Dice) Resolution {
    def := Verbs[in.Verb]
    if !def.Rolls { return Resolution{Class: OutcomeSuccess} }
    switch def.Class {
    case ClassAttack: return s.resolveAttack(in, view, d)
    case ClassSave:   return s.resolveSave(in, view, d)
    default:          return s.resolveCheck(in, view, d)
    }
}
```

- **Check:** `d20 + ability + prof(if_proficient) vs DC`. The DC comes from `case.json` (the `checks:` section for a verb/target) or from `DifficultyFor(in, view)` by environment tags.
- **Attack:** `d20 + ability + prof vs targetAC`. A hit — damage roll. `d20 = 20` — a crit, the damage dice are doubled.
- **Save:** `d20 + ability + prof(if_save) vs DC`. Saved — no effect; failed — hangs a mutation (condition/HP-delta).

**Advantage/disadvantage** — two dice, higher/lower. Sources of situational modifiers: sneaking → advantage on the first attack, blinded → disadvantage. They are collected in `Situational(in, view)`, as in `threshold`.

### 4.3. D&D verbs

They are returned from `adventure.Scenario.ExtraVerbs()`, read by `dnd5e`:

| Verb | Class | What it rolls |
|---|---|---|
| `attack` | Attack | d20+mod+prof vs AC → damage |
| `hide` | Check | Dex(stealth) vs passive Perception of enemies |
| `sneak` | Move | movement + Dex(stealth) |
| `disarm_trap` | Check | Dex(thieves-tools) vs the trap's DC |
| `detect_trap` | Check | Wis(perception) vs the trap's DC |
| `pick_lock` | Check | Dex(thieves-tools) vs the lock's DC |
| `flee` | Move | Dex vs the pursuer's speed |
| `rest_short` | Recover | HP restoration via Hit Dice |
| `rest_long` | Recover | full HP + clearing of conditions |

`examine`, `search` — common verbs, `dnd5e.Resolve` binds them to Wis(perception) or Int(investigation) depending on context.

### 4.4. Package structure

```
rules/dnd5e/
    sheet.go       // Sheet, ParseSheet, модификаторы
    dice.go        // парсер "NdM+mod" с ability-подстановкой, крит
    skills.go      // map skill → ability
    check.go       // resolveCheck
    attack.go      // resolveAttack + damage
    save.go        // resolveSave
    initiative.go  // Dex-based расчёт, tie-breaker rng
    verbs.go       // definitions returned to Scenario.ExtraVerbs()
    resolve.go     // System и диспетчер
```

Each file — one responsibility. Unit tests — 30 to 40 of them: advantage, crit, failed/successful save, every check branch, parsing of "1d10 versatile".

## 5. Growth points to full 5e

Design decisions that ensure "add, don't rewrite":

| What | How it is laid down |
|---|---|
| Spells and slots | `Sheet.Spellbook`, `Sheet.Slots` — optional JSON fields. `ClassSpell` — one switch branch in `resolve.go`. Verb `cast_spell` — is added through `ExtraVerbs`. |
| Classes, level-up | `Classes []ClassLevel` in the sheet. The prof table by level — the file `rules/dnd5e/progression.go`. |
| Feats, features | `Features []FeatureID` in the sheet. Handlers — keyed under `dnd5e/features/`. |
| Reactions, held actions | The field `Reaction bool` in `Encounter.Actions`. Triggers — the hook `Scenario.OnEvent`. Not now, the seam is laid down. |
| All 15 conditions | Conditions — tags on an entity, the effect — a table in `dnd5e/conditions.go`. The first three: `prone`, `poisoned`, `restrained`. |
| Multi-target/AOE attacks | `Intent.Args.Targets []EntityID` (not `Target`). Resolution attacks each one. The mutation `MutHPDelta` already accepts one target — a loop. |
| Death saves, temp HP | `Entity.TempHP`, `Entity.DeathSaves` — optional fields, added at the first need. |

Points where **a small fix will be required**, rather than an extension:

- `Encounter.Order` — now `[]EntityID`; with a readied action there will be "insertions in the middle". Extension to `type InitEntry struct { ID EntityID; Priority int }`.
- The client `Panel` — extending sections for slots/spells. The form stays, the content is appended.

## 6. Additions to `core`

### 6.1. Fields on an entity

```go
type Entity struct {
    ...
    HP     int // 0 — не участвует в HP-механике (детективные NPC)
    MaxHP  int
    AC     int
}
```

Optional. `MaxHP == 0` — the "doesn't count" flag: detective entities are untouched.

### 6.2. Encounter

```go
type Encounter struct {
    Order   []EntityID
    Turn    int          // индекс в Order
    Round   int
    Actions ActionState  // action/bonus использованы?
}

type ActionState struct {
    Action, Bonus bool // false — доступно
}

// В Game:
Encounter *Encounter // nil — не в бою
```

### 6.3. Mutations

- `MutHPDelta{Target EntityID, Delta int}` — damage/healing. HP≤0 → dead, is struck out of `Order` on the next advance of the ribbon.
- `MutSetCondition{Target EntityID, Condition string, TurnsLeft int}` — hangs/removes a condition.
- `MutEncounterStart{Order []EntityID}` — entering combat.
- `MutEncounterEnd` — leaving combat (all enemies are dead or have fled).
- `MutAdvanceInitiative` — the end of an entity's action, the turn passes to the next one.

### 6.4. Hooks for applying a turn

In `Game.Apply`, before resolution:
- If `Encounter != nil` and the current `Turn` is not the player — the refusal "it's not your turn".

After resolution:
- If `Encounter != nil` — `MutAdvanceInitiative`. While the next on the ribbon is an NPC, the core in a loop calls `Scenario.NPCTurn`, applies the received intent and advances the ribbon. Control returns to the player when `Turn` points at the player. Guarantee against looping: `Turn` moves monotonically forward, over one lap of the ribbon its advance equals the length of `Order`; the safety is formally pinned by a counter in the loop equal to `len(Order)+1`.

### 6.5. `NPCTurn` for adventure

The simplest AI: if there is an enemy nearby — `attack` on the nearest one within reach. If there is none — `move_zone` towards the nearest enemy. One attack or one movement per turn. The AI lives in `core/scenarios/adventure/ai.go`.

## 7. The case "Night Lighthouse"

### 7.1. Setting

A lighthouse on a rocky cape above the bay of Havan (the same world as "The Harbour"). The light went out three nights ago — ships are crashing into the reefs. The keeper Talon has disappeared. The Guild pays a bounty for the returned light. The cape: a trail, the ruins of a chapel, the lighthouse gate, a spiral staircase, the lantern room. The crystal heart from the lens was stolen by smugglers from the northern bay.

**Why this setting:** it reuses the setting bible of "The Harbour" (sea, guild, climate); it is compact; vertically structured; it gives three types of interaction and one strong conversational NPC.

### 7.2. The hero

**Kay** — a half-blood smuggler, knows the bay, went into this business for the guild's money. `Str 12, Dex 16, Con 13, Int 11, Wis 12, Cha 10`. Proficient: dex-save, stealth, thieves-tools, perception. Weapons: short sword (1d6+dex), throwing knives (1d4+dex, ranged). MaxHP 12, AC 14, Speed 30.

Not a fighter, not a mage — nimble and cautious. Reflects the philosophy of the case: stealth and conversation matter more than frontal combat.

### 7.3. Nodes

1. **n_shore** — a fisherman's pier under the rock. Start and point of return (victory). An NPC fisherman, a brief dialogue, a low-key context, a spare key to the gate.
2. **n_path** — the trail, a broken bridge. Dex-save DC 12; failure → 1d6 damage and back.
3. **n_ruins** — the ruins of the chapel. 2-3 harpies (HP 4, +2 to hit, 1d4). The first fight.
4. **n_gate** — the lighthouse gate. Three ways: pick_lock DC 15, the key from the fisherman (through conversation), athletics DC 18.
5. **n_stairs** — the spiral staircase. **Talon-ghost** — a large card (voice, life, talks_about about the keepers of the cape, the fire, his wife, the old times). A trap above — a falling beam, detect_trap Wis DC 14; failure → Dex-save DC 13, 2d6.
6. **n_lantern** — the lantern room. **The Thief** (HP 20, AC 13, short sword). The finale: a fight OR a deal (if Kay has learned the key thing from Talon).

### 7.4. Victory/defeat

- Victory: `victory: {type: "return_with", item: "i_lightcrystal", node: "n_shore"}`.
- Defeat: HP≤0 without hit dice.

### 7.5. What the case tests

1. **The D&D rules work live.** Two fights (harpies, the thief) — at a minimum under initiative/action/damage.
2. **Free conversation comes alive.** Talon — a large card. We check whether the boundary of "the truth of the case" (who stole it, where the crystal is) holds under free prose.
3. **The scenario seam holds.** "The Harbour" (deduction) and "The Lighthouse" (adventure) are played in parallel, the detective is not broken.

## 8. Client and turn-view

Descriptor-based presentation (ADR-0006 rev.2, ADR-0004). `Panel(g)` for adventure:

- **Section "Health"** — HP/MaxHP, status bar; conditions (chips).
- **Section "Map"** — known nodes, available directions.
- **Section "Inventory"** — items, equipment.
- **Section "Initiative"** — visible only in combat: the order of turns, whose turn it is, action/bonus state.

The client draws by the descriptor and does not know the concrete fields. The detective casebook — a separate panel implementation, adventure does not affect it.

## 9. Tests and migration gates

Each phase (see §10) has a **gate**: a set of tests that must be green before moving on to the next one.

- **After phase 1:** the e2e harbour and forte_merlo are played identically; the test "the deduction archetype loads by default, without editing the JSON".
- **After phase 2:** harbour and forte_merlo noticed no changes (Encounter nil, HP is not read).
- **After phase 3:** the unit tests of `rules/dnd5e` (30 to 40 of them) are green.
- **After phase 4:** a mini-adventure (2 nodes, 1 monster) passes e2e; the detective is not broken.
- **After phase 5:** both cases are playable in the client.
- **After phase 6:** "Night Lighthouse" is completable, Talon talks live, free conversation does not break the boundary of the case; an e2e test of this run.

Portability guarantee: **the presentation-agnosticism test** (action item №4 of ADR-0006) — the panel has no hardcoded labels of rule/scenario; it is checked as an `architecture_test`.

## 10. Work plan

| Phase | Content | Estimate |
|---|---|---|
| 1 | The scenario seam; moving the detective behind it; regression | 2-3 days |
| 2 | HP/AC/Encounter/mutations in `core`; Apply hooks; deduction returns nil for everything | 2 days |
| 3 | `rules/dnd5e/` — sheet, dice, resolve (check/attack/save), initiative, verbs; unit tests | 3-4 days |
| 4 | `scenarios/adventure/` — Victory/Defeat/Panel/NPCTurn; mini-case integration | 2 days |
| 5 | Client: rendering of `Panel` for adventure; a manual run of the mini-case | 1-2 days |
| 6 | "Night Lighthouse" — authoring of content (JSON) | 2-3 days |
| 7 | Shakeout, prompt-tuning of replies for adventure, metrics | gradually |

**Total:** ~2 weeks of pure work, realistically 2.5-3 with surprises.

**Rollback point:** each phase — its own merge point. Phases 1-2 are almost free to roll back (nobody changed behaviour). From phase 3 the rollback is more expensive, but `rules/dnd5e/` is isolated from the detective.

## 11. What is deliberately left "for later"

- **Encounter builder.** Autogeneration of encounters by a CR/XP budget. For now the author places them by hand.
- **Classes, level-up, XP.** A solo adventure — one immersion. The growth points are in §5.
- **Spells.** The first pass manages without them; the seam is extensible.
- **NPC allies and a party.** They require a `party` model in the core; for now — a single Actor.
- **Rich map UI.** The client draws a list of nodes + connections; a graphical map — later.
- **Metrics on the D&D side.** As soon as a live run starts — we will add them separately.

Each item is an extension, not a refactoring. Nothing in §5 requires "throw it away and redo it".
