package forte_merlo_test

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/store"
)

func TestForteMerloLoadsAndValidates(t *testing.T) {
	if _, err := cases.Load("case.json"); err != nil {
		t.Fatalf("case failed validation:\n%v", err)
	}
}

func TestFlavourIsRealProseNotStubs(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Flavour) < 60 {
		t.Errorf("only %d texts — case is unfinished", len(cfg.Flavour))
	}
	for key, text := range cfg.Flavour {
		if len([]rune(text)) < 20 {
			t.Errorf("text %q is too short: %q", key, text)
		}
		for _, stub := range []string{"TODO", "TBD", "stub", "lorem", "заглушка"} {
			if strings.Contains(strings.ToLower(text), stub) {
				t.Errorf("text %q is a stub: %q", key, text)
			}
		}
	}
}

// The 2-of-3 threshold is the feature the engine was extended for. The case must use it.
func TestHowSlotUsesTwoOfThreeThreshold(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, h := range cfg.DB.Holders["f_strangled_and_staged"] {
		req := h.Gate.Requires
		if req == nil {
			continue
		}
		if len(req.Of) == 3 && req.N == 2 {
			found = true
		}
	}
	if !found {
		t.Error("holder of f_strangled_and_staged does not use the 2-of-3 threshold")
	}
}

func TestTruthFactsHaveIndependentSources(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	// Facts covering accusation slots must come from independent sources —
	// otherwise corroboration cannot reach the 0.8 threshold.
	for _, f := range []store.FactID{"f_drug_program", "f_emilien_at_dawn"} {
		var srcs []store.EntityID
		for _, h := range cfg.DB.Holders[f] {
			srcs = append(srcs, h.HolderID)
		}
		if len(srcs) < 3 {
			t.Errorf("%s has only %d sources: %v", f, len(srcs), srcs)
			continue
		}
		for i := range srcs {
			for j := i + 1; j < len(srcs); j++ {
				if cfg.DB.Related(srcs[i], srcs[j]) {
					t.Errorf("%s: sources %s and %s are related — corroboration will not add up",
						f, srcs[i], srcs[j])
				}
			}
		}
	}
}
