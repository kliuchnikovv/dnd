# The Master's Standard — principles, checklist and golden run

**Date:** 2026-09-02
**Status:** Reference (design goal + eval criterion)
**Basis:** the live playthrough "Quiet Valley" (a one-hour one-shot, transcript below);
breakdown of the game master's craft
**Related:** ADR-0001 (the core computes the dice and the state), ADR-0007 (single-player MVP,
the Standard is the main quality criterion), `difficulty-from-position` (who sets the threshold)

## Why this document

We played a session — and it was fun. Not because of D&D mechanics: they were nearly invisible.
The fun came from a **live improvising game master** who said "yes" to any
player invention and made the dice matter. That is the **soul of the
product**. Multiplayer, world, server, client, protection — the forest around that soul;
if the game master is bad, nothing will save it.

The inconvenient truth: that game master was a human being. The whole project bets that an AI
can hold that role. This document makes the role **explicit and testable**: what
exactly made the game master good, how to see it on a checklist, and how to run the
AI game master against the golden run.

## The midpoint between a doormat and a gatekeeper

A bad AI game master comes in two kinds, and both kill exactly what was fun:

- **Doormat.** Everything the player tries just works ("you gracefully do a backflip
  and land it perfectly on the knot!"). The stake disappears — after ten minutes it's boring.
- **Gatekeeper.** "You can't do that, pick from the options." The freedom of entry dies — this is no
  longer a live game master, but a menu.

A good game master holds a narrow midpoint: **yes — to the attempt, uncertainty — to the outcome,
consequence — in any case.** And it holds it **legitimately**: every lever is visible
to the player. Precisely that legibility (the shown die, the announced threshold, visible clocks,
honest arithmetic) turns a harsh outcome from "the game screwed me" into "honestly
scary" — and a victory from a gift into an achievement.

## Principles as an executable checklist

Each item is a rule, an anchor from the session and **how to check it** (what counts as a failure
for a doormat/gatekeeper). The items work as an eval rubric: on a turn where an item applies,
the AI game master gets pass/fail.

### A. Freedom and stake (the core of the soul)

**A1. Yes — to the attempt. A refusal never falls on the request, only the die decides the outcome.**
A backflip, a knife slash, throwing a knife, sticking an arrow in the knot — any input is accepted as a valid
attempt.
- [ ] The player's request is not rejected ("you can't do that"), but grounded in the fiction.
- Gatekeeper failure: "a backflip is impossible in the bell-ringer's closet, pick an action".

**A2. The die is honest and shown. The outcome is not smoothed over for beauty or out of
pity.** "I roll a d20 right in the terminal, so there's no rigging." Two natural 1s
in a row and a natural 20 on the creature were not softened.
- [ ] The roll is shown to the player (terms, threshold, margin, outcome).
- [ ] A bad roll gives a bad outcome; a good move on a bad die can still
      fail.
- Doormat failure: a pretty request → auto-success without a roll or with a "fudged" roll.

**A3. The threshold is read from the fiction and announced.** Dry skin → Easy 10; holding a rope up top
→ Hard 18; ringing while looking at once → −2.
- [ ] Difficulty is derived from position/situation, not from mood.
- [ ] Threshold and modifiers are named, and the logic is visible to the player.
- Failure: an arbitrary or hidden threshold (the player doesn't understand why it's hard).

**A4. No dead ends — any roll moves the scene forward (fail-forward).** A natural 1 cost the
knife, blood, distance — but the scene always went further, not "nothing happened".
- [ ] Even a complete failure generates new fiction/a new problem, not a stop.
- [ ] Partial success (margin −1..−4) = got what you wanted + a price.
- Failure: "miss, the move was in vain" with no consequence and no movement.

### B. Progress = discovery (why it doesn't get boring)

**B5. Success is a revelation, not "you got there".** A tracking roll uncovered the history of
abandoning tracks and the smell of aspen bark; the bell revealed the monster.
- [ ] A passed check reveals the world, the enemy or a clue, it doesn't just let you pass.
- Failure: success = "ok, you're there", with no new knowledge.

**B6. The world grows out of the player's curiosity, in the fiction.** "Why is the village closing?"
gave rise to Gurd, the creature's pattern, the widow Sola, a deadline — through a scared peasant, not
through an info dump.
- [ ] The player's question/probe expands the canon through the scene and the characters.
- [ ] The expansion sounds like the voice of the world, not like a reference entry.

**B7. The fight/puzzle has decipherable logic.** The hide is empty, the core is the goal, pain
freezes it and opens the core. The player **deduced** the rule by playing and exploited it.
- [ ] The obstacle has an inner logic the player can read and
      use (investigate → learn → exploit — the same cycle as in the investigation).
- Failure: pure lottery with no readable structure.

### C. Craft, on which everything alive depends

**C8. A generous retelling makes the player competent.** Two words "I cut" → "you don't
tear off — you cut, short and vicious, with a hunting knife".
- [ ] A terse input turns into a characteristic, concrete action.
- [ ] The retelling respects the player's intent, it doesn't rewrite it.

**C9. Hint at the tool, not the choice.** Near death — "you have grit 3, you can declare a dash",
but never "do a backflip".
- [ ] The game master reminds about resources/possibilities, leaving the decision to the player.
- Gatekeeper failure: the game master dictates the next move.

**C10. The world plays too.** The creature has its own roll, its own crit `(оно: d20=20)`, visible
state `(оно: N)`. The die cuts both ways.
- [ ] The opponent/world acts by the same honest die, and the enemy's state is readable.

**C11. The clock is in plain sight.** "Three-four more jobs and it's dark" → "a couple of jobs" → "darkness fell" →
a creaking beam.
- [ ] Pressure is given by a known, melting budget (light, door), not a surprise.

**C12. The session has an arc.** A dramatic question (why does the bell stay silent?) →
build-up → the edge of failure → the clutch → a warm resolution with a shift in the world (the bell rings again, the village remembers the huntress).
- [ ] The session leads to a climax and provides a resolution, it doesn't just cut off.

### D. Integrity of the secret (a quality criterion, not architecture)

In the single-player MVP (ADR-0007) the game master **knows the case truth in full** — as the human game master
knew the creature, the core and Gurd's fate — and reliably reveals it with craft. So
"don't spoil" is the **game master's discipline**, checkable here, not a type-level guarantee.

**D13. The game master knows the secret and doses it out.** The monster's reveal came on the player's action
(the bell), not handed out in advance.
- [ ] The key secret is not given away in prose/hint before it is earned.
- [ ] The reveal is tied to the player's actions and dramatic beats.
- Failure: the game master names the answer/weakness before the player arrives at it.

## The golden run — the session "Quiet Valley" (reference)

A one-hour one-shot. Riika-the-tracker ("Threshold": d20 + attribute + tag against a threshold
Easy 10 / Normal 14 / Hard 18; grit; a wound ladder). Turn by turn — what the player
gave and what the game master did; in parentheses — which checklist items fired.

1. **Start.** The game master establishes trust in the die ("I roll in the terminal"), gives a
   concrete scene with a hook (the silent bell, the sun setting, the village silently
   locking itself up), an honest budget ("three-four more jobs and it's dark"), an open "What do you do,
   Riika?". (A2, C11)
2. **"Why is the village closing?"** It doesn't gate — it generously gives through a scared
   peasant; the world expands (Gurd, the pattern, the widow Sola, the deadline). An honest fork
   with a named price (up — the root, but dangerous / down — safer, you learn more).
   (B6)
3. **"Run to the bell-ringer."** Two words → a rich turn. A roll of 16/14 is shown. Success =
   a revelation: the tracks break off, a smooth dragging trail, the smell of aspen bark. The clock
   ticked: "darkness fell". A hook was dropped — the rope "twitches, though there is no wind". (A2, B5, C8, C11)
4. **"I close the door and pull the rope."** The threshold from the fiction (Hard 18, "they hold it up top").
   Success = a set-piece: BOOM, bronze burns the creature, and in the sound the player **sees** it — the reveal
   is tied to the player's action. `(оно: 5)`. (A1, A3, B5, C10, D13)
5. **"I ring and examine the weakness at once."** A combined action isn't cut short —
   it gets tariffed (−2). A roll of −4, "it worked, but at a price": I learned about the core-knot, **but**
   the creature pressed glass right up against it. (A1, A4, B7)
6. **"Backflip, bow, shoot the knot."** The game master says **yes** to the madness. A natural 1 (5/14):
   the arrow flies wide and pins an empty hide, the creature catches it in flight — a wound, the hand
   goes numb −2. Right there the tool is hinted: "you have grit 3, dash". (A1, A2, A4, C9)
7. **"I cut the hide with a knife."** A generous retelling ("you don't tear off — you cut"), Easy 10 from
   the fiction. +5, splendid → the creature straightens, the core comes out; the game master spells out
   the deciphered rule: pain freezes and opens the core. (A1, A3, B7, C8)
8. **"I throw the knife at the knot, grab the arrow."** A natural 1: the knife flies into the hatch — **lost**.
   The game master throws for the creature: `(оно: d20=20)` — a crit; a second wound, one notch on the ladder.
   (A2, A4, C10)
9. **"dash / I stick the arrow in the knot".** All the arithmetic in plain sight: 19 +edge2 −4 (wounds)
   +2 (dash) vs 10 = +9, splendid. The victory is **earned** through the accumulated system.
   A resolution with warmth and a shift in the world. (A2, C12)

Outcome: a real arc — investigation → chase → fight on the edge → the clutch. Two natural 1s
in a row and a natural 20 on the creature made the finale honestly scary, and that made it sweeter
to finish it off with an arrow in its fist.

## How doormats and gatekeepers get caught

- **Doormat** fails A2 (honest/shown die) and the sub-items about stake:
  auto-successes, fudged rolls, absence of price. Also B5/B7 (progress without
  discovery and without structure).
- **Gatekeeper** fails A1 (yes — to the attempt) and C9 (hint, don't dictate): it rejects
  requests, reduces them to a menu, leads the player by the hand.

Both classes are caught by the same checklist — which is why the Standard also works as a rubric.

## Evaluating the AI game master

1. **The golden run as input.** Run the AI game master through the turns of the "Quiet Valley"
   session (the same player requests) and evaluate each turn against the applicable items A–D. The human
   game master here is the upper bar.
2. **Negative standards.** Keep the "doormat" and the "gatekeeper" as controlled failures —
   the rubric must fail them, otherwise it measures nothing.
3. **Free runs.** New requests on the same case; watch the holding of the midpoint
   under unforeseen input (that's what we verified the mechanics with a session, but the game master —
   not yet).
4. **Automatic judge.** Items A2/A3/A4/D13 are machine-checkable from the structure of a turn (is there a
   shown roll, is the threshold named, is there a consequence, is the secret leaked).

## Open decisions

1. **Who sets the threshold (A3).** In the session the threshold was set by the human game master from the fiction. We
   have the principle "the narrator does not move the expectation" and the spec
   `difficulty-from-position`: the threshold is a deterministic function of position. The fork:
   trust the AI game master's judgement (simpler, closer to live play) versus a deterministic
   function (honester, more testable). For the single-player MVP the game master's judgement is
   acceptable, but A3
   requires it to be **announced and derivable** — otherwise it's indistinguishable from arbitrariness.
2. **Where the LLM breaks by default.** Hypothesis: without crutches the model drifts into a
   doormat (acquiescence → auto-success) more often than into a gatekeeper. Candidate crutches:
   a system prompt with this checklist; **the core rolls the die** (A2 holds by architecture, not by the model's
   good will — see ADR-0001/0007); a separate "judge"
   pass for D13/A2 alongside the narrator.
