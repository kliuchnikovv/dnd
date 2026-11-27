# Role Capability Table. Implementation Plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-role-capabilities-design.md`
ADR: `docs/adr/0001-layered-world-trusted-core.md`
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/adr/0001-layered-world-trusted-core.md`,
> `docs/superpowers/specs/2026-08-21-role-capabilities-design.md` and this plan.
> Execute **Phase 1**, TDD. After the phase — `go test ./...`, commit on green.
> Next phase — on my word.

## Invariants (in all phases)

1. The registry is the single truth; `MutatesState`/`RequiresStrictOutput` are
   derived from it.
2. The behaviour of the existing roles does not change: `intent_parser` still
   requires a strict provider, `actor`/`canon_guard` — no.
3. Domain boundary: the registry is in `llm/`, `core`/`rules`/`store`/`cases`/`dice`
   do not import it. `e2e/architecture_test.go` is green.
4. `go test ./...` is green after each phase.

---

## Phase 1 — Types and the registry

Touch `llm/` (a new `capability.go`):
- `type ReadScope string` + constants: `ReadScenePublic`, `ReadPartyKnowledge`,
  `ReadCarriedItems`, `ReadOwnDossier`, `ReadWorldCanon`, `ReadAuthoredFlavour`,
  `ReadMechanicalOutcome`, `ReadCandidateLine`, `ReadPlayerInput`.
  **Intentionally there is no** `Truth`/`AllHolders`.
- `type ProposalKind string` + `ProposeNothing`, `ProposeCommand`,
  `ProposeCanonAmbient`, `ProposeWorldMutation`.
- `type Capability struct { Reads []ReadScope; Proposes []ProposalKind }`
  (there is no field of a direct mutation — by construction).
- `var Capabilities = map[Role]Capability{...}` per the table in §3 of the design.

Tests:
- completeness: every `Role` (the list is fixed explicitly) has an entry; there
  are no extra ones;
- not a single entry contains a forbidden scope (check by the absence of the
  corresponding constants — they simply do not exist, the test guards that
  they were not added).

---

## Phase 2 — Derivation of strictness and routing by the registry

Touch `llm/role.go`, `llm/router.go`:
- `func RequiresStrictOutput(r Role) bool` = `len(Capabilities[r].Proposes) > 0`
  and all of them are proposals applied to the state (for now all non-zero ones
  are such).
- Make `Role.MutatesState()` a thin wrapper over `RequiresStrictOutput` (or
  mark it deprecated and replace the calls). The only current caller is
  `Router.filter`.
- `Router.filter`: filter by `RequiresStrictOutput(role)` instead of
  `role.MutatesState()`. The behaviour for `intent_parser` does not change.

Tests:
- `intent_parser` requires a strict provider (as today); a non-strict target is
  filtered → `ErrSchemaUnsafe` from `Gateway.Do`;
- `actor`/`canon_guard` do not require strict — a non-strict target passes;
- `narrator`/`environment_curator` require strict (new, from the table);
- the derivation of `RequiresStrictOutput` matches the filter's behaviour for
  all roles.

---

## Phase 3 — Boundary invariants in architecture_test

Touch `e2e/architecture_test.go` (or a neighbouring file in the package):
- the test "nobody of the LLM mutates directly": while there is no mutation API
  — fix it as a check that `Capability` has no field of a direct mutation and
  that only `core` changes the state (a stub: check that the role packages —
  `actor`, the future `narrator`/`master` — do not import `store` for writing;
  minimally — that the domain is the only mutator, as today).
- the test "the registry covers all roles" duplicated at the boundary level, so
  that a role added without capabilities breaks CI.

---

## Phase 4 — Bring the existing callers to reading by scope

Goal: the actor/narrator/parser code reads exactly what is declared in its
scope, — so that the contract of §5 is not only on paper.

Touch `actor/`, `intent/` (and `master/`, if it already exists):
- at each place where a prompt is assembled, check against the scope of the
  role: the actor — only `party_knowledge` + own dossier + grants + scene
  (already so, fix it with a comment referencing the scope); the parser — scene
  + `party_knowledge` + inventory; remove any reading outside the scope, if
  found.
- where it is cheap — route the reading through a single scope accessor, so
  that the future runtime-enforcement has a point.

Tests: a role's prompt contains no data outside its scope (check by the input,
as the parser/actor test already does for the presence of what is needed).

## Phase 5 — Verification

`go test ./...` is green; a live `--nl` run behaves as before (the formalization
does not change the gameplay). A readable diff: the registry + the derivation
of strictness + the tests, without changes to the behaviour of the existing
roles.

## Further (not in this work)

With this table in hand the next natural item of ADR-0001 — the **core's
mutation API**: a closed set of mutation types + a validator, the single path
by which `ProposeCanonAmbient`/`ProposeWorldMutation` reach the state. Then
the runtime-enforcement of the read scope and the working paths of the
narrator/curator are switched on as well.
