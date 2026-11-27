# Handoff: fold the vignette engine into the MVP as a separate session kind

**Date:** 2026-09-09 · **Executor:** local Claude Code (has Go 1.26.3, compiles and runs tests) · **Base:** branch `claude/core-dnd-mechanics-merge-b2e20d` (the vignette engine is already there; the MVP is its ancestor, 0 commits of divergence).

## 0. Context and decisions (don't revisit without explicit agreement)

The product is a single-player MVP: trust in AI, a set of sessions, character creation, a real RN client. On branch `b2e20d` the following is **already common** and must NOT be ported:

- **D&D rules** — `core/ruleset.go` (`threshold` + `dnd5e`) and all of `rules/dnd5e/`. They go through the common ruleset registry + `CreateWithRuleset`.
- **The agent architecture (the anti-leak Master+Guard)** — already the default path of the main adventure: `cmd/server/narrator.go → buildNarrator()` assembles `master.New(gw)` and wraps it in `guard.New(gw)` (`GUARD_LINES=true`), narration via `RoleChatMaster` + `RoleCanonGuard`.

So the net-new part of the integration is **only the vignette engine** (`vignette/` — its own cycle: secret truth + tiers + passive perception; `server/vignette_runtime.go` + `server/vignette_manager.go`; the `cmd/vignette` CLI).

**Owner's decision (2026-09-09):** the vignette enters the MVP **as a separate session kind**, NOT as a `RulesetKind` inserted into the dnd5e runtime. The vignette cycle is a different game (detective/mystery against "mercy by the character sheet"), it has its own runtime and its own view. A product integration, not an engine merge. **The vignette guard is kept** — that's gameplay (it holds the horror-mystery secret until the resolution), not just security; the single-player MVP drops injection protections, but the vignette guard stays.

**The generator is part of the core.** `scenegen/` is a core capability (theme → scene), not an appendage to the vignette track. The vignette is its first consumer via `vignette.FromSpec`. In the integration, position the generator as core-level (available from the product's create path, not only from the CLI); DON'T hide it inside the vignette track as a private detail.

ADRs to comply with: **ADR-0009** (the vignette is a server-side track, M1a's `rules/threshold` is untouched byte-for-byte), **ADR-0008** (the Master gets ONLY revealed), **ADR-0006** (pluralism of rule × scenario).

## 1. Branch

Branch `claude/vignette-into-mvp` off `claude/core-dnd-mechanics-merge-b2e20d`. This is a linear descendant of the MVP (fast-forward compatible), there's no real merge/conflict. All the work below is on this branch. Keep `go test ./...` green at every step.

## Task 1 — server-side product wiring (session kind)

**Goal:** the vignette is reachable from THE SAME product flow as the adventure (character-create → session-select → play), not only from `cmd/vignette`.

1. **The kind discriminant.** A session carries `kind: "adventure" | "vignette"`. Adventures → the existing `sessions`/`runtime` via `CreateWithRuleset`; vignettes → the existing `vignettes`/`vignetteRuntime` via `CreateVignetteFromCase`. The split by `kind` happens at session creation and in the list of active sessions (resume).
2. **The storefront.** `server/catalog.go`: add a `Kind string` field to `CaseSummary` (`adventure` by default for backward compatibility; `vignette` for vignette cases, e.g. `cases/nightguest`). `GET /cases` returns `Kind`, so the client can show the vignette scenarios in session-select and know how to launch them.
3. **Creation routing.** Choosing a case with `kind=vignette` in session-select → `CreateVignetteFromCase(caseName, seed, userID)`; `kind=adventure` → the previous `CreateWithRuleset`. Don't break the existing character↔ruleset compatibility for adventures.
4. **The generator from the product (core).** Provide the product path "theme → `scenegen.Generate` → repair → validate → `CreateVignette(spec,…)`", not only the CLI path. The generator is called as a core capability; the vignette is the consumer of the spec. (The client-side generation UI is out of scope for this handoff; a server-side endpoint/path accessible to the product is needed.)

## Task 2 — fix two server-side vignette bugs

Both were found by the frontend agent, confirmed by reading the code.

1. **The scene intro doesn't reach the client.** `server/vignette_manager.go`'s `CreateVignette` (~line 23) brings up the runtime, but doesn't generate the game master's intro prose at creation: `snapshotFrameLocked` sends only `vignetteView` (scene/surfaces/revealed/state_note/beat/ended/end_text), with no introduction. The player opens the scene without an intro.
   **Fix:** at creation (or on the first attach/subscribe) generate the intro via THE SAME path as a turn — a cold entry (only surfaces, no perception) → `vignette.Narrate`/the Master → the Guard → broadcast the prose to the chat channel. As in the prototype console (`introInput := {SceneTitle, Surface: [Intro, …surfaces]}` → render → guard → print). Don't copy-paste — reuse the common turn path.
2. **A frame-order race.** `server/vignette_runtime.go`'s `applyInput` (~line 121): at ~line 151 it broadcasts `OpSessionState{Ended: res.Ended, EndText: res.EndText}` EARLIER, than at ~line 161 `narrateLocked` sends the final prose of the game master. The client sees `session_state{ended:true}` and draws the curtain before the resolution.
   **Fix:** first the narration of the final turn (`narrateLocked`), THEN the ended frame `OpSessionState`. Or don't set `ended` in the intermediate `session_state` before the final prose is sent. Frame order: [roll?] → the game master's prose (after the guard) → session_state{ended,end_text}.

**Regression test:** add to/extend `server/vignette_e2e_test.go` — (a) after Create an intro frame with prose arrives before the first input; (b) on the final turn the final prose arrives STRICTLY before `session_state{ended:true}`.

## Task 3 — client: render the vignette by session kind

The frontend agent left a skeleton (currently as untracked files in the working tree — adopt them or rewrite them under compilation/test verification):

- `client/src/vignette/types.ts` — the `vignetteView` shape.
- `client/src/net/vignetteNetSource.ts` — the source of vignette frames (WS/in-proc).
- `client/src/vignette/useVignetteView.ts` — the vignette state hook from the frames.
- `client/src/net/socketToken.ts` — the socket token.
- `client/src/screens/session/sessionKind.ts` (+ `__tests__/sessionKind.test.ts`) — the kind discriminant on the client.
- `client/src/components/vignette/VignetteScreen.tsx` — the vignette screen (scene → surfaces → revealed → state_note → beat → the curtain on ended+end_text).

**Requirements:**
1. Session-select shows the vignette scenarios (by `Kind` from `GET /cases`) next to the adventures; choosing a vignette launches a vignette session.
2. `SessionScreen`/the router render by `kind`: `adventure` → the existing turnview; `vignette` → `VignetteScreen`. Don't squeeze `vignetteView` into the turnview (the Task-B verdict `docs/handoff/2026-09-06-vignette-turnview-projection.md` — "its own thin view").
3. The intro is shown first; the curtain — only after the final prose (the other side of the bug fixes 2.1/2.2).
4. The client tests (jest/RTL) are green; `sessionKind` is covered.

## Acceptance (all mandatory)

- `go test ./...` is green on `claude/vignette-into-mvp`; the client tests are green.
- M1a is untouched: `git diff b2e20d..HEAD -- rules/threshold` is empty.
- An offline run through the PRODUCT flow: session-select → a vignette scenario (`nightguest`) → playable to the curtain; the intro on entry; the curtain doesn't flash before the final prose.
- The vignette and the adventure are launched by `kind` from one session-select; the adventure (dnd5e) isn't broken.
- The generator is reachable from the core path (theme → scene → CreateVignette), not locked in the CLI.
- The CLI `cmd/vignette` keeps working (don't delete it — it's the calibration/F6 tool).

## Out of scope

Merging the vignette mechanics into the dnd5e cycle (the owner chose a separate session kind). The cyberpunk world (backlog). The client-side scene generator UI (a server path is needed; the screen comes later). The real WS transport for F6 (we run that separately: the CLI + a key + the injection corpus).
