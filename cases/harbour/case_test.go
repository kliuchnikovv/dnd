package harbour_test

import (
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/cases"
	"github.com/kliuchnikovv/dnd/naming"
	"github.com/kliuchnikovv/dnd/store"
)

func TestHarbourCaseLoadsAndValidates(t *testing.T) {
	if _, err := cases.Load("case.json"); err != nil {
		t.Fatalf("case failed validation:\n%v", err)
	}
}

func TestFlavourIsRealProseNotStubs(t *testing.T) {
	// Stubs would give a false negative on the main M1a question: with "TODO"
	// instead of text an investigation cannot feel like a game under any mechanic.
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Flavour) < 30 {
		t.Errorf("only %d texts — case is unfinished", len(cfg.Flavour))
	}
	for key, text := range cfg.Flavour {
		if len([]rune(text)) < 20 {
			t.Errorf("text %q is too short: %q", key, text)
		}
		for _, stub := range []string{"TODO", "TBD", "заглушка", "lorem"} {
			if strings.Contains(strings.ToLower(text), strings.ToLower(stub)) {
				t.Errorf("text %q is a stub: %q", key, text)
			}
		}
	}
}

func TestEveryTruthFactHasThreeIndependentSources(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"f_seal_cord", "f_shortfall", "f_toke_at_quay", "f_tide_night"} {
		var holders []string
		for _, h := range cfg.DB.Holders[storeFact(f)] {
			holders = append(holders, string(h.HolderID))
		}
		if len(holders) < 3 {
			t.Errorf("%s has only %d sources: %v", f, len(holders), holders)
		}
	}
}

func storeFact(s string) store.FactID { return store.FactID(s) }

// A character needs something to talk about. Without it they either stay
// silent or start making things up — both break the conversation.
func TestEveryTalkingNPCHasSomethingToSay(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range cfg.DB.Entities {
		if e.Kind != store.EntityNPC || e.Voice == "" {
			continue
		}
		world, ok := cfg.DB.WorldDossier(id)
		if !ok || len(world.TalksAbout) == 0 {
			t.Errorf("%s (%s) has nothing to talk about — dossier is empty", id, e.Name)
			continue
		}
		for _, topic := range world.TalksAbout {
			if len([]rune(topic)) < 20 {
				t.Errorf("%s: topic too short: %q", id, topic)
			}
		}
		rel := cfg.DB.DossierFor(id, "party")
		if len(rel.OpenThreads) == 0 {
			t.Errorf("%s: no open threads — conversation has nowhere to go", id)
		}
	}
}

// Every place in start_places is named in the briefing.
//
// The place-knowledge spec declares start_places "locations the player knows
// from the briefing". The promise was silently broken: the list contained the
// smithy and the guild office, but the briefing named only the warehouse —
// and a live run got the choice "move to: Smithy" with no reason to know the
// smithy existed.
//
// The test lives here, with the case, not in the shared invariants: the link
// between prose and a node is not machine-readable, and a general rule would
// either be weakened to uselessness or impose this author's briefing style on
// other cases. This is THIS author's promise, and it must be kept near their text.
//
// The check uses the same naming.Mentions the game uses to parse location names
// from player input: case inflection is not a problem, and if the author named
// a place in a way the game's tooling does not recognize, the player likely won't either.
func TestBriefingNamesEveryStartPlace(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	brief := strings.ToLower(cfg.Briefing)
	for _, n := range cfg.StartPlaces {
		name := cfg.DB.Locations[n].Name
		if name == "" {
			t.Errorf("start place %s does not exist", n)
			continue
		}
		if !naming.Mentions(brief, name) {
			t.Errorf("briefing does not name %s (%q) — the player has no way to know about it",
				n, name)
		}
	}
}

// The tavern is not named in the briefing and is not in start_places — and
// this is NOT an oversight. The player learns about it in-game: a location
// that a character revealed is the only knowledge path that tests the
// storytelling mechanic itself. Remove it, and character improvisation
// becomes decoration again.
func TestTavernIsLearnedInPlayNotBriefed(t *testing.T) {
	cfg, err := cases.Load("case.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range cfg.StartPlaces {
		if n == "n_tavern" {
			t.Fatal("tavern is in start_places — the only knowledge path via storytelling is closed")
		}
	}
	if cfg.DB.Locations["n_tavern"].Name == "" {
		t.Fatal("tavern is not in the case — test is guarding something that doesn't exist")
	}
}
