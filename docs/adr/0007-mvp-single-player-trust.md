# ADR-0007: MVP — single-player game, trust in the AI Master, a set of cases

**Status:** Accepted
**Date:** 2026-09-02
**Decider:** Valeriy Klyuchnikov
**Related:** narrows ADR-0003 (the threat model), defers ADR-0005 (multiplayer),
reconsiders ADR-0001 (the trusted core); introduces the quality criterion
`docs/design/2026-09-02-master-reference-standard.md` (the Master's Reference)

## Context

We have assembled a large apparatus of protection and validation: the trusted
core and propose-validate (ADR-0001), the threat model with an injection
classifier and the consistency-guard against gaslighting (ADR-0003), the party
barrier and the verdict/truth split (ADR-0005), the non-contradiction of the
world (StateDigest + `guard/`). All of this was justified by **two pillars**:

1. **Multiplayer** — a shared world where another player's content is an attack
   surface, and where the state must be non-contradictory between sessions and
   parties.
2. **A hostile threat model** — the player or foreign content tries to break the
   game, spoil the case, hijack the narrator with an injection or gaslight the
   state.

A live case showed something else: **the source of fun is a good live Master**,
who says "yes" to invention and makes dice meaningful (see the Master's
Reference). And that Master was a human who **knew the whole case** and revealed
it with craft — that is, the type-isolation of the truth and the "hostile
narrator" worked more against the model of a good Master than for it.

For the MVP we narrow the scope to **single-player cases** and **trust the AI**.
This removes both pillars at once and shifts the weight onto the soul: the
main quality criterion becomes the Reference, and not the apparatus of
protection.

## Decision

Three moves (according to the customer's points).

**1. Single-player only.** One player, one session at a time. Everything
justified exclusively by multiplayer is deferred (ADR-0005 in full: the party
barrier, the world worker, the `user` channel, the verdict/truth split, hero
attribution).

**2. We trust the AI — we drop the protection against injections and
gaslighting.** In a single-player game the only one who can "attack" the game
is the player himself, against his own experience. If he wants to break the
immersion or fish out the solution — **for his own money**, it does not affect
anyone else's experience. Consequences:

- The player's free text goes **straight to the Master**, without the marking
  "untrusted input = data, not instruction" and without an injection classifier
  (`RoleModeration` is not built).
- **The truth of the case is given to the Master in full.** We drop the
  type-isolation/non-serializability of `truth` for the MVP: the Master knows
  the case, as the human in the case knew it. The integrity of the secret is
  held by the **prompt and the craft** (point D of the Reference), and not by
  architecture. Risk: a weak model may spoil it accidentally — so "don't spoil"
  remains a **quality criterion** (D13) and a subject of evaluation, though not
  a guarantee of type.
- The premise "the narrator is hostile" (ADR-0003) is **dropped** for a
  single-player game.

**3. We soften non-contradiction — a set of cases, not a seamless life.**
Continuity is required **within one session** (the Master keeps it in context),
but **not across the world**. Between cases, cross-case non-contradiction of
the character/world is not guaranteed. Consequence: the consistency-guard
(`core/digest.go` StateDigest + `guard/`) is moved to **advisory/off** for the
MVP's game loop; the corpus non-contradiction test does not block the game.

### What remains (the pivot does not demolish the core of the game)

- **The core as the mechanical authority.** The die, the threshold, state
  transitions, wounds, grit — are computed by the **core**, not the narrator.
  This is not "protection from a hostile LLM", but the **foundation of the
  Reference**: the "shown honest die" (A2) holds because the core throws and
  shows it. Hence the reconsideration of ADR-0001 (below).
- **The non-blocking parser / free attempt** (from ADR-0003) — remains: it is a
  direct point of the Reference's "no dead end" (A4), pro-fun, not protection.
- **ADR-0006 (the two axes of plasticity)** — remains and is reinforced: the
  "set of cases" is exactly different scenarios (and rules) behind the seams.
- **The journal (ADR-0002)** — remains as the replay/resumption of the session
  (useful for the server), but the audit stream for injections is not needed.
- **turn-view, the server, the RN client** — remain.

## The statuses of the neighbouring ADRs are reset

- **ADR-0001 (the trusted core):** remains **Accepted**, but is
  **reconsidered**. The core is authoritative over the **mechanics** for the
  sake of the honesty of the game (Reference A2/A3), and not because "the
  narrator is hostile". Propose-validate lives as "the core owns the die and the
  state", without the pathos of a reference monitor against a hijacked model.
- **ADR-0003 (the threat model):** **Superseded** by this ADR **for the MVP**.
  The threat model (injection, gaslighting, consistency-guard, classifier) is
  deferred until multiplayer returns. The non-blocking landing and the leak-safe
  hints from 0003 are **kept** and move under the Reference.
- **ADR-0005 (multiplayer):** **Deferred** (post-MVP). Nothing of it in the MVP.

## Options considered

### A: single-player + trust + cases, the Reference is the criterion (accepted)

We remove both pillars of protection and focus on the soul. Simple, fast to
playability, honest about what actually makes the game good.

**For:** minus a large layer of code on the path to the MVP; the quality
criterion is explicit and checkable. **Against:** the integrity of the secret and
non-contradiction are now held by the Master's craft — they have to be
**checked by evaluation**, not guaranteed by types.

### B: keep all the protection even in single-player

**For:** nothing to rework. **Against:** we pay complexity for a threat that does
not exist in single-player; the apparatus distracts from the Master, and it is
precisely the Master who is unverified. Rejected.

### C: trust the LLM even in the mechanics (the Master computes the dice itself)

**For:** maximum simplicity. **Against:** it kills the "honest shown die" (A2) —
a direct path to being useless, the bet disappears. Rejected: the core
mechanics is about the honesty of the game, not about safety, and it stays.

## Consequences

- **Simpler:** minus the injection classifier, minus the consistency-guard in
  production, minus the type-isolation of the truth, minus the whole multiplayer
  machine in the MVP. Less code before playability.
- **A shift of responsibility:** the integrity of the secret and
  non-contradiction now rest on the **prompt and the craft** of the Master → the
  evaluation harness of the Reference becomes the main quality mechanism, and
  not the isolation tests.
- **Falls asleep as scaffold (we do not demolish it, we mute it):** `guard/`,
  `core/digest.go` (in the game loop), `store/future.go`, the party barrier,
  `RoleModeration`, the world worker — remain in the repository inert until
  post-MVP.
- **To reconsider:** where the truth of the case now lives (the Master sees
  everything) and how the NPC-actor is scoped — this has become a question of
  craft/prompt, not of safety.

## Action items

1. [ ] Consistency-guard — an advisory flag, **off** by default in the
       single-player game loop.
2. [ ] Free player text — a direct path to the Master (drop the "untrusted
       input" marking for single-player).
3. [ ] The Master receives the **whole case** (drop the type-isolation of
       `truth` for the MVP); the secret is held by the prompt.
4. [ ] **Do not build** `RoleModeration`/the injection classifier for the MVP.
5. [x] The Master's Reference as the quality criterion + evaluation —
       `docs/design/2026-09-02-master-reference-standard.md`.
6. [ ] Keep the non-blocking parser and the core mechanics (die/threshold/state).
