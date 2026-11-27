# ADR-0005: Multiplayer — an async shared world and a barrier between parties

**Status:** Proposed
**Date:** 2026-08-21
**Decider:** Valeriy Klyuchnikov
**Related:** `docs/adr/0001-layered-world-trusted-core.md` (layers, worker,
snapshot), `docs/adr/0002-action-log-write-ahead.md` (events, single-writer),
`docs/adr/0003-threat-model-free-dialogue.md` (untrusted content),
`store/future.go` (`Case` verdict/truth, `WorldEvent`, `Region`, `PartyID`)

## Context

The vision has an MMO component: the actions of some players influence the
world. Both kinds of "coop" are needed — playing together in one window and
playing "by the clock" (a turn in a window of a couple of hours, then it
passes on). And multiplayer must not **open an injection/gaslighting vector**
between players (ADR-0003) — while the world is felt to be shared.

## Decision

**An async shared world, synchronised by events.** Parties play in parallel
against a shared persistent world; the outcomes diverge as a ripple through the
world worker. This is what the layers of ADR-0001 were built for (the world is
slow and shared, the environment is a projection, the session is live).

**Both kinds of coop — one mechanism, the turn window as a policy.** A session
is multi-actor, with a queue of turns; a turn = a committed event (WAL).
"Together" and "by the clock" are two presets of one knob: the length of the turn
window + the wait for presence + the absence policy. There is no separate
"realtime engine": the core is turn-based, the journal is event-based, the
cadence is a parameter.

**A party is the unit, and it is already in the code.** `party_knowledge`, the
per-party dossier, `PartyID` key everything by party. A single-player game is a
party of one. Co-op is populating a party with several actors + a turn queue +
a cadence policy. Not a new world — filling in an existing abstraction.

**Two levels of state — one journal in different scopes.** Inside a session
(coop): the state is live and shared, serialised by the turn queue (the only
writer is the core). Session ↔ world: the session runs on a snapshot of the
world, the outcomes leave as events; the snapshot isolates the **session from
the world**, not the participants from each other.

**The world worker is the only writer.** Sessions *propose* events, the worker
applies them in order (event sourcing from ADR-0002). There are no races — one
writer; conflicts over shared facts (who disproved the case, who took the
reward) are resolved by the worker's policy. The truth is isolated per case;
only `verdict` goes out (the verdict/truth split is already in `future.go`).

**The barrier between parties (the central constraint).** Cross-party influence
is **only through the structural canon of the world, never directly**. A party
sees the *results* of someone else's game (a burned village, a saved merchant, a
changed reputation of a figure), but not the clashes, not the exchange, not the
notes. Through the party boundary passes **a closed typed set of facts/events
authored by the system**, and the `Master` retells them **with their own
trusted prompt**. Raw player input is locked in its own session and never
reaches another's context.

## Why the barrier is both safety and product

**Safety:** the injection/gaslighting vector through someone else's saved
content **collapses** — an enum and an id carry no injection, and there is no
free text across the boundary. One thin channel remains — named attribution
(the name of party A's hero surfaces at party B): a structural id + a moderated
name, a small surface for the classifier. Don't want even that — attribution is
abstract ("some travellers").

**Product:** this is not a sacrifice but an identity — **a world of shared
consequences, not of shared presence**. The world remembers everyone's deeds,
but you never meet players directly. Cleaner as a fantasy (no toxic PvP and no
spam), unique on the market, and safe to build. The price: no direct PvP, no
trading, no cross-party coop.

## The trust model holds

Every turn, whoever in the party submitted it, goes through the trusted core —
it validates independently. The truth is isolated, nobody in the party sees it.
Coop **adds no risk to the integrity of the canon** — only social risks (turn
stopping, griefing one's own), and those are treated by the cadence policy +
moderation, not by core changes.

## Options considered

### A: async shared world + barrier through structural canon (accepted)

| Dimension | Assessment |
|---|---|
| Feeling of a shared world | High: everyone's consequences are visible |
| Safety | High: the cross-party free-text vector is eliminated |
| Complexity | Medium: the worker, events, cadence policies |
| Code readiness | High: party/verdict/outbox are already laid down |

**For:** the vision without synchronous presence; the main risk is removed by
the barrier. **Against:** no direct interaction between players — a deliberate
trade.

### B: direct interaction between parties (PvP/trading/cross-coop)

**For:** "real" MMO contact. **Against:** it brings back the free-text vector
of injection/gaslighting and griefing in full; interaction conflicts have to be
resolved. Rejected given the priority of isolation.

### C: only single-player, no shared world

**For:** simple and safe. **Against:** it kills the MMO vision. Rejected.

## Degree of commonality (a sub-decision, an evolution)

**Instances with a ripple** (parties are parallel instances, linked by the canon
layer) → **regional shards** (`Region` is already declared) → **a global
world**. The vision is realised first as instances with a ripple; the global
one comes later.

## The order towards the MVP

1. **Async shared world** — parties of one, a ripple of events through the
   worker. The heart of the vision without session synchronisation.
2. **Long-turn coop** — simpler than live: no latency and no presence, a
   Words-With-Friends cadence, it fits on mobile and pushes.
3. **Live coop** — a lobby, presence, a fast cycle.

## Consequences

- **Simpler:** the barrier removes cross-party safety and interaction conflicts;
  both kinds of coop are presets of one mechanism; party/verdict/outbox are
  reused.
- **Harder:** the world worker and the event protocol; a turn queue + ownership +
  cadence/timeout; a push on turn handover; a classifier on the thin channel of
  names.
- **To reconsider:** the conflict policy for shared facts; the lifetime of a
  snapshot (per-case vs refresh); sharding by region under load.

## Action items

1. [ ] The **party barrier** as an invariant: nothing invented by a player in
       free text is read in another party's context; across the boundary —
       only a closed typed set of world facts. A test guards it as it guards the
       `truth` isolation.
2. [ ] The **world worker** on `outbox`/`world_events`: single-writer, ordering,
       the conflict policy for shared facts; the verdict/truth split.
3. [ ] **Multi-actor session:** participants + a turn queue + `actor_id` in the
       journal; the narrator addresses the party.
4. [ ] **Cadence policies:** turn window, presence, timeout → skip / AI
       companion / hold; the "live" and "long-turn" presets.
5. [ ] **Push on turn handover** (the transport of ADR-0004).
6. [ ] **Named attribution** through the classifier (a moderated hero name) —
       optional; the default is abstract attribution.
7. [ ] **Environment projection** from the shared world canon onto the party
       (following the snapshot from ADR-0001).
