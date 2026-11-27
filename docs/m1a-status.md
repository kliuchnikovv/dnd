# M1a — status after reconciliation and work

Reconciled and refined on the `gate-thresholds` branch.
Tests: 328 functions, `go test ./...` green across the board.

This document describes what was found by reconciling against the M1a brief and
what of that has been closed. The previous version was reconciled against an
earlier revision of the brief and did not see `scene_props`, `survey` and the
ending built from clauses.

---

## 1. Closed

### Camouflage: the list of targets is no longer a map of the solution

Was: 9 of 9 entities in "Harbour" and 21 of 23 in "Fort Merlo" were holders. The
player saw four lines and understood that the whole case was in them.

- `scene_props` is a separate table. A prop cannot be the holder of a fact: this
  is caught by the loader, not by agreement
- `survey` and the scene print one list, without markup, in a stable order
- A prop is a lawful target of any attempt and answers exactly like an entity
  without facts. Its own refusal "there is no such entity in the case" would
  tell the player which targets are real
- A prop without text is rejected: the stub `[prop.p_rug]` would expose it by
  itself
- The threshold is lower, not higher: a node has no fewer props than holders,
  and no fewer than three. 20 props in "Harbour", 45 in "Fort Merlo"

### Ending: DoD fulfilled

Was: a correct accusation printed "The accusation is correct. Attempts: 1." and
nothing else.

- `facts[].summation_clause`, `case.aftermath`, `case.cold_case_text`
- The speech is assembled from the clauses of those facts whose tokens the
  player placed in the slots, in the order who → how → when → why. Two different
  paths give two different endings
- One clause is spoken once, even if the fact covers several slots
- An incorrect accusation gets no ending
- The clocks running out without a correct accusation close the run with the
  text of the fugitive
- The validator requires a clause for every fact behind a correct-answer token

### Balance: the constant modifier is a threshold

`Undetected: !g.Detected` gave +2 to almost every roll. The baseline was +6
against the stated +4: a pure failure came up once in seven instead of once in
four, that is, the taxonomy of the price of failure almost never fired.

- +2 applies only if the verb is from the concealment set and there is someone
  to hide from
- A tool does not raise the base, it cancels the environment penalty, and it is
  taken as a separate turn: a prop with the `tool` tag gives nothing while it
  lies there
- The prop's tag vocabulary has narrowed to one. Negative tags live on the
  node: the environment is a property of the place, and the narrator should not
  move the expectation of the roll. `cover`, `elevation`, `narrow` await M1b
  together with combat
- **The factor frequency test** prints how often each one fires: a factor
  above 60% is a wrongly assigned threshold. It has already caught two errors,
  including my own attempt to hand out `noise` to nodes

The current picture over 200 runs of "Harbour": `adverse` 44%, `undetected` 19%,
the rest 0% — the combat ones do not fire in a case without combat, and that is
correct.

### grit, wounds, mandatory

- grit is spent by **declaring** `push <action>`: one point for +2 before the
  roll. Automatic spending by decision was not done — there is nothing to decide
- The third wound slot takes you out of action; free attempts and rest remain
- One guarantee per fact. Was 50 mandatory holders out of 60 — a second source
  handed out confirmation for free, and corroboration assembled itself. Became
  41 out of 60: roll-based handouts were 10, became 19

### Companion and designed failure

- The line is written by the case author, the moment is chosen by the engine:
  three hard attempts in a row wasted. A find resets the counter, the hint
  sounds once and points only at a reachable target
- "Harbour": Bern at the gate leaves something unsaid. Persuading him is an
  early check that a detective with `will 0` will most likely fail. The fact
  does not disappear, Nils will hand it over
- The price of failure is printed in words in the same turn. A tick noticeable
  only when filling the clocks is not a price, but a surprise in twenty minutes

### Transition and stubs

- `move_zone` is not rolled. An unfriendly witness is not opposition, and a
  failed transition desynchronised the script twice in a session. `flee` is
  still rolled
- The validator requires common text for every verb from the gates: an attempt
  at a target without facts printed `[examine.e_bern]`
- **Both playthroughs reach the correct accusation on 40 of 40 seeds**, and this
  is fixed by a test: the hand-written case is solvable by construction, that
  is, with any die, not with a lucky one

---

## 2. Remaining

| # | Task | Hours | Why |
|---|---|---|---|
| H | **Gate: 3 of my own runs + 2 fresh humans** | 2–3 | human time |

---

### Tick from the passage of time — closed

The documents disagreed with each other: §4 of the M1 scope requires "a tick
from the passage of time", while the brief's section "what moves the clocks"
lists only failure, partial success, an accusation attempt and a long rest — and
directly forbids charging time for observation.

Read narrowly and to the letter of both: time is spent by those verbs that spend
it by their nature. `stake_out` in the M1 scope is described just so — "watch a
node, **spends game time**", and `tail` together with it. Sitting through an
evening in the shadow of barrels costs an evening, successfully or not; asking
questions takes minutes and costs nothing. `look`, `survey`, `emote`, `say`
remain free always — a game that punishes the player for looking around is
measuring the wrong thing.

The flag lives in the core's verb table, not in the price of failure: it is a
property of the action, and it does not depend on the rules system.

Incidentally, an error was found that this very edit introduced: `applyConsequences`
was called repeatedly on an already-applied list, and `HostileTo` is not
idempotent — filling the clocks would knock disposition down by 4 instead of 2.
It is caught only where the price of failure and the spending of time hit the
same clocks in the same turn.

### Empty tables — closed

`cases`, `regions`, `world_events`, `outbox` are declared in `store/future.go`
and are not read by the engine. The verdict in the case row is separated from
the truth: the verdict enters the world and can be wrong, the truth stays in the
database — the hook of the shared world rests on this, where another party
overturns a false closure.

Two fields were also laid down, which the M1 scope explicitly names as expensive
later: `fact_holders.holder_kind` and `relations.strength`.

### The "bits" metric — dropped

It was announced as a criterion for the complexity of an onboarding case and had
no definition. Leaving it unmeasurable does not work out honestly, so the item
was taken off the plan, not moved.

### `kind` markup — closed

In "Harbour" all 15 facts were marked `concept`. Became 5 concept and 10
transition — by the same convention as in "Fort Merlo": concept explains what
happened (four facts behind the truth tokens plus the reason the killing
happened on that very night), transition opens up access.

The validator now requires this: a fact behind a truth token cannot be marked
as transition. In M1a the markup affects nothing, but it will become an input
of the generator validator in M1b, and it must not get there wrong.

### Synthetic case — item dropped

Earlier revisions of this file kept "a synthetic case for tabular tests" in the
remaining list. The item is outdated: `cases/testdata/minimal.json` is a loader
fixture, and one fact is enough for it, while handing out via
`examine`/`search` is covered by a separate fixture `core/discover_test.go` —
progressive handout on a second inspection, mandatory stronger than a failed
roll, refusal on a foreign verb in a gate, the prose key for a handout without
facts.

---

## 3. Discrepancies deliberately left in place

| Discrepancy | Decision |
|---|---|
| The threshold is taken from `gate.threshold`, not "a function of state" | left as is: the branch is named just so, the case author assigns difficulty more precisely than a formula |
| grit does not convert a rolled failure | left as is: the second form requires a "spend it?" question on every failure, and that is spam |
| The `skill` class exists in the code and not in the brief's price-of-failure table | the code filled the hole itself; the document needs an addendum |
| Archetypes — a line in the sheet, there is no catalogue of "4 by 3 abilities" | M1b |
| `look` without a target, `search`/`stake_out` aim at an entity | diverges from the CLI section of the brief |
| The invariant "zero LLM" | replaced by a boundary: the domain is free of `llm` and `net/http`. The packages `llm/`, `intent/`, `actor/` exist |
| Entity diaries | implemented, though the brief places them among "not in M1a on purpose" |

---

## 4. Gate

Technically passable: both cases are played from the first scene to the read
ending, `survey` gives an honest list, a failure in the first session is
designed, the companion hints, the price is visible.

**Fresh humans are still zero.** The cases were written and debugged inside the
session, so the developer cannot judge their interest — that needs those two
people.
