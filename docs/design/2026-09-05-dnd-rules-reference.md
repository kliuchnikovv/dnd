# D&D rules as a reference for the DND prototype

**Date:** 2026-09-05
**Status:** a living reference — we check against it on every mechanics decision
**Why:** don't reinvent the wheel. D&D 5e (and its open part — the SRD) has already solved
almost all the questions we approach by feel: how to roll, what DC, what to
do with a failure, how to avoid spamming a check, how to notice something hidden. Our
task is not to invent our own system, but to **port a ready-made mechanic to a
computer**, stepping away deliberately and only where the text-based AI format requires
it. This document is a mapping table: D&D rule → what we have now →
what we port.

Sources (open, legally clean) — at the end. Everything rule-specific
is marked with an SRD reference; guidebook material from the DMG (not part of the SRD) is marked `[DMG]`
and paraphrased.

---

## 0. How to read the tables

Columns: **D&D** (what the rule says) · **Ours** (the current prototype core) ·
**Port** (adopt — take as is; adapt — take, but simplify; skip — not needed for now) + priority P0/P1/P2.

---

## 1. The core of the roll: d20 + modifier against DC

**D&D.** "Roll a d20 and add the relevant ability modifier… compare the total to
the DC." Success is total ≥ DC. ([SRD: Ability Checks])

**Ours.** Exactly this: `roll(mod, dc)` in `core.go`, an honest `d20 = rng.Intn(20)+1`,
`total = d20 + mod`, `margin = total - dc`. The die is in the core, the game master never touches it.

**Port.** adopt — already done. Matches one-to-one. **P0 (done).**

---

## 2. The difficulty scale (DC)

**D&D.** A single table ([SRD: Ability Checks]):

| Task | DC |
|---|---|
| Very easy | 5 |
| Easy | 10 |
| Medium | 15 |
| Hard | 20 |
| Very hard | 25 |
| Nearly impossible | 30 |

**Ours.** The judge returns a band → DC: trivial 8 · easy 10 · medium 14 · hard 18 ·
extreme 22 (`dcFromBand` in `judge.go`).

**Port.** adapt → **bring it in line with the canonical scale.** Our numbers are too low and
slip. Proposed: trivial→5, easy→10, medium→15, hard→20, very_hard→25,
impossible→30. This is not cosmetics: with a passive threshold of 10+Edge (see §5) medium=15
means that an average character (Edge=+2 → passive 12) passively
**does not get** a medium task, but gets it with an active roll — exactly the stratification "guaranteed
versus risky" that we want. **P1.**

---

## 3. Abilities and modifiers

**D&D.** Six abilities: Strength, Dexterity, Constitution, Intelligence,
Wisdom, Charisma. Modifier = table ([SRD: Ability Scores]): 10–11 → +0,
12–13 → +1, 14–15 → +2, 16–17 → +3, 18–19 → +4, every +2 points → +1 mod.
Formula: `mod = floor((score - 10) / 2)`.

**Ours.** Two axes: `Edge` (dexterity/attention) and `Body` (strength/endurance), straight
as modifiers (Edge=2, Body=0), without "ability points".

**Port.** adapt — our simplification is deliberate and sufficient for a one-shot, but the
mapping is worth pinning down so the generator speaks the language of D&D:

| D&D | Ours |
|---|---|
| Dexterity, Wisdom (Perception/Insight) | **Edge** |
| Strength, Constitution | **Body** |
| Intelligence, Charisma | not yet (see §4, §11) |

Keeping Edge/Body as **modifiers** (−5…+5), rather than points, is right; ability
points aren't needed for us while there's no character growth. **P2** (the mapping is
documentary; no need to expand the axes yet).

---

## 4. Skills → our intents

**D&D.** A skill is tied to an ability ([SRD: Ability Scores]). The key ones for us:

| Skill | Ability | What for |
|---|---|---|
| Perception | Wis | "spot, hear, otherwise detect the presence of something" — notice/hear |
| Investigation | Int | "look around for clues and make deductions" — search, deduce from clues |
| Insight | Wis | "determine the true intentions of a creature… searching out a lie" — see through a lie |
| Stealth | Dex | hide |
| Athletics | Str | climb, pull, hold on |
| Persuasion/Deception/Intimidation | Cha | social stuff |

**Ours.** The judge gives `kind`: look/listen/search/move_on/move_off/call/interact/recall.

**Port.** adapt — the correspondence is almost already there, it's worth separating two things that
D&D distinguishes and we mix up:

- look/listen = **Perception (Wis/Edge)** — notice. ✔ present.
- search = formally **Investigation (Int)** — "search and deduce". For us
  search goes on the same Edge and acts as perception. For a one-shot that's fine, but note it: searching is
  Int work with clues, not the same as "hearing".
- move_on/move_off/climb = **Athletics (Str/Body)**. ✔ present (`attemptClimb` in the body).
- call = currently a stub. Real social play is **Cha**; seeing through the guest's lie
  is **Insight (Wis)**. See §11: "The Guest" is begging for an Insight contest.

**P1** for separating the look↔search semantics in the judge; **P2** for the Cha/Insight axes.

---

## 5. Passive checks (we just adopted them)

**D&D.** "A passive check is… 10 + all modifiers that normally apply to the check.
If the character has advantage on the check, add 5. For disadvantage, subtract 5."
Passive Perception is the standard way for the DM to decide whether a character notices something hidden,
**without a roll and without spam** ([SRD: Ability Checks]).

**Ours.** Exactly this: `passiveScore = 10 + Edge`; a tier is marked `Passive:
<threshold>`, on inspection it opens deterministically, if `passiveScore ≥ threshold` —
without a die, without a natural 1, without a lock. The key tell is guaranteed by inspection; deeper
flavour stays active (via the roll).

**Port.** adopt — **done** (commit `5e913e5`). A direct port of passive
perception. Matches the formula. Left to do: bring the thresholds in line with the canonical DC
(§2) and add ±5 for advantage/disadvantage (§6). **P0 (done)** + a tail in §6.

---

## 6. Advantage / Disadvantage — the missing situational lever

**D&D.** "Roll a second d20… use the higher [advantage] / lower [disadvantage]."
It does not stack (many sources = still just one extra d20); advantage+disadvantage
cancel each other out, you roll one. On passive — ±5. ([SRD: Ability Scores])

**Ours.** None. The situation (fog, darkness, a growling dog nearby hints) is
something the judge is forced to express as a **DC shift** — which muddies the scale and confuses `reason`.

**Port.** adopt → **add it as the primary way to account for circumstances.**
This is D&D's key idea: the difficulty of a task (DC) — comes from the task, while interference/aid from
the environment goes through advantage/disadvantage, **not** through twisting the DC. It lands on us
cleanly: `roll` can roll 2d20 and take the higher/lower; on the passive threshold — ±5.
The judge then returns `{kind, dc_by_task, adv|disadv|none}` — the DC is clean, while "fog" and
"darkness" move into disadvantage. **P1 — important, it fixes muddled `reason` and
gives an honest scale.**

---

## 7. When to roll at all

**D&D `[DMG]`.** A die — only when the outcome is **not predetermined** and a failure has a
**consequence**. If failure is impossible or threatens nothing and there's time — don't
roll: the character either simply copes, or tries until they do (see §9).
("The Role of Dice", DMG — not in the SRD, paraphrase.)

**Ours.** We roll almost always when the action is "checkable". Because of this — absurdity
like "roll a die on the inventory" (already cured by `recall` without a roll) and "roll
perception where a miss costs nothing".

**Port.** adopt-the-principle → **a rule of the judge: no stake — no roll.** Formally:
if an aspect has only passive tells and no danger zone/timer — don't roll, hand out the
passive. We already arrived at this (§5), it's worth lifting into an explicit rule in the judge's
prompt: "assess not only the difficulty but also WHETHER THERE IS A PRICE FOR FAILURE; no price —
kind=recall/passive, no DC". **P1.**

---

## 8. Failure = fail-forward (in RAW, not a house rule!)

**D&D.** Verbatim: failure is "no progress toward the objective **or** makes
progress combined with a setback determined by the GM". That is, "failed → nothing
happens" is an **impoverished** reading of the rule; the canon already includes "you advanced,
but with a complication". ([SRD: Ability Checks])

**Ours.** In dangerous scenarios — yes (stepped off the gully → you sink deeper; didn't get out →
deeper; a natural 1 → you slip). In safe ones — failure is often "nothing", which is now
softened by the passive floor (§5).

**Port.** adopt — the direction is right, keep it as a principle: **every failure has
either a price or a passive floor.** "Nothing happened" is a forbidden outcome
(it breaks both D&D and our pacing). **P1 — carry it through into adjudication.**

---

## 9. Repeating a check: Take 10 / Take 20

**D&D (3.5 SRD — in 5e the principle stays in the DM's hands).**
- **Take 10:** "not in immediate danger or distracted" → treat it as a 10.
  (Our passive 10+mod is literally an institutionalized Take 10.)
- **Take 20:** "plenty of time, no threats or distractions, no penalties for
  failure" → treat it as a 20, **because you keep trying until you succeed**;
  "takes 20 times as long". ([d20 SRD / PF: Taking 10 and 20])

**The meaning for us.** This is a direct answer to our argument about locks. The rule says:
a costless check without a timer **will pass anyway** on a repeat — the only
question is time. So:
- "locking a failure forever" is **against** D&D (Take 20 would say "it'll work out in the end");
- the honest model is — **a repeat is open, the price = time**.

**Ours (commit `5e913e5`).** Success locks an aspect (you can't dig deeper without the situation
changing). A failure **does not** lock — you can come back later. In timer scenarios (hold)
a repeat eats a turn = self-costing (our "Take 20 via time"). In timer-less scenarios —
a repeat gives only the base (a crit tier still comes from one good roll).

**Port.** adopt — **done**, exactly in the spirit of Take 10/20. Tail: if we ever want to
close the fishing hole in timer-less scenarios — introduce an explicit "price of time" (an ambient-
pressure tick per repeat), like Take 20's 20×time. **P0 (done)** + optional P2.

---

## 10. Natural 1 / natural 20 on ability checks

**D&D.** RAW: natural 1s and 20s are special **only for attacks and death saving
throws**, and on **ability checks — no**. A critical success/failure on a skill check is a
popular house rule, but not a rule. (Widely known; the SRD has no special rules for
checks — only for attack rolls / death saves.)

**Ours.** `maybeFumble`: a natural 1 in a dangerous scene drops you into the swamp. This is a **deliberate
house rule**, a deviation from RAW.

**Port.** decide — not a "bug", but mark it as a deviation. It gives weight to failure
(our goal from §8), but the D&D-way to achieve the same effect is **fail-forward by
margin** (a strong miss → setback), not the magic of the number 1. Option: replace
"a natural 1 bites" with "margin ≤ −5 (or −10) → setback" — then the price of failure scales
and isn't tied to superstition. **P1 — decide: keep the house rule or switch to margin.**

---

## 11. Contests (opposed checks) — "hidden" and "lies"

**D&D.** Not everything is against a fixed DC. A **contest** — both sides roll, the higher
total wins ([SRD: Ability Checks]). Two of our cases point straight here:
- **A hidden creature / hiding:** the creature's Dexterity (Stealth) **against the player's passive
  Perception** — this is how the DM decides whether the threat is noticed.
- **The guest's lie / true nature:** the player's Insight (Wis) **against the creature's Deception (Cha)
  — see through it.

**Ours.** We model this with gated tiers: the "truth" sits behind a check/
passive. In essence we already have a contest, but a one-sided one — there is only the player's
threshold, the creature has no "Deception DC".

**Port.** adapt → give the deceiving object **its own concealment class**: the truth-tier
opens if `passivePerception/Insight of the player ≥ DeceptionDC of the creature`. This is the
same `Passive: threshold` of ours, but meaningful as "the difficulty of the creature's deception", and it
can be set by the generator. A dynamic pressure counter (our future hold engine,
§13) is, in essence, a contest that grows over time: the longer you stand, the higher your effective Insight. **P2 — a beautiful unification, but after the MVP.**

---

## 12. Degrees of success / success with a price

**D&D.** RAW degrees (as in PbtA 6−/7−9/10+) don't exist in the core, but fail-forward (§8) and
DMG guidance "success at a cost" give the same thing: margin → how cleanly it came out. `[DMG]`

**Ours.** `depthFromMargin`: <0 nothing · 0–4 one tier · ≥5 deeper. This is our
home-made ladder of degrees, and it's a good one — bandwidth = margin.

**Port.** keep — matches the spirit of "success at a cost". It might be worth tying the
thresholds to the canonical DC gap (for example ≥10 over DC → crit tier). **P2.**

---

## 13. What D&D covers that we don't touch yet (a deliberate skip for the MVP)

We don't drag this into the one-shot, but we know it exists and where it will slot in:

- **HP / damage / death saves.** Our scenes are binary (crossed/sank,
  held out/let in), without a health bar. When clashes appear — take death saves
  and HP as is.
- **Initiative and round-based combat.** A whole sub-layer of the SRD; not needed for our
  puzzle scenes. It'll come with the combat.
- **Conditions** (frightened, grappled, restrained…). "It grabbed you up to the elbow" —
  is effectively `restrained`; later we can call things by their names.
- **Exhaustion** (levels of exhaustion). A natural model for a long hold/journey.
- **Spells, rests (short/long rest), inspiration.** Outside the MVP.

**Port.** skip for now, but each item is a ready-made mechanic for the future. The gameplay
will determine the order of hooking them up, not this document.

---

## Summary: what to port into the core (by priority)

- **P0 — done** (commit `5e913e5`): the d20 core (§1), passive 10+mod (§5),
  lock-on-success / Take-20 spirit (§9).
- **P1 — done** (commit `8d3fdf3`):
  1. ✅ The canonical DC scale 5/10/15/20/25/30 (§2); `climbDC` and the keyword reserve were brought up.
  2. ✅ **Advantage/Disadvantage** — the judge returns `vantage` as a separate field,
     `rollMode` rolls 2d20, ±5 on passive (§6).
  3. ✅ The judge rule "no price for failure — no roll" in the prompt (§7).
  4. ✅ Separation of look/listen (Perception) ↔ search (Investigation) in the kind definitions
     of the judge (§4). *The Int axis doesn't exist yet — search still rolls Edge (a tail in P2).*
  5. ✅ Natural-1 house rule → fail-forward by margin: `margin ≤ -10` in a dangerous scene
     drops you into the swamp (§10).
- **P2 — after the MVP:** the Cha/Insight axes and the deception contest — the creature's own Deception-DC
  (§4, §11); the repeat price tick in timer-less scenarios (§9); success degree thresholds
  from the DC gap (§12); fitting the passive thresholds to the canonical scale, if on live runs the
  key tells turn out too easy/hard (§2, §5).

The general principle it all comes down to: **the DC — from the task; circumstances — through
advantage/disadvantage; noticeability — through passive; failure — through fail-forward;
a repeat — through the price of time.** These are five ready-made D&D bricks for exactly those holes
we were patching by hand.

---

## Sources

- [SRD: Ability Checks] — d20 + mod vs DC, the DC table, contests, passive checks,
  group checks, the definition of failure: https://5thsrd.org/rules/abilities/ability_checks/
- [SRD: Ability Scores] — the modifier table, the list of skills by abilities,
  advantage/disadvantage, Perception/Investigation/Insight: https://www.5esrd.com/using-ability-scores/
- [d20 SRD / PF: Taking 10 and 20] — Take 10 / Take 20, repeats and the price of time:
  https://roll20.net/compendium/pathfinder/Taking%2010%20and%20Taking%2020
- The full SRD 5.1 (primary source, CC-BY-4.0) — Wizards' official publication:
  https://dnd.wizards.com/resources/systems-reference-document
- `[DMG]` — "The Role of Dice" / "success at a cost": Dungeon Master's Guide,
  "Using Ability Scores" (not part of the SRD; paraphrased from memory, check against the book).

> A note on the nature of the sources: 5thsrd.org and 5esrd.com are transcriptions of the open
> System Reference Document (Creative Commons), not pirated PHB copies. For exact
> wording, the primary source is Wizards' official SRD PDF (link above). The DMG
> guide (when to roll, success at a cost) is not part of the SRD — these items are marked `[DMG]`
> and require checking against the book itself if we quote them verbatim.
