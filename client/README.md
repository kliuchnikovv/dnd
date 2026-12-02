# Дознание — RN-клиент (тонкий рендерер turn-view)

Мобильный клиент (React Native / Expo, iOS-first) детективной RPG «Дознание». Клиент —
**тонкий недоверенный рендерер `turn-view`** (ADR-0001/0004/0006): не считает состояние, не владеет
каноном, не решает исход. Рисует типизированный вид, шлёт интенты непрозрачными токенами, сервер
валидирует. Серверный транспорт (HTTP/WebSocket) живёт в [`cmd/server`](../cmd/server) / [`server/`](../server).

## Запуск

```bash
cd client
npm install
npm run ios        # нативный dev-билд в симулятор (нужен Xcode + CocoaPods)
npm run type-check # tsc --noEmit
npm test           # jest: плумбинг, паритет контракта, guard агностичности
```

Сервер поднимается отдельно:

```bash
cd .. && go run ./cmd/server        # или JWT_SECRET=... DEV_AUTH=1 go run ./cmd/server
```

Без `EXPO_PUBLIC_API_URL` клиент берёт `http://localhost:8080`. Каталог дел и персонажи — с сервера,
поэтому без работающего сервера экран создания персонажа показать нечего: каталога нет, а значит
нет и выбора. Это честно — офлайн-путь клиента это мок-фикстуры готовой игры (`src/mocks/haven/`),
а не её создание.

> Примечание про locale: если `pod install` падает с `Encoding::CompatibilityError (ASCII-8BIT)`,
> запускайте с `LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8`.

Expo Go на симуляторе может быть старее SDK 57 («requires newer Expo Go») — тогда только нативный
билд (`npm run ios`) или обновлённый Expo Go.

## Не-переговорные принципы (держать во всём коде)

1. **Тонкий/недоверенный** — никакой игровой логики; состояние только из `turn-view`.
2. **Дескрипторы, не конкретика** (ADR-0006) — `Meter`/`Resolution` от правила, `Panel` от сценария.
   Рендерер не знает слов «grit»/«d20»/«casebook»/слотов who/how/when/why. Их называет только
   конфиг-слой (`src/mocks/haven/skin.ts`, как `cli/refview.go` в ядре). Следит guard-тест
   `src/components/turnview/__tests__/agnostic.test.ts`.
3. **Минимализм через surfacing** — рисуем только `Surface:true` (зеркало `cli/render.go`).
4. **Интент — непрозрачный токен** — тап шлёт `Option.token`/`PanelItem.token` как есть.
5. **Проза — контент** — текст в безопасном контейнере, по нему не навигируем.
6. **Лист персонажа — язык правила** — клиент его не строит и не читает. Каталог архетипов и лист
   приходят с сервера (`GET /rulesets/{kind}/archetypes`, `POST /characters`); клиент выбирает
   архетип по id и показывает то, что сказал сервер.

## Структура

```
src/
  ds/              вендор @genie/ds (Card/Text/Chip/Button/… — API без изменений)
  theme/           вендор тем nomi + ThemeContext; nightDetective.ts (тема «Ночной детектив») + fonts
  turnview/        types.ts — TS-ЗЕРКАЛО view/turnview.go; intents.ts; source.ts (TurnViewSource/MockSource)
  mocks/haven/     фикстуры дела «Гавань» (typed TurnView) + skin.ts (окраска мер, конфиг-слой)
  mocks/app.ts     app-level view-модели (Хаб/Лента Мира) — ПОКА без серверного контракта
  components/turnview/  обобщённый рендерер: MeterRow, ResolutionCard, NarrationFeed, OptionsRail,
                        Panel, MapGraph, Participants, Composer, StreamingCursor
  components/Icon.tsx   линейные SVG-иконки
  components/vignette/  VignetteScreen — виньеточный вид сессии (свой рантайм, ADR-0009)
  screens/         SceneScreen(6b) DialogueScreen(10a) MapScreen(9a) DossierScreen(8a)
                   HubScreen(13b) WorldFeedScreen(15a) CharacterCreateScreen(14a) + SessionScreen (роутер)
  screens/auth/    SignInScreen, ProfileScreen — вход/профиль (см. §Auth)
  screens/session/ SessionSelectScreen (герой → дело → старт), SessionScreen (мост к NetSource)
  navigation/      FloatingDock(12a) + AppShell (маршрутизация табов)
  auth/            googleSignIn.ts (GoogleSignIn/useGoogleSignIn), tokenStore.ts (secure-store)
  net/             authClient.ts (/auth/google, /auth/refresh, /me), cases.ts (GET /cases),
                   sessionsClient.ts (GET/POST /sessions), charactersClient.ts (POST /characters,
                   GET /rulesets/{kind}/archetypes), config.ts (apiBaseUrl),
                   netSource.ts + vignetteNetSource.ts (WS-источники вида)
  state/           store.ts (zustand: таб + источник), useTurnView (привязка источника к экрану),
                   useAuth.ts (authStore/createAuthStore), gate.ts (screenFor — гейт App.tsx),
                   characters.ts (персонажи: запись серверного id)
```

Сессионный под-экран выбирается **из данных вида** (`sessionModeOf`): карта → MapScreen, всплывшая
панель → DossierScreen, игрок в разговоре → DialogueScreen, иначе SceneScreen. Клиент не
интерпретирует токены для навигации.

## Путь игрока

1. **Вход** — Google (`expo-auth-session`), токены в `expo-secure-store`.
2. **Выбор сессии** — персонажи (локальный список записей серверных id) → совместимые дела
   (фильтр по `ruleset` персонажа и дела) → «Начать».
3. **Игра** — WS-источник, `session_state` → рендер вида; действия — интенты непрозрачными
   токенами.

Виньетка — отдельный вид сессии (`kind: "vignette"` в каталоге), и App решает по нему, какой экран
монтировать: `VignetteScreen` или turn-view.

## Auth

Клиент гейтит приложение по статусу `useAuth()`/`authStore` (`src/state/gate.ts`,
`screenFor`): `loading` → сплэш (текущий ActivityIndicator), `signedOut` →
`SignInScreen`, `signedIn` → `AppShell`. Вход — Google (`expo-auth-session`),
токены — `expo-secure-store` (`src/auth/tokenStore.ts`).

### Google client IDs

1. В [Google Cloud Console](https://console.cloud.google.com/) → APIs & Services →
   Credentials создать OAuth 2.0 Client ID для **iOS**, **Android** и **Web**
   (тип «Web application» нужен даже для мобильного flow — им подписывается ID-token).
   - iOS: bundle id `com.kliuchnikovv.client` (см. `app.json` → `ios.bundleIdentifier`).
   - Android: package name + SHA-1 dev-keystore.
   - Web: используется как `webClientId` в `expo-auth-session` (audience ID-токена).
2. Значения положить в `client/.env` (не коммитить):
   ```
   EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID=...apps.googleusercontent.com
   EXPO_PUBLIC_GOOGLE_ANDROID_CLIENT_ID=...apps.googleusercontent.com
   EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID=...apps.googleusercontent.com
   EXPO_PUBLIC_API_URL=http://localhost:8080
   ```
   Код читает их через `process.env.EXPO_PUBLIC_*` (`src/auth/googleSignIn.ts`,
   `src/net/config.ts`) — доступны в рантайме Expo без доп. настройки. `app.json` →
   `expo.extra.googleAuth` содержит только плейсхолдеры-документацию (куда класть
   client ID), рантайм их не читает.
3. Redirect-схема — `app.json` → `expo.scheme` (`dnd-client`); нативные модули
   auth — `expo-auth-session`, `expo-web-browser`, `expo-secure-store`.
4. **После добавления/смены client ID нужен пересбор dev-билда**
   (`npx expo run:ios --device` / `npx expo run:android`), т.к. `expo-secure-store` и
   `expo-auth-session` — нативные модули, а не JS-конфигурация; `expo start` их не
   подхватит без нового нативного билда.

Реальный e2e-проход через Google на устройстве — ручная проверка (client IDs +
пересборка нужны), не юнит-тест.

## Отклонения от исходного плана (осознанные)

- **SDK 57, не 54.** `create-expo-app` дал текущий стабильный SDK 57 (RN 0.86, reanimated 4).
  Донор — SDK 54; вендоренные компоненты на стандартных RN-примитивах перенеслись без правок.
- **Диалог и док построены на turn-view рендерере, а не вендорингом `ChatView`/`MainTabs`.**
  Дерево зависимостей `ChatView` (react-native-markdown-display, модель `Message` из nomi) тяжёлое и
  не ложится на мок-контракт; `DialogueScreen` собран на `NarrationFeed` + пузыри + `OptionsRail`,
  `FloatingDock` — свой по спекам `12a`. Переиспользована архитектура ДС (`@genie/ds`) и паттерны,
  но не их код 1:1.
- **`@gorhom/bottom-sheet` установлен, но командная область сессии пока — инлайн-композер.**
  Bottom-sheet вариант («меры + вход в панели») — следующий заход.
- **Персонажа создаёт сервер.** Каталог архетипов и лист персонажа — язык правила; клиент
  показывает то, что прислал сервер, и хранит id. Копия каталога в клиенте разошлась бы с
  серверной — а guard-тест `src/mocks/__tests__/app.test.ts` не даёт ей вырасти обратно.

## Вне этого захода

Асс-стор/арт — плейсхолдеры (`*Ref`-стабы). Варианты-пары экранов `9b/8b/10b/14b/15b`, монетизация
StoreKit, Sign in with Apple, пуши. Игровые экраны (`Scene`/`Dialogue`/`Dossier`/`Hub`/`Map`/
`WorldFeed`) и `VignetteScreen` не покрыты тестами — покрыты контракт и логика вида.
