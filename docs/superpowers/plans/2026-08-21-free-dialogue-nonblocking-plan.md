# Free Dialogue and Non-Blocking Exploration. Plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-free-dialogue-nonblocking-design.md`
ADR: `docs/adr/0003-threat-model-free-dialogue.md` (№1, №3)
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/adr/0003-threat-model-free-dialogue.md`,
> `docs/superpowers/specs/2026-08-21-free-dialogue-nonblocking-design.md` and this
> plan. Execute **Phase 1**, TDD. After the phase — `go test ./...`, commit on
> green. Next phase — on my word.

## Invariants (in all phases)

1. There is no dead-end outcome: any input lands in fiction.
2. A free attempt does not change the canon, except through a validated path of
   the core.
3. Affordances are from the read-scope, never from `truth`; the set is
   deterministic.
4. The domain boundary is intact; `e2e/architecture_test.go` is green.
5. `go test ./...` is green after each phase.

---

## Phase 1 — Free attempt instead of a dead end

Touch `intent/`:
- `intent/schema.go`: add the outcome `free_probe` (what the player tries, in a
  short description) — next to `intent|clarify|unsupported`. `unsupported` stops
  being a dead end: keep it as an internal signal, but `Interpret` no longer
  rejects on it.
- `intent/parser.go` `validate`/`Result`: non-vocabulary input → `free_probe`
  (with the text of the attempt), not a `Candidate` rejection.
- `intent/parser.go` `GameInterpreter.Interpret`: replace the `Candidate` branch
  ("that won't work: …") with returning the attempt upwards (a new type of
  interpreter result: action | line | **attempt** | clarification-in-character).
- `cli/` (`interpret.go`/`repl.go`): accept the attempt and pass it on to
  resolution (Phase 2).

Tests (with `llm/fake.go`): non-vocabulary input yields an attempt, not a
rejection; speech to an NPC still → `say`; a mechanical action → an intent as
before.

---

## Phase 2 — Resolving a free attempt

Touch `core/`, `cli/` (and `master/`, if ready):
- `core`: `ProbeTargets(scene) ` / the check "does the text of the attempt
  concern an authored target/gate in the scene" — by the names of
  props/entities/items (reuse `naming.Resolve`). If yes — assemble an intent
  and run an ordinary `Apply` (the canon changes validly).
- Otherwise — **a pure attempt**: the Master (narrator) describes a response
  from the scene/canon; the canon is untouched. Guard/restriction: the reply of
  the attempt does not give away a fact of the case and does not change the
  state (along the ADR-0003 edge; a full consistency guard — a separate spec).
- Does a free attempt **spend a turn by its nature?** No: observation is free
  (like `look`/`survey` in the core). If the attempt matched an authored
  action — the price is by the verb, as usual.

Tests: an attempt matching a prop/holder is resolved by the core and (on
success) changes the canon; a non-matching one — narration only, the canon did
not change (check before/after).

---

## Phase 3 — The affordance generator

Touch `core`/`cli` (deterministic set), optionally `actor`/`master` (enlivening):
- `core`/`cli`: `Affordances(game) []Affordance` — a deterministic set from the
  read-scope: present NPCs, known topics, scene targets, reachable nodes,
  carryable items; where there is a gate with a check — an `Affordance` with a
  class tag and a threshold-from-position. 2–4 of them, stable order.
- Leak test: nothing from `truth`/gated-unknown gets into the set.
- (Optionally) enliven the wording via the actor/Master — but that goes into the
  audit, not into the set.

Tests: the set is built from the state deterministically; leak test; the
check-option carries the correct class and threshold.

---

## Phase 4 — Console UX: number or free text

Touch `cli/repl.go`, `cli/render.go`:
- Print every turn: response/scene → numbered list of affordances → input
  invitation.
- Input: a number is unfolded into the corresponding intent/attempt; otherwise
  — free text by the previous path. Both — a single application path.
- The `help` command/hint reflects that both a number and words are possible.

Tests: entering a number gives the same intent as the unfolded option; free
text works as before; a mixed run (numbers + text) reproduces.

## Phase 5 — Live check

An `--nl` run: non-vocabulary attempts land in fiction, not in a rejection;
affordances look like Divinity's and do not spoil; free text and numbers are
equal.

## Further (not in this work)

The remaining items of ADR-0003: the state-based consistency guard
(anti-gaslight), the injection classifier (`RoleModeration`), loosening the
actor's closed set of moves, LLM-enlivened affordance wording.
