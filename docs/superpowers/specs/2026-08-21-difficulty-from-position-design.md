# Threshold from Position: the core judges the unjudgeable action. Design

Date: 2026-08-21
Module: `github.com/kliuchnikovv/dnd`
Status: agreed, ready for the plan
Basis: `docs/adr/0001-layered-world-trusted-core.md`, action item №3
Predecessors: `2026-08-18-m1a-console-detective-design.md`

## 1. Occasion

A live session ran into two interlocked holes. The player was making improvised
actions ("stick the arrow into the node", "cut the shell") that are not in the
authored gate, — and the Master (me) was setting the Easy/Normal/Hard threshold
by eye, out of fiction. This directly violates the ADR-0001 principle: **the
narrator has no power over the die**. The threshold must be set by the core
deterministically, otherwise a live Master moves the expectation of the roll,
and with it the outcome.

Today `Resolve` takes the threshold only from `view.GateThreshold` (authored).
An unjudgeable action has no gate → the threshold is always "Normal" (14), and
position enters only through situational modifiers (±4, clamped). That is, a
strike at an open target point-blank and the same attempt in an unfavourable
position get the same base difficulty — position does not move the
**threshold**, only an addend.

## 2. Decision

Introduce into the rules layer a **deterministic difficulty function from the
state** — `DifficultyFor(intent, view) → easy|normal|hard` — which assigns the
threshold when there is no authored one. Priority:

1. **The authored gate is stronger.** If `view.GateThreshold` is set — it is
   taken. The author of the case assigns the difficulty more precisely than the
   formula; this is the preserved divergence from M1a, the ADR does not cancel
   it.
2. **Otherwise — the function from position.** The base is "Normal". A step
   towards "Hard" with active opposition; a step towards "Easy" with prepared
   advantage. Exactly as in §7.1 of the original spec, but now it is code, not
   "at the discretion" of anyone.

The narrator does not participate in the threshold choice **at all** — neither
directly, nor through a hint. This is ADR-0001 in miniature: the LLM proposes an
action, the core judges it.

## 3. What moves the threshold (a closed list, deterministic)

The function reads what already exists in `SceneView`, plus two new signals. Not
a single "by eye".

**Towards "Hard" (active opposition):**
- the target actively resists this action — a new flag `view.Opposed` (the
  target has the will and the intention to hinder: an enemy in combat, a
  disagreeing opponent);
- the action goes against the environment, which cannot be compensated for (the
  adverse tag of the node without a tool) — already expressed by a modifier, but
  for an unjudgeable action it strengthens the threshold as well.

**Towards "Easy" (prepared advantage):**
- the target is open/helpless — a new flag `view.Exposed` (deafened, bound, the
  core exposed, point-blank and not defending);
- the action on an inert object without opposition (cutting dry peel, kicking
  out a rotten door) — the absence of `Opposed` with an explicit lever.

**Neutral → "Normal".** Everything that falls under none of them.

A shift of **one step** and no more: two steps down would make a hit automatic,
two up — impossible. Stepping is coarser than the ±4 addend, and that is
correct: the threshold sets the class of the task, the addend — the fine tuning
of position. Both add up, as today.

## 4. Improvisation: how the unjudgeable action reaches the roll at all

The threshold is half. For an improvisation to be *doable*, it needs a **class**
(for the die and the taxonomy of failure cost). This is a sibling task, and the
boundary of responsibility is this:

- **The parser (above the domain) proposes** a verb class for a free action:
  either it maps onto an existing verb, or it returns an improvisation with a
  proposed class (`attack`/`skill`/`move`/…). The proposal is untrusted.
- **The core validates and judges:** is the action legal in this position, which
  threshold (this function), which roll and which failure cost. The core
  accepts the class from the parser as a *hint about form*, but legality and
  threshold are decided by the core itself.

That way free input stops being a hole: it runs into a core check. The full
model of an improvised verb (an extensible registry versus a fixed set of
classes) is a separate design; here we fix only that **the threshold for it is
set by the core with this function**, and not by the Master.

## 5. Invariants

1. **Determinism.** `DifficultyFor` is a pure function of `(intent, view)`, like
   `Situational`. The same `(seed, view)` gives the same threshold.
2. **The narrator has no power over the die.** Not a single input of the
   function comes from the LLM-narrator. `Opposed`/`Exposed` are set by the core
   from the state of combat/scene, not by the text of the model.
3. **The authored gate is untouched.** An action judged by the authored
   threshold behaves exactly as today; the e2e "Harbour" and the distribution of
   outcomes stay green.
4. **Domain boundary.** The function lives in `rules/threshold`, `core` does not
   import it (nor the whole ruleset). `architecture_test` is green.
5. **Measurability, not "by eye".** A threshold factor that fires almost always
   is a bug, and the frequency test catches it, like `FactorNames`/the factor
   test today.

## 6. Boundaries

Present: the difficulty-from-position function for an unjudgeable action, the
`Opposed`/`Exposed` flags in `SceneView`, the priority of the authored gate, the
threshold frequency test, the boundary of responsibility with the parser over
improvisation.

Intentionally absent: the full model of an improvised verb registry; called
shots and body parts; weapon range/reachability; sustains/continuing actions;
combined actions. All of these — separate items after this foundation (see the
findings of the session).
