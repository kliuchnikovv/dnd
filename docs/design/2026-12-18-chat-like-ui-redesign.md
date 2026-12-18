# TZ: chat-like iOS UI redesign

Date: 2026-12-18 · Platform: React Native (Expo SDK 57), iOS-first
Mockups: claude.ai artifact `D&D iOS — chat-like interface` (14 artboards: 7 dark + 7 light)
Supersedes visual direction of: [2026-08-21-mobile-design-brief.md](2026-08-21-mobile-design-brief.md) (framing: nomi theme family stays)
Scope: client/ only. No server or protocol changes required.

## Idea

A single, always-on chat with the GM. Everything in the game — scene narration, NPC lines, the battle map, dice rolls, item reveals — shows up **inline as chat bubbles in the same feed**. Side screens (Character, Journal) and modals (dice sheet, side panel) hang off the chat. No "game modes" the player has to switch between.

## Design system — Coral Ember (dark + light)

Pulled from the Keystone app. Full parity dark/light.

Tokens (CSS/RN):
- bg scale — dark: `#13100f / #1f1917 / #2b2320` · light: `#f5f0ec / #ebe4dd / #ddd3c8`
- border — dark `#40332e` · light `#c7b9ad`
- fg scale — dark: `#f0e4e0 / #a08f88 / #70605a` · light: `#1f1917 / #6b5f57 / #9a8c82`
- accent (coral) — dark `#f87171` · light `#c23838`
- semantic — `ok #4ade80 / #2e7d4a`, `warn #fbbf24 / #a67208`, `ally #60a5fa / #2d5f9e`

Type:
- Inter (400/500/600/700) for everything
- JetBrains Mono for numbers, codes, timestamps, coordinates, HP values
- No italic as a default. Italic is reserved for emphasizing a single important word.

Shape:
- Interactive controls, chips, dock buttons, avatars → fully round (`border-radius: 999`)
- Chat bubbles → asymmetric tail: GM/NPC `4 22 22 22`, player `22 22 4 22`
- Multi-row cards (breakdowns, action panels with wrapping text) → `radius 18–20`, **not** fully round, so end-caps don't eat text
- Tinted NPC bubble background: `mix(accent 12%, bg2)` with `1px solid mix(accent 35%)`

Live mockups — 14 artboards covering all these pieces at pixel-accurate sizes.

## Target screens (RN mapping)

| Mockup                      | Existing RN screen            | Change                                           |
|-----------------------------|-------------------------------|--------------------------------------------------|
| Main.dc.html                | `CaseChatScreen.tsx`          | full rebuild                                     |
| Battle.dc.html              | `MapScreen.tsx` (repurposed)  | interactive combat map w/ ghost + tokens         |
| NPCDialog.dc.html           | `DialogueScreen.tsx`          | portrait reveal + attitude + reply chips         |
| DiceRoll.dc.html            | *(new modal sheet)*           | bottom-sheet over chat                           |
| Character.dc.html           | `DossierScreen.tsx` *(reuse)* | hero portrait + stat tiles + inventory           |
| Journal.dc.html             | *(new)*                       | timeline + quests + people + maps tabs           |
| SidePanel.dc.html           | *(new drawer)*                | left drawer from chat                            |

Dead code to drop: `SessionScreen.tsx` (already flagged unused in kanban #17 notes), `HubScreen.tsx` & `WorldFeedScreen.tsx` folded into the chat + side panel.

## Feed items (the only extension point for the GM)

A chat feed item is `{ side: 'gm' | 'player' | 'npc' | 'system', kind, payload }` where `kind` is one of:

- `scene_divider` — centered rule with scene label (e.g. "Day 4 · Whisper Cave · 03:17")
- `narration` — GM prose bubble
- `npc_line` — tinted bubble with NPC name chip above
- `player_text` — right-aligned player bubble
- `player_roll` — compact dice roll card (label, breakdown, total, Success chip) as a player-side bubble
- `inline_map` — scrollable mini map preview, GM-side bubble, tap → opens Battle screen
- `typing` — three-dot placeholder
- `reveal` — portrait/item reveal card used the first time an NPC or artifact appears

Everything inline keeps the asymmetric-tail rule above. No kind renders outside a bubble.

## Pill dock

Floating bottom tab bar on Main / Character / Journal:
`position: in-flow, margin: 16px, border-radius: 999, bg: bg2, border: 1px, shadow 6/20 rgba(0,0,0,.35) dark · 4/16 rgba(31,25,23,.12) light`.
Tabs: Session · Character · Journal · Party. Home-indicator sits under it, unobstructed.

## Art — placeholder vs real

Every illustrative SVG in the mockups is tagged `data-art-placeholder` with a visible amber-dashed "★ art · placeholder" badge and a `<!-- TODO(art): ... -->` comment. **These are not production art.** The following must be generated or drawn before shipping:

- Character portrait (Traen — hooded half-elf rogue)
- d20 face (dice stage)
- Battle-map cave background
- Inline-map thumbnail in the chat
- Journal mini-map thumbnail
- NPC reveal portraits (Erlin and the GM's library)

Grep anchor: `data-art-placeholder` across mockups; replace 1:1 by file.

## Interaction specs (worth repeating)

- Battle map action bar: compact pill-ish card (`radius 18`, not 999), text content with `white-space: pre-line` so "15 / 30 ft\nmove to (180, 230)" stays on two lines.
- Dice sheet breakdown card: `radius 20`, `padding 12/16`, rows never clipped by pill end-caps.
- Side panel: 318 px drawer from the left, dim+blur scrim over the remaining 72 px of chat, close "✕" pill top-right over the scrim.
- Active-assets strip at the top of chat: horizontal chips for the active map, party avatars, enemy group, quest progress. Tap a chip → opens the corresponding screen/sheet.

## Out of scope

- No changes to `turn-view` protocol or server rendering.
- No new engine mechanics — the feed only renders what the server already emits (narration, npc, roll result, map ref).
- No tablet / desktop layout yet.
