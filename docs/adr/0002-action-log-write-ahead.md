# ADR-0002: Action journal and write-ahead log (WAL)

**Status:** Accepted, implemented
**Date:** 2026-08-21 (accepted 2026-08-21, implemented 2026-08-23)
**Decider:** Valeriy Klyuchnikov
**Related:** `docs/adr/0001-layered-world-trusted-core.md`;
`store/future.go` (`OutboxMessage`, `WorldEvent`)

## Context

ADR-0001 made the core the only trusted party and set the reproducibility
contract "`(snapshot, seed, script)` reproduces the session". But the `script`
itself as a reliable entity does not exist: an action is processed and is not
recorded anywhere before processing. Hence three holes:

- **Durability.** A crash in the middle of a turn loses the turn; the session
  cannot be restored.
- **Reproducibility.** The ADR-0001 contract exists on paper — there is no
  journal that would be that very `script`.
- **Audit and safety.** Player input and model output are untrusted
  (ADR-0001). Without a record of "what was proposed" against "what the core
  applied", an injection cannot be seen or investigated afterwards.

The key difficulty is that **the intent parser is a nondeterministic LLM**. That
means raw player text cannot be replayed: a second run through the model gives a
different intent. The journal must take this into account within its very
boundary, otherwise reproducibility is illusory.

## Decision

Introduce an **action journal with a write-ahead log** and split it into two
streams by purpose:

1. **Command journal (the truth of the replay).** It is written with the
   **parsed structured intent plus the roll context** (seed/position of the
   named stream) — *after* parsing and *before* the core resolves it. This is a
   deterministic seam: `(world snapshot, core version, command journal)`
   reproduces the session exactly.
2. **Audit stream.** Raw player input, the LLM's proposal (intent/class/utterance)
   and the core's verdict. Not the source of truth for the replay — the source
   of truth for investigating incidents and detecting injections.

**Write-ahead** literally: the command is written into the journal with the
status `pending` in one transaction **before** the core's mutation; the core
processes it; then the effect-events and the status `applied` are appended. A
crash between "wrote it" and "applied it" → on start we replay `pending`. Double
application is excluded by an **idempotency key** on the command — the same
trick as the `Published` flag in `OutboxMessage`.

**The source of truth is a hybrid** (per the layers of ADR-0001):
- **session** — the command journal: replay = re-execute the deterministic core
  against the snapshot and the version;
- **world** — the event journal / `outbox`: replay = re-apply the effects,
  because the world worker is asynchronous and version-decoupled.

The incoming command journal is a mirror of the outgoing `OutboxMessage`.
Together they close the loop: command → core → events/`outbox` → world worker.

## Options considered

### Option A: command journal as the truth of the session + audit + events for the world (accepted)

| Dimension | Assessment |
|---|---|
| Complexity | Medium: WAL, statuses, idempotency, core versioning |
| Durability | High: pending-replay after a crash |
| Reproducibility | High and thin: commands + seed, not raw text |
| Audit/safety | High: a separate "proposed/applied" stream |

**For:** it rests on the ADR-0001 contract and on the existing `outbox`; the
journal is lean (commands, not full states); the boundary takes the LLM's
nondeterminism into account. **Against:** replay requires **versioning the
core/ruleset** — otherwise a rules change alters a past replay; the version must
be honestly written into the session header.

### Option B: event journal as the only source of truth (event sourcing)

| Dimension | Assessment |
|---|---|
| Complexity | Medium-high |
| Durability | High |
| Reproducibility | Version-independent (effects are re-applied) |
| Audit/safety | Medium: effects are visible, but not "what the player/LLM proposed" |

**For:** the replay does not depend on the code version. **Against:** the journal
is fatter; the truth of the state moves out of the core into the log; it does not
by itself store the untrusted input, a separate audit is needed anyway. For the
world we take exactly this (asynchrony), but as the only mechanism for the
session it is redundant. Rejected as the only one.

### Option C: no journal, only state snapshots

| Dimension | Assessment |
|---|---|
| Complexity | Low |
| Durability | Medium: everything after the last snapshot is lost |
| Reproducibility | None |
| Audit/safety | None |

**For:** cheap. **Against:** it kills the ADR-0001 contract and the audit of
injections. Rejected.

## Trade-off analysis

The fork is not "commands versus events" but "whose truth is whose". A session
is determined by the core → it is cheaper and more precise to store as commands
and re-execute. The world is asynchronous and will outlive code changes → its
truth is events. The audit of untrusted input is a cross-cutting stream, needed
under any choice, therefore it is set apart instead of being crammed into the
replay. The price of option A is the discipline of core versioning; it is
useful in itself too (the replay will honestly say "this run was recorded on
core vX").

## Consequences

- **Simpler:** recovery after a crash; a bug report = snapshot + version + a
  slice of the journal; investigation of a security incident via the audit
  stream; the ADR-0001 contract becomes executable.
- **Harder:** every turn is a transaction with a WAL and statuses; an
  idempotency key and core versioning are needed; two streams instead of one.
- **To reconsider:** journal retention and compaction (snapshot + command tail);
  global ordering with many parties; the connection between the audit stream and
  moderation.

## Action items

1. [x] The **command journal** schema: `(session_id, seq, snapshot_id, core_version,
       intent, dice_ctx, idempotency_key, status)`; append-only, statuses
       `pending → applied`. — `store/journal.go`
2. [x] The **audit stream** schema: raw input, the LLM's proposal (role,
       intent/utterance), the core's verdict; a reference to the command by
       `seq`. — `store/journal.go`, written from `cli/`
3. [x] **Write-ahead** in the turn loop: the WAL before the core's mutation. —
       `cli/repl.go`; the invariant is guarded by a test with a substituted
       rules system that peeks into the journal from inside `core.Apply`
4. [x] An **idempotency key** on the command; re-execution does not apply
       twice. — `cli/journal.go`; the replay moreover does not append to the
       journal at all (see below)
5. [x] **Versioning of the core/ruleset** in the session header; the replay
       checks the version. — `core.Version`, the check in `cli/replay.go`
6. [x] The **replayer**: `(snapshot, version, command journal)` → session state;
       a version mismatch is an explicit error, not a silent drift. —
       `cli/replay.go`, flags `--journal`/`--replay` in `cmd/dnd`
7. [ ] Bring the incoming journal and `outbox` to one command→events loop; a
       boundary test guards that the world changes only through events. —
       **remaining**: `outbox` is still an empty stub, the loop will be closed by
       the server layer

## How it was implemented

Five phases, `e403e5a`…`7d6f8d9`, per the spec
`docs/superpowers/specs/2026-08-21-action-log-design.md`. The decision withstood
the implementation in full; below is only what looked different in the design,
and why.

**The intent in the journal is `jsonb`, not a structure.** `store` does not
import `core` (the dependency arrow is one-directional, guarded by
`architecture_test`), and a second copy of the intent form inside `store` would
diverge from the real one. The column stores raw JSON; the contract of the field
names is fixed by the json tags on `core.Intent`/`Args` and by a test on them.
`core.Version` appeared along the way.

**`compare` is journalled too.** The design named the actions, `accuse`, `rest`
and `present`; the comparison did not make it into the list, and yet it derives
facts — that is, it changes state. Without it the replay diverges from the run
on the very first deduction turn, on which the playthrough of "Harbour" rests.

**A world refusal is journalled too and marked as applied.** Write-ahead by
definition cannot know in advance that the core will refuse. Leaving such a
command in the `pending` tail would mean replaying it at the next start.

**The replay goes through the same path as a live turn — through the presentation
layer.** Not elegant, but necessary: movement lives in `cli.afterAction` (a
known seam — the core resolves the roll, the presentation changes the node),
and a replay that bypassed the presentation would leave the player standing in
place for the whole recorded session. For the sake of the common path, the
bodies of rest and of comparison were moved into one function used by both the
command and the replay.

**The replay reads the journal, it does not write it.** The first version went
through the ordinary write and relied on a match of the idempotency key — and
that turned out to be fragile: the key is computed from the payload, so any
drift in its shape would double the journal on every run. Now during the replay
the writing of commands and of the audit is disabled, and an interrupted turn
gets only an "applied" mark. Double application is impossible by construction,
and the idempotency key remains what it should be — protection of the live
write.

**The `pending` tail is replayed not separately, but together with the whole
journal.** As long as the state is not snapshotted anywhere, after a crash
nothing remains in memory that the tail could be appended to, so the recovery is
a replay of the entire journal. "Snapshot plus tail" comes together with
retention, that is, with the server layer.

**The audit stream: one line per command plus one line per role.** The parsing
(`intent_parser` or `chat_master`) and the character's utterance (`actor`) are
each responsible for their own words under one command. A turn that never
reached the core (the model returned a question instead of an intent) is audited
with a zero `seq` and no verdict: an injection lives precisely on such an input,
and leaving it without a trace means never seeing it. The verdict is written
with data values (`refused`, `crit`, `success`, `partial`, `fail`, `applied`),
and not with an interface string.

**The journal file is line-by-line JSON.** Three kinds of lines for three events:
the session header, the recorded command, the "applied" mark. The mark is a
separate line, because the status changes after the core's mutation; merging it
with the command would mean writing the command after processing. One document
per file does not work for the same reason: a record readable only after the file
is closed does not save you from a crash in the middle of a turn.

**The prototype's snapshot is a content hash of the case plus the seed**
(`harbour@2881834e`), and not a path to a file: an edit of the case makes the
journal un-replayable, and one has to learn about it at replay time. The case
name in the identifier is left readable — the snapshot goes into a bug report.

**What the replay refuses.** `--replay` is incompatible with `-script` (the
journal is itself the input) and with `-nl`/`-chat` (the truth of the replay is
the recorded intent; a second run through the model would give a different one).
A mismatch of the seed, the snapshot or the core version is an error with an
indication of the place (`seq N: …`). A broken record is sticky and fails the
run with a non-zero code: a journal that has lost a line is no longer a
journal.
