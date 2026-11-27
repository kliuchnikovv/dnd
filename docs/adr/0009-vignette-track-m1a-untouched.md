# ADR-0009: Vignette as a separate track; M1a — the measuring instrument — is left untouched

**Status:** Accepted
**Date:** 2026-09-06
**Decider:** Valeriy Klyuchnikov
**Related:** corrects the execution of the proto→core merge (spec
`../handoff/2026-09-06-merge-proto-into-core.md`); keeps ADR-0006 (the two axes
of plasticity) and ADR-0008 (the three-role anti-leak) for both tracks; refines
ADR-0007 (in single-player we trust the player) in the part of where the
idle/delimiter live.

## Context

The F0 archaeology established: the domain core is **M1a**, the detective
deduction "measuring" engine (`rules/threshold` + FactHolder/Knowledge/Clocks),
while the prototype tested **another** engine — the horror vignette
(object/aspect/tier, passive, hazard, traverse/disable/hold modes, beats). Two
different mechanics on different domain models.

The first execution of the merge closed the fork "isolate the proto rules (A)
vs retune M1a (B)" as "**replace the ruleset**" and retuned `rules/threshold` in
place (DC→5–30, adv/dis 2d20, removal of nat-1, passive-perception in
`core.Game`), and it brought the idle/delimiter into the M1a parser/guard. That
changed the **calibration of M1a in all cases** and rewrote its guard tests. At
the same time the assembled engine `vignette/` remained an **orphan** — nobody
imported it, and the new game could not be played through the server. Result:
minus option B (M1a retuned) plus a dead option A (the vignette-island).

## Decision — the clean option A

1. **M1a is not touched.** The retune of `rules/threshold` is rolled back to the
   pivot; the passive-perception in the core and the idle/delimiter in the M1a
   parser/guard are dropped. The measuring surface (`rules/threshold`,
   `rules/dnd5e`, `core/turn.go`, `core/resolution.go`, `store/rows.go`,
   `intent/{parser,schema,metrics}`, `guard/guard.go`, `server/runtime.go`) is
   byte-for-byte equal to the pivot — checked by `git diff`.

2. **The vignette is a self-contained parallel engine** (`vignette/`): its own
   State/Scene/turn-loop and **its own** canonical DC scale (`vignette/dc.go`,
   5/10/15/20/25/30). From the core it takes only the honest die `core.Dice`;
   `rules/threshold` is NOT imported. It is neither `core.Scenario` nor
   `core.RuleSystem`: the vignette has a state (Progress/OffPath/MireDepth/hold-
   turn/Beats) and a turn (move_off/climb/bandwidth-reveal) that do not fit into
   `core.Game` (FactHolder/Knowledge/turn) — the interfaces `core.Scenario`/
   `core.RuleSystem` are defined entirely in terms of `*core.Game`, which the
   vignette does not build.

3. **The hook-up as a track** borrows only the *idea of registration* of ADR-0006:
   the case declares itself `"rules":"vignette"`, the hero —
   `Character.Ruleset="vignette"`; the server on this key goes to a parallel
   builder (`Manager.CreateVignette*`) and runtime (`vignetteRuntime`), and NOT
   to `core.NewGame`. The WS transport, the frame protocol, the prose stream and
   the `master.Master` narrator are reused as they are (the `liveSession`
   interface gives both tracks a common contract for the WS layer, without
   changing `sessionRuntime`).

4. **Anti-leak (ADR-0008) — for both tracks, by construction.** In the vignette
   the Master receives ONLY `Result.Revealed`; the truth of the scene
   (`Scene.Truth`) and the closed tells live in the core and (later) with the
   guard. The test `TestVignetteTrackPlaysAndNeverLeaks` guards the wiring
   itself: neither `Truth` nor the text of a closed tell appears in the
   narration.

## idle / delimiter — where and why (frame)

The idle outcome, the delimiter and the meta-safety net live in the **vignette's
judge**, and NOT in M1a. The reason converges from two ADRs:

- **ADR-0007:** in single-player M1a trusts the player, the protection against
  injections was dropped — "for his own money". That means there should be no
  protective filters there.
- **ADR-0003:** M1a's philosophy is "no dead end, everything lands" — garbage is
  resolved into `free_probe`/`clarify` without catastrophe. The idle is neither
  needed there nor good there (it changes the measuring surface).

In the vignette it is the other way round: there is hidden truth and a
**fatal** move_off, so the idle (so that the player does not lose on garbage/a
typo), the delimiter and the meta-safety net are in their place. **Important:**
here they are **robustness and hygiene**, and not "protection against a hostile
player". The anti-leak is held by CONSTRUCTION (the core does not give the
Master the truth) and not by these filters, so they do not contradict ADR-0007.

## Options considered

- **A — the vignette as a separate engine-track, M1a untouched (accepted).**
  The instrument stays whole, it is playable in the new game. The price is two
  coexisting engines (ADR-0006 is exactly about this) and some of the server
  plumbing running in parallel.
- **B — replace/retune M1a under the proto mechanics (rejected).** It breaks the
  calibration of the live measuring instrument for the sake of a second game;
  ADR-0009 rolls this back.
- **C — express the vignette as `core.Scenario`/`core.RuleSystem` (rejected).**
  The interfaces are tied to `*core.Game`; we would have had to either pour the
  vignette's state into `core.Game` (which re-reads "M1a is not touched") or
  hollow out the methods (they ignore their `*core.Game`). The vignette borrows
  only the idea of registration, not the contracts.

## Consequences

- **Invariant-regression:** the measuring surface of M1a == pivot (git diff is
  empty); the vignette's Master does not receive `Truth`/closed tells (the
  anti-leak test).
- The vignette is played through the server (`POST /sessions` with
  `rules:"vignette"` → `vignetteRuntime`; the WS layer serves both tracks via
  `liveSession`).
- The vignette's persistence is DELIBERATELY minimal in this slice: the session
  in memory goes through the whole scene; a full WAL/replay through `Adjudicate`
  is a second pass.

## Action items (second pass, a separate PR)

1. [ ] improvise in the vignette's play path (right now the engine can do it,
       the judge classifies it; finish it — the grant into the inventory through
       play).
2. [ ] The vignette's guard-editor (leak-editor) + the carve-out on `ended`
       (the revealed ending into "allowed").
3. [ ] Eval infrastructure: a JSONL recorder of a run + the injection corpus as a
       regression; a live F6 run with a key.
4. [ ] A real LLM judge (with a delimiter) and an LLM generator
   `theme→SceneSpec`.
5. [ ] The vignette's WAL/replay for resumption after a restart; the client
   screens.
