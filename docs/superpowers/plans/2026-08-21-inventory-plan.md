# Inventory and Presentation. Implementation Plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-inventory-and-present-design.md`
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/superpowers/specs/2026-08-21-inventory-and-present-design.md` and
> this plan. Execute **Phase 1**. TDD, test before code. After the phase —
> `go test ./...`, commit only on green. Do not proceed to the next phase
> without my word.

## Invariants (in all phases)

1. Inventory and `present` are pure domain (`core`/`store`), determinism.
   Voicing the reaction is above the domain. `e2e/architecture_test.go` stays
   green.
2. `cases.truth` is inaccessible to items and `present`.
3. The `mandatory` path to every fact is preserved; `e2e/reachability` and
   "40 seeds out of 40" stay green.
4. Any item referenced by a gate must be obtainable — a new validator
   invariant, it fails at start.
5. `go test ./...` is green after each phase.

---

## Phase 1 — Item and inventory (data, without effects)

Goal: items load, the party carries them. There is no behaviour yet.

Touch:
- `store/rows.go`: type `Item{ ID ItemID; CaseID CaseID; Kind string; Name, Text
  string; AssertsFact FactID; Tags []string }`; type `ItemID string` (in
  `store/ids.go`).
- `store/db.go`: `Items map[ItemID]Item`; the party's inventory set
  `Inventory map[ItemID]bool` (or `map[PartyID]map[ItemID]bool` for the
  future); methods `HasItem`, `AddItem`.
- `cases/schema.go`: `Items []store.Item` and `StartInventory []store.ItemID` in
  `File`.
- `cases/load.go`: unpack `items` into `DB.Items`, `start_inventory` into the
  inventory.
- `core/game.go`: `Carries(ItemID) bool`, `Acquire(ItemID)`.

Tests: loading of items and start inventory; `Carries`/`Acquire`; absence of an
item. The existing case tests stay green.

---

## Phase 2 — The verb `present` and the `requires_items` gate

Goal: deterministic effect of presentation.

Touch:
- `core/verbs.go`: `"present": {"present", ClassSocial, false, false, false}`.
  (Update `allverbs_test`/verb counters — a table-driven test checks them.)
- `store/rows.go`: `Gate.RequiresItems []ItemID`.
- `core/`: the presentation flag in the relational layer — `Dossiers.MarkPresented(holder,
  item)`, `Presented(holder, item) bool` (store in `store.Dossier`, new field
  `Presented []ItemID`).
- `core/turn.go` `Apply`: the `present` branch:
  - validation: does the party carry `item`; is the target in the scene.
  - `MarkPresented(target, item)`; if `item.Kind == credential` — the authored
    `Adjust` (take the value from the item/gate data; for MVP — a fixed +1 or
    the `Item` field `DispositionDelta`).
  - granting the fact: if the holder `target` holds a fact whose `gate.verbs`
    includes `present` and `gate.requires_items` is satisfied by the presented
    (and the other `requires`) — open the fact **without a roll** (a
    mandatory-type branch), write into `party_knowledge`, apply `fact_unlocks`.
  - `spendTime`/`noteTurn` as for other turns.
- `core/…` where gate applicability is computed: take `RequiresItems` into
  account via `Presented`/`Carries` (decide ownership-vs-presentation per design
  §5 — MVP: presentation).

Tests (table-driven):
- presented a valid credential → the fact is open, the disposition shifted;
- presented the wrong item → the fact is closed, the NPC gave nothing (no
  refusal-hint);
- `present` without the item in the inventory → refusal (not a failure, the turn
  is not spent);
- repeated presentation is idempotent with respect to disposition (it does not
  accumulate endlessly — decide: one shift per item, like `MarkTold`).

---

## Phase 3 — Parser wiring (removes the original bug "show the warrant")

Touch:
- `intent/…` `SceneHint`: pour the carryable inventory into `Tools` (or a new
  `Carried`), so that the `item` enum and `verbNamesFor` include `present`.
  `BuildHint` takes the inventory from `core.Game`.
- `intent/arity.go`: for `present` the `item` is required, `target` optional.
- `intent/parser.go` `validate`: `resolveByName(text, carried)` for `item`, as
  for targets/topics; "warrant" → `i_writ`.
- An example in `systemPrompt`: "show the warrant to Bern" →
  `{"outcome":"intent","verb":"present","item":"i_writ","target":"e_bern"}`.

Tests: with `llm/fake.go` — "show the warrant" is parsed into `present` with the
correct `item`; without inventory `present` is not in the grammar; the item
name is resolved.

---

## Phase 4 — Granting an item by fact and the obtainability validator

Touch:
- `store`/`cases`: the `fact → grants_item` link (a field on `Fact` or a
  separate `fact_grants` table). On `Learn(fact)` in `core` — `Acquire(grantedItem)`.
- `cases/validate.go`: every `ItemID` from any `gate.requires_items` must be
  in `start_inventory` **or** be granted by some fact; otherwise a failure at
  start with a comprehensible message.

Tests: `validate_test` — an unobtainable item in a gate breaks the load;
granting an item by fact puts it into the inventory.

---

## Phase 5 — The case "Harbour": the warrant thread + presentation

Touch:
- `cases/harbour/case.json`: item `i_writ` ("Magistrate's Warrant"),
  `start_inventory: ["i_writ"]`; the gate of Bern's cooperative fact —
  `verbs:["present","question"]`, `requires_items:["i_writ"]`, a disposition
  shift; preserve the `mandatory` source (Nils).
  Flavour: `present.e_bern` (what is visible upon presentation).
- `cli/render.go`: the `items` command (what you carry) + a line in `help`; with
  `-nl` the reaction is voiced by the actor/master.
- `cases/harbour/walkthrough.txt`: add a branch via `present i_writ e_bern`;
  update the e2e playthrough test — the case still passes both through the item
  and without it (through Nils).

Tests: the e2e "Harbour" passes by both paths; distribution/reachability stay
green.

## Phase 6 — Live run

Play `--nl`, check: "show the warrant" → `present`, Bern reacts with a live
line, the fact opens, without the warrant — evasion without a hint.

## Cleanup (after acceptance)

Fold the prop's `tool` tag into the common item kind `kind:"tool"` as a separate
diff, once the inventory is accepted, so as not to keep two models of a tool.
