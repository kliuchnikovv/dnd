# Role Capability Table. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0001-layered-world-trusted-core.md` (the core of option A)

## 1. Occasion

ADR-0001 established: **the LLMs propose, the core disposes**, and each role has
its own powers. Today this is expressed by a single boolean function
`Role.MutatesState()`, hardcoded for the single `intent_parser`, plus implicit
rules: the actor reads `party_knowledge`, the narrator — flavour, and so on —
but nowhere is this written down or checked. The number of roles is growing
(narrator, environment curator, world worker), and "who is allowed to read and
to propose what" must become an **explicit registry**, not a verbal agreement.
Otherwise a new role easily gains excess reading (a leak) or excess power (a
bypass of the core).

## 2. Decision

Introduce into `llm/` a **capability registry per role**: what the role
**reads** (least-privilege), what it **proposes** to the core, and — as an
invariant — that **no LLM role mutates directly**. `RequiresStrictOutput` stops
being hardcoded and is **derived** from the registry. The registry is the single
truth about powers; the router and the boundary tests enforce it.

Two axes of capability:

- **Read scope** — a closed set of read domains. What is not in the scope of a
  role does not reach its prompt. Among the scopes there is **no `Truth`** and
  no "all holders": the truth of the case and gated foreign facts are
  inaccessible to anyone of the LLM by-design (the `truth` type is already
  unserializable — the registry makes this a rule for all roles).
- **Proposal kind** — what the role is allowed to propose to the core. A role
  does not apply a mutation — it **proposes** it, the core validates and
  applies it. The "mutates" field is absent for LLM roles by construction.

## 3. The table (contract)

| Role | Reads | Proposes | Strict out |
|---|---|---|---|
| `intent_parser` | scene, `party_knowledge`, carryable inventory | **command** (the player's action) | yes |
| `narrator` (Master) | authored flavour, scene, world canon, mechanical outcome (fact key, cost) | **canon-ambient** (extension of the world on request) | yes |
| `actor` | `party_knowledge`, own dossier (voice/wishes/threads), the Master's grants, scene | nothing (text + `needs`) | no |
| `canon_guard` | the checked reply + the material permitted to it | nothing (verdict-advice) | no |
| `moderation` | input/output under check | nothing (verdict-advice) | no |
| `environment_curator` (`worldsmith`) | world canon, scene (the non-canonical layer) | **canon-ambient / world** | yes |
| world worker | world state | **world mutation** | yes |

**Nobody** reads: `cases.truth`, gated facts the party does not know.
**Nobody of the LLM** mutates directly: only the core applies.

`RequiresStrictOutput` = the role proposes something (`Proposes != nothing`).
Why: a proposal that the core will apply to the state, parsed from "almost
valid" JSON, mutates the canon. Advice (guard, moderation) and mere text (the
actor's line) do not require a strict provider — bad parsing there gives a pale
line, not a corruption of state. This is exactly today's logic of `MutatesState`,
only derived from the table and extended to the narrator and the curator.

## 4. What becomes stricter, and that is correct

Today a strict provider is required only by `intent_parser`. According to the
table **the narrator with the curator** begin to require it too — as soon as
they get the right to propose canon. This is not a regression but the closing of
a hole: a canon mutation from misparsed JSON is more dangerous than a bad
line. While the path `needs → grants → мутация` is not built (that is work
under the core's mutation API), the narrator/curator propose canon "into the
void" — the registry is declared, and the enforcement of their strictness is
switched on together with the API. For the existing roles the behaviour does
not change.

## 5. What is already checked by machine today

- **Completeness.** Every declared `Role` has a registry entry; there are no
  entries for non-existent roles. A forgotten role is a test failure, not a
  silent hole.
- **Derivation of strictness.** `RequiresStrictOutput(role)` matches what the
  router filters on. The router begins to filter by capability, not by the
  hardcoded `MutatesState`.
- **No `Truth` in scope.** Not a single entry contains the forbidden read
  domain (such a scope constant simply does not exist; the test guards that it
  was not added).
- **Nobody of the LLM mutates.** The capability structure has no field of a
  direct mutation; the boundary test fixes that only the core applies the state
  (a stub for the future mutation API).

Runtime-enforcement of the read scope itself (a role physically cannot read
outside the scope) requires routing all reads through a scope accessor — that is
separate work, it comes with the mutation API and with a snapshot of the
environment. Here the scope is a **contract and verifiable negative
invariants**, and the callers (actor/narrator/parser) are brought to read
strictly from the accessors of their scope.

### 5.1 The runtime enforcement (done later)

The separate work above was done: the `scope` package holds material TAGGED
by scope, and `scope.Select(role, material)` is what a role gets. The actor's
material, the narrator's prose material and the intent hint's sections are all
built through it.

Three things follow, and they are the reason it was worth doing:

- a piece of material without a scope cannot be added, because the type
  demands one — so a new field cannot widen a role's knowledge merely by
  joining a list;
- a role that is not declared reads nothing, the same rule the proposal side
  always had;
- the scope of the case truth stays absent by construction: there is no
  ReadScope constant for it, so material of that kind cannot be assembled at
  all.

The test that matters is the counterfactual: narrow a role's scope in the
registry and watch the material shrink. A test that only confirms the current
scope is in force proves nothing.

The scope package may not become a second truth: it holds no registry of its
own, does not depend on the domain, and writes nothing. The architecture tests
hold all three by parsing the source, so a call in a comment cannot pass for
one.

## 6. Invariants

1. The registry is the single truth about powers; `MutatesState`/`RequiresStrictOutput`
   are derived from it, not set separately.
2. No LLM role has the right of a direct mutation; a mutation is a proposal to
   the core.
3. `Truth` and foreign gated facts are outside the scope of every role.
4. The domain boundary is intact: the registry lives in `llm/`, the domain does
   not import it; `architecture_test` is green.
5. The behaviour of the existing roles (`intent_parser`, `actor`, `canon_guard`)
   does not change — it is only formalized.

## 7. Boundaries

Present: the capability registry (read scope + proposal kind), the derivation
of `RequiresStrictOutput`, the router's filter by the registry, the completeness
and boundary tests, bringing the existing callers to reading by scope.

Intentionally absent (comes with the core's mutation API): the working paths of
canon proposal by the narrator/curator; the closed set of mutation types
itself. The runtime enforcement of the read scope is no longer absent — see
§5.1. The world worker arrived too, with the world layer (ADR-0001).
