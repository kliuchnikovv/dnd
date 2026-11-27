# Dialogue Actor and Master as World Authority. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed at the brief, ready for the implementation plan
Predecessors: `2026-08-18-m1a-console-detective-design.md`

## 1. Why, and what changes

M1a proved that a text investigation feels like a game. But the LLM layer on top
of it does not play it out: the actor is one-shot (each `Line()` is independent),
locked into a closed set of moves, and its line is rejected at the slightest
doubt in favour of a bureaucratic stub. The player sees not a character, but a
`template()`: `— Тут я вам не помогу`, `— Есть тут одна вещь, но это долгий разговор`.

Three causes of the woodenness, all three of them removed by this design:

1. **No memory.** The actor does not remember that the player introduced itself
   a turn earlier. "Holding context" for a one-shot call is impossible in
   principle.
2. **The form is constrained, not the content.** The closed set of moves limits
   *how* to speak. A living conversation has to be limited differently — by
   *what can be asserted about the case*.
3. **The Guard cuts the paint.** "An invention is any new fact about the world,
   even a small one" rejects "спину сорвал" just the same as a fabricated farmer
   Olsen. A rejected line falls back to the stub.

The reversal: **the actor becomes a dialogue agent with memory, but loses the
right to expand the world. Only the Master expands the world. The actor asks
the Master for data.**

## 2. Three kinds of content and who authors them

The one invariant the game rests on: the characters do not give away the
solution, and the case is solvable by-design, not by the luck of the dice. It
survives because the content is divided into three classes with different
authors.

| Class | What it is | Author | How it reaches the line |
|---|---|---|---|
| **Case facts** | the riddle: who/how/when/why and the path to them | the case author | the `fact_holders` gate, only through `party_knowledge`; nobody improvises |
| **World bait** | voice, daily life, setting, weather, rumours about nothing | the case author | `voice`, `talks_about`, the case's setting bible |
| **World expansion** | an ambient detail absent from the bait | **only the Master**, on request | it gets canonicalised and remembered |

The actor authors nothing. It voices class 1 (by the whitelist), class 2 (the
bait) and class 3 (what the Master granted), plus its own conversation memory.
A case fact is never canonicalised by improvisation — only the author writes it.

## 3. The Master is the only authority over the canon

The Master (`RoleNarrator`, a role already declared in `llm/role.go`, connected
nowhere) gets two functions:

1. **Narrator.** Describes the scene and the outcome of a turn in prose instead
   of static `flavour` text and mechanical lines `[d20=… margin …]`. The case's
   bait is not replaced, it serves as the frame: the Master brings it to life
   without contradicting it.
2. **Authority over the world.** Answers the actor's request for data. Decides
   the ambient detail, **canonicalises** it (writes it into the world canon) and
   returns it to the actor. Ask a second time — the same thing comes back, not a
   new invention.

The Master does not see `cases.truth` — this is guaranteed by the type
(`MarshalJSON` → error), and nothing changes here. Containment lives on **one**
boundary: at the Master's output, not smeared across every line of the actor.
The Master is free to canonicalise daily life and the world, but is not free to
introduce content resembling the case (the suspect's name, a clue, an event
around the crime, a number). This is exactly what the guard checks — now there
is one guard, on one boundary.

## 4. The "actor asks the Master for data" protocol

A minimal tool-call, bounded in rounds. One turn of conversation:

```
1. Актёр(история, белый список, затравка, реплика игрока)
     → { line?, needs?: [ "о чём спрашивают, чего у меня нет" ] }
2. если needs пуст → line готова, показать.
3. если needs есть → Мастер(needs, канон мира, сцена)
     → { grants: [ {topic, answer, canon: true|false} ], refuse?: [...] }
   Мастер канонизирует answer (пишет в канон), если canon=true.
4. Актёр(та же история + grants) → { line }   // договаривает с данными
5. guard(line, белый список + канон + grants) → ok | repair
   при срабатывании — один переспрос «то же, но без Х», не заглушка.
```

The round is exactly one: `needs` of the second pass are ignored, the actor
finishes with what it was given. The per-turn call cap (`cap-turn`, currently 4)
already covers this: actor + master + actor + guard = 4.

The Master's refusal ("there is nothing about this in the world / this is the
case's territory") is a legitimate outcome: the actor then honestly deflects,
and this deflection is alive, because it has memory and daily life rather than
an empty wall.

## 5. The actor is a dialogue agent

- **System prompt in the voice of a person:** "You are Bern, the harbour
  watchman. You live here." Not "you voice an NPC". It does not leave the role.
- **Memory:** a running transcript per NPC, per-party, injected every turn. It
  remembers that the player introduced itself; it does not repeat what was said;
  it refers back to what was said earlier.
- **Knowledge — three sources, and only those:** the case whitelist
  (`party_knowledge` + its own secrets, which it is entitled to **hint at, but
  not disclose**), the bait, and `grants` from the Master. It does not know — it
  asks, it does not make things up.
- **The closed set of moves goes away** as the main mechanism. A thin structural
  hint may remain (the flag "I am hinting at a secret"), but it is not what
  holds the line together.

## 6. Storage

Memory and canon are new state. Both rest on the existing schema.

- **Conversation history.** `store.Dossier` (per-party, per-entity) gets
  `History []Exchange{Player, Reply, Turn}`, limited to the last N; on overflow
  the old one is folded into the existing `Summary` field. `core.Dossiers` gets
  `Remember(e, player, reply)` and `Recent(e) []Exchange`. Read determinism is
  preserved — a join by scene, not a search by vectors.
- **World canon.** A growing table of ambient facts, key `(case_id, topic)` →
  text. It rests in `store/future.go`, which is already defined but not yet
  read (`world_events`, `cases`). This is also the substrate of the shared
  world: canon that one run expanded is visible to the next one. A direct support
  under the MMO hook from the brief.

## 7. Invariant, determinism, budget

- **Solvability by-design holds.** Case facts are not canonicalised by
  improvisation; the `mandatory` path to each fact is untouched; the e2e test
  "both cases pass on 40 seeds out of 40" stays green — the LLM layer is not
  part of it.
- **Determinism.** Structural commands are reproduced by the `(seed, script)`
  pair as before. Free text and conversation were not reproducible (documented)
  and will not become so — memory deliberately makes a line context-dependent.
- **Budget.** The worst turn is 4 calls (actor×2, master, guard), of which the
  master and guard go on the cheap tier. Memory grows the prompt — hence the cap
  N and the folding into `Summary`. The existing `Ledger`/`Caps` already enforce
  this.

## 8. Guard: from "any fact" to "case leak", with repair

The guard prompt changes: an invention is not any new fact, but **specifics
resembling the case**, outside the permitted material: a name, a place, a
number, an event, an institution around the crime. Everyday paint, emotion,
deflection, retelling — pass. When it triggers — **one cheap re-ask** "say the
same, without X", not a substitution with a stub: the voice is preserved. The
stub remains only as the floor after a failed repair, and its wording is
rewritten from bureaucratic to living.

A frequency test (in the spirit of the factor test from M1a): on a set of lines
the guard must cut planted leaks (the culprit's name, a non-existent clue) and
let planted paint through (weather, a back, daily life). The number of false
positives is a metric, not "by eye".

## 9. Phases — each compiles and is tested locally

1. **Memory.** `Dossier.History`, `Dossiers.Remember/Recent`, folding into
   `Summary`, tests without an LLM. The actor is still the old one, but it
   receives the history in context.
2. **World bait.** The case's setting bible + per-NPC daily life into the schema
   and the loader; one written bait for "The Harbour".
3. **Dialogue actor.** A new prompt in the voice of a person, three sources of
   knowledge, the set of moves is gone. The Master and the guard are off for now
   — we look at the raw behaviour.
4. **The Master as world authority.** `RoleNarrator`: narration of the
   scene/outcome + the `needs → grants` protocol, canonicalisation into the
   world canon. Hooking into the REPL.
5. **Guard as leak detector + repair.** The rewritten prompt, the re-ask path,
   the frequency test.
6. **A live run of "The Harbour" with `-nl`, tuning the thresholds and N.**

## 10. Session limitation

The design was assembled without compiling: there is no Go 1.26 in the cloud
and the network to `proxy.golang.org` is closed, and there is no toolchain on
the mounted machine. The code of the phases is handed over as files and diffs
for your local `go test ./...` build, not as a ready green build. This affects
the order of delivery, but not the design.
