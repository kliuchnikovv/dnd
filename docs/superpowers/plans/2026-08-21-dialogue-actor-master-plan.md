# Dialogue Actor and Master-Authority. Implementation Plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-dialogue-actor-master-authority-design.md`
Executor: local Claude Code (Go 1.26 needed, `go test ./...`)

## How to run it

Open `claude` at the root of the repository and work phase by phase:

> Read `docs/superpowers/specs/2026-08-21-dialogue-actor-master-authority-design.md`
> and this plan. Execute **Phase 1**. Work TDD: test before code. After the phase
> run `go test ./...` — commit only on green. Do not move to the next
> phase without my word.

One phase — one reviewable diff. Do not merge phases: each must leave the build
green on its own.

## Invariants (to hold in all phases)

1. **The domain boundary.** `core`, `rules`, `store`, `cases`, `dice` do NOT
   import `llm`, `intent`, `actor`, the new `master`/`narrator`, `net/http`.
   This is already checked by `e2e/architecture_test.go` — it must stay green.
   The new Master code lives ABOVE the domain, like `actor/`.
2. **Isolation of the truth.** `cases.truth` reaches neither the actor, nor the
   Master, nor the guard. The actor's material is only `party_knowledge` + its
   secrets (a hint, not a disclosure) + the bait + the Master's `grants`.
   Guaranteed by the type; do not work around it.
3. **Solvability by-design.** Case facts are not canonicalised by improvisation.
   The `mandatory` path to each fact is untouched. `e2e/*walkthrough*`,
   `e2e/reachability_test.go`, "40 seeds out of 40" — stay green (the LLM layer
   is not part of them).
4. **Determinism.** Structural commands are reproduced by `(seed, script)`. Add
   nothing nondeterministic in `core`. Memory and conversation are deliberately
   nondeterministic and live outside the domain.
5. **`go test ./...` green after every phase.** A red commit is unacceptable.

---

## Phase 1 — Conversation memory (no LLM, independent of strictness)

Goal: the actor remembers what it said. Still the old one-shot actor for now,
but with the history in context.

Touch:
- `store/dossier.go`: add the type `Exchange struct { Player, Reply string; Turn int }`
  and the field `History []Exchange` to `Dossier` (the relational layer, per-party).
- `core/dossiers.go`: methods
  - `Remember(e store.EntityID, player, reply string, turn int)` — appends to
    `DossierFor(e, party).History`, bumps `Version`; when the length exceeds N
    it folds the oldest into `Summary` (a one-line digest) and trims to N.
  - `Recent(e store.EntityID) []Exchange` — the last N in a stable order.
  - The constant `historyCap` (starting at N=12).
- `actor/actor.go`: add `History []Exchange` to `Situation`; in `renderPrompt`
  print "From this conversation:" before the player's line (who said what).
- `actor/actor.go` `GameVoicer.Voice`: after getting `line`, call
  `v.Game.D.Remember(target, playerText, line, turn)`. Pass the turn number
  through — it already exists in `cli.Session.turn`; if it is not reachable in
  the voicer, pass it via `Situation`/context.

Tests (TDD, `core/dossiers_test.go`):
- remembered → `Recent` returned it in order;
- overflow of N → the old one folded into `Summary`, length trimmed;
- different parties — different histories (the `DossierKey` key);
- `Remember` does not touch the world layer.

Verification: `go test ./...` green; `architecture_test` green (the history is
pure `store`).

---

## Phase 2 — World bait (data)

Goal: the Master and the actor have an authored world frame to hang onto
without making things up.

Touch:
- `cases/schema.go`: for the `Dossiers[i]` record add `Life string` (the daily
  life of a specific character: shift, habits, what they grumble about). At the
  `File` level — `Setting string` (the case's setting bible: place, time,
  order of life, weather, what "everyone knows anyway").
- `store`/`core`: plumb `Setting` through to the place where the prompt is
  assembled (possibly via `core.Game` with the field `Setting string`, read
  only by the layer above the domain). `Life` should land in the world layer of
  the dossier (`store.Dossier.Summary` must NOT be touched — that is
  impressions; introduce a separate field `Life` in the world-layer `Dossier`,
  or put it in `WorldDossier`).
- `cases/harbour/case.json`: write `setting` and `life` for Bern and Nils with
  real text (not stubs).
- `cases/validate.go`: `setting`/`life` are optional; do not introduce new
  required invariants.

Tests: the loader reads the fields; extend `cases/load_test.go`; the existing
case tests stay green.

---

## Phase 3 — Dialogue actor (Master and guard off for now)

Goal: to see the raw behaviour of a character with memory and in the first
person.

Touch `actor/actor.go`:
- A new `systemPrompt` IN THE VOICE OF A PERSON: "You are {Name}. You are
  {Voice}. You live here." Explicitly: three sources of knowledge — what you
  know yourself (below), what has already been said in this conversation, what
  the Master will report. What you do not know — you do not make up: you set
  a `needs` request.
- Remove the closed set of moves as the load-bearing mechanism.
  `movesFor`/`Act`/`Classify` and the `Move` enum — do not delete them right
  away, but stop gating the output with them; leave them as an optional hint.
  (The cleanup — a separate phase, so that the diff is readable.)
- Response schema: `{ "line": string, "needs": [string]?, "hinting_secret": bool? }`.
  `needs` — what is being asked about that the character does not have.
- `Line`: for now `needs` is ignored (there is no Master yet) — we just return
  `line`, and on an empty string we fall back to the rewritten (Phase 5) humane
  template.
- Do not hook up the guard for now (do not call `WithGuard` with a flag in this
  phase, see below).

Observation flag: in `cmd/dnd` introduce `-guard-lines=false` by default for
the duration of Phases 3–4, so that we can see the raw behaviour; restore
`true` in Phase 5.

Tests: with `llm/fake.go` — the actor returns `line` from the fake response;
`needs` is parsed; the memory from Phase 1 reaches the prompt (check the
contents of `Input`).

---

## Phase 4 — The Master as world authority

Goal: hook up `RoleNarrator`; the actor requests data, the Master gives it and
canonicalises it; the scene and the outcome go through the Master's prose.

New package `master/` (above the domain, like `actor/`):
- `Master` with an `*llm.Gateway`, role `llm.RoleNarrator`.
- `Narrate(ctx, frame, scene, outcome) (string, error)` — prose of the
  scene/outcome. `frame` = the authored `flavour` as a frame (do not
  contradict it), `outcome` = the outcome class/what was learned (the fact
  KEY, not the truth)/the price. Mechanical lines (`[d20=…]`, `+ learned`,
  `price`) stay as they are — the Master does not replace them.
- `Grant(ctx, needs, canon, scene) (grants, refusals, error)` — decides the
  ambient, canonicalises it (`canon=true`), returns it. A refusal is a
  legitimate outcome.
- The Master's boundary guard: the Master is not allowed to introduce content
  resembling the case. (Reuse the check from Phase 5.)

World canon (domain, deterministic reading):
- `core`/`store`: a table of ambient canon, key `(CaseID, topic)` → text. It
  is read by the layer above the domain; it is written through
  `core.Game.CanonPut/CanonGet`. It is already declared next to
  `store/future.go` (a form for `WorldEvent`), but for now it is a simple
  `map` in `store.DB`. Persisting in Postgres — later.

Wiring:
- `cmd/dnd/main.go`: in the router add `Route(llm.RoleNarrator, target)` and
  `RouteCheap(llm.RoleNarrator, cheap)`; assemble `master.New(gw)`; pass it into
  the session (`session.WithMaster(...)`).
- `cli`: with `-nl` print the scene/outcome through the Master (`Render.Scene`/`Turn`
  remain the fallback without `-nl`).
- The protocol in `GameVoicer.Voice`: `actor → needs` → `master.Grant` →
  `actor` finishes with the `grants` → (Phase 5) guard. The round is exactly
  one; `cap-turn` (4) covers actor×2 + master + guard.

Tests: `master` with `llm/fake.go` — `Grant` canonicalises and a second
request for the same `topic` returns the same thing; `Narrate` is not empty;
the protocol `needs→grants→line` passes on the fake; a repeated `topic` does
not produce new canon.

---

## Phase 5 — Guard as leak detector + repair

Goal: the guard cuts the case leak, but lets everyday paint through; when it
triggers it repairs rather than substituting with a stub.

Touch `actor/guard.go`:
- Rewrite `guardPrompt`: an invention = specifics RESEMBLING THE CASE, outside
  the material (a name, a place, a number, an event, an institution around the
  crime). Everyday paint, emotion, deflection, retelling, weather, daily life
  — pass.
- `actor/actor.go` `Line`: on `invented=true` — one re-ask of the model "say
  the same, without {what}" (the cheap tier), and only on a repeated failure —
  the template.
- `template(...)`: rewrite the wording from bureaucratic to living; `MoveDeflect`
  gets its own humane default (it currently falls through to "Тут я вам не помогу").
- Restore `-guard-lines=true` by default.

Frequency test (in the spirit of `e2e/factors_test.go`): a set of lines with
planted leaks (the culprit's name, a non-existent clue) and planted paint
(weather, a back, daily life). The guard must cut the first ones and let the
second ones through; the share of false positives — a printable metric with a
threshold, not "by eye".

---

## Phase 6 — A live run and tuning

Not automated — played by hand. A sample command:

```
go run ./cmd/dnd --case cases/harbour/case.json --nl \
  --provider openrouter --model anthropic/claude-sonnet-4.5 \
  --model-cheap anthropic/claude-3.5-haiku \
  --price-in 3 --price-out 15 --price-in-cheap 0.8 --price-out-cheap 4 \
  --cap-day 0.20 --debug-llm
```

To turn: `historyCap` (N), the repair threshold, exactly what the Master is
allowed to canonicalise. The criterion: the conversation from the brief's
transcripts (`здравствуйте` → a live answer; an open question → not "Тут я вам
не помогу", but a deflection/a hint/a request to the Master; "что вы о деле
знаете" → an honest "по делу — только установленное", without a stub and
without a leak).

## Cleanup order (after acceptance)

Remove the dead closed-moves mechanism from `actor/act.go` (`Move`, `movesFor`,
`Classify`, `Act`) as a separate diff — once the dialogue path is accepted and
there is no reason to keep two.
