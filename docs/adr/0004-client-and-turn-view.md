# ADR-0004: Thin client, turn-view protocol and asset store as world canon

**Status:** Proposed
**Date:** 2026-08-21
**Decider:** Valeriy Klyuchnikov
**Related:** `docs/adr/0001-layered-world-trusted-core.md` (layers, trusted core,
mutation API), `docs/adr/0002-action-log-write-ahead.md` (audit of generation),
`docs/adr/0003-threat-model-free-dialogue.md` (untrusted content, affordances)

## Context

The game needs to be packaged into a mobile app (iOS-first) with interactivity
beyond chat: tappable maps and movement, generated art, maps and avatars. The
question is how to make the client without destroying the trust model of
ADR-0001/0003, where the server-core is authoritative and all LLM output is
untrusted. Plus: the team already has work on React Native chats (the nomi
project) that would be nice to reuse.

## Decision

**The client is a thin untrusted presentation layer over the server-core.** It
renders a trusted snapshot and sends intents; it does not own canon, does not
store the truth, does not decide outcomes. A hacked client can only send a
command that the server validates — the same stance as the narrator's. Almost
all the logic is already on the server, so the client is thin by construction.

**Interactive = an object bound to an intent.** Every interactive element is a
canonical object with an intent: a map node → `move_zone`, an NPC avatar →
`talk_to`, an item on the sheet → `present`, a prop → `examine`, HUD clocks →
info. The server returns the list of interactive objects and each one's intent;
the client draws them (chips, hotspots on the art, sheet rows) and on a tap
sends **the same typed intent** as the free text would. One model — many
renderings; the affordances of ADR-0003 are that same list.

**The turn-view protocol** (typed, versionable) carries per turn: narration
blocks (prose/utterances — content in containers, **not markup**), affordances
with check tags, the state HUD, the roll result, **scene-visual** (a link to the
art), **map-view** (art + hotspots by `node_id` with reachable/known flags),
**participants** (avatar links). Everything is links and typed hotspots, never
markup and never navigation from the model.

**Assets are canon of the world layer, in the store, not in the cache.** Art,
maps, avatars are persistent addressable assets: generated once, stored, shared
between players, surviving sessions. The cache/CDN is delivery in front of the
store, the source of truth is the store. Adding an asset = a **world mutation**
through the mutation API (the illustrator role proposes from the read-scope,
never from `truth` → safety classifier → validation → store → provenance into
the audit). **Immutable-by-reference:** regeneration gives a new version/id,
not an overwrite — otherwise in the shared world "the same face" would drift
apart for different people.

**Map: topology is data, the picture is an overlay.** The graph of locations
(`adjacent`) is in the core; the art is a decorative background; hotspots are
bound to `node_id`. What is tappable and where to go is the core's state
(`party_knowledge`/visited), not the drawing. An extra detail on the art without
a hotspot is harmless.

**Transport is two channels:** request-response for commands (intent → turn-view)
and streaming/push (prose streamed by tokens; world events from other players).
Under Go — gRPC/Connect or REST for commands, WebSocket/SSE for streaming.

**Platform is React Native, iOS-first.** The chat stream is reused from nomi;
the interactive layer (HUD, sheet, tappable map, die, avatars) is new, with
react-native-skia under it (canvas, gestures, animations). Android — the road is
open.

## Avatar taxonomy (a sub-decision)

- **Named figures of the world:** a canonical character, one avatar per
  `entity_id`, everyone sees the same face — recognisability and reputation
  between players.
- **A pool of reusable faces:** a library of pre-generated faces, assigned to a
  random NPC deterministically by (archetype, region, hash of `entity_id`) and
  canonicalised — the same NPC with the same face, the marginal cost ≈ 0.
- **The player hero's avatar:** generated/custom, in the store, persistent.

## Options considered (platform)

### React Native (accepted)

| Dimension | Assessment |
|---|---|
| Reuse | High: chats from nomi are ready |
| Interaction/animations | Good through skia; not the native maximum, but enough |
| Path to Android | Open out of the box |
| Speed to iOS | High |

**For:** ready-made work, one codebase, a thin client minimises portable logic.
**Against:** the "game" feel is slightly below native; heavy graphics go through
skia.

### SwiftUI (native)

**For:** the maximum feel, haptics, polish. **Against:** a new stack for a Go
shop, Android from scratch, nomi's work cannot be reused. Rejected given
iOS-first + the RN experience.

### PWA in a wrapper

**For:** fastest on the web. **Against:** App Store friction, weak native feel
and haptics, worse interaction. Rejected.

## Consequences

- **Simpler:** the trust model extends to the client without exceptions (tap =
  intent, prose/picture are decoration); assets in the store give visual
  consistency to the shared world and save generation (once for everybody).
- **Harder:** a new illustrator role + a safety classifier + an asset store with
  versioning; the turn-view protocol has to be designed and versioned; the RN
  interactive layer is new work on top of nomi's chats.
- **To reconsider:** the source of interactive objects (generalise affordances to
  spatial hotspots); the policy of regeneration/versions of assets; StoreKit
  monetisation and Apple UGC moderation (which connects to the injection
  classifier).

## Action items

1. [ ] Design the **turn-view protocol** (typed, versionable): narration,
       affordances, HUD, roll, scene-visual, map-view, participants.
2. [ ] **Interactive objects as intents:** generalise the affordance generator
       into a list of object→intent with coordinates/hotspots.
3. [ ] **Asset store** (asset schema: id, kind, provenance, storage link, safety,
       version) + references from entities/locations; immutable-by-reference.
4. [ ] The **illustrator role** in the capabilities table (`ProposeVisualAsset`,
       read-scope, not `truth`); generation-as-mutation through the mutation API;
       provenance into the audit.
5. [ ] **Avatar taxonomy:** named figures, a pool with deterministic assignment,
       the player's avatar.
6. [ ] **Transport:** commands (req/resp) + streaming/push (prose, world events).
7. [ ] **RN skeleton:** chat from nomi + interactive layer (skia): HUD,
       map-hotspots, die, avatars; asset loading with placeholders.
8. [ ] **App Store:** StoreKit monetisation, UGC moderation (safety on generated
       visual), Sign in with Apple.
