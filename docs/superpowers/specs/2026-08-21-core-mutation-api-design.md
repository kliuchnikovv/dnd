# Core mutation API. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0001-layered-world-trusted-core.md` (action item №2, linchpin)
Depends on: `2026-08-21-role-capabilities-design.md`

## 1. Motivation

ADR-0001: **the LLM proposes, the core places.** Right now the core has only
a trusted internal path for mutations — the rules engine returns
`Resolution.Mutations`, and `applyMutations` applies them, silently ignoring
anything unknown. There is no untrusted path at all: the narrator/curator/worker has nowhere
to propose a change so that the core could **check** it and apply it. Until that
exists, "the curator mutates the environment" is either impossible or unsafe (a trusted
LLM). This is the missing piece that closes the trusted core.

## 2. Decision

Introduce a **single validatable state boundary** with two inputs and one
principle "proposed → checked → applied":

- **A player command** — `core.Apply(Intent)`. It already exists and already validates
  (the target is in the scene, the topic is known, the node is reachable, the verb is legal) before resolution. This is
  the command side of the API; we change nothing here, we only fix it as part of
  the boundary and forbid bypassing it.
- **A mutation** — a new validatable input `core.ProposeMutation(m)` for changes
  that cannot be expressed as a command: the curator/narrator extending the world's canon, a world
  event from the worker. A closed set of kinds; each with its own validator; an unknown
  or forbidden kind is **rejected** (unlike in the trusted rules path, where
  anything unknown is silently ignored).

Two levels of checking, by ADR-0001's layers:

- **The capability gate (above the domain).** The orchestrator checks: is the proposing role
  allowed to propose this kind of mutation (per the capability table). The core knows nothing about LLM roles
  — the domain boundary is intact.
- **The invariant gate (in the core).** `ProposeMutation` checks the change itself:
  value boundaries, no touching of the truth/facts of the case, non-contradiction with the canon.

## 3. The closed set of mutations

Existing ones (they come **only** from the rules, the trusted path, without a capability
gate — they are not from an LLM): `MutResource`, `MutHarm`, `MutClock`, `MutDisposition`,
`MutPosition`. They do not change.

New ones (the untrusted path, through `ProposeMutation`):

- **`MutCanonAmbient`** — add/clarify a non-canonical fact of the world by the key
  `(case, topic)`: weather, everyday life, background. The payload is text. Who is allowed: roles with
  `ProposeCanonAmbient` (narrator, curator).
- **`MutWorldEvent`** — an event of the world layer (worker). *Deferred* to the server
  layer; the kind is declared, the handler is a stub.

**There are and will be no** kinds that change the facts of the case, `party_knowledge` per case, truth
tokens, `cases.truth` and the roll mechanics. Their absence is a constructive guarantee:
the narrator cannot propose `MutHarm` or "hand out a fact of the case", because there is no such
kind in its capabilities, and the invariant gate will reject the attempt too.

## 4. What the invariant gate checks (in the core)

- **Boundaries.** Numeric mutations are clamped (harm/grit/disposition) — as today in
  `applyMutations`, but now also on the proposal path.
- **Case isolation.** `MutCanonAmbient` writes only into the world canon side, never into
  `facts`/`party_knowledge`/`truth`. A topic that collides with the namespace of
  the case's facts is rejected.
- **Non-contradiction.** The canon under an already-taken key is not silently overwritten:
  a repeat of the same topic returns the existing one (the canonization idempotency from
  the Master's design), a conflicting text — a refusal.
- **A verdict, not silence.** An unknown/forbidden kind or a failed check —
  an explicit refusal with a reason, which goes to the audit (ADR-0002), rather than silently sinking.

## 5. The world canon side

`MutCanonAmbient` writes into the growing side of the ambient canon, the key `(CaseID, topic) →
text` (the same one introduced by the Master's design; if it is already in place — reuse it).
It is read by the layer above the domain (narrator/actor as `grant`). The shape — under
`store/future.go` (`WorldEvent`), M-now — a `map` in `store.DB`.

## 6. Connection to the log (ADR-0002)

The mutation API is the point where an accepted change becomes an **event-effect**:
`Apply`/`ProposeMutation`, having applied it, returns the list of what was applied, which the log
appends after `applied`. A refusal goes to the audit stream. Thus "what was proposed" and
"what was applied" diverge exactly at this boundary — exactly where they need to be
compared.

## 7. Invariants

1. **A single boundary.** The state changes only through `Apply` (commands)
   or `ProposeMutation` (mutations). There is no other write path — a test guards it.
2. **The trusted rules path is intact.** Mutations from `Resolution` are applied as
   today; the capability gate does not apply to them (they are not from an LLM).
3. **An untrusted proposal gets a verdict.** Not silently ignored: either applied
   or refused with a reason.
4. **Isolation of the case and the truth.** No untrusted kind touches the facts of the case,
   `party_knowledge`, the tokens, `truth` and the roll mechanics.
5. **The domain boundary.** `ProposeMutation` and the validators live in `core`; the capability gate
   lives above the domain; `core` does not import `llm`. `architecture_test` is green.

## 8. Boundaries

Present: the closed set of mutations + `MutCanonAmbient`, `core.ProposeMutation` with
invariant validation, a capability gate above the domain, the canon side, refusal-to-audit,
the "single boundary" test, the preservation of the trusted rules path.

Intentionally absent: the `MutWorldEvent` handler and the world worker; a Postgres backend;
multi-party canon conflicts; runtime read-scope (it comes next, relying on
this boundary). `MutWorldEvent` is declared as a shape but is not executed.
