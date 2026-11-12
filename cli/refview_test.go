package cli

import (
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/view"
)

// meterByKind — the meter of the given kind from the set, for surface checks.
func meterByKind(ms []view.Meter, kind string) (view.Meter, bool) {
	for _, m := range ms {
		if m.Kind == kind {
			return m, true
		}
	}
	return view.Meter{}, false
}

// TestRulesetHidesHarmAtFullHealth — a healthy character does not see the wound
// meter: there is no reason to surface it, and minimalism is enforced by the
// ruleset flag, not by client-side inspection.
func TestRulesetHidesHarmAtFullHealth(t *testing.T) {
	g := renderGame(t)
	harm, ok := meterByKind(RefRuleset{}.Meters(g), "harm")
	if !ok {
		t.Fatal("wound meter not in the set")
	}
	if harm.Surface {
		t.Errorf("wounds surfaced at full health: %+v", harm)
	}
}

// TestRulesetSurfacesHarmWhenWounded — a wound surfaces the meter. That is
// surfacing: the meter comes up when it has become relevant right now.
func TestRulesetSurfacesHarmWhenWounded(t *testing.T) {
	g := renderGame(t)
	g.DB.Characters[g.Actor].Harm = 1
	harm, _ := meterByKind(RefRuleset{}.Meters(g), "harm")
	if !harm.Surface || harm.Value != 1 {
		t.Errorf("wound did not surface the meter: %+v", harm)
	}
	if harm.Max == nil || *harm.Max != core.HarmMax {
		t.Errorf("wound has no ceiling: %+v", harm)
	}
}

// TestRulesetSurfacesClockNearFull — a clock surfaces when close to triggering
// and is silent while far away.
func TestRulesetSurfacesClockNearFull(t *testing.T) {
	g := renderGame(t)
	fresh, ok := meterByKind(RefRuleset{}.Meters(g), "clock")
	if !ok {
		t.Fatal("no clock in the meter set")
	}
	if fresh.Surface {
		t.Errorf("fresh clock surfaced: %+v", fresh)
	}
	// Up to the second-to-last segment: one tick from triggering.
	g.C.Tick("c_suspicion", *fresh.Max-1)
	near, _ := meterByKind(RefRuleset{}.Meters(g), "clock")
	if !near.Surface {
		t.Errorf("clock near threshold did not surface: %+v", near)
	}
}

// TestDetectiveObjectiveHiddenByDefault — the objective panel is hidden by
// default: it is revealed by gesture, not left on screen.
func TestDetectiveObjectiveHiddenByDefault(t *testing.T) {
	g := renderGame(t)
	p := Detective{}.Objective(g)
	if p == nil {
		t.Fatal("objective panel is nil")
	}
	if p.Surface {
		t.Errorf("panel surfaced on its own: %+v", p)
	}
	if p.Kind != "deduction" {
		t.Errorf("panel archetype is not deduction: %q", p.Kind)
	}
}

// TestDetectiveObjectiveListsKnownFacts — a known fact appears in the panel
// under its own words, not its identifier.
func TestDetectiveObjectiveListsKnownFacts(t *testing.T) {
	g := renderGame(t)
	p := Detective{}.Objective(g)
	want := g.DB.Facts["f_ligature"].Key
	found := false
	for _, s := range p.Sections {
		for _, it := range s.Items {
			if it.ID == "f_ligature" && it.Label == want {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("known fact f_ligature not in panel under words %q: %+v", want, p.Sections)
	}
}

// TestDetectiveObjectiveHasAccusationSlots — the panel carries accusation slots
// who/how/when/why, backed by the gathered facts.
func TestDetectiveObjectiveHasAccusationSlots(t *testing.T) {
	g := renderGame(t)
	p := Detective{}.Objective(g)
	slots := map[string]view.Slot{}
	for _, s := range p.Sections {
		for _, sl := range s.Slots {
			slots[sl.Name] = sl
		}
	}
	for _, name := range []string{"who", "how", "when", "why"} {
		sl, ok := slots[name]
		if !ok {
			t.Errorf("slot %q not in panel", name)
			continue
		}
		if len(sl.Options) == 0 {
			t.Errorf("slot %q has no options, but a fact is gathered", name)
		}
	}
}
