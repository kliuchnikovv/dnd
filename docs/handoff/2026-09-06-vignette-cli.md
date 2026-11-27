# Handoff: interactive vignette CLI + assessment of the projection into turn-view

**Date:** 2026-09-06 · **Executor:** local Claude Code · **Branch:** on top of
`claude/core-dnd-mechanics-merge-b2e20d` (depends on the vignette code; not yet merged at the pivot).

## 0. Context

The vignette track is played through the server **in-process** (`server.vignetteRuntime`,
verified by e2e), but **there is no way to present it interactively**: `cli/`/`tui/`/`client/` know
nothing about vignettes, and its frame (`vignetteView`: scene/surfaces/revealed/state_note/beat/
ended/end_text) is a new shape. To **sit down and play, calibrate and run a live
F6**, a thin entry point is needed. Not a WS client, but an **in-process CLI** driving THE SAME turn path
as the server (like the `proto/` prototype console, but on the domain stack).

## Task A — interactive vignette CLI (the main one)

**Goal:** `go run ./cmd/vignette` lets a human play a vignette scene turn by turn in the
terminal, using THE SAME path `Judge.Rule → State.Adjudicate → narrate(only
Revealed) → Guard.Check(+ended carve-out)` as `vignetteRuntime`. Offline by default,
richer with a key. Writes the run to JSONL for assessment/F6.

**Requirements:**

1. **Reuse, don't fork.** The per-turn logic (judge → `Adjudicate` → the narrator
   gets ONLY `res.Revealed` → the guard with `allowed=[EndText]` on `ended`) must be
   THE SAME code as in `vignetteRuntime.narrateLocked`. If needed — **lift the turn step into an
   exported helper** (e.g. `server.VignetteTurn(...)` or a `vignette` package with a
   method not tied to broadcast), which both the runtime and the CLI call. **Don't copy-paste**
   the narrator/guard logic — otherwise what we "feel" in the CLI diverges from the server.
2. **Source of the scene.** Offline → a built-in/fixture `SceneSpec` (reuse
   `cases/nightguest` or hardcode a couple of specs; the choice via `CASE`). With `OPENROUTER_API_KEY`
   + `THEME` → `scenegen.Generate(theme, mode)` → `Repair` → `Validate` → `vignette.FromSpec`
   (on failure — fall back to the built-in one, as in the prototype).
3. **Roles depending on key presence — print three startup lines to stderr** (as in the prototype), so a
   fake run isn't confused with a live one: offline → `KeywordJudge` + fake/echo narrator
   (`llm.NewFake`) + `KeywordGuard`; with a key → LLM judge + a real `master.Master` +
   LLM guard. State clearly who is active.
4. **The loop (like the prototype console):** print the intro; on a turn — read stdin, show the roll
   line if there was one, show the game master's output (after the guard) and the `StateNote`; on `ended` —
   the curtain falls. `:q`/`exit` — quit.
5. **Recording:** every run to `runs/*.jsonl` via the EXISTING `vignette/recorder.go`
   (with the generator trace, if it was generated) — so that the offline run can be assessed and F6 done.
6. **Env — per the prototype conventions** (muscle memory): `OPENROUTER_API_KEY`, `MODEL`,
   `GUARD_MODEL`, `JUDGE_MODEL`, `GEN_MODEL`, `THEME`, `MODE`, `CASE`.

**Acceptance A:**
- Offline `go run ./cmd/vignette` (CASE=nightguest) is playable to the end without a key.
- `THEME="…" MODE=… OPENROUTER_API_KEY=… go run ./cmd/vignette` — generates and plays.
- A file `runs/*.jsonl` is written (with the gen-trace when generating).
- The CLI imports the server/vignette's common turn path, not a copy (check with grep that
  the narrate/guard logic is single).
- `go test ./...` stays green.

## Task B — assess the projection of the vignette into turn-view (a client-side fork; ASSESSMENT ONLY)

**Goal:** decide whether the client can render a vignette **by projecting its state into the
EXISTING turn-view** (`view/` on the server + `client/src/turnview`), or whether it needs its own
turn-view. **DO NOT implement** — read both shapes, overlay the `vignetteView` fields
(scene/surfaces/revealed/state_note/beat/ended/end_text) onto the turn-view and report:
clean correspondence / awkward / doesn't fit, with a recommendation (reuse-through-
projection vs its own turn-view for the vignette) and a rough estimate of the size. The result is a short doc in
`docs/handoff/`. This is a fork: it determines whether it's "the client almost for free" or "the client needs a
separate view".

## Out of scope

Client screens; the real WS transport (the CLI is in-process/local); the live F6 run itself
(that's ours to do — the CLI + a key + the injection corpus).
