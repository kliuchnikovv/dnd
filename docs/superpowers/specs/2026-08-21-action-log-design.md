# Action log and write-ahead recording. Design (console implementation)

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0002-action-log-write-ahead.md`

## 1. Scope

ADR-0002 describes the log in full, all the way up to the server, Postgres and the shared world.
This spec implements it **in the current prototype**: a single console session,
an in-memory/file store. The shape of the tables is aimed at a future Postgres (like all of `store`),
but it is assembled and tested locally, without a server and without a network. The server-side part
(multiplayer, global ordering, the world worker) is out of scope for this work.

Good news: half of it already exists. The M1a contract `(seed, script)` is a
primitive command log: `--script` stores structured commands, `--seed`
makes the dice roll deterministic. This work turns it into a **reliable
log with statuses, audit and replay**, rather than replacing it.

## 2. What we build

Two streams by purpose (per ADR-0002):

- **The command log — the truth of replay.** For every turn that changes the state,
  the parsed **intent** plus the determinism context (session seed,
  turn ordinal) is written — **before** the `core.Apply` call. Status `pending →
  applied`. Replay: the same random die is reproduced from `(seed, order of
  intents)`, because the streams are named and deterministic.
- **The audit stream.** The player's raw input, the LLM's proposal (for `--nl`: the intent from the
  parser, the actor's reply), the core's verdict. Not a source of truth for replay —
  a source for incident analysis and for detecting injections. It references the command
  by `seq`.

**Write-ahead recording:** the orchestrator (the `cli` layer, NOT the core) writes the command
as `pending` before `Apply`, then marks it `applied` and appends the effect events.
A crash between "wrote it" and "applied it" is healed at startup by replaying the `pending` tail.
Double application is excluded by an **idempotency key** on the command.

## 3. The determinism boundary (the key thing)

The truth of replay is the **structural intent, not the raw text**. In the normal mode the input
is structured anyway (`cli.Parse`). In `--nl` the LLM parser turns the text into an intent —
into the command log goes the **resulting intent** (replayed deterministically), while
the raw text and the model's proposal go into the **audit** (you cannot replay a run through the model
a second time — a different intent would come out). This is literally ADR-0002, applied to
`--nl`.

## 4. Where it lives (the domain boundary stays intact)

- **The core stays clean and deterministic.** It knows nothing about persistence,
  it does not import the log. `architecture_test` is green.
- **The log lives above the domain**, in the orchestrator (`cli`) or in a new package
  `journal`/`session` above `core`. It calls `core.Apply`, and it keeps the record around
  the call. The store holds log rows (a shape aimed at Postgres), the write is
  append-only.

## 5. Data model (a shape aimed at Postgres)

- **CommandLogEntry**: `session_id, seq, snapshot_id, core_version, intent
  (structural), dice_ctx (seed + turn number), idempotency_key, status`.
  Append-only, statuses `pending → applied`.
- **AuditEntry**: `session_id, seq (reference to the command), raw_input, llm_role,
  llm_proposal, core_verdict`. Append-only.
- **Session snapshot** in the prototype = `(case_id, hash of the case contents, seed)`:
  the initial state is deterministic from the case and the seed. `snapshot_id` — this hash.
- **core_version** — a constant, raised when the rules change; replay compares
  it and fails on a mismatch rather than silently drifting.
- The world's event stream (`outbox`/`world_events` from `store/future.go`) —
  a placeholder; it is not filled here, but the command log does not conflict with it.

## 6. The replayer

`(case + seed + command log)` → session state. In essence a generalization of the
existing walkthrough test: today it drives `--script`, it will drive a recorded
log. A `core_version` mismatch — an explicit error. Replay is the
sole arbiter of "the bug is reproducible": a bug report = case + seed + a slice of the log.

## 7. Invariants

1. **The core is clean.** The domain does not import the log; the determinism of the core is untouched.
   `architecture_test` is green.
2. **The truth of replay is the intent, not the text.** Raw input/LLM output only in the audit.
3. **Write-ahead recording.** The `pending` command appears before `Apply`; `applied`
   and the events — after. At startup the `pending` tail is replayed.
4. **Idempotency.** Replaying `pending` does not apply twice.
5. **Reproducibility is preserved and strengthened.** `(seed, script)` continues to
   work; the log is its reliable form. The existing walkthrough/reachability
   tests are green.

## 8. Boundaries

Present: the command log with statuses and write-ahead recording, the audit stream, an idempotency
key, `core_version`, the replayer, the wiring into `cmd/dnd` (session recording +
replay mode), the shape of the tables aimed at Postgres.

Intentionally absent: the server, a Postgres backend, multiplayer and global ordering,
the world worker and filling `outbox`, log retention/compaction. These arrive with the server
layer later; the shape of the tables is already prepared for it.
