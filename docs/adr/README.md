# Architectural Decision Records (ADR)

An index of the project's decisions. An ADR records **a choice with
consequences**: the context, the options considered, what was chosen and why.
Specs and plans are about *how* to implement what was chosen; they are grouped
under their ADRs below.

Statuses: **Proposed** — awaiting signature · **Accepted** — in force ·
**Superseded** — overridden by a later one · **Deferred** — outside the current
scope (MVP), to return later · **Obsolete** — withdrawn.

## Decisions

| # | Decision | Status | Essence in one line |
|---|---|---|---|
| [0001](0001-layered-world-trusted-core.md) | Layers world/environment/session and a trusted core | **Accepted** | The core owns the dice and the state; in the MVP — for the honesty of the game (ADR-0007), not as a monitor against a hostile model |
| [0002](0002-action-log-write-ahead.md) | Action journal and write-ahead log (WAL) | **Accepted** | A command is written before the mutation; the truth of the replay is intent+roll; in the MVP it holds session resumption |
| [0003](0003-threat-model-free-dialogue.md) | Threat model, free dialogue and non-blocking exploration | **Superseded** (ADR-0007, for the MVP) | The threat model is deferred until multiplayer; the non-blocking parser and leak-safe hints are kept under the Reference |
| [0004](0004-client-and-turn-view.md) | Thin client, turn-view protocol and asset store as world canon | **Proposed** | A thin RN client; interactive = object→intent; assets are world canon in the store |
| [0005](0005-multiplayer-shared-world.md) | Multiplayer — an async shared world and a barrier between parties | **Deferred** (post-MVP) | The async world and the party barrier are outside the scope of the single-player MVP; they return after a playable solo one |
| [0006](0006-pluggable-rules-and-scenario.md) | Two axes of plasticity — rule and scenario, descriptors | **Accepted** (in code) | The rule axis (`threshold`+`dnd5e`) and the scenario axis (`deduction`+`adventure`) sit behind seams; the rule belongs to the hero |
| [0007](0007-mvp-single-player-trust.md) | MVP — single-player game, trust in AI, a set of cases | **Accepted** (point 2 superseded by ADR-0008) | Single + trust in AI (we drop the protection against injections/gaslighting) + a set of cases; the Master's Reference is the quality criterion |
| [0008](0008-three-role-anti-leak.md) | Three-role anti-leak — the core owns the truth, the Master does not receive it | **Accepted** | A reversal of ADR-0007 point 2: the truth does NOT go to the Master (the prototype proved it); the judge is blind, the guard-editor holds the truth and subtracts the leak |
| [0009](0009-vignette-track-m1a-untouched.md) | Vignette as a separate track; M1a untouched | **Accepted** | Clean option A: the measuring M1a was rolled back to the pivot; the horror vignette is a self-contained engine (its own DC constants), hooked to the server as a track by the idea of the registry of ADR-0006; idle/delimiter — in the vignette's judge as robustness, anti-leak by construction on both tracks |
| [0010](0010-view-ruleset-registry.md) | The view axis of the rule is plural via a registry | **Accepted** | An extension of ADR-0006 along the view axis: a registry `RulesetKind → view.Ruleset`, the server takes the session's rule instead of hardcoding `cli.RefRuleset{}`; a foundation for dnd5e meters and cyberpunk (Humanity/Heat); M1a untouched |

## MVP quality criterion

- **The Master's Reference** — `../design/2026-09-02-master-reference-standard.md`.
  The principles of a good Master as an executable checklist + a golden run (the
  case "Quiet Valley") + an evaluation rubric. Under ADR-0007 this is the
  **main quality criterion**: the soul of the product matters more than the
  forests, and it is exactly what we check.

## Work under the decisions

A spec is the design, a plan is a phased brief for local Claude Code. They live
in `docs/superpowers/specs/` and `docs/superpowers/plans/`.

### Foundation (before the ADRs)

- **M1a — console detective**: [spec](../superpowers/specs/2026-08-18-m1a-console-detective-design.md) ·
  [plan](../superpowers/plans/2026-08-18-m1a-console-detective.md) ·
  [status](../m1a-status.md). Core, "Threshold", two cases, CLI, tests.

### Under ADR-0001 (layers and trusted core)

- **Role capabilities table**: [spec](../superpowers/specs/2026-08-21-role-capabilities-design.md) ·
  [plan](../superpowers/plans/2026-08-21-role-capabilities-plan.md).
- **Core mutation API** (keystone): [spec](../superpowers/specs/2026-08-21-core-mutation-api-design.md) ·
  [plan](../superpowers/plans/2026-08-21-core-mutation-api-plan.md).
- **Dialogue actor + Master authority**: [spec](../superpowers/specs/2026-08-21-dialogue-actor-master-authority-design.md) ·
  [plan](../superpowers/plans/2026-08-21-dialogue-actor-master-plan.md).
- **Threshold from position**: [spec](../superpowers/specs/2026-08-21-difficulty-from-position-design.md) ·
  [plan](../superpowers/plans/2026-08-21-difficulty-from-position-plan.md).
  The core sets the difficulty of an unadjudicated action as a function of
  position. It holds point A3 of the Reference (the threshold is annotated and
  derivable).
- **Inventory and presenting**: [spec](../superpowers/specs/2026-08-21-inventory-and-present-design.md) ·
  [plan](../superpowers/plans/2026-08-21-inventory-plan.md).

### Under ADR-0002 (action journal)

- **Action journal and WAL**: [spec](../superpowers/specs/2026-08-21-action-log-design.md) ·
  [plan](../superpowers/plans/2026-08-21-action-log-plan.md).

### Under ADR-0003 (free dialogue)

- **Free dialogue and non-blocking exploration**: [spec](../superpowers/specs/2026-08-21-free-dialogue-nonblocking-design.md) ·
  [plan](../superpowers/plans/2026-08-21-free-dialogue-nonblocking-plan.md).
  Implemented and **kept** through the pivot: a non-vocabulary input lands as a
  free attempt (Reference A4). From 0003 only this + leak-safe hints move into
  the MVP; the consistency-guard and the injection classifier are deferred
  (ADR-0007).

### Under ADR-0004 (client and turn-view)

- **turn-view protocol** (rev.2, descriptor-based): [spec](../superpowers/specs/2026-08-21-turn-view-design.md) ·
  [plan](../superpowers/plans/2026-08-21-turn-view-plan.md). Implemented in `view/`.
- **Server layer and Railway deploy** (rev.2, WS frame): [spec](../superpowers/specs/2026-08-21-server-railway-design.md) ·
  [plan](../superpowers/plans/2026-08-21-server-railway-plan.md). Implemented
  (`server/`, `cmd/server/`, Postgres journal, reconnect/resumption, Dockerfile,
  railway.toml).
- Screen design briefs — `../design/2026-08-21-*.md` (mobile feel, dossier panel,
  map, dialogue, dock, home, character creation, world feed).
- Handoff to the RN developer — `../handoff/2026-08-21-rn-client.md`.

### Under ADR-0006 (two axes of plasticity)

- **Consistency-guard**: [spec](../superpowers/specs/2026-08-21-consistency-guard-design.md) ·
  [plan](../superpowers/plans/2026-08-21-consistency-guard-plan.md). Implemented
  (`core/digest.go`, `guard/`), but under ADR-0007 in the MVP game loop it is
  **advisory/off**.

## Open action items (per ADR)

**ADR-0001:** snapshot+environment projection · environment curator
(propose-validate) — within the scope of the single-player game.

**ADR-0007 (MVP):** consistency-guard advisory/off · free player text — a
direct path to the Master · the Master receives the whole case (drop the
type-isolation of the truth) · do not build an injection classifier · keep the
non-blocking parser and the core mechanics.

**Deferred (post-MVP):** everything from ADR-0005 (party barrier, world worker,
`user` channel, verdict/truth); the injection classifier and the consistency-guard
as protection (ADR-0003).

## Findings of a live case (Reference + mechanics backlog)

The craft of the Master has been moved into the **Master's Reference**
(`../design/2026-09-02-master-reference-standard.md`). Mechanical findings are in
the backlog: an improvised registry of verbs · called shots and part targets ·
the distance and reachability of weapons · sustain/lasting actions · combined
actions (a tariff for splitting) · spending and losing items. The threshold from
position is the foundation for the first two.
