# Knowledge of places instead of permission to enter. Design

Date: 2026-08-25
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0001-layered-world-trusted-core.md`
Builds on: `2026-08-21-core-mutation-api-design.md` (mutation boundary),
`2026-08-21-role-capabilities-design.md` (capability registry)

## 1. Occasion

A live run, three turns in a row:

```
Вы: Обращаюсь к Нильсу и спрашиваю как дойти до склада
— А, до склада? Прямо по настилу до второй тумбы, потом левее, где бухты
  лежат — там я и ночую, всё вижу, кто куда шастает.
Вы: Иду к складу
так не получится: Склад не значится среди мест, куда отсюда можно пройти
прямо сейчас.
```

The world said one thing, the mechanics said another. The reason lies in the data:
`n_warehouse` is adjacent to the quay, but it is locked by the unlock
`f_ledger_erasure`, which holds the ledger in the guild's office. The case
imposes an order — "first someone else's bookkeeping, then the body" — which for
a detective is inside out, and two mandatory facts (the furrow from the cord,
the guild seal) sit behind an unlock in the middle of the case.

But fixing it by editing a single line of JSON would be treating the symptom.
The real problem lies in the mechanics itself: **the node is locked by
permission, not by knowledge.** A player who was just told the way gets a
refusal, because the permission conveys a fact, not a conversation. As long as
the gate rests on permission, the characters' improvisation stays decoration:
whatever they tell, the world does not change because of it.

## 2. Solution

The movement gate moves from "permitted" to "known".

* You can go to any **known** place of the case. Adjacency stops being a wall:
  the settlement is small, there are legs. The graph stays for two things —
  the prose of the road and the answer to what the character is entitled to
  tell about.
* An unknown place is inaccessible not by prohibition, but by ignorance: it is
  not in the list of places, and there is nothing to say "I'm going there" about.
* `fact_unlocks` of kind `node` changes its meaning: not "permitted to enter",
  but "the place became known". The data of both cases already expresses this
  — the five entries read as "this fact opens this place", and there is no need
  to rewrite them.
* A character who tells the road makes the place known — through the mutation
  boundary (`ProposeMutation`), with a capability gate above the domain. The
  conversation becomes progress rather than decoration.

## 3. What makes a place known

Four paths, and all of them go through the core:

1. **The starting node.** The player stands in it.
2. **Declared by the author.** A new case field `start_places: []NodeID` — places
   the player knows from the briefing. For "Harbour" this is `n_warehouse`: the
   briefing names the warehouse in the first line, and the player cannot not
   know about it. The field is explicit, and not derived from the briefing
   text: the link between prose and node cannot be machine-readable, and a
   guess by substring is a second parser.
3. **Opened by a fact.** `fact_unlocks` of kind `node`, the new meaning. The five
   existing entries ("Harbour" — one, "Forte Merlo" — four) keep working:
   learned about the night noise — learned about Zheber's office.
4. **Told by a character.** The actor declares it with a response field, the core
   checks and records it (see §5).

Visiting is not a separate path: you cannot get to a place without knowing it,
  and therefore a visited place is always known. `Game.visited` stays what it
  was — a memory for intuition.

## 4. Store: a separate table, not party_knowledge

`known_places`, key `(PartyID, CaseID, NodeID)`. The shape is for the future
Postgres, like all the other store tables.

Separate from `party_knowledge` **constructively**, not by taste. The mutation
API design declares as an invariant: no untrusted kind touches the case facts,
`party_knowledge`, tokens or truth. Place knowledge neither violates nor
weakens this invariant: a place is public geography, it proves nothing, opens
no tokens and is not part of the indictment speech. Keeping it in the facts
table would mean erasing this difference and opening the door to the clues for
the untrusted layer. This is what the test checks.

## 5. The MutPlaceKnown mutation

A new kind in the closed set, the untrusted path:

* `MutPlaceKnown` — `Target` is a node, `Text` is not used.
* The `ProposePlaceKnown` capability in the capability registry. It gets the
  **actor** role — and this is a deliberate extension: so far the actor's
  `Proposes` was empty, with the recorded rationale "his output is speech and
  needs". The rationale stays true for case facts and the world; telling the
  road is not the same thing as deciding something about the world. The kind is
  narrow, the invariant is strict, you cannot invent a place: the set of nodes
  is closed by the case.
* The actor declares it with the response field `told_place`, enumerating
  **places adjacent to the current node**. A schema, not text parsing: guessing
  from a reply whether the character mentioned the warehouse means introducing a
  second unreliable parser.

The invariant gate in the core:

* the node exists in the case;
* the node is **adjacent to the current one**. You can tell about where the
  road leads from here — "straight along the decking to the second bollard". You
  cannot jump half a map with one line, and scouting stays an occupation;
* a repeat is idempotent: an already known place is returned as applied;
* everything else — a refusal with a reason, like with the other untrusted
  kinds.

The capability gate above the domain (package `propose`) checks the role's
permission before calling the core. The order is the previous one: capability,
then invariant.

## 6. Movement

`move_zone` checks knownness instead of adjacency. A refusal on an unknown place
stays a refusal of the core and, like all refusals, does not hint at how to
open it.

The "where can I go" list becomes the list of **known places of the case** minus
the place the player stands at — instead of the list of adjacent nodes. This
changes both the presentation and the enumeration of nodes in the parser prompt
(`SceneHint.Reachable`): the player and the model see the same set, and a second
source of truth about what is available does not appear.

Distance is not distinguished by time for now: a longer path costs the same as
a neighbouring one. Deliberately — distance is a new mechanic, and there is no
need for it yet.

## 7. Searching for something specific

The rule "named it — knows it" already works in the core: `validate` refuses on
a topic the party does not know, and it does so for any verb. What is missing
is expressiveness — the parser sets the topic only for `question` and
`cross_reference`, so "search for the cord on the body" is not expressible in
free text at all.

`examine` and `search` get the topic in parsing. The knowledge gate fires on
its own, no new checks in the core are needed.

A general inspection without a named topic stays as it is and yields whatever
is found: it rests on the invariant of blind passability — the case is closed by
a player who does not know the identifiers of facts.

## 8. Invariants

1. A place is known or unknown; there is no third state, and "permitted"
   disappears as a concept. `nodeLocked` goes away with it.
2. Place knowledge lives separately from `party_knowledge`. The untrusted path
   to the case facts, tokens and truth stays closed.
3. Only the core makes a place known — through `Apply` or `ProposeMutation`.
   There is no third door, and the existing boundary test guards it.
4. A character makes known only a place adjacent to the current node.
5. One list of what is available for the whole game: the presentation and the
   parser prompt read the same set.
6. Both cases stay solvable: the `mandatory` path to each fact is intact, "40
   seed out of 40" are green.

## 9. Cost and boundaries

**Touched:** `store` (table), `core` (mutation kind, validator, movement,
knownness instead of `nodeLocked`), `propose` (capability), `llm` (registry),
`actor` (response field, prompt), `intent` (enumeration of what is available,
topic for `examine`/`search`), `cli` (list of places), `cases` (field
`start_places`, validator), `e2e/reachability_test.go` (guards reachability
through unlocks — rewrite it under knowledge).

**Case data:** "Harbour" — one `start_places` line. "Forte Merlo" — no changes:
its four node unlocks work in the new sense as they did. Check separately: in
"Forte Merlo" all the progression hangs on these unlocks, and solvability must
be confirmed, not assumed.

**Intentionally not:** distance and travel time; guarded places, where you know
the road but are not let in (this mechanic was discussed and deferred — now it
was the permission that played its role, and bringing it back together with
knowledge would mean keeping two gates); marking "which NPC will tell about
which places" (adjacency replaces it without new data); place knowledge between
parties in a shared world.

## 10. Open question for the data of "Harbour"

The unlock `f_ledger_erasure → n_warehouse` after the change of meaning means
"the ledger tells about the warehouse". The warehouse is known from the start
(§3.2), that is, the entry becomes meaningless, but harmless. Delete it or keep
it — a decision of the case author, not of the engine; the plan will propose to
delete it and will call this a separate step.
