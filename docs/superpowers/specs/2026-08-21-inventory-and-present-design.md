# Inventory and Presentation. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed at the briefing, ready for the implementation plan
Predecessors: `2026-08-18-m1a-console-detective-design.md`

## 1. Occasion

A live run ran into a hole: the detective wants to **present a warrant** to Bern,
but the game has neither carryable items nor a "show" action. The parser honestly
did not understand "show the warrant" — in the context of the scene there is
neither such an item nor a verb for it. The hole is core, not cosmetic: without
an inventory the detective has no lever that is basic to the genre — "I have the
paper, you are obliged to talk".

## 2. What already exists (and is reused)

Inventory is not built from scratch — half the bones are already laid:

- **The `item` argument** in the intent and in the parser schema; the enum is
  taken from `SceneHint.Tools`. `verbNamesFor` removes the item verb from the
  grammar when the scene has no items — meaning `present` appears exactly when
  the player has something to present.
- **`FactHolder.HolderKind`** — "the holder can be a document, an item and a
  place, not only an NPC" (not read yet, but laid down).
- **`Requirement` gates** (`gate.requires`) — the primitive "need at least N
  from the list". It fits items as well.
- **The no-roll branch** in `core.Apply` (mandatory granting) — a model for the
  deterministic effect of presentation.
- **`Dossiers.Adjust`** — a shift of disposition. Presenting the warrant moves
  disposition by it as well.
- **The `tool` tag** on `scene_props` + `use_item` — an existing sub-role for
  items (cancels the environment penalty). It folds into the common inventory as
  one of the kinds.

What is missing: a carryable set for the party and the verb of presentation.

## 3. Item: a portable abstraction

An item is a carryable object carrying one of the abilities that already exist
in the game as primitives. This makes the inventory portable: it works both in
the detective and in ordinary D&D, because it introduces no new mechanics but
gives things keys to the old ones.

| Kind (`kind`) | What it does | Through which primitive |
|---|---|---|
| **credential** | authority: presented to an NPC — opens a social gate and/or shifts disposition | `requires_items` gate + `Adjust` |
| **evidence** | evidence: carries a fact; presented to the holder — opens a gated reaction | `HolderKind`+`requires_items`, no-roll branch |
| **tool** | cancels the environment penalty in a run | existing `tool` tag (folds in here) |
| **key** | opens a node/passage | node's `requires_items` gate — *deferred* |
| **consumable** | consumable | existing `use_item`/`use_ability` resource — *present* |

MVP closes **credential** and **evidence** and folds in **tool**; key and
consumable are already covered or deferred.

The effect of an item is **authored and deterministic**: which gate it opens and
by how much it moves disposition is set by the author of the case in the data,
not by code and not "at the master's discretion". Zero invention is preserved:
the model does not decide the effect, it only voices it.

## 4. The verb `present` (present / show)

Arguments: `{ item (обяз.), target? }`.

- `present <credential> to <npc>` — authority. If the item opens a gate held
  by this NPC (`gate.verbs` includes `present`, `gate.requires_items` contains
  the item, the other `requires` are satisfied), the gate fires **without a
  roll**: a valid paper *is* the authority, not a skill check. The authored
  disposition shift is applied. The NPC reacts — the actor gives the line, the
  effect dictates the content.
- `present <evidence> to <npc>` — a face-to-face confrontation. If the NPC holds
  the fact, gated for that evidence, the fact is opened. Otherwise the NPC
  evades/hints — the actor in character, but introduces no new content.
- `present <item>` without a target — presentation to a node (post, passage):
  opens the node's gate. Not required for MVP, we keep the form.

**There is no roll in the MVP.** Presenting a valid, sufficient item is a key
that either fits or does not, not a trial. Bluffing with a worthless or forged
item is the future roll-based `deceive`/`forge`, a separate design. This keeps
solvability by-design: the path through an item is deterministic, not "lucky
with the die".

The verb class is `social` (when the target is a person): that way the
disposition shift and social gates apply to it. `Rolls=false`, `Hard=false`,
like `talk_to`.

## 5. Storage and case data

- **Item table.** `store.Item{ ID, CaseID, Kind, Name, Text,
  AssertsFact FactID (for evidence, optional), Tags []string }`.
- **Inventory.** Carried by the **party** (in M1a the party is a single actor;
  that way it later lays onto the shared world). `store`: a set `Inventory`
  (item ids) + methods "carries", "add". Through `core.Game` — `Carries(item)
  bool`, `Acquire(item)`.
- **Gate.** `store.Gate` receives `RequiresItems []ItemID` — in parallel with
  `Requires *Requirement` over facts. The holder gives up the fact only if the
  party has presented (or carries — see below) the needed items.
  - *Ownership vs. presentation.* MVP: the gate checks **presentation** — the
    item was shown to this holder (flag `(holder, party, item)`), not merely
    lying in a pocket. That way "show" is a visible action with a reaction, not
    a passive pass. The presentation flag lives in the relational layer of the
    dossiers.
- **Case format.** `items: [...]`, `start_inventory: [item_id]`. Replenishment:
  (a) start; (b) granting upon learning a fact (found a knife → received the
  evidence `i_knife` and the fact at once — the `fact → grants_item` link in
  the data); (c) transfer from an NPC upon closing a thread — *deferred*.

## 6. Parser wiring (removes the original bug)

- **Inventory into the scene context.** `SceneHint` receives carryable items
  (pour into `Tools` or introduce `Carried` nearby; simpler — extend `Tools` to
  "what can be applied: node props-tools + carryable inventory"). Then the
  `item` enum and `verbNamesFor` include `present`/`use_item` automatically.
- **The verb `present`** into the registry and into arity (required `item`).
  It appears in the grammar only when there is something to carry — already
  ensured by `verbNamesFor`.
- **Name resolution.** `resolveByName(text, carried)` — "warrant" → `i_writ`,
  as it is now for targets and topics. Then "show the warrant" is parsed
  without clarification.
- **The parser's replies** are already in character ("no papers on me") — leave
  them.

## 7. Invariants

1. **Zero invention.** The effect of presentation is authored; the actor/master
   only voice the reaction, introducing no new case content.
2. **Solvability by-design.** An item is a deterministic key, not luck. Any
   item referenced by a gate must be **obtainable** (in `start_inventory` or
   granted by a fact) — the load validator checks this at start, like the other
   invariants. The `mandatory` path to every fact is preserved: an item is a
   lever and paint, not the only key to a truth token, unless the author has
   consciously made it reachable.
3. **Truth is isolated.** `present` produces no truth tokens beyond what the
   author gated on the item. `cases.truth` is inaccessible to items.
4. **Domain boundary.** Inventory and `present` live in `core`/`store` (pure
   domain, determinism). Voicing the reaction is above the domain.
   `architecture_test` stays green.
5. **Determinism.** The structural command `present i_writ e_bern` reproduces
   `(seed, script)` like any other.

## 8. The case "Harbour" — a demonstrative thread

Give the detective `i_writ` ("Magistrate's Warrant") in `start_inventory`. The
early thread with Bern (he "talks around it" — already in the M1a status)
receives a gate: Bern's cooperative fact — `gate.verbs: ["present","question"]`,
`requires_items: ["i_writ"]`, plus `Adjust +1` upon presentation. Then:

- without the warrant Bern evades (the actor is alive, but the fact is closed);
- "show the warrant to Bern" → the fact opens, disposition warms, Bern talks
  differently — exactly the genre beat that was missing.

The second source of the same fact (Nils, `mandatory`) is preserved — the
warrant is a lever, not the only path.

## 9. MVP boundaries

Present: credential + evidence, the verb `present`, `requires_items`, start
inventory, granting an item by fact, parser wiring, the obtainability
validator, the "Harbour" thread.

Intentionally absent: bluffing/forging with a roll (`deceive`/`forge`),
transferring an item to an NPC, key items for nodes, inventory
weight/capacity, wear/consumption of a credential. All of this later lays onto
the same primitives.
