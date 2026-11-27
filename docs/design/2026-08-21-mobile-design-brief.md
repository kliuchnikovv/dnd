# Design brief: DND mobile client

Date: 2026-08-21 · Platform: React Native, iOS-first · Basis: ADR-0004 (turn-view), ADR-0003 (free dialogue)
Design system: **nomi / genie-api** (`front/src/themes/`) — reused, not reinvented.
Reference mockups: https://claude.ai/code/artifact/58819d18-46cf-411b-a3ab-0a6360d6774d

## The product in one paragraph

A text RPG on D&D mechanics where the game master and the characters are AI. The player investigates
a handwritten case in an atmospheric dark-fantasy world (the first case is "The Harbour":
a port settlement, night, rain, lanterns). The core is narration and free choice:
the screen must read like a book, but respond like a game.

## Framing: DND is a theme and a set of components in the nomi system

Not a new visual language, but an extension of an existing one. Specifically:

- **The nomi token contract is reused in full** — `ThemeColors`, `ThemeEffects`
  (glass cards, `cardBorderRadius: 20`, `cardPadding: 16`, glass background/blur,
  raised/inset shadows), `ThemeSpacing` (xs–xxl), `ThemeRadius`, typography from
  `tokens.ts`. DND screens are built from these tokens, not from their own numbers.
- **DND adds a new theme** (or a family) alongside `tokyoNight`/`darkMinimal`.
  That way the player gets the familiar theme-switching mechanic, and we get dark/light parity
  for free.
- **The nomi chat components are reused** for the narration feed and dialogue
  (streaming replies is already solved in nomi). The only new thing is the gameplay interaction layer.

## What needs to be designed (turn-view from ADR-0004)

The client renders a typed `turn-view` from the server. The design needs four
screens and one cross-cutting pattern.

1. **Scene (game loop)** — the main screen. Top: location + scene art
   (placeholder), "pressure clock". Centre: narration feed (game master's prose +
   NPC lines — nomi components). Bottom — **glass action panel**: HUD
   (wounds/grit/clues) + **affordance chips** (2–4 options) + a free-text input field.
2. **Dialogue** — in the style of Divinity/BG: an NPC line + numbered options, among
   them — a **check option** (`[Persuasion · Normal]`), an item option ("Present
   the writ"), and always "say it in your own words".
3. **Map** — tappable nodes (go to), the current location is highlighted, unknown ones
   are in the fog. Topology is data; art is background.
4. **Sheet/inventory** — 4 attributes, tags, grit/wounds, items (with a
   "present" action).

**Cross-cutting pattern — "an object is an action".** Any interactive element (chip,
map node, item, line) sends one action on tap; free text is an
equal alternative at the bottom. One model, four screens.

## Tone and direction — one must be chosen

Two candidates, both as nomi themes (see mockups):

- **Night detective** (default) — dark base (close to `darkMinimal`:
  `#0A0A0F`-type background), but the accent is not indigo but **warm lantern amber** —
  the atmosphere of a night quay. A literary serif for prose on top of nomi typography.
- **Parchment** — light, bookish, engraved. The same screen, a different tone.

Design task №1 — pick a direction and carry it through as a theme. The mechanics (chips,
HUD, map) do not depend on the choice.

## Constraints

- Touch targets no smaller than 44px. No fake iOS status bar and keyboard — real ones
  are rendered on top.
- Dark/light parity — through theme tokens, not two mockups.
- The game master's prose streams in (text arrives progressively) — provide for a "the master
  is thinking" state and a smooth appearance.
- Art, avatars, maps — asynchronous assets from the store (ADR-0004), in the mockups —
   marked-up placeholders; final generation is a separate track.
- Icons — linear SVG in a single style (as in the mockups), not emoji.

## What design must deliver

1. The chosen direction as a **nomi theme** (palette per the token contract, dark + light).
2. High-fidelity of the four screens on these tokens.
3. A specification of the gameplay interaction layer (action chip, check chip, HUD, map
   node) as reusable components on top of nomi's glass/radii.
4. States: streaming reply, empty turn, model unavailable, tap feedback.
