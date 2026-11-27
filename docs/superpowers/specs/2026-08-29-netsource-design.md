# NetSource — the client's live connection to the server. Design

Date: 2026-08-29
Status: agreed, ready for the plan
Scope: the RN client (`client/`) + the server (`github.com/kliuchnikovv/dnd`, Go)
Basis: the server transport (`server/` WS Frame protocol, `docs/superpowers/specs/2026-08-21-server-railway-design.md`), the client's seam `client/src/turnview/source.ts` (`TurnViewSource`), authorization (`2026-08-29-google-auth-design.md`)

## 1. Motivation

The client renders the turn-view on `MockSource` (fixtures) and does not talk to the server. The server does everything realtime (sessions, a turn → `session_state`, a prose stream, reconnect, private sessions under auth). We need to replace `MockSource` with a real `NetSource` behind the same `TurnViewSource` interface, so that the turn-view screens do not change, plus give the player a way to choose/create a session.

## 2. Decisions (agreed)

1. **A session selection screen** (neither "always new" nor a silent "resume"): a list of the player's sessions + "New game".
2. **Everything as one epic, three slices:** `GET /sessions` (the server) + the NetSource transport (the client) + the SessionSelectScreen (the client).
3. **Reconnect — lean:** backoff + ping/pong + reliance on the server's re-send of `session_state`+`history`. No outbox/stall-watchdog (we are not porting nomi's ChatSocket).
4. **The connection lifecycle lives in the container** (SessionScreen), the turn-view screens do not change.
5. **Our own WS wrapper** for our `Frame`, with an injection of a socket factory for tests.

## 3. Invariants

1. The turn-view screens do not change: `NetSource` implements `TurnViewSource` (`current`/`send`/`subscribe`) just like `MockSource`.
2. The client does not decide the outcome: `send` only sends the intent; the state comes from the server (`session_state`).
3. Privacy: the WS and REST go with the Bearer token from `useAuth`; the server already checks the ownership of `chat_id`.
4. There are no secrets in the code; the token is taken from `useAuth` and is not kept in the NetSource longer than the request.
5. `npx jest` is green, `npx tsc --noEmit` is clean; `go test ./...` is green.

## 4. The flow

```
SignIn → SessionSelectScreen ──выбор chat_id──▶ SessionScreen (контейнер)
             │  GET /sessions (список)               │ владеет жизненным циклом NetSource
             │  POST /sessions (новая)               │ connect → спиннер → turn-view
             ▼                                        ▼
      sessionsClient (REST, Bearer)          NetSource : TurnViewSource
                                              │  WS /chat/ws?token=&chat_id=
                                              │  send(intent) → message-кадр; резолв на следующий session_state
                                              │  session_state → view; data-дельты → view.narration; done
                                              ▼
                       существующие turn-view экраны (useTurnView) — без изменений
```

---

# Slice A — the server `GET /sessions` (Go)

## A.1 Storage
- `SessionRecord` gets `CreatedAt time.Time`.
- `Store` gets `SessionsByUser(ctx, userID string) ([]SessionRecord, error)`:
  - memStore: filter `s.sessions` by `UserID` (an empty userID does not match the legacy sessions with an empty owner — they are not in the list).
  - pgStore: `SELECT chat_id, case_id, seed, user_id, created_at FROM sessions WHERE user_id=$1 ORDER BY created_at DESC` (+ add `created_at` to the SELECT/scan of the existing `Sessions`, so that `CreatedAt` is filled there too).

## A.2 The handler
- `GET /sessions` under `requireAuth`: `userIDFrom(ctx)` → `SessionsByUser` → `200 [{chat_id, case_id, seed, created_at (unix seconds)}]`. No token → 401.
- `POST /sessions` (creation) already exists — "New game" calls it; it already puts `user_id` from the token.
- Registration: `GET /sessions` is added next to `POST /sessions`; both are behind the gate, when `auth != nil`.

## A.3 Tests (the server)
- memStore `SessionsByUser` returns only the owner's sessions; two users are isolated; an empty owner does not get in.
- The handler: 200 with the list under a token; 401 without a token; foreign sessions are not visible.
- pgStore `SessionsByUser` — gated by `DATABASE_URL` (like phase 6), verified against a live Postgres by the controller.

---

# Slice B — the NetSource transport (the client, the core)

## B.1 Frame (the wire)
`client/src/net/frame.ts` — the type `Frame { id:number; chat_id:string; channel:string; kind:string; op:string; payload?:any; error?:any }` and the op/kind/channel constants, a mirror of the server (`server/frame.go`). Plus the payload types: `inputPayload {token?,text?}`, `textDelta {type:'text',delta,ix}`, `historyPayload {type:'narration',text}`.

## B.2 NetSource
`client/src/net/netSource.ts` — `class NetSource implements TurnViewSource`:
- The constructor: `{ chatId, wsUrl, getToken(): Promise<string>, onAuthLost(): void, makeSocket?: (url) => WebSocketLike }`. `makeSocket` by default is the global `WebSocket`; in tests a fake is injected.
- `current(): TurnView` — an inner `view`, starting with the placeholder `{ version: 0, scene: {…empty}, options: [] }` (the container shows a spinner while `version===0`).
- `connect()`: builds `${wsUrl}?token=${await getToken()}&chat_id=${chatId}`, opens the socket. Frame handling:
  - `op:session_state` (kind:data) → replace the mechanics of the view (scene/options/meters/resolution/… from the payload as a `TurnView`), reset the prose accumulator of the new turn; `emit`; resolve the waiting `send`.
  - `op:message` kind:data payload `{type:'text',delta,ix}` → append `delta` to `view.narration` (the prose accumulator of the turn); `emit`.
  - `op:done` → mark the prose as finished; `emit`.
  - `op:history` payload `{type:'narration',text}` → fill `view.narration` with the ready-made text (a reconnect of a finished turn); `emit`.
  - `op:ping` → answer with a `ping` frame (pong).
  - `kind:error` → `emit` the error state / the callback (not fatal).
- `send(intent: Intent): Promise<TurnView>` — send `op:message` `{token}` or `{text}` with a monotonic `Frame.id` (a client counter, it survives a reconnect — idempotency on the server by id); return a Promise that resolves with the NEXT `session_state`. One waiting resolver per turn (the turns are sequential). A timeout/disconnect → reject.
- `subscribe(listener)`: a `Set` of listeners; `emit` on every change of the view; returns an unsubscribe function.
- Reconnect: an unexpected close → exponential backoff (1s→30s) → `connect()`; the server re-sends `session_state`+`history` by itself. `close()` — an intentional stop (a flag, it muffles the reconnect).
- Auth: a refusal at the handshake/`kind:error code 401` → one `getToken` with a refresh (through useAuth) → reconnect; a repeated refusal → `onAuthLost()` (the container does `logout()`).

## B.3 sessionsClient
`client/src/net/sessionsClient.ts` — `listSessions(token): Promise<SessionSummary[]>`, `createSession(token, caseName, seed?): Promise<{chatId}>` (fetch + `Authorization: Bearer`, mapping snake→camel, like authClient). `SessionSummary { chatId, caseId, seed, createdAt }`.

## B.4 Tests (NetSource)
Injection of a fake socket (a `WebSocketLike` emulator: open/message/close + `push(frame)`):
- after `session_state`: `current()`/`subscribe` give a view with mechanics;
- the `data` deltas accumulate in `view.narration`, `done` finishes it;
- `send(token)` resolves on the next `session_state`;
- reconnect: a close → a repeated connect → a new `session_state` replaces the view;
- a `401` → `getToken` is called for the refresh → reconnect; a repeated `401` → `onAuthLost` is called;
- `history` on a reconnect fills the prose.
sessionsClient — a fetch mock (list/create/401).

---

# Slice C — SessionSelectScreen + the wiring (the client)

## C.1 The selection screen
`client/src/screens/session/SessionSelectScreen.tsx`: on mount `listSessions(token)` → a list (case + the relative time of `createdAt`) + a "New game" button (→ `createSession('harbour')`). The selection/creation sets the current `chatId` and leads into the game. A spinner while the list is loading, an error line on failure.

## C.2 The game container
`client/src/screens/session/SessionScreen.tsx`: builds `new NetSource({ chatId, wsUrl, getToken: () => useAuth token, onAuthLost: () => useAuth.logout() })`, `connect()` on mount, `close()` on unmount. While `view.version===0` — a spinner; on a drop — an unobtrusive "reconnecting" banner; otherwise it renders the existing turn-view via `useTurnView(netSource)` (the screens do not change).

## C.3 The wiring in the app
- The app's gate: `signedIn` → SessionSelectScreen → (a chatId is chosen) → SessionScreen. A small state of the "current chatId" (zustand or locally in the shell).
- `client/src/state/store.ts`: the `source` field is reused for the `TurnViewSource` interface (it is currently hard-wired to `MockSource`); `MockSource` stays available as a dev/offline switch, the production path is the NetSource from the container.

## C.4 Tests (the client, C)
- sessionsClient — see B.4.
- The selection logic (mapping the list→the view model, "new game" → createSession) — a unit test on the pure functions/reducers.
- Rendering the RN screens and the real socket — on a device.

---

## 5. Error handling

- Connecting — a spinner; a drop — an auto-reconnect + a banner, the server's re-send restores the state.
- Losing auth — `onAuthLost` → `logout()` → SignIn.
- An invalid intent — the server's `error` frame → a non-blocking toast, the view does not change.
- `send` during a drop — reject (lean, no outbox); the UI unblocks the input.

## 6. Boundaries (not here)

Free NL text (the server has no parser — the client sends `{token}`/a number); multiplayer and the `user` channel; an offline queue/outbox; optimistic UI; deleting/renaming sessions; choosing a case other than harbour in "New game".

## 7. A note about the branch

The implementation should be done on a fresh branch off `main` (both halves of auth are already in `main`). The three slices are independently reviewable: the server (Go, gated pg), the transport (the client, fake-socket), the screen (the client).
