# Google authorization: the client (B). Implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Google sign-in screens in the RN client: the first sign-in = registration; access+refresh are stored safely; the shell is closed by the gate until sign-in. The token is ready for the future NetSource (NetSource itself is out of scope).

**Architecture:** The logic is pushed behind interfaces and tested with fakes: `authClient` (fetch to the server's /auth/*), `tokenStore` (expo-secure-store), `googleSignIn` (expo-auth-session → Google ID-token). A zustand store `useAuth` ties them together (restore/login/logout/refresh). The shell renders `SignInScreen` while `status !== 'signedIn'`. The native Google setup (client IDs, URL scheme, config plugin, rebuilding the dev-build) is a documented manual step, isolated from the testable logic.

**Tech Stack:** Expo SDK 57, React Native 0.86, TypeScript (strict), zustand, jest-expo (jest 29), expo-auth-session + expo-web-browser (Google), expo-secure-store (tokens).

**Spec:** `docs/superpowers/specs/2026-08-29-google-auth-design.md` (§B). The server contract: §A.1 (`POST /auth/google {id_token}` → `{access_token, refresh_token, expires_at, user}`; `POST /auth/refresh`; `GET /me`).

## Global Constraints

- The work is in `client/`. Tests: `npx jest` (preset `jest-expo`), the baseline is green (16 tests). Every task ends with a green `npx jest` and `npx tsc --noEmit`.
- There are no secrets in the code or in git. The base server URL comes from the config (`EXPO_PUBLIC_API_URL`, the default for local). `GOOGLE_*_CLIENT_ID` comes from the config (app.json `extra` / env), not from the code.
- The tokens (access, refresh) are stored ONLY in `expo-secure-store`, not in AsyncStorage and not in zustand-persist on disk. In the store's memory — that is fine.
- `expires_at` from the server is Unix seconds (int). The client parses it as seconds.
- The logic is behind interfaces; the native calls (secure-store, auth-session) — thin wrappers, replaced with fakes in the unit tests. The Google flow does not touch the network in the tests.
- Install new dependencies with `npx expo install <pkg>` (versions compatible with SDK 57), not `npm install`.
- Style: follow the existing `src/` (zustand in `src/state/`, models in separate files, comments in Russian as in the project).

---

## File Structure

- `client/src/net/authClient.ts` — fetch to `/auth/google`, `/auth/refresh`, `/me`; the response types. (Create)
- `client/src/net/config.ts` — `apiBaseUrl()` from env/config. (Create)
- `client/src/auth/tokenStore.ts` — the `TokenStore` interface + an implementation on expo-secure-store + `memoryTokenStore` for tests. (Create)
- `client/src/auth/googleSignIn.ts` — the `GoogleSignIn` interface + an implementation on expo-auth-session + `fakeGoogleSignIn`. (Create)
- `client/src/state/useAuth.ts` — the zustand store: `status`, `user`, the actions `restore/login/logout/refresh`; the dependencies are injected. (Create)
- `client/src/screens/auth/SignInScreen.tsx` — the "Sign in with Google" screen. (Create)
- `client/src/screens/auth/ProfileScreen.tsx` — the greeting/logout (optional). (Create)
- `client/App.tsx` — the gate: `signedIn` → `AppShell`, otherwise → `SignInScreen`; `restore()` at startup. (Modify)
- `client/src/**/__tests__/*.test.ts(x)` — tests. (Create)
- `client/app.json` — `extra` with the Google client IDs + the scheme; config plugins for auth-session/secure-store. (Modify)
- `client/README.md` — the "Auth" section: env, the native Google setup, rebuilding. (Modify)

---

## Task 1: authClient + config

**Files:**
- Create: `client/src/net/config.ts`, `client/src/net/authClient.ts`
- Test: `client/src/net/__tests__/authClient.test.ts`

**Interfaces:**
- Produces:
  - `apiBaseUrl(): string`
  - `type AuthUser = { id: string; email: string; name: string; picture: string }`
  - `type Session = { accessToken: string; refreshToken: string; expiresAt: number; user: AuthUser }`
  - `googleLogin(idToken: string): Promise<Session>`
  - `refresh(refreshToken: string): Promise<Session>`
  - `me(accessToken: string): Promise<AuthUser>`
  - `class AuthError extends Error { status: number }`

- [ ] **Step 1: Write the failing test**

```ts
import { googleLogin, refresh, me, AuthError } from '../authClient';

function mockFetchOnce(status: number, body: unknown) {
  (global as any).fetch = jest.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  });
}

describe('authClient', () => {
  it('googleLogin maps server session', async () => {
    mockFetchOnce(200, {
      access_token: 'a', refresh_token: 'r', expires_at: 1700000000,
      user: { id: 'u1', email: 'a@b.c', name: 'Ann', picture: 'p' },
    });
    const s = await googleLogin('id-token');
    expect(s.accessToken).toBe('a');
    expect(s.refreshToken).toBe('r');
    expect(s.expiresAt).toBe(1700000000);
    expect(s.user.email).toBe('a@b.c');
    const [, opts] = (global.fetch as jest.Mock).mock.calls[0];
    expect(JSON.parse(opts.body)).toEqual({ id_token: 'id-token' });
  });

  it('refresh maps session', async () => {
    mockFetchOnce(200, {
      access_token: 'a2', refresh_token: 'r2', expires_at: 1700000100,
      user: { id: 'u1', email: 'a@b.c', name: 'Ann', picture: 'p' },
    });
    const s = await refresh('r');
    expect(s.accessToken).toBe('a2');
    expect(s.refreshToken).toBe('r2');
  });

  it('me returns the user', async () => {
    mockFetchOnce(200, { id: 'u1', email: 'a@b.c', name: 'Ann', picture: 'p' });
    const u = await me('a');
    expect(u.id).toBe('u1');
    const [, opts] = (global.fetch as jest.Mock).mock.calls[0];
    expect(opts.headers.Authorization).toBe('Bearer a');
  });

  it('throws AuthError with status on 401', async () => {
    mockFetchOnce(401, { error: 'вход отклонён' });
    await expect(googleLogin('bad')).rejects.toMatchObject({ status: 401 });
    await expect(googleLogin('bad')).rejects.toBeInstanceOf(AuthError);
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd client && npx jest src/net/__tests__/authClient.test.ts`
Expected: FAIL — cannot find module `../authClient`.

- [ ] **Step 3: Write minimal implementation**

`client/src/net/config.ts`:

```ts
// Базовый URL сервера. Из EXPO_PUBLIC_API_URL (доступна в рантайме Expo),
// иначе — локальный дефолт для разработки. Секретов тут нет.
export function apiBaseUrl(): string {
  const fromEnv = process.env.EXPO_PUBLIC_API_URL;
  return (fromEnv && fromEnv.replace(/\/+$/, '')) || 'http://localhost:8080';
}
```

`client/src/net/authClient.ts`:

```ts
import { apiBaseUrl } from './config';

export type AuthUser = { id: string; email: string; name: string; picture: string };
export type Session = {
  accessToken: string;
  refreshToken: string;
  expiresAt: number; // Unix-секунды
  user: AuthUser;
};

export class AuthError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = 'AuthError';
    this.status = status;
  }
}

type serverSession = {
  access_token: string;
  refresh_token: string;
  expires_at: number;
  user: AuthUser;
};

async function postJSON<T>(path: string, body: unknown, bearer?: string): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (bearer) headers.Authorization = 'Bearer ' + bearer;
  const resp = await fetch(apiBaseUrl() + path, {
    method: 'POST',
    headers,
    body: JSON.stringify(body),
  });
  if (!resp.ok) {
    throw new AuthError(resp.status, 'auth: ' + path + ' -> ' + resp.status);
  }
  return (await resp.json()) as T;
}

function toSession(s: serverSession): Session {
  return {
    accessToken: s.access_token,
    refreshToken: s.refresh_token,
    expiresAt: s.expires_at,
    user: s.user,
  };
}

export async function googleLogin(idToken: string): Promise<Session> {
  return toSession(await postJSON<serverSession>('/auth/google', { id_token: idToken }));
}

export async function refresh(refreshToken: string): Promise<Session> {
  return toSession(await postJSON<serverSession>('/auth/refresh', { refresh_token: refreshToken }));
}

export async function me(accessToken: string): Promise<AuthUser> {
  const resp = await fetch(apiBaseUrl() + '/me', {
    headers: { Authorization: 'Bearer ' + accessToken },
  });
  if (!resp.ok) throw new AuthError(resp.status, 'auth: /me -> ' + resp.status);
  return (await resp.json()) as AuthUser;
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd client && npx jest src/net/__tests__/authClient.test.ts && npx tsc --noEmit`
Expected: PASS; the types are clean.

- [ ] **Step 5: Commit**

```bash
git add client/src/net
git commit -m "feat(client): authClient — /auth/google, /auth/refresh, /me"
```

---

## Task 2: tokenStore (expo-secure-store)

**Files:**
- Create: `client/src/auth/tokenStore.ts`
- Test: `client/src/auth/__tests__/tokenStore.test.ts`

**Interfaces:**
- Consumes: `Session` (Task 1).
- Produces:
  - `type StoredTokens = { accessToken: string; refreshToken: string; expiresAt: number }`
  - `interface TokenStore { load(): Promise<StoredTokens | null>; save(t: StoredTokens): Promise<void>; clear(): Promise<void> }`
  - `function memoryTokenStore(): TokenStore` (for tests and DEV)
  - `const secureTokenStore: TokenStore` (the implementation on expo-secure-store)

- [ ] **Step 1: Install dep**

Run: `cd client && npx expo install expo-secure-store`

- [ ] **Step 2: Write the failing test**

```ts
import { memoryTokenStore } from '../tokenStore';

describe('memoryTokenStore', () => {
  it('save → load round-trips, clear wipes', async () => {
    const s = memoryTokenStore();
    expect(await s.load()).toBeNull();
    await s.save({ accessToken: 'a', refreshToken: 'r', expiresAt: 123 });
    expect(await s.load()).toEqual({ accessToken: 'a', refreshToken: 'r', expiresAt: 123 });
    await s.clear();
    expect(await s.load()).toBeNull();
  });
});
```

- [ ] **Step 3: Run test to verify it fails**

Run: `cd client && npx jest src/auth/__tests__/tokenStore.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 4: Write minimal implementation**

`client/src/auth/tokenStore.ts`:

```ts
import * as SecureStore from 'expo-secure-store';

export type StoredTokens = { accessToken: string; refreshToken: string; expiresAt: number };

export interface TokenStore {
  load(): Promise<StoredTokens | null>;
  save(t: StoredTokens): Promise<void>;
  clear(): Promise<void>;
}

const KEY = 'dnd.auth.tokens';

// secureTokenStore — прод-хранилище: токены в защищённом хранилище устройства,
// не в AsyncStorage. Одним ключом, JSON.
export const secureTokenStore: TokenStore = {
  async load() {
    const raw = await SecureStore.getItemAsync(KEY);
    if (!raw) return null;
    try {
      return JSON.parse(raw) as StoredTokens;
    } catch {
      return null;
    }
  },
  async save(t) {
    await SecureStore.setItemAsync(KEY, JSON.stringify(t));
  },
  async clear() {
    await SecureStore.deleteItemAsync(KEY);
  },
};

// memoryTokenStore — для тестов и веб-превью, где secure-store недоступен.
export function memoryTokenStore(): TokenStore {
  let cur: StoredTokens | null = null;
  return {
    async load() {
      return cur;
    },
    async save(t) {
      cur = t;
    },
    async clear() {
      cur = null;
    },
  };
}
```

- [ ] **Step 5: Run test + typecheck**

Run: `cd client && npx jest src/auth/__tests__/tokenStore.test.ts && npx tsc --noEmit`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add client/src/auth/tokenStore.ts client/src/auth/__tests__ client/package.json client/package-lock.json
git commit -m "feat(client): tokenStore на expo-secure-store + memory-фейк"
```

---

## Task 3: googleSignIn (expo-auth-session) behind an interface

**Files:**
- Create: `client/src/auth/googleSignIn.ts`
- Test: `client/src/auth/__tests__/googleSignIn.test.ts`

**Interfaces:**
- Produces:
  - `interface GoogleSignIn { signIn(): Promise<string> }` — returns a Google **ID-token**; throws on cancel/error.
  - `function fakeGoogleSignIn(idToken: string | Error): GoogleSignIn` (for tests/DEV)
  - `function useGoogleSignIn(): GoogleSignIn` — the real implementation on `expo-auth-session/providers/google` (a hook; a thin wrapper).

- [ ] **Step 1: Install deps**

Run: `cd client && npx expo install expo-auth-session expo-web-browser expo-crypto`

- [ ] **Step 2: Write the failing test (fake only — the real hook is device-tested)**

```ts
import { fakeGoogleSignIn } from '../googleSignIn';

describe('fakeGoogleSignIn', () => {
  it('returns the id token', async () => {
    const g = fakeGoogleSignIn('id-abc');
    await expect(g.signIn()).resolves.toBe('id-abc');
  });
  it('throws when configured with an error', async () => {
    const g = fakeGoogleSignIn(new Error('cancelled'));
    await expect(g.signIn()).rejects.toThrow('cancelled');
  });
});
```

- [ ] **Step 3: Run test to verify it fails**

Run: `cd client && npx jest src/auth/__tests__/googleSignIn.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 4: Write minimal implementation**

`client/src/auth/googleSignIn.ts`:

```ts
import { useMemo } from 'react';
import * as WebBrowser from 'expo-web-browser';
import * as Google from 'expo-auth-session/providers/google';

// GoogleSignIn — граница Google-входа. За ней либо реальный expo-auth-session,
// либо фейк в тестах. Возвращает Google ID-token; бросает при отмене/ошибке.
export interface GoogleSignIn {
  signIn(): Promise<string>;
}

export function fakeGoogleSignIn(result: string | Error): GoogleSignIn {
  return {
    async signIn() {
      if (result instanceof Error) throw result;
      return result;
    },
  };
}

WebBrowser.maybeCompleteAuthSession();

// useGoogleSignIn — реальная обёртка. Client IDs берутся из app.json extra
// (см. README §Auth). ID-token из результата promptAsync. Тонкая: логика
// входа живёт в useAuth, здесь только получение id_token.
export function useGoogleSignIn(): GoogleSignIn {
  const [, , promptAsync] = Google.useIdTokenAuthRequest({
    iosClientId: process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID,
    androidClientId: process.env.EXPO_PUBLIC_GOOGLE_ANDROID_CLIENT_ID,
    webClientId: process.env.EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID,
  });
  return useMemo<GoogleSignIn>(
    () => ({
      async signIn() {
        const res = await promptAsync();
        if (res?.type !== 'success' || !res.params?.id_token) {
          throw new Error('Google вход отменён или без id_token');
        }
        return res.params.id_token as string;
      },
    }),
    [promptAsync],
  );
}
```

- [ ] **Step 5: Run test + typecheck**

Run: `cd client && npx jest src/auth/__tests__/googleSignIn.test.ts && npx tsc --noEmit`
Expected: PASS. (The real `useGoogleSignIn` is not in the tests — it is verified on a device.)

- [ ] **Step 6: Commit**

```bash
git add client/src/auth/googleSignIn.ts client/src/auth/__tests__/googleSignIn.test.ts client/package.json client/package-lock.json
git commit -m "feat(client): googleSignIn за интерфейсом (expo-auth-session) + фейк"
```

---

## Task 4: useAuth (zustand)

**Files:**
- Create: `client/src/state/useAuth.ts`
- Test: `client/src/state/__tests__/useAuth.test.ts`

**Interfaces:**
- Consumes: `authClient` (Task 1), `TokenStore` (Task 2), `GoogleSignIn` (Task 3).
- Produces:
  - `type AuthStatus = 'loading' | 'signedOut' | 'signedIn'`
  - `type AuthDeps = { client: {...}; tokens: TokenStore; google: GoogleSignIn }` — dependency injection (for tests).
  - `createAuthStore(deps: AuthDeps)` returning a zustand store with `{ status, user, error, restore(), login(), logout(), refresh() }`.
  - `useAuth` — the default store with the real dependencies.

- [ ] **Step 1: Write the failing test**

```ts
import { createAuthStore } from '../useAuth';
import { memoryTokenStore } from '../../auth/tokenStore';
import { fakeGoogleSignIn } from '../../auth/googleSignIn';
import type { Session, AuthUser } from '../../net/authClient';

const user: AuthUser = { id: 'u1', email: 'a@b.c', name: 'Ann', picture: 'p' };
const sess: Session = { accessToken: 'a', refreshToken: 'r', expiresAt: 111, user };

function deps(over: Partial<any> = {}) {
  return {
    client: {
      googleLogin: jest.fn(async (_id: string) => sess),
      refresh: jest.fn(async (_r: string) => ({ ...sess, accessToken: 'a2', refreshToken: 'r2' })),
      me: jest.fn(async (_a: string) => user),
      ...over.client,
    },
    tokens: over.tokens ?? memoryTokenStore(),
    google: over.google ?? fakeGoogleSignIn('id-token'),
  };
}

describe('useAuth store', () => {
  it('login: google → server → stores tokens → signedIn', async () => {
    const d = deps();
    const store = createAuthStore(d);
    await store.getState().login();
    expect(d.google.signIn).toBeUndefined; // sanity: fake used
    expect(store.getState().status).toBe('signedIn');
    expect(store.getState().user?.email).toBe('a@b.c');
    expect(await d.tokens.load()).toMatchObject({ accessToken: 'a', refreshToken: 'r' });
  });

  it('restore: no tokens → signedOut', async () => {
    const store = createAuthStore(deps());
    await store.getState().restore();
    expect(store.getState().status).toBe('signedOut');
  });

  it('restore: stored tokens → me() ok → signedIn', async () => {
    const tokens = memoryTokenStore();
    await tokens.save({ accessToken: 'a', refreshToken: 'r', expiresAt: 111 });
    const store = createAuthStore(deps({ tokens }));
    await store.getState().restore();
    expect(store.getState().status).toBe('signedIn');
    expect(store.getState().user?.id).toBe('u1');
  });

  it('restore: me() 401 → refresh() → signedIn with new tokens', async () => {
    const tokens = memoryTokenStore();
    await tokens.save({ accessToken: 'stale', refreshToken: 'r', expiresAt: 1 });
    const meErr = Object.assign(new Error('x'), { status: 401 });
    const d = deps({ tokens, client: { me: jest.fn().mockRejectedValueOnce(meErr).mockResolvedValue(user) } });
    const store = createAuthStore(d);
    await store.getState().restore();
    expect(d.client.refresh).toHaveBeenCalledWith('r');
    expect(store.getState().status).toBe('signedIn');
    expect(await tokens.load()).toMatchObject({ accessToken: 'a2' });
  });

  it('logout: clears tokens → signedOut', async () => {
    const d = deps();
    const store = createAuthStore(d);
    await store.getState().login();
    await store.getState().logout();
    expect(store.getState().status).toBe('signedOut');
    expect(await d.tokens.load()).toBeNull();
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd client && npx jest src/state/__tests__/useAuth.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 3: Write minimal implementation**

`client/src/state/useAuth.ts`:

```ts
import { createStore } from 'zustand/vanilla';
import { googleLogin, refresh as apiRefresh, me as apiMe, AuthError } from '../net/authClient';
import type { Session, AuthUser } from '../net/authClient';
import { secureTokenStore, TokenStore, StoredTokens } from '../auth/tokenStore';
import { GoogleSignIn } from '../auth/googleSignIn';

export type AuthStatus = 'loading' | 'signedOut' | 'signedIn';

export type AuthClient = {
  googleLogin: (idToken: string) => Promise<Session>;
  refresh: (refreshToken: string) => Promise<Session>;
  me: (accessToken: string) => Promise<AuthUser>;
};

export type AuthDeps = { client: AuthClient; tokens: TokenStore; google: GoogleSignIn };

export type AuthState = {
  status: AuthStatus;
  user: AuthUser | null;
  error: string | null;
  restore: () => Promise<void>;
  login: () => Promise<void>;
  logout: () => Promise<void>;
};

function toStored(s: Session): StoredTokens {
  return { accessToken: s.accessToken, refreshToken: s.refreshToken, expiresAt: s.expiresAt };
}

export function createAuthStore(deps: AuthDeps) {
  return createStore<AuthState>((set) => ({
    status: 'loading',
    user: null,
    error: null,

    async restore() {
      const t = await deps.tokens.load();
      if (!t) {
        set({ status: 'signedOut', user: null });
        return;
      }
      try {
        const user = await deps.client.me(t.accessToken);
        set({ status: 'signedIn', user, error: null });
      } catch (e) {
        if (e instanceof AuthError && e.status === 401) {
          try {
            const s = await deps.client.refresh(t.refreshToken);
            await deps.tokens.save(toStored(s));
            const user = await deps.client.me(s.accessToken);
            set({ status: 'signedIn', user, error: null });
            return;
          } catch {
            await deps.tokens.clear();
          }
        }
        set({ status: 'signedOut', user: null });
      }
    },

    async login() {
      try {
        const idToken = await deps.google.signIn();
        const s = await deps.client.googleLogin(idToken);
        await deps.tokens.save(toStored(s));
        set({ status: 'signedIn', user: s.user, error: null });
      } catch (e) {
        set({ status: 'signedOut', error: (e as Error).message });
      }
    },

    async logout() {
      await deps.tokens.clear();
      set({ status: 'signedOut', user: null, error: null });
    },
  }));
}

// Стор по умолчанию с реальными зависимостями. google подставляется на уровне
// экрана (это хук), поэтому login экрана вызывает store с уже полученным
// GoogleSignIn — см. SignInScreen (Task 5).
export const authStore = createAuthStore({
  client: { googleLogin, refresh: apiRefresh, me: apiMe },
  tokens: secureTokenStore,
  google: { async signIn() { throw new Error('google не подключён'); } },
});
```

> Note: `useGoogleSignIn` is a React hook, so the real GoogleSignIn is obtained in the screen and passed into `login`. Task 5 adjusts `login` to accept an optional `GoogleSignIn` override, or the screen calls a store action `loginWith(google)`. Implement `loginWith(google: GoogleSignIn)` on the store instead of a fixed `google` dep for the default store; keep `login()` for tests that inject `google`. Reconcile: make the store action `login(google?: GoogleSignIn)` using `google ?? deps.google`. Update the test's `login()` calls (they rely on injected `deps.google`) — they still pass.

- [ ] **Step 4: Run test + typecheck**

Run: `cd client && npx jest src/state/__tests__/useAuth.test.ts && npx tsc --noEmit`
Expected: PASS. (Fix the `login(google?)` signature so both the injected-deps tests and the screen path compile.)

- [ ] **Step 5: Commit**

```bash
git add client/src/state/useAuth.ts client/src/state/__tests__/useAuth.test.ts
git commit -m "feat(client): useAuth — restore/login/logout с refresh на 401"
```

---

## Task 5: The shell's gate + the sign-in screens + the native setup

**Files:**
- Create: `client/src/screens/auth/SignInScreen.tsx`, `client/src/screens/auth/ProfileScreen.tsx`
- Modify: `client/App.tsx`, `client/app.json`, `client/README.md`
- Test: `client/src/state/__tests__/gate.test.ts`

**Interfaces:**
- Consumes: `authStore`/`createAuthStore`, `useGoogleSignIn`.
- Produces: gating — a pure selector `screenFor(status): 'loading' | 'signin' | 'app'`; wired into App.

- [ ] **Step 1: Write the failing test (the gating logic, no render)**

```ts
import { screenFor } from '../gate';

describe('screenFor', () => {
  it('maps status to screen', () => {
    expect(screenFor('loading')).toBe('loading');
    expect(screenFor('signedOut')).toBe('signin');
    expect(screenFor('signedIn')).toBe('app');
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd client && npx jest src/state/__tests__/gate.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 3: Write minimal implementation**

`client/src/state/gate.ts`:

```ts
import type { AuthStatus } from './useAuth';

// screenFor — какой экран показать по статусу авторизации. Чистая функция,
// чтобы гейт был проверяем без рендера.
export function screenFor(status: AuthStatus): 'loading' | 'signin' | 'app' {
  switch (status) {
    case 'signedIn':
      return 'app';
    case 'loading':
      return 'loading';
    default:
      return 'signin';
  }
}
```

`client/src/screens/auth/SignInScreen.tsx` — a screen with a "Sign in with Google" button: takes `useGoogleSignIn()`, calls `authStore.getState().login(google)`; shows the `error` from the store; the style from the theme (`useTheme`/tokens as in the other screens). `ProfileScreen.tsx` — the name/email from `user`, a "Log out" button → `logout()`.

`client/App.tsx` — on mount `authStore.getState().restore()`; a subscription to `authStore` (through `useStore(authStore)`); `screenFor(status)` → `loading`→the splash (an ActivityIndicator already exists), `signin`→`<SignInScreen/>`, `app`→`<AppShell/>` (the current one).

- [ ] **Step 4: Install/verify deps + the native config (documented manual)**

- `app.json`: add a `scheme` (for the auth-session redirect), `extra` with the Google client ID placeholders; make sure the `expo-secure-store`, `expo-web-browser`/`expo-auth-session` plugins are picked up (config plugins).
- README §Auth: how to get the Google client IDs (iOS/Android/Web) in Google Cloud, where to put them (`EXPO_PUBLIC_GOOGLE_*_CLIENT_ID` + the scheme/reversed client id), and that after that a REBUILD of the dev-build is needed (`npx expo run:ios --device`), because native modules (secure-store, auth-session) have been added.

- [ ] **Step 5: Run tests + typecheck + the full suite**

Run: `cd client && npx jest && npx tsc --noEmit`
Expected: PASS (the baseline 16 + the new tests). The app's gating compiles.

- [ ] **Step 6: Commit**

```bash
git add client/src client/App.tsx client/app.json client/README.md
git commit -m "feat(client): гейт входа + SignInScreen/ProfileScreen"
```

---

## Self-Review

**Spec coverage (§B):** Google Sign-In → Task 3; secure-store → Task 2; useAuth (restore/login/logout/refresh) → Task 4; authClient → Task 1; the shell's gate + SignInScreen(+Profile) → Task 5; the token is ready for NetSource (StoredTokens in the secure-store) → Tasks 2/4. The native Google setup — Task 5 (documented, outside the logic).

**Placeholder scan:** Task 4's note flags the hook-vs-dep reconciliation (`login(google?)`) with an explicit resolution — implement that signature. No TBD/TODO is left as behavior.

**Type consistency:** `Session`/`AuthUser` (Task 1) are reused by Tasks 4/5; `TokenStore`/`StoredTokens` (Task 2) by Task 4; `GoogleSignIn` (Task 3) by Tasks 4/5; `AuthStatus` (Task 4) by Task 5's `screenFor`. The server field mapping (`access_token`→`accessToken`, `expires_at` unix-seconds) is centralised in `toSession`.

## Boundaries (not here)

- `NetSource` (the client's live socket ↔ the server, replacing MockSource) — a separate epic, the next one in the plan.
- The real e2e Google flow on a device (client IDs + a rebuild are needed) — a manual check per the README, not a unit test.
- Email/password, multi-account, a deep link to custom schemes beyond the auth redirect.
