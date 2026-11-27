# Handoff to development: Free dialogue and non-blocking exploration

**Status:** ready to work on · **Track:** server core (Go) · **Executor:** local Claude Code
**Date:** 2026-08-21

## One sentence

The parser stops bouncing off non-vocabulary input ("that won't work") — any
attempt lands in the fiction; plus a generator of Divinity-affordances from read-scope.

## Documents

- Design: `docs/superpowers/specs/2026-08-21-free-dialogue-nonblocking-design.md`
- Plan (5 phases): `docs/superpowers/plans/2026-08-21-free-dialogue-nonblocking-plan.md`
- ADR: `docs/adr/0003-threat-model-free-dialogue.md`

## Why this, why now

A live run ran into the "that won't work" dead end — exploration is cut off at the root.
This is the most visible gap between the current engine and the desired Divinity-feel, and
it's pure domain (Go), with no external dependencies and no client. The result is immediately
visible in a console `--nl` run.

## Definition of Done

- Non-vocabulary input yields a **free probe** (a fiction reply), not a refusal.
- A probe that matches the author's goal/gate is resolved by the core; a non-matching one —
  only narration, the canon doesn't change (verified by a before/after test).
- The affordance generator returns 2–4 leak-safe options from read-scope, with
  check-options (class + threshold); the leak test is green.
- The console accepts **a number or free text** through a single path.
- `go test ./...` is green; `e2e/architecture_test.go` is untouched.

## Kickoff (paste into the local `claude` at the repo root)

> Read `docs/adr/0003-threat-model-free-dialogue.md`,
> `docs/superpowers/specs/2026-08-21-free-dialogue-nonblocking-design.md` and
> `docs/superpowers/plans/2026-08-21-free-dialogue-nonblocking-plan.md`.
> Execute **Phase 1**, TDD, the test before the code. After the phase — `go test ./...`,
> commit only on green. Don't move on to Phase 2 without my word.

## Risk note

Phase 2 (resolving the probe) borders on the consistency-guard from ADR-0003 — but a full
guard is not in this scope: here "a probe doesn't change the canon and doesn't give out a
case fact" is enough. A state-based guard is a separate spec, it doesn't block this work.
