# ADR-0006: Two axes of plasticity — rule and scenario, the client renders descriptors

**Status:** Accepted (implemented in code)
**Date:** 2026-08-28 · implementation confirmed 2026-09-02
**Decider:** Valeriy Klyuchnikov
**Related:** `docs/adr/0001-layered-world-trusted-core.md` (the `RuleSystem` seam),
`docs/adr/0004-client-and-turn-view.md` (client, turn-view), ADR-0007 (a set of
cases = different scenarios/rules behind the seams)

## Context

The game is built on D&D mechanics and on a detective scenario — but this is a
**reference**, not a ceiling. Two different things have to be configurable and
changeable, and they are easy to confuse:

1. **A ruleset** — how an action is resolved, which stats and resources, the
   model of the die. "Threshold"/D&D is one implementation. In the core this is
   already laid down: `core` does not import `rules`, the seam is via the
   `RuleSystem` interface (Intent/SceneView/Dice → Resolution).
2. **A scenario archetype** — a genre: the goal, special screens/workspace, the
   victory condition, special resources. Detective (deduction: facts,
   corroboration, who/how/when/why) is one archetype; dungeon, heist, intrigue are
   others.

The first axis was already in the core. The second **was not**: the detective
logic (the fact graph, corroboration, the accusation form) lived directly in
`core`, not behind a seam. And the new layer — client/turn-view — risked
stitching both specifics (grit, d20, casebook, who/how/when/why) into the
presentation. An explicit principle is needed, otherwise portability would
remain words only.

## Decision

**Two orthogonal axes of plasticity, and everything above the domain speaks with
descriptors.**

- **The rule axis** — the `RuleSystem` seam. Stats, resources, resolution, the
  die — properties of the rule.
- **The scenario axis** — the "archetype" seam: the goal, the work panel, the
  victory condition, special resources — properties of the scenario. Detective
  deduction becomes **one archetype behind that seam**, not a built-in core.
- **The presentation (turn-view, UI) renders descriptors, not specifics:**
  meters and resolution come from the rule (`Meter{Label,Kind,…}`,
  `Resolution{Terms,Target,Outcome}`), the goal panel comes from the scenario
  (`Panel/Section/Slot`; the detective dossier is its instance). Neither
  "grit", nor "d20", nor "casebook" as concepts exist in the presentation.

**Discipline:** we build **one pair** behind honest seams, not N implementations
at once. The seam is guarded by a test — as `architecture_test` guards the domain
boundary.

## Options considered

### A: two descriptor axes, the scenario seam is introduced (accepted)

**For:** it makes "configure and change rules and scenarios" real; the rule axis
already exists, we extend it with the scenario axis and the descriptor
presentation. **Against:** the detective logic in `core` will have to be moved
behind the seam over time.

### B: bake in the D&D detective, refactor later

**Against:** portability via retrofit — the most expensive and risky path.
Rejected.

### C: only the rule axis, the scenario is baked in

**Against:** the detective leaks into the core and the UI; "not only detective"
is unachievable. Rejected as half-hearted.

## How it was implemented

Both axes have reached the code (confirmed 2026-09-02).

**The rule axis** — a registry in `core/ruleset.go`: `RegisterRuleset(kind, factory)`
/ `LookupRuleset(kind)`, registration through `init`. Two implementations:
`threshold` ("Threshold", the reference) and `dnd5e`. The rule **belongs to the
character** (`Character.Ruleset`), and not to the case: the commit `character
outside case.json — the ruleset belongs to the hero, not to the case`, and the
start of the session checks the compatibility of the hero's ruleset and the
case's.

**The scenario axis** — `core/scenarios/` with the archetypes `deduction`
(detective deduction behind the seam, not in the core) and `adventure` (solo
D&D: the special verbs attack/hide/disarm_trap and the like), registered through
`RegisterScenario`; `cases` knows nothing about the specifics of an archetype.

**The presentation** — turn-view (`view/`, rev.2) is descriptor-based: meters and
resolution from the rule, the panel from the scenario.

## Consequences

- **Simpler:** a second rule or genre does not rewrite the presentation and the
  engine; the principle became a decision, not a verbal norm; the "set of cases"
  (ADR-0007) naturally rests on different scenarios behind the seams.
- **Harder:** the detective logic will have to be moved behind the seam
  eventually; the descriptor presentation is slightly more expensive than a
  baked-in one.
- **To reconsider:** the completeness of the demarcation of the detective code
  under the scenario seam; a test of the agnosticism of the presentation.

## Action items

1. [x] The **scenario seam** — `core/scenarios/` (deduction, adventure),
       `RegisterScenario`.
2. [~] **Demarcate the detective in `core`** as the archetype "deduction" — it is
       declared; the full move behind the seam happens as it is touched.
3. [x] **turn-view is descriptor-based** — `view/` (rev.2).
4. [ ] A **test of the agnosticism of the presentation** — no hardcoded labels of
       a rule/scenario; in the spirit of `architecture_test`.
5. [x] **One pair per axis** — `threshold`+`dnd5e` on the rule axis,
       `deduction`+`adventure` on the scenario axis; the seams are debugged on
       them.
