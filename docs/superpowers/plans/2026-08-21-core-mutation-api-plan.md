# Core mutation API. Implementation plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-core-mutation-api-design.md`
ADR: `docs/adr/0001-layered-world-trusted-core.md` (action item №2)
Depends on: the role capability table (`2026-08-21-role-capabilities-*`)
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/adr/0001-layered-world-trusted-core.md`,
> `docs/superpowers/specs/2026-08-21-core-mutation-api-design.md` and this plan.
> Execute **Phase 1**, TDD. After the phase — `go test ./...`, commit on green.
> Wait for my word before the next phase.

## Invariants (in all phases)

1. The state changes only through `Apply` or `ProposeMutation`; there is no other path.
2. The trusted rules path (`Resolution.Mutations` → `applyMutations`) does not change
   and is not subject to the capability gate.
3. An untrusted kind does not touch the facts of the case, `party_knowledge`, the tokens, `truth`,
   the roll mechanics — constructively (there is no such kind) and through the invariant gate.
4. The domain boundary: `ProposeMutation`/the validators live in `core`; the capability gate lives above
   the domain; `core` does not import `llm`. `e2e/architecture_test.go` is green.
5. `go test ./...` is green after each phase.

---

## Phase 1 — Extend the set of mutations and the canon side

Touch `core/`, `store/`:
- `core` `MutationKind`: add `MutCanonAmbient` (and declare `MutWorldEvent`
  as a shape without a handler). Add a `Text string` field to `Mutation` for the
  canon payload (it does not get in the way of numeric kinds).
- `store`: the ambient canon side — a `map[canonKey]string`, the key `(CaseID, topic)`;
  the methods `Canon(case, topic) (string, bool)`, `PutCanon(case, topic, text)`.
  If the canon side is already in place from the Master's work — reuse it, do not duplicate.

Tests: put/get of the canon; the key is `(case, topic)`; a repeat returns the same.

---

## Phase 2 — The validatable input ProposeMutation

Touch `core/mutate.go`:
- `func (g *Game) ProposeMutation(m Mutation) (Applied, Refusal)` (the result types
  — what was applied / the reason for the refusal):
  - `MutCanonAmbient`: the topic is not from the namespace of the case's facts; the text is non-empty;
    for an already-taken key — return the existing one (idempotently), on a conflict — a refusal;
    otherwise `PutCanon` and return applied.
  - numeric kinds on this path: **not accepted** from an untrusted proposer
    (they are the prerogative of the rules); a refusal with a reason.
  - an unknown kind → a refusal (unlike `applyMutations`, which stays silent).
- Do not touch `applyMutations` (the trusted rules path).

Tests: a valid `MutCanonAmbient` → applied + the canon written; a topic-as-a-case-fact →
a refusal; empty text → a refusal; a repeated key → idempotent; `MutHarm` through
`ProposeMutation` → a refusal; an unknown kind → a refusal.

---

## Phase 3 — The capability gate above the domain

Touch the orchestrator (`cli`/`master`/a new thin layer above `core`):
- The gate function: `(proposerRole, Mutation) → ok|refuse`, where the admissibility of a kind
  is taken from the capability table (`ProposeCanonAmbient` → `MutCanonAmbient`;
  `ProposeWorldMutation` → `MutWorldEvent`). A role without the required `Proposes` — a refusal
  before the core is called.
- The order: the capability gate (above the domain) → `core.ProposeMutation` (the invariant).
  Both must pass.

Tests: a role with `ProposeCanonAmbient` passes the canon; a role without it — a refusal at the
gate, the core is not called; a role cannot pass a numeric kind neither at the gate nor in the core.

---

## Phase 4 — The invariant "a single boundary"

Touch `e2e/architecture_test.go` (or a neighbouring test in the package):
- Verify that the state is written only through `Apply`/`ProposeMutation`:
  at minimum — that the mutating store methods (`PutCanon`, the clock ticks, a shift of
  disposition, etc.) are called only from `core`, and that the layer above the domain goes through
  `ProposeMutation`, and not straight to the store. Where a full check is hard —
  fix the invariant with a comment + a targeted test on the key paths.

Tests: an attempt by an untrusted layer to write to the store bypassing `ProposeMutation` does not
compile/does not pass (if possible), or is covered by a test for the absence of
such calls.

---

## Phase 5 — Connection to the log and verification

Touch the integration point with ADR-0002 (if the log is already implemented):
- an accepted mutation returns applied → the log appends the event; a refusal → the audit.
  If the log is not ready yet — leave the seam (the return of applied/refusal) and a TODO link.

Verification: `go test ./...` is green; the diff is readable; the trusted rules path and the
existing e2e are untouched.

## What comes next (not in this work)

`MutWorldEvent` + the world worker; runtime read-scope on top of this boundary; a server
backend and canon conflicts between parties.
