# Handoff to development: Difficulty threshold from position

**Status:** ready to work on · not started (checked: `DifficultyFor`/`Opposed`/`Exposed` are not in the code)
**Track:** server core (Go) · **Executor:** local Claude Code · **Date:** 2026-08-21

## One sentence

For an unjudged/improvised action, the difficulty is set by the **core** with a function of
position (`Opposed` → towards Hard, `Exposed` → towards Easy), not by the narrator and not by a flat Normal.
The author's `gate.threshold` is still stronger.

## Documents

- Design: `docs/superpowers/specs/2026-08-21-difficulty-from-position-design.md`
- Plan (5 phases): `docs/superpowers/plans/2026-08-21-difficulty-from-position-plan.md`
- ADR: `docs/adr/0001-layered-world-trusted-core.md` (action item #3)

## Why this, why now

From a live session: improvised actions ("stick an arrow into the knot") were getting
a threshold eyeballed by the game master — a direct violation of the ADR-0001 principle "the narrator
is powerless over the bone". This is the last ready spec that hasn't been assembled yet, and it
unblocks the improvisation from ADR-0003. The dependencies are in place: the mutation API,
capability, `SceneView` — already on `main`.

## Definition of Done

- `SceneView` carries `Opposed`/`Exposed`, sets them from the state by the **core**,
  not from model text.
- `DifficultyFor(intent, view)` in `rules/threshold`: the author's gate is stronger;
  otherwise the base is Normal, one step towards Hard/Easy, no more than one; a pure function.
- `Resolve` takes the threshold via `DifficultyFor`; the behaviour of actions judged by a gate
  doesn't change (the outcome distribution stays green).
- A threshold frequency test (in the spirit of the factor test) catches skew.
- `go test ./...` is green; `e2e/architecture_test.go` is untouched (the function lives in
  `rules/threshold`, `core` doesn't import it).

## Kickoff (paste into the local `claude` at the repo root)

> Read `docs/adr/0001-layered-world-trusted-core.md`,
> `docs/superpowers/specs/2026-08-21-difficulty-from-position-design.md` and
> `docs/superpowers/plans/2026-08-21-difficulty-from-position-plan.md`.
> Execute **Phase 1**, TDD, the test before the code. After the phase — `go test ./...`,
> commit only on green. Don't move on to Phase 2 without my word.

## Note

Judging difficulty from position is the foundation under the session findings that await
further work: called-shot/partial targets and weapon range rely on `Opposed`/`Exposed`.
Improvisation-in-class (the parser proposes a class) is a sibling, Phase 4 of the plan.
