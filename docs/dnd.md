# BYOP submission — dnd

Fill-in sheet for the labeler questionnaire, field by field, in the order the form
shows them.

---

## ✅ Repository state: ready to submit

`main` is at `7a1e296` (PR #1 merged) — MIT LICENSE and the rewritten English README
are live on the default branch. 12 open issues (#2–#13) map the planned work. The
repository description and topics are set.

---

## 1. Your GitHub profile URL

```
https://github.com/kliuchnikovv
```

## 2. Project name

```
dnd
```

## 3. Repository link

```
https://github.com/kliuchnikovv/dnd
```

## 4. Short description of the project (what it does and its intended use)

```
dnd is a console detective role-playing game whose rules engine is deterministic and
whose narrator is a language model. The Go core decides what is true — facts, corroboration,
the pressure clock, and the accusation — without ever calling a model. Language models
only narrate what the core has already decided, and a guard role audits every line for
case leakage. The llm/ package is a client-side gateway to hosted APIs: it selects a
provider per role, follows a fallback chain, and enforces call and spend ceilings. There
is no model code, no training, no inference server and no model weights in the repository.
A playthrough is reproducible from (seed, input), which makes the narrative layer
debuggable. It is intended for players who want a text detective game that runs offline
and for developers interested in trust boundaries around model output.
```

*(Key phrase in §4: "The `llm/` package is a client-side gateway to hosted APIs" and
"There is no model code, no training, no inference server and no model weights in the
repository." This directly addresses the "AI model training/serving/infra" ineligibility
category. The LLM usage here is an application using hosted APIs, not model infra.)*

## 5. Which license is the project under?

```
MIT
```

The `LICENSE` file is at the repository root (`7348d95`). Full copyright notice:
"Copyright (c) 2026 Valerii Kliuchnikov".

**Note on `client/LICENSE`:** the Expo/React Native app under `client/` has a LICENSE
file that carries "Copyright (c) 2015-present 650 Industries, Inc. (aka Expo)" — that
is the Expo project template's standard license for its scaffolding code, not the
user's own code. The root MIT LICENSE covers the project. This is unlikely to cause a
problem (many projects have third-party LICENSE files in subdirectories), but if the
form asks for a single root license, the answer is MIT.

## 6. What is your relationship to this project?

Pick the option equivalent to **author / sole maintainer**. If there is a distinct
"author" vs "maintainer" vs "contributor" choice, take **author**.

Supporting detail, if the field allows prose:

> I started dnd in August 2026 as a personal project and I am the only person who
> commits to this repository. All 331 commits in the history carry a single author
> email — my GitHub-linked noreply address. There are no outside contributors.

## 7. Is the project owned by a company, partnership or other entity (including your own startup)?

```
No
```

Supporting detail, if the field allows prose:

> I own it personally. No company owns it, no part of it was commissioned by an
> employer, client or course, and it has never been used in a work context.

## 8. Do other people actively work on this repository with you?

```
No
```

Supporting detail, if the field allows prose:

> No. I am the only person who commits to this repository. There have been no outside
> pull requests, and the issues and roadmap are my own plans.

## 9. We may run a format where two people work on the same repository, each in their own sessions, and review each other's work. Would you take part?

```
Yes
```

## 10. Anything else we should know about this project?

```
dnd is my own personal project, started in August 2026. All 331 commits in the history
are authored by my GitHub account via a single noreply address — there are no corporate
emails in this history.

The most important thing to state clearly: the llm/ package is a client-side gateway
to hosted model APIs, not model infrastructure. It selects a provider and model per
narrative role, follows a fallback chain, enforces call and spend ceilings, and streams
the response over HTTP to a hosted endpoint. There is no model code, no training
pipeline, no inference server and no model weights in the repository. This is an
application that uses LLM APIs as an external service — the same way a web app uses a
payment API — not AI serving or training infrastructure.

The project is unusual in the depth of its design documentation: 10 architecture
decision records, 15 design specs, and 17 implementation plans are committed to
docs/superpowers/. The planned work is tracked as 12 open GitHub issues (#2–#13), and
docs/status.md §6 is the source of truth for what comes next. The near-term items are:
the world worker behind the existing MutWorldEvent boundary (the last ADR-0001
deliverable declared but not built), runtime enforcement of the read-scope that is
currently only asserted by tests, and a CI workflow. The estimated planned work is well
above the 20-hour threshold.
```

---

## Facts a reviewer can check themselves

| | |
|---|---|
| Repository | https://github.com/kliuchnikovv/dnd |
| License | MIT (`LICENSE` at the repo root) |
| Language | Go 1.26.3 (module `go.mod`) |
| Public | yes |
| Created | 2026-08-27 |
| Commits | 331 |
| Author emails | single — `56191756+kliuchnikovv@users.noreply.github.com` |
| Contributors | 1 — `kliuchnikovv` |
| Merged PRs | 1 (#1 — README + LICENSE) |
| Open issues | 12 (#2–#13) |
| CI | none yet (issue #13) |
| Dependencies | Go std lib + charmbracelet (TUI), pgx, coder/websocket, golang-jwt, google.golang.org/api, various hosted LLM provider SDKs |
| Secrets in history | none — only `client/.env.example` (a template), gitignored at root |
| Personal/customer data | none — hand-authored fictional cases only |
| LLM usage | client-side gateway to hosted APIs; no model code, training, inference server or weights |
| Plans in view | 12 open GitHub issues + `docs/status.md` §6 + `docs/superpowers/plans/` (17 plans) |

---

## Checklist

### Done

- [x] MIT `LICENSE` added at repository root (`7348d95`)
- [x] README rewritten in English — what it does, who it is for, what it is built with,
      how to run it, architecture overview with the explicit LLM-client-gateway sentence
- [x] 12 GitHub issues created (#2–#13) — all from `docs/status.md` §6 and §4
- [x] Repository description (324 chars), topics (12) and homepage set
- [x] **PR #1 merged into `main`** (`7a1e296`, merge commit, no squash) — README and
      LICENSE are live on the default branch
- [x] No secrets in history (only `client/.env.example` — a template, gitignored)
- [x] No personal or customer data — only hand-authored fictional case files

### Left for the user

- [ ] **Fill in the form** using §1–§10 above.
- [ ] **Optionally fix `client/LICENSE`** — currently carries the Expo template's
      copyright ("650 Industries, Inc."). Not blocking submission, but worth noting.
- [ ] **Revoke the leaked PAT** in `genie-api/.git/config` (mentioned in
      `/Users/kliuchnikovv/byop/engi.md`) if not yet done.
