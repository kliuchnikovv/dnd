# M1a — Console Detective Prototype. Design

Date: 2026-08-18
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the implementation plan

## 1. Goal and stopping criterion

A console prototype of a detective game without a single LLM call. One hand-written
case is loaded from JSON. The prototype answers exactly one question: **does the
textual investigation feel like a game.** A negative answer stops the project here.

A secondary but permanent result: a harness for debugging and eval runs. Therefore
reproducibility is laid down from the very first commit, rather than bolted on later.

## 2. Boundaries

**Present:** core, the "Threshold" rule system, one hand-written case, CLI, tests.

**Intentionally absent:** LLM, natural language, case generator, generation validator,
dormant paths and shields, web, party and co-op, regions, assets, moderation, billing,
entity diaries, night shift. The hand-written case is solvable by construction,
therefore the reliability machinery moves to M1b.

**No losing state.** Clocks, once filled, change the world, but do not kill the
run. The prototype measures engagement, not frustration.

## 3. Decisions taken at the brief

| Question | Decision |
|---|---|
| Who writes the case | The executor writes the case entirely: entities, fact graph, `truth`, real flavour text |
| Depth of combat | All combat verbs resolve and are covered by tests; the hand-written case does not require them, the walkthrough is purely detective |
| Determinism | `--seed N` + scripted input. No event journal and no snapshots in M1a |
| Architecture | Approach A: separate packages `core` / `rules`, the seam via an interface |

## 4. Package structure

```
core/      fact graph, holders, unlocks, party_knowledge,
           corroboration, clocks, accusation form, failure cost taxonomy,
           RNG with named streams, Intent/SceneView/Resolution/Mutation types
rules/     threshold: character sheet, situational modifiers, threshold choice,
           Resolve, grit, verb dictionary and their applicability
store/     "tables" — map[ID]Row, column for column with the future Postgres schema
cases/     case JSON loader + invariant validator
cli/       command parser, scene render, REPL and scripted mode
cmd/dnd/   main
```

Dependencies point in one direction: `cli → core → store`, `cli → rules`,
`rules → core` (only for the boundary types). **`core` does not import `rules`.**

## 5. The "core / rule system" seam

### 5.1 Interface

```go
// declared in core
type RuleSystem interface {
    Resolve(Intent, SceneView, Dice) Resolution
}
```

The core passes `(Intent, SceneView, Dice)` and receives `Resolution`. The core
never sees dice: the roll value exists only inside `Resolve` and in the
human-readable `Resolution.Log`.

### 5.2 Boundary types

```go
type Intent struct {
    Verb  Verb      // one of those listed in §8
    Actor EntityID
    Args  Args      // target?, topic?, node?, facts?, item?, ability?, tag_claim?
}

type SceneView struct {
    Node         NodeID
    NodeTags     []string   // environment tags: dark, crowd, rain, indoors, ...
    Allies, Foes int        // numbers in the zone
    Undetected   bool
    Cover        bool
    TargetTier   int
    ActorTier    int
    Tools        []string
    Harm         int        // filled wound pips
    Grit         int
    Sheet        json.RawMessage // character sheet, opaque to the core
}

type Resolution struct {
    Class     Outcome     // Crit | Success | Partial | Fail
    Margin    int
    Costs     []CostKind  // chosen by the rules from the core's taxonomy
    Mutations []Mutation
    Log       RollLog     // d20 and named terms, for player-facing output
}

type Mutation struct {
    Kind   MutationKind // Resource | Clock | Harm | Disposition | Position
    Target string       // resource/clock/entity name — given by the rule system
    Delta  int
}
```

**`SceneView` has no fact graph and no `cases.truth`.** The rule system
physically cannot read them. What exactly the party learned on success — the core
decides, according to `fact_holders.gate` and the outcome class.

**`Sheet` is opaque to the core.** The core stores `characters(id, sheet, harm[],
grit)`: `harm` and `grit` are counters known to the core, because the failure cost
taxonomy refers to them; everything else in the sheet contents is bytes that the core
passes to the rules without parsing.

### 5.3 The flow of a single turn

`core.Apply(intent) → Outcome` performs exactly five steps:

1. **Validation.** Is the topic in `party_knowledge`? Is the node reachable? Is the
   target in the scene? Is the verb applicable to the target? A refusal is not a
   failure: the turn is not spent, the clocks do not tick.
2. **The branch without a roll.** A `mandatory` fact at the required node is
   handed over immediately, `Resolve` is not called. `compare` belongs here too —
   a contradiction either exists or it does not.
3. **Assembling the `SceneView`.**
4. **`rules.Resolve(intent, view, dice)`** — a pure function.
5. **Application.** The core picks the fact that was opened, writes a row into
   `party_knowledge` with the source, applies `Mutations`, executes `Costs`.

### 5.4 Failure cost taxonomy

A closed enum of the core:

```
TickClock | FalseLead | Debt | DispositionDown | PositionWorse |
HarmSelf | ResourceSpent | HalfEffect
```

The rules **choose** elements by verb class and double the list at a margin of
≤ −10. The core **executes**. Neither side does both things.

### 5.5 Seam check

Mechanically, in CI:

- `go list -deps ./core` does not contain `./rules`
- grep over `core/` for `d20`, `math/rand`, `grit +`, attribute names — empty

## 6. Data model

The tables mirror the future Postgres schema. References are by id, **without pointers
between entities**: the move to Postgres must be a mechanical `INSERT`, not a
rewrite of the traversal.

```
facts            (id, case_id, key, kind)              kind: concept | transition
fact_holders     (fact_id, holder_id, gate, mandatory, latent)
fact_unlocks     (fact_id, unlocks_kind, unlocks_id)
entities         (id, name, kind, voice)               kind: npc | record | thing
locations        (id, name, adjacent[])
relations        (from_entity, to_entity, kind)
cases            (id, archetype, truth, status)
party_knowledge  (fact_id, learned_from_entity, confidence, learned_at)
clocks           (id, name, segments, filled, tick_policy)
characters       (id, sheet, harm[], grit)
```

`party_knowledge` is keyed by the pair `(fact_id, learned_from_entity)`: two
testimonies — two rows. This is the basis of corroboration.

### 6.1 The semantics of the three `fact_holders` fields

**`gate`** — the condition of issuance, not a number:

```json
{ "verbs": ["question", "examine"], "threshold": "normal", "requires": ["fact_id"] }
```

A verb not in the list does not hand over the fact. `requires` — preconditions;
without them the holder stays silent.

**`mandatory`** — the holder hands over the fact without a roll. The case invariant:
**every fact has at least one mandatory holder.** The only protection against "the
die killed the case".

**`latent`** — the holder has the fact, but there is no topic for it in the bank
until `fact_unlocks` opens it. This is what turns a set of checks into an
investigation.

### 6.2 Isolation of `truth`

`cases.truth` does not get into any output — and this is guaranteed by the type, not
by discipline:

```go
type Truth struct { who, how, when, why FactID } // private fields

func (Truth) String() string               { return "<redacted>" }
func (Truth) MarshalJSON() ([]byte, error) { return nil, ErrTruthNotSerializable }
```

The only access is `accusation.Check(form) bool`, returning a single boolean.

### 6.3 Case format

A single JSON: `entities`, `locations`, `facts`, `fact_holders`, `fact_unlocks`,
`relations`, `clocks`, `truth`, `flavour`.

`flavour` — a dictionary `key → text`: scenes of locations, replies of holders per
fact, "I don't know" answers, descriptions of clock consequences. **The code never
concatenates text, it only fetches it by key.** The flavour is written by the author
of the case; stubs would give a false negative on the main question, therefore the
text is written for real.

### 6.4 The load validator

It fails at startup, rather than on the fortieth minute of the game:

- every `truth` slot is reachable from the initial state
- every fact has a mandatory holder
- every truth fact has ≥ 3 pairwise independent sources
- all `flavour` keys referenced by the data exist
- `adjacent` is symmetric, all ids resolve

## 7. The "Threshold" rules

### 7.1 Resolution

```
Итог  = d20 + Атрибут + Тег + Ситуативные
Маржа = Итог − Порог

Маржа ≥ +5   → КРИТ
Маржа  0…+4  → УСПЕХ
Маржа −1…−4  → ЧАСТИЧНО
Маржа ≤ −5   → ПРОВАЛ

нат-20 → класс на ступень вверх
нат-1  → класс на ступень вниз
```

The threshold is a closed set: `Легко 10`, `Норма 14`, `Трудно 18`. It is assigned
by a function of the state: "Норма" by default, "Легко" with an environmental or
tool advantage, "Трудно" with active opposition.

### 7.2 Character sheet

- 4 attributes `body`, `edge`, `mind`, `will`; the starting sum is 4, the maximum +3 in one
- 2 tags, +2 to the roll; **applicability — by list** of verbs and environment tags,
  not by meaning
- 3 wound pips, −2 per pip, at the third the character is out of action
- `grit 3` — the only push resource: 1 point gives +2 before the roll or
  converts a rolled Failure into a Partial
- 4 archetypes of 3 abilities each

In M1a the character is pre-generated in the case; there is no character creation
screen.

### 7.3 Situational modifiers

The sum is within ±4, computed, not judged:

| Factor | Value |
|---|---|
| Numerical superiority in the zone | ±2 |
| Cover or high ground | +2 |
| Undetected | +2 |
| Darkness, rain, crowd | −2 |
| Wounds | −2 per pip |
| Tier difference with the target | ±2 |
| A suitable tool | +2 |

Not a single "at the GM's discretion": `Resolve` is a pure function of
`(Intent, SceneView, Dice)`.

### 7.4 Choosing the failure cost

| Class | Partial | Failure |
|---|---|---|
| investigate | got it + `TickClock` | `FalseLead` or `TickClock` |
| reason | — | — |
| social | got it + `Debt` | `TickClock` + `DispositionDown` |
| move | got hit + `PositionWorse` | stayed + `TickClock` |
| attack | damage to the target + `TickClock` | `HarmSelf` or `PositionWorse` |
| support | `HalfEffect` | `HarmSelf` |
| resource | effect + `ResourceSpent` | `ResourceSpent` without effect |
| skill | got it + `PositionWorse` | `TickClock` + `PositionWorse` |

Margin ≤ −10 → the cost list is doubled.

### 7.5 Rest

Short: restores `grit`. Long: removes a wound pip **at the price of a clock tick,
which is presented to the player before the rest**. A long rest is a structural
transition, not arithmetic of game clocks.

## 8. Verbs

The arguments are homogeneous: `{target?, topic?, node?, facts?, item?, ability?, tag_claim?}`.

| Level | Verbs | Class | Roll |
|---|---|---|---|
| Flavour | `look`, `emote`, `say` | — | no |
| Soft | `talk_to`, `ask_about`, `thank`, `threaten_verbally` | social | no |
| Soft | `theorize` | reason | no |
| Hard | `examine`, `search`, `question`, `stake_out`, `tail` | investigate | yes |
| Hard | `compare` | reason | **no** |
| Hard | `cross_reference` | reason | yes |
| Hard | `strike`, `grapple` | attack | yes |
| Hard | `move_zone`, `take_cover`, `flee` | move | yes, except the safe ones |
| Hard | `sneak`, `pick`, `recall` | skill | yes |
| Hard | `persuade`, `intimidate`, `command` | social | yes |
| Hard | `aid`, `mend` | support | yes |
| Hard | `use_ability`, `use_item` | resource | per the flag in the definition |

In total **30** verbs. See §12 about the discrepancy with the number "26" in the brief.

Three rules:

1. **The topic bank is built from `party_knowledge`.** Asking about a fact the
   party does not know is impossible. This is protection against guessing, not a
   limitation.
2. **`compare` without a roll.** A contradiction between two known facts is a
   property of the data, not luck. The player compared — the player noticed.
3. **A `mandatory` fact is handed over without a roll**, if the party is at the
   required node and the action is meaningful.

## 9. Accusation, corroboration, clocks

**Accusation.** Slots `who / how / when / why`; a token is available only under a
collected fact. The check is symbolic and holistic: either all four are correct, or
"there are errors" — **without indicating the slot**. An attempt costs a clock tick,
otherwise the slots get brute-forced one by one. The attempt counter is visible to
the player.

**Corroboration.** The sources of a fact are traversed in chronological order; a
source counts if there is no edge in `relations` to any already counted source.
Then `1 − Π(1 − pᵢ)` at `p = 0.5`: one source — 0.5, two — 0.75, three — 0.875.
The effectiveness threshold is 0.8, that is, three independent sources are needed.
The traversal is deterministic; there is no enumeration of independent sets.

**Clocks.** Filling is not a loss, but the firing of a consequence from the case:
a witness leaves, evidence disappears, a holder turns `hostile`. The solvability
invariant is preserved: the mandatory path to every fact remains.

## 10. CLI

```
question <источник> <тема>        расспросить
examine <предмет>                 осмотреть
search <локация>                  обыскать
compare <факт> <факт>             сопоставить
cross_reference <факт> <запись>   сверить
stake_out <локация>               наблюдать
theorize <текст>                  зафиксировать гипотезу
accuse                            открыть форму обвинения
facts                             известные факты с источниками и confidence
state                             узел, часы, ранения, grit, попытки
clocks                            часы давления
help
```

The input is structured, not natural language: `question ivar ledger`.

**A refusal ≠ a failure.** An unknown verb, an unknown topic, an unreachable node →
a refusal message with a hint; the turn is not spent, the clocks did not tick. The
player must see the difference instantly, otherwise they will decide the game is
broken.

`facts` prints the fact, the list of sources and the `confidence` — the only
interface to corroboration, and through it one sees why a third witness is needed.

The scene output is taken from the case flavour by key.

### 10.1 Determinism

```
dnd --case case.json --seed 7                   интерактивный REPL
dnd --case case.json --seed 7 --script run.txt  скриптовый прогон
```

The RNG is named streams: `resolve`, `false_lead`, `flavour`, each with its own
PRNG from `hash(seed, name)`. Adding a roll in one place does not shift the
sequence in another — otherwise `--seed` stops reproducing the run after any edit.
The pair `(seed, script)` fully determines the output; a bug report is two files.

## 11. Tests

The order of work is TDD. The outcome distribution test and the solvability test
are written before the engine: both are formulated earlier than the code exists.

| Test | How |
|---|---|
| Outcome distribution | **Exact enumeration** of 20 faces, not sampling: at +4/Normal exactly 11/20 success+, 4/20 partial, 5/20 failure, accounting for the shifts from nat-20 and nat-1. Not a single flaky test |
| Every verb resolves | table-driven over all 30, not a single `default: panic` |
| Every cost is applied | 8 classes × {Partial, Failure}, plus doubling at a margin of ≤ −10 |
| mandatory is stronger than the die | `Dice`, always returning 1 — the case is still passable |
| Reachability | 200 runs of a random agent, seed 0..199: the accusation form is collectible in each |
| Corroboration | related sources do not give 0.875 |
| The accusation is not brute-forceable | 3 correct slots and 0 correct give byte-identical output |
| The seam | `go list -deps ./core` does not contain `./rules` |
| Not a single LLM | grep over the repository: no network imports and no model calls |

The target distribution for the test:

| Modifier | Threshold | Success+ | Partial | Clean failure |
|---|---|---|---|---|
| +4 | Normal | 55% | 20% | 25% |
| +6 | Normal | 65% | 20% | 15% |
| +4 | Hard | 35% | 20% | 45% |

"Partial" holds at 20% under almost any modifier — a consequence of the
fixed margin window of 4 points. The share of fail-forward does not depend on
character advancement, and that is a feature.

## 12. Discrepancies of the brief and how they are closed

**The number of verbs.** The brief states 26 (18 basic + 8 detective), but
lists 30. There are exactly 8 detective ones (`examine`, `search`, `question`,
`stake_out`, `tail`, `compare`, `cross_reference`, `theorize`), and 22 basic
ones come out. **The source of truth is the list, not the number.** All 30 are
implemented; the "every verb resolves" test iterates over the list, not a constant.

**The `skill` class is absent from the failure cost taxonomy.** The brief gives 7 rows
(investigate, reason, social, move, attack, support, resource), but `sneak`,
`pick`, `recall` have the class `skill`. An eighth row was added in §7.4:
Partial → got it + `PositionWorse`; Failure → `TickClock` + `PositionWorse`.
The logic is: a failed stealth costs position and time, but not blood.

**`use_ability` / `use_item` — "roll: depends".** It is permitted by the flag
`requires_roll` in the definition of an ability or item in the case data, rather
than by a heuristic in the code.

**The behaviour of filled clocks is not specified by the brief.** The decision in §9:
a consequence from the case, not a loss.

## 13. Definition of done

- The hand-written case is passed from the first scene to the correct accusation only through the CLI
- The script `walkthrough.txt`, passing the case to the correct accusation, lies in the
  repository and is run in tests: a case broken by an edit brings CI down
- All tests of §11 are green
- Not a single LLM call in the code
