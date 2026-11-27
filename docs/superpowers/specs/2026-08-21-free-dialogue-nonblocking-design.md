# Free Dialogue and Non-Blocking Exploration. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0003-threat-model-free-dialogue.md` (action items №1, №3)

## 1. Occasion

A live run showed the pain: the parser rejects non-vocabulary input —
`GameInterpreter` on `unsupported` returns "that won't work: …". This is exactly
"exploration gets cut off at the root". We want Divinity/BG: free input plus a
pair of hint-variants, and any attempt **lands in fiction**, not in a refusal.

## 2. Decision

Two related things, one surface:

- **The parser stops blocking.** Instead of `intent | clarify | unsupported`
  the outcome becomes "always land somewhere": a mechanical action → the core;
  speech/social → the actor; **an incomprehensible attempt → a "free attempt"**
  (the Master describes a response from the scene/canon, the canon does not
  change). The `unsupported` dead end is removed; `clarify` remains only as a
  clarification **in character**, also without a refusal.
- **Affordances.** Every turn the trusted layer gives 2–4 hint-variants from the
  read-scope of the canon; free text is equal and always available.

## 3. Free attempt (the core of non-blocking)

Any input that does not fit a verb and is not speech to an NPC becomes a
**free attempt** — an attempt to explore without a declared mechanic.

The route of an attempt, in order:

1. **Does it match the authored?** The core checks: does the attempt concern a
   target/gate in the scene (prop, holder, item). If yes — it is an ordinary
   turn, resolved by the core (dice, gate, threshold-from-position), the canon
   changes **through a validated path**. That way authored content is reachable
   with free text too, not only by command.
2. **Otherwise — pure narration.** The Master describes a response from the
   scene and the canon (looked at, poked, sniffed — texture, maybe a
   clarification in character). **The canon does not change.** This is ambient
   along the ADR-0003 edge: free in form, safe in consequence.

The worst outcome of an attempt is "you try, nothing comes of it" in fiction.
There is no dead end.

## 4. Affordances (Divinity hints)

The **set** is generated deterministically from the state (no LLM is needed for
the set — and this makes it leak-safe and reproducible):

- present NPCs → "talk to …";
- known topics (`party_knowledge`) → "ask about …";
- targets in the scene (props/entities) → "examine/search …";
- reachable nodes → "go to …";
- carryable items, to the place → "present …";
- where there is a gate with a check — **an option with a check tag**
  (`[Persuasion]`, `[Stealth]`): verb class + threshold-from-position, the
  core rolls.

The **wording** of the options can optionally be enlivened by the actor/Master,
but the **set** and its safety come from the read-scope (scene + `party_knowledge`
+ inventory), not from the truth of the case. A variant leading to a solution
does not get into the set by-construction.

Free input is always at hand and equal: affordances are accelerators and a way
to show the player what is even appropriate, not a closed menu.

## 5. UX in the console

Every turn is printed: the response of the Master/scene → a numbered list of
2–4 affordances → an invitation to free input. The player enters a number
**or** free text; both go through the single application path (the number is
unfolded into the same intent/attempt). The fullscreen `tui` is an optional
render of the same model.

## 6. Invariants

1. **We do not block.** There is no dead-end outcome; any input lands in
   fiction (an action, a line, a free attempt or a clarification in character).
2. **An attempt does not touch the canon**, except through a validated path of
   the core (it matched the authored → ordinary resolution). A pure attempt is
   narration only.
3. **Affordances are leak-safe:** the set is from the read-scope, never from
   `truth`.
4. **The set of affordances is deterministic** from the state: `(seed, script)`
   does not break; the wording (if enlivened by an LLM) goes into the audit,
   not into the truth of the replay.
5. **Domain boundary.** The set of affordances and the route of an attempt to
   the authored are in `core`/`cli`; the narration of an attempt is above the
   domain. `architecture_test` is green.

## 7. Boundaries

Present: a non-blocking parser with a "free attempt", the route of an attempt to
authored content through the core, a deterministic leak-safe affordance
generator with check tags, the console UX (number or free text).

Intentionally absent (other items of ADR-0003): the state-based consistency
guard (anti-gaslight) and the injection classifier — separate specs; enlivening
the affordance wording by an LLM — an optional upper layer; the fullscreen TUI
render.

**Three deviations from the first edition of the design**, all three about
leakage:

* **The threshold-from-position is not printed in an affordance — only the check
  class.** The number is taken from `store.Gate.Threshold` of the fact's
  holder, that is, from the case data. Printing it means marking which targets
  have an authored gate: the same "decision map" that `Survey` forbids and
  that the camouflage invariant holds (no fewer props in a node than holders).
  The verb class is derived from the `core.Verbs` registry and is not a leak.
* **Carryable items are not part of the route of an attempt to the authored.**
  The core validation requires a target in the node, and `present` needs an
  addressee — guessing the addressee from the text of the attempt means
  introducing a second parser. Presentation is covered by an affordance.
* **The question in the set is open, without a topic.** The core accepts a topic
  in a question only where the target holds that fact: the variant "ask Bern
  about the cord" would appear exactly where Bern knows about the cord, and its
  very appearance would give away authored content. The alternative — to offer a
  move that the core rejects, that is, to lie to the menu. An open question is
  always legitimate, and the person will tell what they are willing to tell;
  known topics remain available by words and by command.
