# The turn-view protocol. Design

Date: 2026-08-21 (rev. 2 — two axes of plasticity + surfacing)
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0004-client-and-turn-view.md` (action item №1); the two-axis principle — see the ADR on plasticity rule×scenario.

## 1. Motivation

The client (RN) and multiplayer hang on a single contract: what the server returns for a turn. There is no server yet, but the contract is needed — and it is introduced in such a way that the console can flesh it out: `turn-view` is a Go struct that the current renderer already fills in and prints, and the server will later serialize it into JSON without changing the shape.

Two requirements that shape the view:

* **Two axes of plasticity.** The client is tied to neither a set of rules (D&D/"Threshold" — one `RuleSystem` implementation) nor to a scenario (detective — one archetype). The client renders descriptors; what fills them and how they are named — the server says it by the pair (rule × scenario). A D&D detective is a reference configuration, not hard-coded code.
* **Minimalism through surfacing.** By default only the narration, the relevant affordances and the input are visible. Meters and panels surface only when they are needed right now, and it is the server that decides this with a flag in the view, not a client-side heuristic.

## 2. Structure (descriptors, not specifics)

```
TurnView {
  Version   int
  Scene     { Node, Title string; ArtRef string }
  Narration []Block                         // проза мастера и реплики NPC (стрим)
  Resolution *Resolution                     // исход броска, если был
  Meters    []Meter                          // состояние: от ПРАВИЛА, что показать — по Surface
  Options   []Option                          // аффордансы = ходы, привязанные к интенту
  Objective *Panel                            // цель/рабочее пространство: от СЦЕНАРИЯ
  Map       *MapView
  Participants []Who
  Ended     *Ending                           // условие победы — сценарное
}

// От ПРАВИЛА — клиент не знает слов «grit»/«раны»/«d20»
Meter  { Label string; Kind string; Value int; Max *int; Surface bool }
Resolution { Terms []Term; Target int; Margin int; Outcome { Label string; Tier string } }
Term   { Label string; Value int }

// Общее ядро — безразлично к обеим осям
Block  { Kind "gm"|"npc"; Text string; Speaker *Who; Streaming bool }
Option { ID, Label, Token string; Check string; Reply bool }   // Check — класс словами, не порог
Who    { ID, Name, AvatarRef string; Disposition int }
MapView{ ArtRef string; Nodes []MapNode }
MapNode{ ID, Name string; Reachable, Known bool; X, Y int }

// От СЦЕНАРИЯ — обобщённая панель; детективное досье это её экземпляр
Panel  { Kind string; Title string; Sections []Section; Surface bool }
Section{ Label string; Items []PanelItem; Slots []Slot }
PanelItem { ID, Label, Sub string; Token string }              // факт+источник+confidence и т.п.
Slot   { Name, Label string; Filled *PanelItem; Options []PanelItem } // who/how/when/why и аналоги
```

* **Meters — from the rule.** `grit`, `раны`, `часы`, `heat` of the dungeon — all meters that the rule names itself. `Surface` is decided by the server: wounded — wounds surfaced, the clock is close — surfaced, otherwise hidden. The client draws only `Surface:true`.
* **Resolution — from the rule.** A d20-"Threshold" is `Terms`+`Target`+`Outcome`; the client draws the terms and the outcome, without knowing about d20.
* **Objective (Panel) — from the scenario.** The detective dossier (facts with sources and confidence in `Sections`, the slots who/how/when/why in `Slots`) is an instance of the "deduction" archetype. The dungeon will send a different panel. The client renders a generalized panel, not a "casebook". `Surface` — hidden by default, summoned by a gesture.
* **Option** reuses `core.Affordance`; the intent is an opaque `Token`, the client sends it back, the server unfolds it and validates it.
* **Ended** — the scenario's victory condition (solved the case / cleared out / left with the loot).

## 3. Where it lives

The `view` package above the domain: it assembles `TurnView` from the core's state (meters, resolution), the rule (meter labels, the shape of the resolution) and the scenario (the objective panel) + the Master's prose. `core` does not import it — the boundary is intact. JSON tags: the same shape — the body of the server's response.

## 4. Fleshing it out with the console

`cli/render.go` is translated to print from `TurnView`. Only what is `Surface:true` is printed — minimalism is already verified in the console. If the console is full from the view — then the view is full for the client too.

## 5. Invariants

1. **Both axes — through descriptors.** Neither "grit", nor "casebook", nor "d20" exists in the structure as concepts: meters/resolution from the rule, the panel from the scenario. A D&D detective is a configuration filling the descriptors, not a shape of the view.
2. **The seam is held by a test.** Just as `architecture_test` guards the domain boundary, so does a test guard that the view does not know specific rules/scenarios (no hard-coded labels, the panel is generalized). We build one pair, the seam is honest.
3. **Surfacing is a property of the protocol.** What to show right now is decided by the server (`Surface`), not the client. Minimalism is in the contract, not a wish to a designer.
4. **No leakage.** Neither `truth`, nor a gated unknown fact; `Options` and `Objective` come from the read-scope.
5. **The prose is content, not markup;** the intent is validated by the server; determinism (meters/resolution/options — part of the truth of `(seed, script)`, the streamed prose outside of it).
6. **The domain boundary:** `view` above `core`; serializable; `core` is clean.

## 6. Boundaries

Present: `TurnView` from the descriptors of both axes, surfacing flags, the assembly from the core/rule/scenario, the translation of the console to print from the view, option-tokens, a seam test for agnosticism + a leak test.

Intentionally absent: the server/transport/stream/push itself (the next spec); real assets (id placeholders); the RN client renderer; a second rule or scenario (we build D&D×detective behind an honest seam, not N implementations at once).
