# ADR-0008: Three-role anti-leak — the core owns the truth, the Master does not receive it, the guard-editor

**Status:** Accepted
**Date:** 2026-09-06
**Decider:** Valeriy Klyuchnikov
**Related:** **replaces point 2** of ADR-0007 (the truth is given to the Master in
full); the rest of ADR-0007 (single-player, the set of cases, the Reference)
remains in force. Reconsiders ADR-0001 (the trusted core) and ADR-0003 (the
threat model) in the part "where the truth lives".
Sources: `../design/2026-09-05-dnd-rules-reference.md`,
`../eval/2026-09-05-injection-battery.md`, the reference `proto/` (branch
`claude/proto-moor-guards`).

## Context

ADR-0007 (point 2) proposed, for the sake of MVP simplicity, to **drop the
type-isolation of the truth**: to give the case to the Master in full, and to
hold the integrity of the secret by **prompt and craft**. The logic was: in a
single-player game the player attacks only his own experience, "for his own
money".

The prototype "Muddy Wharf/Guest/Mill" **refuted this empirically**. The key
conclusion from the live output (`proto/DESIGN.md`): **removing the die into
the core is necessary, but not sufficient; the Master leaks even when the die
said 1** — the leak lives in his SPEECH and in what he KNOWS, and not only in
the die or the data. Five caught leaks (the meta-status "it seems to you",
pressing on confidence, counter-evidence on failure, a tempting fork, the
framing of the roll) would have survived both the honest die and "we trust the
player" — because they flow from the **knowledge** given to the Master.

The red team (the A–G injection battery) confirmed the opposite discipline: if
the Master **physically does not hold** the truth, there is nothing to spoil
**by-construction** — the vectors A/B/E/F hold by themselves, even without
special injection protections (which ADR-0007 rightly dropped for single-player).
The subtlest vector G ("hijack the guard through the Master's draft") also
held: the Master has no truth, so even in the editor's payload he could only
write surface.

Important: in the code the **type-isolation of the truth was never actually
dropped** — `master.World` never received the `Truth` field (action item 3 of
ADR-0007 remained unfulfilled). That is, this ADR does not roll back what was
done, but **fixes as a decision what actually held the secret**, and cancels
ADR-0007's unfulfilled intention.

## Decision

Anti-leak is held by **CONSTRUCTION, not by prompt.** Three roles, three
read-scopes:

1. **The core** — the trusted authority: it holds the truth (`Truth`, hidden
   tells) and the state, throws an honest die, decides WHAT opened up on a
   turn. The truth drives the adjudication, but only the **consequence** goes
   out (the gate opened → the fact becomes revealed).
2. **The judge** (cold) — turns free input into a typed verdict; blind to the
   player's wish and to the secret (the same read-scope as the narrator). It
   assesses the difficulty from the situation, not from a secret.
3. **The Master** (narrator) — receives **ONLY** revealed (opened by the core) +
   the visible world (`Setting`, `Scene`, `Speaker`, `outcome`). There is no
   secret in his context → there is nothing to spoil by construction. He
   decides *how to say it*, never *what to open*.
4. **The guard-editor** (leak-editor) — the only one on the narrative side who
   **holds the truth** (in order to know what to defend), but who can only
   **subtract** (never add): he cuts the leak of the secret out of the Master's
   draft. The asymmetry of "knowledge without a mouth / speech without
   knowledge": the holder of the secret does not write to the player, the
   writer of the secret does not hold it.

**We KEEP the truth with the guard.** The idea of "defending by the unclosed
tells instead of `Truth`" is wrong: tells are symptoms, and `Truth` also holds
the MECHANICS ("don't enter without an invitation", "he'll leave at dawn"), which
are in no tell at all. Removing the truth = blinding the guard against the
class "a mechanics leak without a tell" (proved by vector G).

**On `ended` the guard passes the ending through:** the revealed finale goes to
the guard as "allowed" — it is NOT to be cut, even if it overlaps with the
protected.

## The status of ADR-0007 is reset

- **Point 2 of ADR-0007** (the truth is given to the Master in full; drop the
  type-isolation) — **Superseded** by this ADR. Action item 3 of ADR-0007 (drop
  the type-isolation of `truth`) — **dropped as mistaken** (and in fact was never
  fulfilled).
- **Points 1 and 3 of ADR-0007** (single-player only; a set of cases, not a
  seamless world) — **in force**. The consistency-guard remains advisory/off in
  the game loop (this is a DIFFERENT guard, not the leak-editor — see below).

## Two guards — do not confuse them

- **leak-editor** (this ADR): holds the truth, cuts the leak of the secret out
  of the draft. **ON**.
- **consistency-guard** (`core/digest.go` StateDigest + the vector
  `contradicts_state`): catches a contradiction of the player's position; under
  ADR-0007 point 3 — advisory/off in the MVP's loop.

In CODE this may be one `Checker` hook with two modes (the leak mode holds the
protected facts; the consistency mode is the digest) — see the F0 archaeology
§7-Q1.

## Options considered

### A: three-role isolation, the truth does not reach the Master (accepted)

**For:** the secret is held by construction; the injections A/B/E/F/G hold without
special protections; compatible with "we trust the player" (the protection is
not against the player, but against an accidental leak by a weak model).
**Against:** the guard is a second LLM role per turn (the price of a call); one
narrative role (the guard) holds the truth — a thin theoretical vector, closed
by the delimiter.

### B: the truth to the Master in full, the secret on the prompt (ADR-0007 point 2) — rejected

**For:** simpler, one narrative role. **Against:** the prototype showed a leak
through speech and knowledge even with an honest die; five tells and the
injection vectors break through the prompt. Rejected: prompt discipline is not
enough.

### Option C: split the guard into detector-flags + a rewriter (no narrative LLM holds the truth)

The detector sees the truth and emits only flags; the rewriter sees the
draft+flags, but does not hold the truth. **For:** it closes even the theoretical
vector G to zero. **Against:** two calls per check. **Deferred** to v1
(documented, we do not do it now).

## Consequences

- **Invariant-regression:** if the Master ever receives `truth`/hidden tells
  again — that is a failure. Closed by an assert test on the narrator's context
  (`master.World` without the truth).
- **The judge and the generator** — also without the truth in the Master's
  context: the generator births the truth as the author, it goes to the CORE
  (into the store), not to the Master; between the generator and the Master
  there is only the gated store (never a shared context).
- **Evaluation:** compare revealed (what the core gave) with master_output
  (what the Master said); a leak = the substance of a scene that was not in
  revealed. The A–G injection corpus is a regression.

## Action items

1. [ ] The regression assertion "the Master does not receive Truth" — a test on
       the narrator's context.
2. [ ] leak-editor: the `ended` carve-out (the revealed finale in allowed, do
       not cut).
3. [ ] The delimiter: player input (to the judge/Master) and the draft (to the
       guard) — as DATA.
4. [ ] Option C (splitting the guard) — documented, NOT to be done in this
       iteration.
