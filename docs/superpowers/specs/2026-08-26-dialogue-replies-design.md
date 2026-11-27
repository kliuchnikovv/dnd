# Reply Options in a Conversation. Design

Date: 2026-08-26
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0003-threat-model-free-dialogue.md` (action item №1 —
non-blocking grounding; №3 — leak-safe set of prompts)
Builds on: `2026-08-21-free-dialogue-nonblocking-design.md` (the set of
affordances and the selection panel), `2026-08-21-core-mutation-api-design.md`
(the mutation boundary), `2026-08-21-role-capabilities-design.md` (the
capabilities registry)

## 1. Occasion

The set of options shows what you can **do**, and says nothing about what you
can **say**. In a conversation this is visible immediately: the player spoke to
the watchman and got a list of examining barrels and going to the forge.
Conversation is half of the detective work, and it is not in the list.

A second occasion turned up in the very core. The test
`TestRefusedProbesCountAsBeingStuck` stores a record of a live playtest: the
agent produced **dozens** of refusals "nobody will tell about this here", and
the hunch did not fire once in three runs. The wall was not removed then — they
learned to count refusals as a sign of "stuck". This is the same dead end the
previous work was chosen out of, only in social moves.

Two things turned out to be one: while it is impossible to ask a person about
something they do not know, a reply with a topic is either impossible or it
reveals who knows what.

## 2. Decision

Four linked things:

* **The core stops refusing a question.** "This person has no such holder" —
  not a refusal, but an ordinary move: they simply do not know. Protection
  against guessing stays separate.
* **The set in a conversation — replies.** Three replies and one exit; the
  composition is deterministic and is built from the read-scope and the party's
  own memory.
* **The words are given by the Master**, the set is chosen by the code. The
  wording goes into the audit, not into the truth of the replay.
* **Replies are printed in quotation marks**, actions are not.

## 3. The core stops refusing a question

`validate` refuses right now in two cases, and they have to be separated.

**Stays:** the party does not know the topic. This is protection against
guessing, and it is needed: the structured input `question e_bern f_secret`
must be rejected, and the enumeration of the schema for free text is built from
`party_knowledge` and gives no unknown topic. The exception is as before — a
`mandatory` holder gives the fact regardless of whether the party knew of its
existence.

**Goes:** this person has no such holder. Asking a witness about something they
did not see — a normal conversational move, not an impossible action.

**The roll stays.** The absence of a roll would brand the unknowing — the same
logic by which examining an inert detail rolls a die on a par with a real
target (a camouflage invariant). The price of failure is as before: an
unsuccessful interrogation costs the same, whether the interlocutor knows or
not.

The text for this has already been written. The common key `question` in both
cases says exactly what is needed: "The interlocutor answers eagerly and not
about the case — that is how people talk when they have nothing to say." The
refusal all this time covered the prose written for it.

The hunch benefits from the change: an interrogation without a find is already
counted as a wasted move, and a stuck player is seen more honestly than through
a refusal counter. `TestRefusedProbesCountAsBeingStuck` stays — on a different
refusal (the target is not here).

## 4. The composition of the set in a conversation

The conversation goes if `spokenTo` is named and that person is at the node.
Then the first three slots are replies, the fourth is the exit.

Candidates in order of priority; the first three suitable ones are taken:

1. **Interrogate about a topic.** The topic is the fact with the lowest
   corroboration (`Knowledge.Confidence`), ties broken by `FactID`. The rule
   is not arbitrary: a detective going around witnesses in search of a second
   source for a shaky clue is doing exactly this, and it is computed entirely
   from `party_knowledge`, without the holders graph. It also rotates by
   itself — you confirmed one, another became the weakest. Zero known topics →
   an open question without a topic.
2. **Present.** If the party carries an item and **this person** has not been
   shown it yet (`Dossiers.Presented`). The action's own memory, not case
   data.
3. **Ask about the world** (`ask_about`). Always legal, reveals nothing about
   the case, and it is that reply with which you keep a conversation going when
   there is nothing to ask about the case.
4. **Press** (`threaten_verbally`), if the first three did not make up three.

Fewer than three suitable ones — fewer than three lines. There is nothing to
pad the set with for the sake of a round count: an option invented to fill a
slot lies just as much as one rejected by the core.

The fourth slot is the exit: examine a detail of the node, and if there are no
details — go to a known place. Examination goes before the move because it
leaves the player in place: leaving the conversation is not obliged to be
leaving the scene. There is no exit at all only if there are neither details
nor known places; then there are three lines.

The exit is last and is not displaced by replies: there must be a way out of
the conversation with one press, not only with words.

Outside a conversation the set is as before (§4 of the previous spec).

## 5. Leak-safety

The generator still does not read the holders graph. After §3 this is no longer
tidiness but a consequence: since anyone can be asked, the presence of an
option tells nothing.

The other two fields possess the same property constructively: the topic is
taken from `party_knowledge` (the party knows it), the item — from what is
carried, and the presentation is filtered by the action's own memory.

## 6. The words

A new role `llm.RoleOptions`:

* `Reads: {scene_public, party_knowledge, carried_items}`;
* `Proposes:` empty. From this `RequiresStrictOutput` derives that a strict
  provider is not needed: the role brings nothing to the state, and a bad parse
  costs a pale line, not canon;
* the cheap tier: the wording of four lines is not the kind of work you pay
  the main model for.

One call per turn and **only when the set has changed**; the key is the intents
themselves. The set often repeats from turn to turn, and a repeat must not be
paid for.

**The application rule:** the words are applied only if there are exactly as
many of them as there are options. No match — the whole set is printed with the
code words. Partial application is the worst of the refusals: a line slides
onto a neighbouring intent, and the player who chose "thank" threatens.

A failure, the spending cap, disabled models — the same thing: the code words.
The game without models has to work as it worked.

The wording goes into the audit and does not go into the command log. The
choice travels by number through the same `Feed`, so the truth of the replay
does not change at all.

## 7. UX

Replies are printed in quotation marks, actions are not: the player must see
where he speaks and where he acts.

```
Что можно:
  1. «А где вы были в ту ночь?»
  2. «Взгляните — предписание магистрата.»
  3. «Как тут вообще живут, в такую-то воду?»
  4. осмотреть Штабель бочек [расследование]
  или напиши своими словами
```

The panel and the arrow-key selection do not change: they work with any set.

One consequence is named out loud. `TestAffordanceLinesAreNotMistakenForSpeech`
requires that not a single line of the list be parsed as speech — otherwise an
option retyped by the player would travel into `say`. For replies in quotation
marks this is no longer true, and that is right: for a reply the words **are**
what the player would have said, and a phrase that went into `say` is a
consistent outcome, not a breakage. The test narrows to action lines, where the
former reasoning still holds.

## 8. Invariants

1. The set is deterministic from the state; `(seed, script)` does not break.
2. Not a single option is rejected by the core: the menu does not lie.
3. The set does not read the holders graph and names nothing outside the
   read-scope.
4. The words are applied wholly or not at all.
5. The wording — into the audit, the intent — into the command log.
6. The domain boundary is intact; `e2e/architecture_test.go` and
   `e2e/border_test.go` are green.

## 9. What verifies it

In the core: the composition of the set is deterministic; an option with a
topic appears regardless of whether the interlocutor holds the fact (leak test,
unexecutable until §3); the exit is always in the set when there is somewhere
to go out to; a question without a holder is not a refusal, but the roll
happens and takes the price of failure.

In e2e: over two hundred random turns on both cases not a single option is
rejected and not a single one named what the player does not see.

A caveat without which the test would be falsely green: `Check` does not cover
all refusals. Presentation refusals live in `Apply` (`present` checks the item
and the addressee already inside the turn), so the invariant "the menu does not
lie" is verified by executing the turn, not by a single `Check`.

In `llm`: the new role has a capability, it is routed and it lands in the
report — the last is already guarded by `TestReportCoversEveryRoutedRole`.

In `cli`/`master`: the words are applied only on an exact match of the count;
on a failure the code words are printed; the wording lands in the audit and
does not land in the command log.

## 10. Boundaries

**Present:** the removal of the refusal on a question, the set of replies in a
conversation, the voicing role with the cheap tier and the "all or nothing"
rule, quotation marks on replies.

**Intentionally absent:** the other social verbs in the set (`persuade`,
`intimidate`, `command`, `thank`) — available as free text; choosing a topic by
freshness (`party_knowledge` does not store the time it was learned); rotation
of the set outside a conversation; the consistency guard and the injection
classifier (their own items in ADR-0003).
