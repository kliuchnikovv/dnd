# Action log and WAL. Implementation plan for Claude Code

Date: 2026-08-21
Design: `docs/superpowers/specs/2026-08-21-action-log-design.md`
ADR: `docs/adr/0002-action-log-write-ahead.md`
Executor: local Claude Code (Go 1.26, `go test ./...`)

## How to run

> Read `docs/adr/0002-action-log-write-ahead.md`,
> `docs/superpowers/specs/2026-08-21-action-log-design.md` and this plan.
> Execute **Phase 1**, TDD. After the phase — `go test ./...`, commit on green.
> Wait for my word before the next phase.

## Invariants (in all phases)

1. The core stays clean: `core`/`rules`/`store`/`cases`/`dice` do not import the
   log; the determinism of the core is untouched. `e2e/architecture_test.go` is green.
2. The truth of replay is the structural intent, not the raw text; raw input/LLM output —
   only in the audit.
3. `(seed, script)` continues to work; walkthrough/reachability are green.
4. `go test ./...` is green after each phase.

---

## Phase 1 — The log schema (data, a shape aimed at Postgres)

Touch `store/`:
- `CommandLogEntry{ SessionID, Seq, SnapshotID, CoreVersion, Intent (structural
  — reuse the serializable shape of `core.Intent`/`Args`), DiceCtx{Seed,
  Turn}, IdempotencyKey, Status }`; `Status` = `pending|applied`.
- `AuditEntry{ SessionID, Seq, RawInput, LLMRole, LLMProposal, CoreVerdict }`.
- Append-only "tables" in `store.DB` (slices/map in the Postgres shape) + the methods
  `AppendCommand`, `MarkApplied`, `AppendAudit`, `PendingTail`.

Tests: append + read in `Seq` order; `MarkApplied` changes the status; `PendingTail`
returns the unfinished ones.

---

## Phase 2 — Write-ahead recording in the turn loop

Touch `cli/` (the orchestrator; do not touch the core):
- Wrap the application of an intent (`applyIntentWithHint` → `Game.Apply`): before
  `Apply` — `AppendCommand(status=pending)` with the intent, `DiceCtx{seed, turn}`,
  `IdempotencyKey`; after — `MarkApplied` (and, if we introduce it, append the
  effect events from `TurnResult`).
- Turns that change the state are logged (actions, `accuse`, `rest`, `present`).
  Free probes/queries (`survey`, `facts`, `help`) do not go into the command log.
- The idempotency key: deterministic from `(session_id, seq)` or
  `(seed, turn, intent-hash)`.

Tests: on a turn the log shows `pending` before and `applied` after; the `Seq`
order matches the order of the turns; non-judicial commands are not logged.

---

## Phase 3 — The audit stream (including --nl)

Touch `cli/`, `intent/`, `actor/` (passing data upwards, without editing the domain):
- For every turn write an `AuditEntry`: the player's raw input; for `--nl` — the intent from
  the parser and/or the actor's reply as an `LLMProposal`; the core's verdict (`refused`/the class
  of the outcome) as `CoreVerdict`; `Seq` = a reference to the command.
- The truth of replay takes the **intent**, the audit takes the raw text. Verify that the raw `--nl` text
  does not get into the command log as a source.

Tests: `--nl` writes the intent into the command log, the raw text — into the audit; the normal mode
writes the command without an LLM audit proposal.

---

## Phase 4 — The replayer and the core version

Touch `cli/` (or a new `journal`/`replay` above `core`), `core`:
- `CoreVersion` — a constant in the domain (raised when the rules change).
- The replayer: `(case + seed + command log)` → session state; compares
  `CoreVersion` with the `snapshot` header, on a mismatch — an explicit error.
- At startup: if the log contains a `pending` tail — replay it (recovery
  after a crash), idempotently.

Tests: a recorded session replays into an identical state (generalize the
walkthrough test to the log instead of `--script`); a `CoreVersion` mismatch kills the
replay; the `pending` tail is replayed exactly once (idempotency).

---

## Phase 5 — Wiring into cmd/dnd

Touch `cmd/dnd/main.go`:
- The `--journal <file>` flag — write the session log (commands + audit).
- Replay mode: `--replay <file>` — run the log instead of interactive input
  (alongside the existing `--script`), comparing `seed`/`CoreVersion`.

Tests/verification: record a live session with `--journal`, then `--replay` gives the same
output; `go test ./...` is green.

## What comes next (not in this work)

The server layer: a Postgres backend for the log, multiplayer and global ordering,
a world worker on `outbox`/`world_events`, retention and compaction (snapshot + tail).
The shape of the tables from Phase 1 is already laid out for this.
