# Project Status

Date: 2026-11-30
Branch: `docs/readme-license`. The code is translated into English — the comments,
the prompts, the player-facing strings and the documents — while the game content
(case data, the golden transcripts, the vignette scenes) stays Russian, because
that is the material the game is made of. The world layer (ADR-0001) is
implemented: the worker, the world store, the curator and the projection into the
next turn. The read scope is enforced at runtime too: the prompt is assembled
from the capability registry, not checked against it after the fact.
Tests: 1211 test functions, `go test ./...` is green across the board, `go vet`
and `gofmt` are clean, `go test -race ./tui ./core ./cli` is clean.
The client's own suite: 94 tests in 21 suites, green.
Predecessor: `docs/m1a-status.md` (reconciliation with the M1a brief)

This document describes what the game has right now, how it is verified, and what
was deliberately not done. It does not restate the designs — those live in
`docs/superpowers/specs/`, and the work plans in `docs/superpowers/plans/`.

---

## 1. What the game can do

**A hunch instead of a companion.** The engine picks the hint for a stuck player:
the first unknown fact whose holder is reachable, after `HintAfter` wasted turns.
Earlier the hint was spoken by the companion-NPC — and it ended up answerable for
words it had not chosen: four of the six "Harbour" hints name a person or a
record, that is, exactly the two categories that the guard is obliged to cut as
character invention. Now the hint belongs to the player and is labelled "Hunch";
it has no speaker, `companion` has been removed from the action schema, and Nils
and Koval remain full-fledged NPCs with their own facts.

The hunch itself is currently OFF (enabled by the `-hunch` flag) — see §4.

The hunch rests only on what has been seen: the hint arrives if the holder of the
fact stands where the player HAS ALREADY BEEN, and not merely in an adjacent
node. Its language is dry too — it names places and things and says what the
player has not done, but it does not name people and does not ascribe motives to
them. Both rules come from one live run: at the Wharf the hunch reported "Ivar
doesn't leave the counter, ask him about the money" about a blacksmith the player
had never met — both the motive and the name came out of thin air. Twelve hints
across two cases were rewritten to this rule.

**Briefing.** The game starts with the reason the player is here: an authored
paragraph (who he is, what happened, what is expected of him), then a list of
what is known and what he carries, and only then the place. The cases always had
that material — the starting fact as a full sentence and the magistrate's
instruction in the inventory — but the game did not show it: a live run stalled
on "we know nothing about the case at the start of the game". The briefing
brings the Master to life, just like the description of the place, but its prompt
is its own and the strictest: this is the only place where the player is obliged
to get the case facts exactly, so adding names, positions, numbers and versions is
forbidden outright. The list of what is known prints code — prose cannot be
trusted for accuracy. The `briefing` field is mandatory and the validator
requires it.

**Investigation core (M1a).** Facts, holders with gates, a threshold-based rules
system, pressure clocks, an accusation assembled from tokens, an ending built
from authored clauses, corroboration across independent sources, camouflage from
props. Two hand-written cases: "Harbour" and "Fort Merlo".

**Dialogue actor and Master** (`actor/`, `master/`). The character speaks in the
first person, remembers the conversation, and knows only three things: their
daily life and the settlement (the authored hook), what was said in this
conversation, and the case facts within the whitelist. What they do not know they
ask the Master for, rather than invent. The Master decides ambient details and
canonicalises them: ask a second time and the same thing comes back. He also
describes the scene and the outcome in prose, where the authored text remains the
frame.

**Guard against case leakage.** It catches specifics about the crime and new
inhabitants of the world that are outside the material; daily life, emotion and
evasion pass. When it fires, there is one cheap re-ask — "the same, without the
invented part" — and only then a stub. The tier is the main one, not the cheap
one: measurement on a marked corpus (22 utterances) showed that the cheap judge
lets one leak in ten through, while the main one lets none through, with zero
false positives for both.

**Full-screen console chat** (`tui/`). A transcript with speaker labels and line
wrapping, input history, scrolling, a debug panel on `Tab`, and the turn in a
separate goroutine. It is enabled only when both input and output are a
terminal; `-plain` forcibly returns to line-by-line mode.

**Your own line in the transcript.** The player sees what they typed, under the
label "You" — and can compare it with how the game understood it. The echo lives
in `tui`, not in `cli`: a `TextSink` receiver would print it, and the line-by-line
output would stop being byte-for-byte the same. The `say` turn prints the
player's line itself, and the nearest duplicate is removed by exact string
comparison — the command "say to Bern "…"" and what was said differ, and both
must be visible.

**The Master utters refusals.** "You can't" is no longer an impersonal service
line: `master.Refuse` reformulates the refusal in the language of the world with
the cheap tier, and in the transcript it is signed by the Master. The wording is
still decided by the core — only the refusal text and the scene are sent to the
Master. The mechanical tail "(turn not spent)" is appended by the code, otherwise
a living phrase would eat the only sign by which a refusal is distinguishable
from a failure. Service refusals ("not understood", "translator unavailable") are
not given to the author: that is about the tool, not about the world.

**Chat mode** (`-chat`, experiment). One model call parses the phrase and answers
the player with the same call via a non-evaluative Master utterance; the core
decides afterwards, and a refusal eats the utterance. In this mode the Master does
not describe the outcome — the core prints it with an authored frame and
mechanics — so a turn costs one call, cheaper than `-nl` with its parsing and
narrative. It lives alongside the main path: `-nl` together with `-chat` is a
startup error, not a silent priority.

**Inventory and presenting.** An item is a key to existing primitives, the effect
is authored: `disposition_delta` shifts disposition, `gate.requires_items` opens a
gate by PRESENTED item (not by possession). A fact can bring an item. The
validator requires that an item from any gate be obtainable. A tool is one kind
for two tables (`kind: "tool"` on a node prop and on a carried item).

**Input parsing** — four layers, of which the model is only one: structural
parsing without a model → cheap intercepts (inventory by words, a single name as
an addressee) → one model call with a strict schema, whose enumerations are
assembled from the scene → deterministic repair, an arity check and one round of
re-asking. `-chat` changes exactly the third layer — the same call also asks for
the utterance; the other three work as they are, so help, facts, state and exit
in chat mode are untouched by the model.

**The mutation boundary.** "LLMs propose, the core disposes" has stopped being an
verbal rule. State changes through two doors, and both validate: `Apply` for
player commands, `ProposeMutation` for proposals from those the core does not
trust. The second door is new, and it closes the hole that made "a curator
mutates the environment" either impossible or unsafe: there was no untrusted
input at all, while the trusted path silently ignores the unknown.

Only one kind currently passes through it — ambient world canon: weather, daily
life, background by the key "case + topic". There are two checks, by layer. The
role's authority looks at the `propose` package over the domain (the core knows
nothing about LLMs): canon may be proposed by the narrator and the curator, the
actor and the judges — nothing. The change itself is checked by the core: the
topic is not from the namespace of case facts, a repeat of the same answer is
idempotent, a different answer on a resolved topic is refused, because canon
keeps its word. Numeric mutations — wounds, clocks, disposition — are not
proposed to the untrusted at all: they have neither authority in the registry nor
a passage in the core.

There is already a live caller at the boundary: canon that the Master decides on
a character's request goes through it. The character does not voice a rejected
detail — for them it is the same refusal as the Master's silence — and the core's
verdict lands as a line of the audit stream on the same command: without it the
utterance is in the audit, but the rejected world detail left no trace anywhere.

**A world that lives between turns.** The shared world (ADR-0001) is now a
layer of its own. The Master's granted detail may be marked `shared` — it
concerns other parties, not just this session. The curator proposes it through
the capability gate, the core records it in the world log and the outbox, and
the worker — which runs between turns, after the turn is applied and
broadcast, never inside one — decides what it means and settles the fact.

The first answer wins: a world that answers the same question two ways is a
contradiction generator, and a party already reading it would see the world
change under its feet. A refused event stays in the log with its reason — the
log is the trace, and a dropped event would be a gap in it.

The settled facts are projected into the session's ambient canon, which the
scene and the Master's prompt already read. That is the bridge into the next
turn. The projection does not overwrite: the canon is the case's own layer, and
a shared world that overwrote it would be a way to rewrite the case's voice.

Two guards hold the shape: the border test includes the world package, and a
new architecture test fixes the direction — the world knows the domain and the
capability registry, knows nothing about the presentation, and the domain cannot
reach it, or the layer between turns would be reachable from inside a turn.

---

## 2. Invariants that the tests hold

- **Domain boundary.** `core`, `rules`, `store`, `cases`, `dice` know nothing
  about models, the network or presentation; `cli` knows nothing about `tui`.
  This is checked by `e2e/architecture_test.go` by dependencies, not by agreement.
- **External dependencies are on a list.** The allowlist is in the same test: the
  Anthropic SDK, three charmbracelet modules, `golang.org/x/term`. Extending the
  list is a deliberate act, not a side effect.
- **Reproducibility.** A structural run is repeated with a `(seed, script)` pair;
  full-screen mode is not enabled outside a terminal precisely for this reason.
  The line-by-line output being byte-for-byte the same is a specification, fixed
  by the `cli` tests.
- **Solvability by design.** The `mandatory` path to each fact is intact; "40 of
  40 seeds" and reachability are green; an item is a lever, not the only key
  (there is a test of passing WITHOUT presenting).
- **Blind solvability.** `TestCaseIsSolvableWithoutKnowingFactIDs`: the case is
  closed in 24 turns by a player who does not know the fact identifiers and
  obtains everything by inspection and open questions. The test separately checks
  that the path does not name `f_` identifiers outside `compare`.
- **Help is a contract.** `TestHelpFormsActuallyParse` substitutes a sample into
  every help placeholder and requires that the form parses and the value lands in
  its field. Help cannot silently lie.
- **The prompt agrees with the examples.** `TestExamplesAgreeWithTheRules`: an
  example that contradicts a rule fails the test. Twice in one session it was
  exactly an outdated example that taught the model the wrong thing.
- **No role is left without a route.** `appRoles` is reconciled with
  `llm.AllRoles()`, and that with the constant declarations in `role.go`, which
  the test reads by parsing the source. A new role must either make it into the
  wiring or into the list of unused roles with a reason. Earlier the list was
  kept by hand, and that was not enough: the chat-mode role was invoked without a
  route, breaking not a single test.
- **The read scope is enforced by the way the prompt is built.** The capability
  registry declares what each role may read, and the material is assembled
  TAGGED by scope and filtered through the registry before it reaches the
  prompt. A piece of material without a scope cannot be added, because the type
  demands one — so a new field cannot widen a role's knowledge merely by
  joining a list. A role that is not declared reads nothing: the registry's
  silence means "reads nothing", the same rule the proposal side always had.
  The test that matters is the counterfactual: it narrows a role's scope and
  watches the material shrink. A test that only confirms the current scope is
  in force proves nothing.
- **The scope package may not become a second truth.** It holds no registry of
  its own, does not depend on the domain, and writes nothing — the
  architecture tests hold all three by parsing the source, so a call in a
  comment cannot pass for one.
- **The core is the only authority on "allowed".** `Game.Check` answers whether
  the world permits an action, and changes NOTHING; `Apply` goes through it too,
  so no second source of truth appears. The tests require both: identical
  refusals from `Check` and `Apply`, and unchanged state after `Check` (node,
  clocks, knowledge, disposition, the wasted-turn counter, hypotheses).
- **A gate refusal does not hint — now a matter of data.** Earlier this was held
  by the wording in the code, and a living voice could blur it. The Master is
  given only the refusal text and the scene; the core does not hand out the
  gate's requirements at all, so there is nothing to hint with structurally. It
  is checked by a test on the prompt content.
- **The game's answer completes what was started.** Having asked "who are you
  addressing?", the game holds the turn and completes it with the answer.
  Earlier the intent was discarded, the next line was parsed afresh, and a
  single-word name was intercepted as an addressee: a live run received "you
  are starting a conversation about the weather" instead of its question. The
  turn is released in any case — locking the player into a question is not
  allowed.
- **The character knows what was said in this conversation — and the guard
  respects that.** Earlier utterances of the character THEMSELVES are part of the
  allowed material. The player's lines are not, and this is not forgetfulness:
  otherwise the world is fitted to the input, enough to name "farmer Olsen"
  yourself and ask for a repeat.
- **The briefing is printed once and before the place.** The order of the start
  events — prose, list of what is known, scene — is fixed by a test: the player
  must learn why he is here before seeing where he is.
- **The hunch does not know what the player has not seen.** The holder of a fact
  must stand in a visited node; visits are tracked by the core (`Game.MoveTo`),
  not by the presentation, which changes the node. The help does not disappear
  in the process: the starting node is visited from the first turn, and in
  "Harbour" three of six hints are available immediately.
- **A hint does not name a person who does not hold the fact.** The validator
  catches this by comparing the DISTINCTIVE words of the name (a word that is
  also in the name of a place, or in the name of another person, does not count
  as a name — otherwise an honest hint like "in the guild office they keep the
  books" reads as a mention of the clerk by the surname "guild"). The check is
  needed because the eye cannot catch it: a hint about Ivar, whom
  `f_ivar_debt` does not hold — the widow holds it — survived both the author's
  edit and the correction right after it.
- **The actor's stub names the cause.** Four paths lead to it — an empty
  utterance, a guard failure, a repair failure, a leak after repair — and from
  the outside they all give the same phrase. The cause goes into the debug ring
  (`Tab`), not to the player: a live run took the stub for the question being
  ignored, and it could only be figured out by reading the code. A successful
  utterance reports nothing — noise in the debug output is worse than silence.
- **A hint must be reachable.** The validator rejects a hint on a fact from
  `start_facts`: the hunch skips what is known, and such a hint would never
  fire. Hints are required only where there is something to obtain — a case all
  of whose facts are given at the start can only point to what is known. The
  rule immediately found three bad hints in the fixtures.
- **The single state boundary.** There are no writes outside `Apply`/
  `ProposeMutation`. What can be closed off in words is closed off: the canon
  writer is not exported, neither is `applyMutations`, and a test holds the list
  of exported items in `core/mutate.go`. The rest is guarded by
  `e2e/border_test.go`: by parsing the source it catches a call to a mutating
  method of the world and a write to a store table from layers above the domain.
  It does not forbid a third door — it makes it visible: one can only add it by
  writing it into the list of exceptions with a reason. There are two there now:
  the gate itself and the actor's dialogue memory.
- **An untrusted proposal gets a verdict, not silence.** An unknown kind in the
  trusted rules path is a legitimate boundary of responsibility and silence; in
  `ProposeMutation` it is a refusal with a reason. Silence in response to an
  untrusted proposal is indistinguishable from application, and that is exactly
  why the paths differ.
- **Canon does not hand out case facts.** A topic is rejected both by the
  prefix of the identifier and by the authored fact key: proposing `f_toke_lied`
  and proposing "Toke lied about the night of the tide" are the same attempt to
  get around `fact_holders`. It is checked at a real seam: the Master, reaching
  out towards the case territory, is cut off by the core, and the detail does
  not reach the actor even as material. The prompt no longer held this boundary.
- **A role's authority is derived from the registry, not from a second list.**
  `propose` asks `llm.Capabilities`; an undeclared role gets empty capabilities,
  because the registry's silence means "proposes nothing", not "anything is
  allowed". The closed list in the test requires a new capability to be
  explained, not obtained silently.
- **A refusal counts as a wasted turn in all modes.** Chat mode has no right to
  lose that count: a stuck player produces precisely refusals, and without the
  count the companion falls silent exactly when it is needed. It is checked by
  the fact that the companion speaks up after `HintAfter` refusals in a row.

---

## 3. What the playtests found and what it cost

Five runs by player-agents (three on haiku, two on sonnet) with a ban on reading
`cases/`, `e2e/` and `docs/`. None solved the case; here is why, and all of it is
fixed:

1. **Help lied about the grammar** of three commands: `search <location>` and
   `stake_out <location>` required a target, and `cross_reference` had its
   arguments in the reverse order. The player tried the documented form, got a
   refusal and concluded the mechanic was unavailable.
2. **There was no way to ask a person about something you do not know.** Three
   facts open the "who" slot, all obtained by asking; a topic was required, and
   there was nowhere to get the identifier of an unknown fact. The core could
   handle an open question from the very beginning — one line of parsing kept it
   from getting out.
3. **The companion was silent.** The wasted-turn counter counted only executed
   attempts, and a stuck player produces refusals. The cleanest sign of being
   "stuck" was not counted at all.
4. **The screen legend of facts** explained the asterisk and was silent on whether
   it was mandatory; the agent inferred that the accusation required three
   sources, and stopped, having everything it needed in hand.
5. **The model did not fill optional fields.** With a strict schema and a single
   `outcome` in `required`, it returned an action without a target even where the
   target was named in words — four times out of four, including the re-ask
   round. Bargaining in the field description and in the input text did not help;
   what helped was declaring `target`, `topic` and `item` mandatory with an empty
   value in the enumeration.

The first live `-chat` run (seven turns, about a cent per turn) gave four more,
and all of them were about the honesty of authorship:

6. **The game ate the player's question.** "'And how do you know about the
   money?'" → "to whom?" → "Nils" — and the question disappeared: the intent
   was discarded, and the name went off to the engine as a separate addressee.
7. **The stub looked like an ignoring.** "Who would know. Only raw" — not the
   model's answer, but a hardcoded evasion bottom. Four paths from `finish()`
   lead to it, and from the outside they are indistinguishable; which one fired
   is visible only in the dump.
8. **The companion did not know what it had said itself.** The hint was printed
   past the diary, and `allowedMaterial` did not include the conversation
   history at all — meaning any answer on the substance was within the guard's
   right to count as invention. Hence also the stub: the game made Nils point
   with a finger and structurally forbade answering for his own words. Fixed
   twice: the hint is no longer anyone's speech (see §1), and the character's own
   earlier utterances are part of the material.
9. **The hunch worked like an oracle.** The hint arrived if the holder was in an
   ADJACENT node, that is, "you could go there" instead of "you were there": from
   the Wharf the player received the name of a blacksmith he had never met, and
   a motive he could not possibly know. Separately it came out that the hint
   about Ivar's debt pointed past the target — the widow holds that fact — and
   the error was in the authored text too.
10. **Duplicate utterance and double name.** The echo in quotation marks did not
    collapse with "— …" by exact comparison, and the companion's name stood both
    as a label and inside the line.

11. **The hunch fired on a calm inspection** — the "stuck" counter counts any
    turn without a find as a wasted one. Disabled until the sign becomes more
    honest.
12. **The game did not say why the player is here.** The starting fact and the
    magistrate's instruction lay in the data and were not shown; everything that
    followed relied on the warehouse or on the paper and read as knowledge out of
    nowhere.

Separately, from a live player, not from agents:

- place details did not get into the hint at all — the engine counted them as
  targets, it knew nothing about free text about them;
- in full-screen mode your own line was not visible at all. The line-by-line
  mode prints the input via the terminal, and on it this was not noticed: the
  conversation read as a monologue of the world, and there was nothing with which
  to compare your own wording against how the game understood it.

---

## 4. Deliberately not done

- **The accusation form does not say which slot is wrong.** Protection against
  brute force: otherwise the slots get brute-forced one by one.
- **A gate refusal does not hint.** Otherwise brute-forcing the topic across
  people reads the case graph. With the Master's living voice the rule did not
  weaken: there is nothing to hint with, because the core does not hand out the
  gate's requirements (see §2).
- **`stake_out` spends time with no guarantee of return.** A property of the
  action, not a defect; one of the playtests burned clocks on it.
- **The morphology in `naming` is narrow:** a match allows a difference in one
  last letter. It cannot be loosened — "country" would start to match
  "guard". Cases are parsed by the model, `resolveByName` is the fallback path.
- **Bluffing with a useless item, transferring items to NPCs, key-items to
  nodes, inventory weight** — announced by the inventory design and deferred.
- **`seed` defaults to 1**, and its sequence opens with two fours in a row: the
  first impression of the game by default is "the die is stuck". The die is
  fine, verified; it is a question of cosmetics and of one number.
- **The Master is allowed to paint colour onto people in the scene** (called a
  guard "an old man"). By design this is lawful: the world expands the Master.
  If only the case author should determine appearance, that is a line in the
  narrative prompt.
- **The refusal of the accusation form stayed a service one.** It is not handed
  to the Master: the form deliberately does not say which slot is wrong, and a
  living wording would blur that. The accusation is a mechanic, not a
  conversation with the world.
- **The hunch is off by default.** A live run showed that it fires while the
  player calmly inspects the world: the "stuck" counter counts any turn
  without a find as a wasted one, and an inspection without a find is a normal
  inspection. The hint came right after a CRIT. Until the "stuck" sign becomes
  more honest, the help stays silent: a hint that reads the decision aloud at
  the wrong moment is worse than no hint at all. The `-hunch` flag turns it on.
- **The hunch gate does not limit the TEXT of the hint.** It checks where the
  holder of the fact stands, and the text talks about the subject of the fact —
  and those are different things: about the warehouse around the corner it is
  entitled to tell the one who stands here. So "The warehouse was locked with a
  lock" passed the gate with Bern at the wharf. What closes this is not the gate
  but the briefing: the place of the crime is now named to the player from the
  first line.
- **The outcome in chat mode is not brought to life.** The Master has already
  answered the player BEFORE the roll, and a second prose text about the same
  turn would be a retelling of what was just read. The price of the decision:
  the authored frame of the outcome in `-chat` is paler than in `-nl`. That is
  the subject of comparing the two modes, not an unfinished job.
- **The world layer does not yet survive a restart.** The worker, the world
  store and the event log live in the memory of the process; a server restart
  loses them. The journal of the session is durable (Postgres or memory), but
  the world that sits above it is not yet. The move is mechanical — the
  tables have the shape of the future schema — but it is not done.
- **There is no mutation-effect entry in the COMMAND journal.** It would mean
  that the replay re-applies the canon, while today canon simply does not arise
  during model-less reproduction. Changing the semantics of the replay in the
  middle of the work on mutations is wrong: the boundary returns what was
  applied, appending an event is one line, once it is decided how the replay
  handles canon. The verdicts themselves are already written — into the audit.
- **The actor's dialogue memory goes around the boundary.** `MarkTold` and
  `Remember` write the entity's diary: what the character has already told and
  what was said in the conversation. It has no kind of mutation of its own, and
  inventing one for two calls would mean expanding the closed set before it is
  clear what the set should be. This entry does not touch case facts or the
  truth; the exception is written out in the boundary test.
- **`-chat` was never played to the end live.** The first run on a live model
  failed on the very first turn: the role `RoleChatMaster` was declared,
  invoked and NOT routed — the gateway returned `ErrNoProvider`, and the
  overlay's rollback said "translator unavailable". The route was added; along
  the way the whole class was closed — `llm.AllRoles` is reconciled with the
  declarations in `role.go` by parsing the source, and the wiring must either
  use each role or name it as unused with a reason. But beyond the first turn
  the mode has not yet run: whether the schema agrees with the utterance on a
  live provider, and whether a non-evaluative utterance reads as a conversation
  — not verified.

---

## 5. How to run it

Hunch hints are off by default; `--hunch` turns them on.

Without models — deterministic and free:

    go run ./cmd/dnd --case cases/harbour/case.json

With free text, conversations and Master's prose:

    go run ./cmd/dnd --case cases/harbour/case.json --nl \
      --provider openrouter --model anthropic/claude-sonnet-5 \
      --model-cheap anthropic/claude-haiku-4.5 \
      --price-in 2 --price-out 10 --price-in-cheap 1 --price-out-cheap 5 \
      --cap-day 0.30

The dialogue input experiment: one call per turn instead of two, the outcome is
printed by the core.

    go run ./cmd/dnd --case cases/harbour/case.json --chat \
      --provider openrouter --model anthropic/claude-sonnet-5 \
      --model-cheap anthropic/claude-haiku-4.5 \
      --price-in 2 --price-out 10 --price-in-cheap 1 --price-out-cheap 5 \
      --cap-day 0.30

`-nl` and `-chat` together deliberately do not work: these are two different
parsings of one phrase, and a silent priority for one of them would mean the
player got a parsing they did not ask for and did not know about it.

A turn costs roughly two cents; the daily cap and the per-turn call cap
(`-cap-turn`, default 8) keep the spend down. `--debug-llm` in full-screen mode
goes to the panel on `Tab`, not to the screen. OpenRouter's model slugs change:
`anthropic/claude-3.5-haiku` is no longer served, the live ones are
`anthropic/claude-haiku-4.5` and `anthropic/claude-sonnet-5`.

A live measurement of the guard thresholds (needs a key):

    DND_GUARD_MODEL=anthropic/claude-sonnet-5 DND_GUARD_PRICE_IN=2 \
      DND_GUARD_PRICE_OUT=10 go test ./actor -run TestGuardFrequencyOnLiveModel -v

---

## 6. What comes next

- **A live `-chat` run and a comparison with `-nl`** on the same case and the
  same seed. There is something to measure: `reportMetrics` prints how many
  Master utterances were shown and how many were eaten by a core refusal. A
  high eaten share would mean that the order "answer first, check afterwards" is
  wrong — and then the experiment honestly loses, instead of being tuned.
- **Teaching the player.** The companion's hints now fire, but the game still
  explains neither `compare` as a way to link two facts, nor that the clocks
  tick from the price of failure. The playtests inferred "timer — bluff" from
  this.
- **A sixth playtest on sonnet.** It will for the first time have everything it
  needs, including its own line in the transcript and a live refusal, and that
  will become an honest check of blind solvability by a live player, and not by
  me following the collected path.
- **Canon in the replay.** Right now reproduction without models gives a world
  without ambient canon: the verdicts are in the audit, the effects are not in
  the command journal. The decision — to record what was applied as an event, or
  to consider canon non-reproducible by definition — should be taken explicitly,
  rather than staying as it is by default.
- **`seed` by default and showing the seed in `state`** — minutes of work,
  removes the false impression about the die.
