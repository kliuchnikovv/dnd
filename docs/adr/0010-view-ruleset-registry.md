# ADR-0010: The view axis of the rule is plural via a registry

**Status:** Accepted
**Date:** 2026-09-09
**Decider:** Valeriy Klyuchnikov
**Related:** extends ADR-0006 (the two axes of plasticity) along the view axis;
the foundation for the dnd5e meters (spec
`../handoff/2026-09-09-spec-2-dnd5e-view-conformance.md`) and the cyberpunk
ruleset (spec `../handoff/2026-09-09-spec-3-cyberpunk-red-ruleset.md`); it does
not touch the M1a mechanics (ADR-0009).

## Context

An audit of the seams before adding a new rules system exposed an asymmetry.
**The mechanical axis is plural:** `core.RegisterRuleset`/`LookupRuleset`, the
die `core.Dice` is free, the verbs are extended through `ExtraVerbs()`, the
character sheet is opaque to the core (each system parses it itself). But the
**view axis is not.** The `view.Ruleset` interface ("the rule names its own
meters: wounds, grit, clocks, heat") exists, but:

- the only implementation is `cli.RefRuleset{}` (the "Threshold" axis);
- dnd5e has no meters of its own (health is worked around with an objective
  panel from the core, a patch on the adventure archetype);
- the server and the CLI **hardcode** `serverRuleset = cli.RefRuleset{}` and
  `RefRuleset{}.Meters(g)`;
- there was no registry of `RulesetKind → view.Ruleset`.

Result: you change the mechanics honestly, but the meters on the screen of
**any** system are the Threshold's. An extension with new rules is visible in
the resolution, but not on the screen.

## Options considered

- **A. A registry of view rules** (following the pattern of the mechanical
  axis). Accepted.
- **B. Keep the hardcode, each system gets its own ad hoc path in the
  server/CLI.** Rejected: it does not scale, and each new ruleset blindly
  rewrites the turn path of the server.
- **C. Pour the meters into `core.RuleSystem`.** Rejected: `view/` must remain
  free of the words of a concrete rule; the meters are presentation, not
  mechanics.

## Decision — a registry of view rules

1. **The registry.** `view.RegisterRuleset(core.RulesetKind, func() view.Ruleset)`
   + `LookupRuleset(kind) (view.Ruleset, bool)` — a mirror of
   `core.RegisterRuleset`. The registry holds ONLY values of the `view.Ruleset`
   interface; `view/` knows no words of a concrete rule (`grit`, `Humanity`) —
   they are in the implementations, registered by the side effect of importing
   the rules package.
2. **Threshold is registered.** `cli.RefRuleset{}` → `RegisterRuleset(RulesetThreshold, …)`
   in `init`.
3. **The server takes the session's rule.** The global `serverRuleset` hardcode
   is removed; `sessionRuntime.viewRuleset` is resolved from the session's
   `RulesetKind` at creation (`resolveViewRuleset`), and `view.Build` receives
   it. The same for the CLI (`cli/render.go` via `resolveRuleset`) — no direct
   references to `RefRuleset{}` remain in the turn path.
4. **Fallback.** An unknown/unregistered kind → Threshold + a `log.Printf`
   warning (backward compatibility with cases without `rules`).

## Consequences

- Each rules system shows ITS OWN meters; dnd5e (spec 2) and cyberpunk with
  Humanity/Heat (spec 3) declare them themselves through that same registry.
- **M1a (`rules/threshold`) is untouched byte-for-byte** (ADR-0009) — only HOW
  the view rule is selected changes; `git diff -- rules/threshold` is empty.
- Threshold goes through the registry to the same `RefRuleset` — the behaviour
  has not changed, the previous view tests are green.
- A third axis of plasticity — character creation — goes through the same
  registry pattern (spec `../superpowers/…`/the design `spec-character-creation`):
  the `CharacterBuilder` is per ruleset, the server assembles the sheet
  authoritatively.
