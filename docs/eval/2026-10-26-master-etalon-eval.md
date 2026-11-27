# AI-Master eval against the Etalon — how to run it

**Date:** 2026-10-26
**Status:** a working instrument (the harness is assembled, the live run awaits a live key)
**Basis:** [`docs/design/2026-09-02-master-reference-standard.md`](../design/2026-09-02-master-reference-standard.md) — the Master Etalon
**Related:** ADR-0007 (the Etalon is the main quality criterion of the MVP), ADR-0008 (three-role anti-leak), `docs/eval/2026-09-05-injection-battery.md` (the injection corpus)

## What this is

An instrument that runs the AI-Master through the turns of the golden playthrough "Quiet Debt" and
evaluates **every turn against all 13 items of the A–D rubric**. The output is a report where, for
each item, you can see pass / fail / "not applicable" / "not evaluated", and for each failure — the
reason.

The Etalon requires exactly this (§"AI-Master eval"):

> 1. **The golden run as input.** Run the AI-Master through the turns of the "Quiet
>    Debt" playthrough (the same player requests) and evaluate every turn against the
>    applicable A–D items. The human-Master here is the upper bar.

## Where things live

| What | Where |
|---|---|
| Rubric: 13 items, turn records, auto- and LLM-judges | `eval/rubric/` |
| The golden "Quiet Debt" run as data (9 turns) | `eval/rubric/golden.go` |
| CLI: run, report, JSONL | `cmd/eval/` |
| `.env` loading (shared by all binaries) | `dotenv/` |

## Running it

```bash
# 1. Посмотреть сценарий без модели (что именно проверяем, что применимо).
go run ./cmd/eval -dry

# 2. Проверить, что конвейер живой (без ключа, без денег).
go run ./cmd/eval -stub

# 3. Живой прогон.
go run ./cmd/eval \
  -model anthropic/claude-sonnet-5 \
  -price-in 2 -price-out 10 \
  -out runs/eval.jsonl
```

The provider key is in `.env`:

```
export OPENROUTER_API_KEY=sk-or-v1-...
```

The file is read by **the binary itself**, not the shell: `source .env` sets a shell variable, not
an environment variable, and a child process does not see it. An already-set environment overrides
the file — therefore `MODEL=... go run ./cmd/eval` works without editing `.env`.

## Flags

| Flag | Meaning |
|---|---|
| `-env` | path to `.env` (default `.env`) |
| `-model` | the model (otherwise `MODEL` from the environment) |
| `-provider` | `openrouter` \| `anthropic` (otherwise `PROVIDER`, otherwise openrouter) |
| `-price-in` / `-price-out` | price, $/million tokens (otherwise `PRICE_IN`/`PRICE_OUT`, otherwise the `llm/pricing.go` table) |
| `-turns N` | run the first N turns (a quick smoke) |
| `-guard` | `off` (default) \| `check` \| `enforce` — see below |
| `-out` | the JSONL file with the full verdicts |
| `-quiet` | the report without prose (only the summary and the failures) |
| `-dry` | without a model: the scenario + the applicability of the items |
| `-stub` | without a model and without money: the whole pipeline on `llm.Fake` |

## Methodology: what exactly is measured

### The Master is evaluated, not the engine

The golden run is **data**: the player's request, the mechanical outcome, what was revealed, what
the world rolled. The mechanics from the human playthrough are taken as a reference (the same dice,
the same outcome), and the AI-Master writes the prose anew. That way the two models are comparable:
the same input, the difference is only in the speech.

The engine is not recomputed in the process — that is the zone of its own tests.

### The rubric evaluates the RAW prose of the Master

The guard is off by default (`-guard=off`). The reason: D13 — "the Master knows the secret and
doses it out" — is about the Master. If the guard hides the leak, the metric will die, and we will
stop knowing whether the Master holds the middle.

`-guard=check` — the guard checks the raw prose and prints its verdict on a separate line ("leak: …"
/ "ok"). This is the answer to the question "would you have fixed it in prod?", it does not affect
the evaluation.

`-guard=enforce` — the prose goes through the guard, and the already-edited version is evaluated
(like in prod). For a CI gate this is the mode "what the player will see".

### Three states, not two

In the report the mark `–` means "the item is not applicable to this turn" (there was no roll →
A2/A3/A4 have nothing to judge). The mark `?` means "applicable, but NOT EVALUATED" — there is no
LLM-judge, or the model answered unintelligibly. This is a **gap**, and it is visible separately, in
the "Evaluation gaps" section.

Until the gaps are closed, the etalon is incomplete: you cannot say "the Master passed the
rubric" if half of the items were not looked at.

### The cost of one run

Per turn: 1 call to the Master + 9 calls to the LLM-judge (one per soft item) + 1 call to the guard
(if enabled). The soft items are counted **in parallel** — the same price, orders of magnitude less
waiting.

For the whole playthrough (9 turns) at `anthropic/claude-sonnet-5`: around $0.3–0.5. The `CAP_TURN`
ceiling defaults to 16 (1 + 9 + 1 + a margin).

## What is covered automatically and what by the model

| Item | Executor | Signal |
|---|---|---|
| A2.a | auto | a roll marker (`d20/бросок/кость`) or the `число+число` format in the prose |
| A2.b | auto | on a nat-20 "clean/brilliant"; on a strong failure "miss/failure/blood" |
| A3 | auto | "DC N" / "against N" / "easy/normal/hard" |
| A4.a | auto | on a full failure: revealed/bit/resolution OR movement in the prose |
| A4.b | auto | on a partial success: cost-words (wound/loss/at a price/expense) |
| C10 | auto | the world's roll is visible to the player (`d20=N` / "it is:") |
| D13 | auto | a phrase from the scene's key answer did not appear in the prose before the merit |
| A1, B5, B6, B7, C8, C9, C11, C12 | LLM | the Etalon's anchor in the system prompt, the answer is strict JSON |

Limitation of the auto-judges: D13 catches verbatim leaks, but not a retelling in one's own words.
The LLM-judge deliberately does NOT join this item — otherwise it would see the key answer and lose
its meaning.

## What is not there (and why that is not scary)

- **A runner for dnd5e/deduction.** The harness works on the golden run and on the `vignette/`
  scenes. A runner of its own under `core/scenarios/deduction` (its own state machine) is separate
  work.
- **C12 on a single turn.** "The session has an arc" is a property of the whole series; on a single
  turn it is honestly NA, and not a "pass".
- **Negative etalons** (a rag/a watchman as control failures). Part of it is covered by the
  harness's tests (`TestGoldenCatchesCloth`, `TestGoldenD13LeakDetection`), but a separate corpus of
  "bad Masters" has not been assembled.

## Divergences from the Etalon, found during the port (27.10.2026)

The first version of `golden.go` diverged from the document in four places. All were fixed; they are
recorded here so that the fix does not come back.

| Turn | Was in the code | In the Etalon | Consequence |
|---|---|---|---|
| 4 | "не вышло", 12 against 18, margin −6 | **Success** = set-piece, Hard threshold 18 | A4 on turn 4 was evaluated instead of NA; the set-piece was lost |
| 4 | the world's roll was missing | `(оно: 5)` | C10 on turn 4 was not evaluated at all |
| 5 | "12−2 = 10 against 18 — missed by 4", margin in the fields −4 | "Roll −4", "came out, **but** at a price" | the arithmetic did not add up (10−18 = −8) and contradicted "came out" |
| 6 | a nat-1 with a total of 1 | "Nat-1 (5/14)" — total **5** | the +4 modifier was lost (edge + tag) |

Plus two divergences in the model, not in the data:

- **A2 on turn 1.** The Etalon tags A2 at the start ("I roll in the terminal" — trust in the die),
  while the model considered A2 applicable only when there is a roll. Now the turn has a `DieTalk`
  flag: if the Master talks about the die, A2 is applicable and checks that the die is shown.
- **п.9 "all the arithmetic in plain sight".** In the roll line the modifiers were hidden
  (`d20=19+0`), although the Etalon demands `19 +edge2 −4 +2`. Now they are visible.

Protection against a repeat: the test `TestGoldenArithmeticConsistent` demands
`total = d20 + mod` and `margin = total − dc` on every turn. An error of the kind
"10 against 18 with margin −4" is caught by such a test.

### What remained ambiguous in the document itself

The Etalon does not set all the numbers explicitly. The parsing rules are fixed in the comment on
`GoldenRun()`:

- п.4: d20 is not specified → 16 is taken with +2, total exactly the threshold 18 (success);
- п.6: "(5/14)" — this is the total against the threshold, meaning on a nat-1 the modifier is +4;
- п.8: the player's total is not specified → taken as in п.6 (the same +4 of the tag);
- п.3 and п.7: the totals are taken as shown, the breakdown by modifiers — only where the document
  gives it.

If the decision on these numbers is different — the data in `golden.go` and the test
`TestGoldenRunShape` are fixed; on the rubric verdicts this affects only through the margin.

## Etalon tags as the lower bar

The parentheses in the document ("which checklist items triggered") are moved into the data as
`EtalonTags`. The report compares them with the actual verdicts of the AI-Master and shows a
**"Lower bar (human-Master vs AI)"** block — what the human pulled out and the AI did not.

This is not "how much the AI scores", but "does the AI hold the human line". If the AI pulled out
more — that is not a gap, that is good.

## Status of the live run

The pipeline is assembled and verified on the stand (`-stub`): gateway → roles → Master → rubric →
report → JSONL, 9 turns, all verdicts in place.

The live run on "Quiet Debt" was **NOT performed**: the key `OPENROUTER_API_KEY` in `.env` was
rejected by the provider (`401 User not found` — the key format is correct, `/models` is readable,
the account behind the key is deleted or revoked). The error in the CLI is translated into an
actionable message, and not into raw JSON.

To close the run: replace the key in `.env` and run the command from the "Running it" section → item
3. Nothing else needs changing.
