# Authorization via Google (server + RN client). Design

Date: 2026-08-29
Status: agreed, ready for the plan
Scope: the server (`github.com/kliuchnikovv/dnd`) + the RN client (`client/`)
Basis: the nomi transport (`../genie-api`, `api/internal/auth`, `services/auth_service.go`), ADR-0004 (transport), the server spec `2026-08-21-server-railway-design.md` ("MVP — an anonymous token, Apple-auth later")

## 1. Motivation

The backend is currently open: the WS accepts any non-empty `token`, does not check the signature, sessions are anonymous — anyone who knows the `chat_id` connects to someone else's game. This was a deliberate MVP choice; the time has come to put real protection in place. We implement Google-account sign-in following the nomi model, plus login/registration screens in the client.

## 2. Decisions (agreed)

1. **Google only** (no email/password). The first sign-in = registration.
2. **Private sessions:** `sessions.user_id`, the WS checks ownership of `chat_id`.
3. **With refresh tokens** (like nomi): access 24h + refresh 30d with rotation.
4. **Anonymous sessions are cut off** when the gate is enabled.
5. **The gate is always strict:** the server does not start without `JWT_SECRET`; local/tests go through `DEV_AUTH`.
6. **A and B together**, in one spec; `NetSource` (the client's live socket) is out of scope.

## 3. The nomi model (what we repeat)

The client does Google Sign-In → receives a Google **ID-token** → `POST /auth/google {id_token}` → the server verifies the ID-token via OIDC (audience = the Google client ID) → **finds-or-creates** the user → issues **its own** JWT (HS256) + refresh. The client sends the access as `token` in the WS query and as `Authorization: Bearer` in REST; on a 401 — refresh. nomi's pluggable OAuth (Gmail/Calendar) — not about sign-in, we don't take it.

## 4. Invariants

1. Identity is checked cryptographically: only our JWT, signed with `JWT_SECRET`, is accepted; the Google ID-token is checked against `GOOGLE_CLIENT_ID`.
2. Session privacy: access to a `chat_id` only for the owner (`sessions.user_id`).
3. The layer boundary: the `auth` package lives ABOVE the domain; `core`/`rules`/`store`/`dice`/`cases` know nothing about it; `e2e/architecture_test.go` is green.
4. No prod backdoors: `POST /auth/dev` exists only with `DEV_AUTH=1`.
5. Secrets are not in the code and not in the repository: `JWT_SECRET`, `GOOGLE_CLIENT_ID` come from env. The DB stores the hash of the refresh token, not the token itself.
6. `go test ./...` is green; `architecture_test` is green.

---

# A. The server

## A.1 API contract (the A↔B seam)

- `POST /auth/google` `{ "id_token": "<google-id-token>" }`
  → `200 { "access_token", "refresh_token", "expires_at", "user": {"id","email","name","picture"} }`
  ID-token verification error → `401`.
- `POST /auth/refresh` `{ "refresh_token" }`
  → `200 { "access_token", "refresh_token", "expires_at" }` (rotation: the old refresh is revoked, a new one is issued). Unknown/expired → `401`.
- `GET /me` (Bearer) → `200 { "id","email","name","picture" }`.
- `POST /auth/dev` `{ "email" }` → like `/auth/google`, but without Google. **Only with `DEV_AUTH=1`; otherwise `404`.**
- Existing: `POST /sessions` and `GET /chat/ws` — now behind the gate (see A.4).

## A.2 Data (embed migration `0002_auth.sql`)

```sql
CREATE TABLE IF NOT EXISTS users (
    id         TEXT PRIMARY KEY,           -- uuid
    google_sub TEXT UNIQUE,                -- subject из Google (стабильный id)
    email      TEXT NOT NULL,
    name       TEXT,
    picture    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    token_hash TEXT PRIMARY KEY,           -- sha256(refresh), сам токен не хранится
    user_id    TEXT NOT NULL REFERENCES users(id),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_id TEXT REFERENCES users(id);
```

Old anonymous sessions (`user_id IS NULL`) are unreachable under a strict gate — access requires the owner's match.

## A.3 The `auth` package (above the domain)

- `auth.Verifier` — the interface for verifying the Google ID-token: `Verify(ctx, idToken) (Identity{Sub,Email,Name,Picture}, error)`. The prod implementation is `google.golang.org/api/idtoken` (audience = `GOOGLE_CLIENT_ID`). The tests use a fake verifier without the network.
- `auth.Tokens` — issuing/verification/rotation: `Issue(user) (access, refresh, expiry)`, `Verify(access) (Claims, error)`, `Rotate(refresh) (...)`. JWT HS256 over `JWT_SECRET`; the refresh — random 32 bytes, the DB holds `sha256`.
- `auth.Service` — `GoogleLogin(idToken)`, `Refresh(refresh)`, `Me(userID)`; find-or-create by `google_sub`. The storage is an extension of the server's `Store` (users/refresh_tokens) next to the log.
- Does the package import `net/http`? No — the HTTP handlers stay in `server`; `auth` gives pure logic. `server` calls `auth.Service`.

## A.4 The gate (middleware in `server`)

- REST: `Authorization: Bearer <access>` → `authMiddleware` puts `userID` into the context; missing/broken → `401`.
- WS: the token is in `?token=` (like nomi) → the same parsing before the upgrade; missing/broken → `401` before `websocket.Accept`.
- `POST /sessions`: creates a session with `user_id` from the token.
- `GET /chat/ws`: after the token check — a comparison that the `chat_id` belongs to `userID` (otherwise `403` before the upgrade). The reconnect semantics of phase 5 do not change.
- Strict startup: without `JWT_SECRET` `cmd/server` fails with a clear error; `GOOGLE_CLIENT_ID` is mandatory unless only `DEV_AUTH` is set.

## A.5 Config and dependencies

- Env: `JWT_SECRET` (mandatory), `GOOGLE_CLIENT_ID` (mandatory for a real sign-in), `DEV_AUTH` (off by default).
- The `architecture_test` allowlist: `google.golang.org/api/idtoken`, `github.com/golang-jwt/jwt/v5`, `github.com/google/uuid`.

## A.6 Testing (the server)

- `auth`: a fake `Verifier` → `GoogleLogin` creates/finds the user; `Issue`/`Verify`/`Rotate` (the rotation revokes the old refresh); an expired/foreign refresh → an error.
- `server`: no token → `POST /sessions` and the WS give `401`; a foreign `chat_id` → `403`; your own → ok and the session is under `user_id`; `POST /auth/dev` is 404 without `DEV_AUTH`, ok with it.
- pgStore: users/refresh_tokens CRUD (gated by `DATABASE_URL`, like phase 6).
- The existing server tests are updated: they mint a valid access via `auth` (or `DEV_AUTH`), then go about their business as before.

## A.7 The server's phases

1. The `auth` package: `Verifier`(fake+google), `Tokens`(JWT+refresh), `Service`(find-or-create) — TDD, without the network.
2. Storage: migration `0002`, users/refresh_tokens in the mem- and pg-Store; `sessions.user_id`.
3. Handlers + middleware: `/auth/google`, `/auth/refresh`, `/me`, `/auth/dev`; the REST/WS gate; `chat_id` ownership.
4. The strict startup of `cmd/server`; updating the existing tests; the allowlist; e2e is green.

---

# B. The RN client (`client/`)

The client is a thin renderer of the turn-view on mocks (`TurnViewSource`→`MockSource`). The screens live behind `AppShell`. We add sign-in without touching the gameplay.

## B.1 Composition

- **Google Sign-In:** `expo-auth-session/providers/google` (Expo SDK 57) → a Google **ID-token**. The Google client ids (iOS/Android/web) come from the config (`app.json`/env).
- **Token storage:** `expo-secure-store` (not AsyncStorage) — access+refresh in the protected storage.
- **`src/state/useAuth.ts`** (zustand): `{status:'loading'|'signedOut'|'signedIn', user, tokens}`, the actions `login()`, `logout()`, `refresh()`, `restore()` (reading from the secure-store at startup).
- **`src/net/authClient.ts`:** `googleLogin(idToken)`, `refresh(token)`, `me()`; the base server URL from the config; on a `401` in `me`/future calls — `refresh` and a retry.
- **The shell's gate:** `status==='signedIn'` → the current `AppShell`; otherwise → the **sign-in screen** ("Sign in with Google"). The first sign-in creates an account; an optional light **profile/onboarding screen** (show the name from Google, "Continue").
- The token is ready for the future `NetSource`; `NetSource` itself is out of scope.

## B.2 Screens

- `src/screens/auth/SignInScreen.tsx` — logo/slogan + a "Sign in with Google" button; sign-in errors.
- `src/screens/auth/ProfileScreen.tsx` (optional) — a greeting by the name from Google, an avatar, "Continue". It doubles as the exit point (`logout`).

## B.3 Testing (the client)

- `authClient` against a mock server (success/`401`/refresh-retry).
- `useAuth` — reducers/status transitions; `restore` from the secure-store (a mock).
- Gate rendering: `signedOut`→SignInScreen, `signedIn`→AppShell (without touching the network).

## B.4 The client's phases

1. `useAuth` + `authClient` + the secure-store — TDD (mocks).
2. `SignInScreen` + the Google provider; the gate in the shell.
3. `ProfileScreen`/onboarding + `logout`.

---

## Boundaries (not here)

- Email/password; `NetSource` (the client's live socket ↔ the server); multi-account and "log out of all devices"; rotation of `JWT_SECRET`; rate-limiting on `/auth/*`; Apple-auth.

## A note about the branch

The server layer (`worktree-server-railway`) is finished and is waiting to be merged into `main`. This feature is a separate epic; the implementation should be done on a fresh branch off the updated `main` (after the merge), and not on top of server-railway.
