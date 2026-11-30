# ADR-0001: Layers world / environment / session and a trusted core

**Status:** Accepted
**Date:** 2026-08-21 (accepted 2026-08-21)
**Decider:** Valeriy Klyuchnikov
**Related:** `docs/superpowers/specs/2026-08-18-m1a-console-detective-design.md`,
`…/2026-08-21-dialogue-actor-master-authority-design.md`,
`…/2026-08-21-inventory-and-present-design.md`

## Context

The game is heading towards a world that LLMs describe and populate (master
narrator, actor), a shared and living world (the actions of one party are
visible to others), and free player input. Three forces pull in different
directions:

- **Liveliness.** The world must expand and react — otherwise it is a gamebook.
- **Integrity.** The case must not fall apart, the rules must not bend under the
  die, canon must not contradict itself.
- **Safety.** Player input and model output are untrusted. A prompt injection
  must not be able to change the state of the world, the economy or the outcome
  of a roll. Nobody has worked on that protection yet, but it must be laid into
  the foundation, not later.

A live playthrough highlighted that it is precisely free input (improvisation:
"a backflip, drawing the bow", "stick the arrow into the node") that presses
hardest on the boundary of "who and what may change what" and "who sets the
roll threshold". One principle is needed, under which the master, the inventory
and the improvisation will all lie.

## Decision

Adopt a **layered architecture with a trusted core as a reference monitor** and
a capability model of authorities:

**Layers by tempo and scope:**
- **World** — shared, authoritative, slow. A background worker moves it once or
  twice a day. Event-consistent.
- **Environment** — the projection of the world onto the player/party, living at
  the tempo of the session.
- **Session** — real time: turns, dice, conversation.

**Authorities (capabilities):**
- **Narrator** and **actor** — only read and produce text. **They have no right
  to mutate.** A narrator captured by an injection ruins a paragraph, but not
  the state.
- **Environment curator** — the only one who changes the environment, but
  **only by proposing a mutation to the core**, which validates and applies it.
  The curator's output is untrusted, like any LLM's.
- **World worker** — the only one who changes the shared world, also through
  validation by the core.
- **Core** — the only trusted party. Deterministic, testable. It validates
  legality, sets thresholds, rolls dice, applies mutations, isolates the truth.
  LLMs **propose, the core disposes** (propose-validate, like a syscall through
  the core).

**Consequence for the die:** the roll threshold is set by the **core** as a
function of position and state, and not by the narrator. That way the narrator
stays powerless over the outcome — it describes the result, but does not move
the expectation.

## Options considered

### Option A: Trusted core, LLMs propose (accepted)

| Dimension | Assessment |
|---|---|
| Complexity | Medium: a strict mutation API and a validator are needed |
| Safety | High: no LLM is trusted, an injection does not touch the state |
| Liveliness | High: the curator and the worker expand the world, but within verification |
| Testability | High: the trusted logic is deterministic |

**For:** the injection is localised to the text; one principle for all roles; it
rests on what already exists (`Role.MutatesState`, `StrictOutput`, `truth`
isolation, `outbox`). **Against:** every mutation goes through the validator —
more engineering at the boundary.

### Option B: Trusted LLM orchestrator

The narrator/curator have real power over the state; the core is a thin layer.

| Dimension | Assessment |
|---|---|
| Complexity | Low at the start |
| Safety | Low: an injection means compromising the state and the economy |
| Liveliness | High |
| Testability | Low: the truth of the state is in the model's output |

**For:** fast, flexible. **Against:** exactly the hole this ADR closes;
fabrication of canon comes back. Rejected.

### Option C: Zero mutations from LLMs

The model only retells the author's; only deterministic code changes the world.

| Dimension | Assessment |
|---|---|
| Complexity | Low |
| Safety | Maximal |
| Liveliness | Low: the world does not expand, only the authored data |
| Testability | Maximal |

**For:** safest possible, fully reproducible. **Against:** it kills the living
and shared world — the central bet of the project. Suitable as a degradation,
not as a goal.

## Trade-off analysis

A against B is "trust the code" against "trust the model". For a game with
untrusted input and a shared world, you cannot trust the model: the price of an
error is a spoiled other party's game and a broken economy, not one bad turn. A
against C is "a living world under verification" against "safe but dead". A
takes the liveliness of C at the price of one engineering discipline: a **strict
mutation API**. It is the same discipline that already holds the actor
together, raised to a general rule.

## Three boundaries, forced to a conclusion (sub-decisions)

**1. Mutations world↔environment and the race.** The session opens on a
**frozen snapshot of the world**. Inside the session the curator changes only
the **environment** (the projection) — locally and reversibly. Changes
significant to the shared world are written by the core into `outbox`/
`world_events`; the worker applies them to the world asynchronously. The
conflict "the player changed what the worker rewrote" is resolved on the world's
side: the truth is the world, the environment is re-projected at the next
opening. A live session is not torn apart by a rewrite of the world, because it
reads the snapshot.

**2. What the curator agent gives that the core does not.** Only
**non-canonical enrichment**: ambient details, daily life, weather, background —
what brings things to life but does not decide the case and does not change the
rules. The canonical (case facts, truth tokens, economy, roll outcome) is
inaccessible to the curator by design: the core rejects such a proposed
mutation. The curator is a narrator with a narrow right to ambient canon, not a
second master.

**3. The reproducibility contract.** The M1a contract `(seed, script)` is
replaced with **`(world snapshot, seed, script)` reproduces the session**. The
evolution of the world by itself is nondeterministic (a live worker), but it is
journalled by events: a run is recoverable from the snapshot, a bug report is a
snapshot + seed + input.

## Consequences

- **Simpler:** thinking about safety — there is one rule, "the LLM proposes, the
  core checks"; adding new LLM roles without widening the trusted base.
- **Harder:** every mutation needs a schema, a validator and a boundary test;
  a layer of snapshots and environment projections appears.
- **To reconsider:** the `world_events`/`outbox` protocol under a real worker;
  the threshold-from-position function (needed for improvisation from a case);
  the environment model as a projection; the conflict resolution policy
  world↔session under load.

## Action items

1. [x] Fix the role capabilities table: who reads, who proposes, what exactly
       each may mutate. Extend `llm.Role`/`MutatesState` to it.
2. [x] Describe the **core mutation API**: a closed set of mutation types + a
       validator, the only path for changing the environment and the world.
3. [ ] Move the **roll threshold into a function of position/state** (closes the
       improvisation fork from the case) — as a separate design.
4. [x] Design the **world snapshot and the environment projection**; define the
       contract of session reproducibility from the snapshot.
5. [x] Raise `outbox`/`world_events` to a working worker protocol; the
       conflict policy world↔session.
6. [x] Bring the master, the curator and the actor to one propose-validate
       pattern; arrange the boundary so that `architecture_test` guards it.

## What the world layer turned out to be

Item 5 was the last piece of this ADR, and it decided the shape of two more.

**The world is a separate store.** A session's game owns its own domain
state — the case is loaded fresh for every session. The world cannot live
there: it has to survive the session and be visible to another party. So
`core.Config` carries a `World *store.DB` beside the session's own `DB`, and
the manager hands out its store's.

**The core records, the worker applies.** `ProposeMutation` on a
`MutWorldEvent` validates the proposal and writes it to the world log and
the outbox. It does not apply it. The worker — a layer that runs between
turns — decides what the event means and settles the fact. First answer
wins: a world that answers the same question two ways is a contradiction
generator, and a party already reading it would see the world change under
its feet.

**The projection is one-way.** The world's settled facts become ambient
canon of the session, which the scene and the Master's prompt already read.
The projection does not overwrite: the canon is the case's own layer, and a
shared world that overwrote it would be a way to rewrite the case's voice.

**The race is resolved on the world's side**, as sub-decision 1 said. The
worker runs after the turn is applied and broadcast, never inside one. A live
session reads the snapshot; the world may change under it, and the session is
not torn apart.

**The curator proposes; it does not decide.** The Master's granted detail may
be marked `shared` — it concerns other parties. The curator proposes it
through the capability gate, and the core records it. Whether the world takes
it is the worker's judgement, and the worker may refuse it for reasons the
core knows nothing about.

**The read scope is now enforced, not asserted.** The capability registry
declared what each role may read, and the guarantee lived in the test suite
and in the discipline of whoever wrote the prompt. The material is now
assembled TAGGED by scope and filtered through the registry before it reaches
the prompt, so a role cannot be handed a fact its scope does not allow. This
matters for the world layer in particular: the worker reads the shared world,
and its authority over that world rests on the same boundary as everything
else — enforced rather than observed.

Two guards hold the shape: the border test includes the world package (and
caught the first draft of the projection writing the canon table directly —
the write goes through the store, where the first-answer rule lives), and a
new architecture test fixes the direction — the world knows the domain and
the capability registry, knows nothing about the presentation, and the domain
cannot reach it, or the layer between turns would be reachable from inside a
turn.
