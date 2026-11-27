# Threshold from Position. Implementation Plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-difficulty-from-position-design.md`
ADR: `docs/adr/0001-layered-world-trusted-core.md` (action item №3)
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/adr/0001-layered-world-trusted-core.md`,
> `docs/superpowers/specs/2026-08-21-difficulty-from-position-design.md` and this
> plan. Execute **Phase 1**, TDD, test before code. After the phase — `go test ./...`,
> commit on green. Next phase — on my word.

## Invariants (in all phases)

1. `DifficultyFor` is a pure function, determinism like `Situational`.
2. Not a single input comes from the LLM-narrator; `Opposed`/`Exposed` are set
   by the core.
3. The authored `gate.threshold` is stronger: an action judged by it does not
   change. `e2e/*`, the distribution of outcomes and reachability stay green.
4. Domain boundary: the code is in `rules/threshold`, `core` does not import it.
   `e2e/architecture_test.go` is green.
5. `go test ./...` is green after each phase.

---

## Phase 1 — Position signals in SceneView

Goal: the core has something to judge with, without the participation of the
model's text.

Touch:
- `core/scene.go` (type `SceneView`): add `Opposed bool` (the target actively
  hinders the action) and `Exposed bool` (the target is open/helpless).
  Comment "the core sets it from the state, not the narrator".
- `core/…` where `SceneView` is assembled (`Game.SceneView`): fill the new
  fields from the state. In the M1a detective combat there is none → both are
  usually `false`; set them where the state clearly gives them (e.g. `Exposed`
  when bound/deafened — for now it may be stubbed as `false`, it is important to
  establish the channel).

Tests: `SceneView` carries the new fields; their assembly sets them from the
state deterministically.

---

## Phase 2 — The difficulty function

Goal: threshold from position for an unjudgeable action; the authored gate is
stronger.

Touch `rules/threshold/`:
- `mods.go` (or a new `difficulty.go`): `DifficultyFor(in core.Intent, view
  core.SceneView) string` → `"easy"|"normal"|"hard"`:
  - if `view.GateThreshold != ""` → return it (the authored is stronger);
  - otherwise the base `"normal"`; a step towards `"hard"` with `view.Opposed`
    (or adverse without a tool); a step towards `"easy"` with `view.Exposed`
    (or an explicit lever without `Opposed`); **no more than one step**.
- `resolve.go` `Resolve`: replace `th := ThresholdFor(view.GateThreshold)` with
  `th := ThresholdFor(DifficultyFor(in, view))`. The behaviour with a given gate
  does not change (the function will return the same gate).

Tests (table-driven, exact parsing as in the factor test):
- a gate is set → the threshold equals the gate under any `Opposed/Exposed`;
- no gate, neutral → Normal;
- no gate, `Opposed` → Hard; `Exposed` → Easy;
- `Opposed`+`Exposed` at the same time → it does not go beyond one step (decide
  the priority: opposition outweighs — return Normal or Hard, fix it with a
  test);
- the outcome distribution from §11 of the original spec stays the same for
  actions judged by a gate.

---

## Phase 3 — The threshold frequency test

Goal: catch an incorrectly assigned threshold before the game, not after.

Touch:
- `rules/threshold/…_test.go`: on a set of typical `SceneView` print the share
  of Easy/Normal/Hard for unjudgeable actions. A threshold that yields Hard (or
  Easy) almost always is a bug; the test fails on a skew above the threshold
  (in the spirit of the factor test). The numbers are a metric, not "by eye".

---

## Phase 4 — The boundary with the parser (a class hint for improvisation)

Goal: an unjudgeable/improvised action reaches the roll, but the threshold is
still set by the core.

Touch:
- `intent/…`: if the free text does not fit a verb, but describes a physical
  action, the parser may **propose a class** (`attack`/`skill`/`move`/…) as a
  hint about form — untrusted. (Minimally: extend `reply`/validation with a
  channel "improvisation + proposed class".)
- `core/turn.go`: accept the proposed class as the form, but **the threshold
  and legality are decided by the core** (`DifficultyFor`), not by the parser.
  The full model of an improvised verb registry is a separate design; here only
  the channel + judging.

Tests: an improvised action gets the threshold from `DifficultyFor`, not from
the parser's hint; the class hint does not affect the threshold.

## Phase 5 — A check on a session

Play `--nl` a short combat/scene: make sure that a strike at an open target is
noticeably easier, at a resisting one — harder, and that the threshold does not
depend on the player's formulations or the Master's prose — only on the
position.

## A note for the future (not in this work)

The findings of the session waiting for their ADR items: called shots/body
parts, weapon range and reachability, sustains/continuing actions, combined
actions, consumption and loss of items. Threshold-from-position is the
foundation under the first two.
