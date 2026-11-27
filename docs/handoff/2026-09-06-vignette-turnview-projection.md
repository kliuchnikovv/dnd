# Assessment: projecting the vignette into turn-view (a client-side fork)

Date: 2026-09-06 · Task B of the handoff `…-vignette-cli.md` · ASSESSMENT ONLY, no code.

## The question

Can the client render a vignette **by projecting** its state (`vignetteView`) into the
EXISTING turn-view (`view/turnview.go` + `client/src/turnview/types.ts`), or does the
vignette need its **own** turn-view?

## Verdict: AWKWARD. I recommend the vignette gets its own small view.

Projection into a full `TurnView` **is possible, but not "almost for free"**: it requires a
hand-written mapper (reusing `view.Build` is impossible — see §4), it does violence to two
fields that define the vignette (`Surfaces`, `StateNote` — they have no home, §3), and it
leaves ~5 of the 11 `TurnView` fields permanently empty, which means the client's rich
components (option chips, meters, the objective panel, the map, participants) draw
nothing for a vignette. At the same time **what is genuinely "for free" is already common** and doesn't
depend on the fork (§2). So the honest conclusion: the vignette's own thin view costs
roughly the same as a distorting mapper, but without the modelling debt.

## 1. The shapes we compare

`vignetteView` (`server/vignette_runtime.go:47`) — a flat snapshot of 7 fields:
`scene` (title), `surfaces` []string, `revealed` []string, `state_note`,
`beat`, `ended`, `end_text`.

`TurnView` (`view/turnview.go`, mirrored in `client/src/turnview/types.ts`) —
a descriptor contract: `scene{node,title,art_ref}`, `narration[]Block`,
`resolution`, `meters[]`, `options[]`, `objective(Panel)`, `map`,
`participants[]Who`, `ended(Ending)`. It's assembled for a game with a location graph,
actors, affordance-options and an objective panel.

## 2. What is ALREADY common (doesn't depend on the fork — this is the real "for free")

- **The game master's prose.** A vignette streams prose with the same frames `OpStart → OpMessage
  (textDelta) → OpDone` as M1a (`vignette_runtime.go:214–218`). In `TurnView`
  that's `narration[]Block`, and the stream is the same mechanic. The prose channel is already
  common at the transport level today.
- **Free input.** The client's `Intent` (`client/src/turnview/intents.ts`) already
  carries `{kind:'free', text}` as an **equal** alternative to a tap token.
  A vignette is pure free input; the client's interaction model accepts it
  unchanged.

Conclusion: the two channels that matter most for "the client almost for free" — prose out
and free input in — are common under ANY branch. The argument is only about **the body of
the mechanical snapshot** (`OpSessionState`).

## 3. Field by field: `vignetteView` → `TurnView`

| `vignetteView`   | Where it goes in `TurnView`           | Assessment |
|------------------|---------------------------------------|------------|
| `scene` (title)  | `scene.title` (`node` empty)      | clean (node isn't relevant) |
| `ended`,`end_text` | `ended{kind,text}`             | almost clean — a win/lose `kind` is needed, which `vignetteView` does NOT have right now (it's in `Result`) |
| `beat`           | `narration[]Block` (as an event)     | awkward — a structural "escalation event" becomes prose |
| `revealed`       | `narration[]` or nowhere             | redundant — the stream already carries prose; raw revealed strings have no home in the mechanics |
| `surfaces` []    | **no home**                     | **doesn't fit** (§3.1) |
| `state_note`     | **no home**                     | **doesn't fit** (§3.2) |
| — (the roll)       | `resolution{terms,target,margin,outcome}` | clean, BUT `vignetteView` doesn't expose that role (only the recorder/narrator does). A possibility, not a blocker |

Always empty for the vignette: `options` (free input, no options), `meters`,
`objective`, `map`, `participants`.

### 3.1 `surfaces` — no home

The surfaces of present objects ("A door is barred; someone knocks on it.", "A dog growls
at the door.") — always an open, non-secret inventory of the scene (`vignette/view.go`
`Surfaces()`). `TurnView` has no structure for "objects that are here right now": there is
`participants[]Who` (actors with disposition — a door and a dog are not actors) and `map.nodes`
(locations — not that). Folding it into `narration` blocks = losing the semantics of "this is
the situation, not the game master's prose" — the client stops telling one from the other.

### 3.2 `state_note` — no home

A neutral physical position ("You're by the hearth, the door is barred.", "The water is up
to your chest.") — a **constant textual** status line. `Meter` in `TurnView` is numeric
(`value int`) — text doesn't fit there. The closest is `narration` again, with the same
loss of meaning (status ≠ prose).

## 4. The structural barrier: `view.Build` requires `*core.Game`

`view.Build(g *core.Game, …)` (`server/runtime.go:75,166,290`) assembles a `TurnView`
from the core. A vignette is **not** a `core.Game`: it has its own `State/Scene`, and it
deliberately doesn't import `rules/threshold` (`vignette/scene.go` header). That means even
with the "projection" option chosen, `view.Build` CANNOT be reused — a hand-written
`vignette→TurnView` mapper is needed. "Reuse" here is only about the SHAPE
(the `TurnView` struct + the client's renderer), not about the assembler.

## 5. A latent contract violation already exists

`OpSessionState` is documented as "the full TurnView of the current turn"
(`server/frame.go:43`), but the vignette puts a `vignetteView` under it
(`vignette_runtime.go:108,151`). A client that decodes `OpSessionState` as a
`TurnView` blindly would get an almost empty/broken `TurnView` from the vignette. That means
the client **must branch on session type** under any arrangement. This cancels out the
projected advantage of the projection ("one path on the client"): the branch is needed
anyway.

## 6. Recommendation and a rough size estimate

**I recommend: the vignette's own thin view.** Keep `vignetteView` as the body of
`OpSessionState` for a vignette session and give the client a small vignette view component
over 7 fields, reusing unchanged the common prose stream (§2) and
free input (§2). The rich descriptor components of `TurnView` are not needed by the
vignette.

Rough estimate:

- **Projection into TurnView** (rejected): a Go mapper `vignette→TurnView` ~80–120 lines
  + enrichment of `vignetteView` (the roll, win/lose kind) + on the client: special cases
  to hide the 5 empty components and reinterpret "narration blocks
  that are really surfaces/state_note" + a fix to the parity fixtures
  (`source.test.ts`). On average — and it **forever** carries the modelling debt:
  the vignette pretends to be an adventure turn.
- **The vignette's own view** (recommended): one small RN component over the snapshot
  (~120–180 lines: title + the list of surfaces + the revealed/state_note/beat lines
  + the ended banner) on top of the ALREADY common prose and free input. The server's `vignetteView`
  already provides it. Clean in meaning, without distortion, without empty components.

The difference in size is small; SEMANTICS and debt decide it, not lines. Hence the conclusion.

## 7. Follow-ups (outside this assessment)

- Split `OpSessionState`: either a body type tag (`turn`|`vignette`), or a
  separate Op for the vignette — so that the contract "OpSessionState = TurnView" stops
  lying (§5).
- If a unified client framework is ever wanted — the common part shouldn't be `TurnView`, but
  the two already-common channels (the prose stream, free input), with the snapshot left
  per-mode.
- `vignetteView` is worth enriching with the roll (to show the d20 line) and the win/lose kind —
  regardless of the fork.
