# The turn-view protocol. Plan for Claude Code

Date: 2026-08-21 (rev. 2 — two axes + surfacing)
Design: `docs/superpowers/specs/2026-08-21-turn-view-design.md`
ADR: `docs/adr/0004-client-and-turn-view.md`
Executor: local Claude Code (Go 1.26, `go test ./...`)

## Invariants (in all phases)

1. Both axes — through descriptors: meters/resolution from the rule, the panel from the scenario; neither "grit", nor "casebook", nor "d20" exists as a concept in the structure.
2. What to show right now is decided by the server (`Surface`), not the client.
3. No `truth`/gated unknown; `view` above the domain; `architecture_test` is green.
4. `go test ./...` is green after each phase.

## Phase 1 — The types (descriptors)

* The `view` package: `TurnView`, `Meter` (Label/Kind/Value/Max/Surface), `Resolution` (Terms/Target/Margin/Outcome), `Option`, `Panel`/`Section`/`Slot`/`PanelItem`, `Block`, `Who`, `MapView`, `Ending`, `Version`. JSON tags.
* Tests: a JSON round-trip; the optional ones (`Resolution`,`Map`,`Objective`,`Ended`) are omitted.

## Phase 2 — Assembly from the core/rule/scenario

* `view.Build(...)`: Scene; Meters — from the rule (labels+values+`Surface` from the state: wounded→show, the clock is close→show); Resolution — from `res.Res` as terms+outcome; Options — `g.Affordances(with)`+the words; Objective — the scenario's panel (for the detective: facts+sources+confidence in Sections, the slots who/how/when/why); Participants; Ended (the scenario's condition).
* Tests: the assembly from "Harbour"; `Surface` follows the state; without the models Narration is empty, the meters/resolution/panel are full.

## Phase 3 — The console prints from the view (only Surface)

* `cli/render.go`: printing from `TurnView`; only `Surface:true` meters and the panel go to the screen. The existing render tests are green or deliberately updated.
* Test: a hidden meter is not printed; a surfaced one is printed.

## Phase 4 — Options as tokens

* A stable `Token` on `Option`; entering a number/token → the same intent by the same path.
* Test: a token gives the same intent as the unfolded option.

## Phase 5 — The agnosticism seam + leak

* The test "the view does not know the rule/scenario": no hard-coded meter labels, the panel is generalized (the detective fills it with data, not with a shape). In the spirit of `architecture_test`.
* The leak test: there is no `truth` and no gated unknown in `TurnView`.

## What comes next (not here)

The transport (req/resp + stream/push) — the next spec; real assets — the asset store; the RN renderer — the client track; a second rule/scenario — later, the seam is already ready.
