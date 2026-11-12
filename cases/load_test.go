package cases

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/store"
)

func TestLoadBuildsPlayableConfig(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Start != "n_quay" || cfg.Actor != "pc" {
		t.Errorf("start state: node %q, actor %q", cfg.Start, cfg.Actor)
	}
	if len(cfg.DB.Locations) != 2 || len(cfg.DB.Entities) != 2 {
		t.Errorf("tables not fully populated: %d locations, %d entities",
			len(cfg.DB.Locations), len(cfg.DB.Entities))
	}
	if got := cfg.DB.Locations["n_quay"].Tags; len(got) != 1 || got[0] != "rain" {
		t.Errorf("location tags = %v", got)
	}
	if len(cfg.DB.Holders["f_ligature"]) != 1 {
		t.Error("fact holder not loaded")
	}
	if cfg.Flavour["look.n_quay"] == "" {
		t.Error("flavour not loaded")
	}
	if len(cfg.Tokens) != 4 {
		t.Errorf("accusation tokens %d, expected 4", len(cfg.Tokens))
	}
}

func TestStartFactsArePrewritten(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.DB.Knowledge) != 1 || cfg.DB.Knowledge[0].FactID != "f_ligature" {
		t.Errorf("start facts not written: %v", cfg.DB.Knowledge)
	}
}

// Character no longer comes from case.json — the character sheet is placed by
// the test directly into the database; only that the database does not corrupt
// the raw bytes is verified.
func TestSheetSurvivesAsRawBytes(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	sheet := json.RawMessage(`{"attrs":{"body":0,"edge":1,"mind":3,"will":0}}`)
	cfg.DB.Characters["pc"] = &store.Character{ID: "pc", Sheet: sheet}

	var probe struct {
		Attrs map[string]int `json:"attrs"`
	}
	if err := json.Unmarshal(cfg.DB.Characters["pc"].Sheet, &probe); err != nil {
		t.Fatalf("sheet could not be parsed: %v", err)
	}
	if probe.Attrs["mind"] != 3 {
		t.Errorf("mind = %d, expected 3", probe.Attrs["mind"])
	}
}

func TestTruthNeverAppearsInConfigDump(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	// Config serialization must fail, not print the correct answer.
	if b, err := json.Marshal(cfg.Truth); err == nil {
		t.Fatalf("truth serialized: %s", b)
	}
	if s := cfg.Truth.String(); strings.Contains(s, "toke") {
		t.Errorf("truth leaked: %q", s)
	}
}

func TestBrokenJSONReportsPath(t *testing.T) {
	if _, err := Load("testdata/does-not-exist.json"); err == nil {
		t.Fatal("non-existent file loaded successfully")
	}
	if _, err := Parse([]byte("{не json")); err == nil {
		t.Fatal("broken JSON loaded successfully")
	}
}

// Whoever holds a fact knows it. Derived from fact_holders, not written by
// hand: a mismatch would only surface in conversation.
func TestDossierKnowledgeDerivedFromHolders(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	world, ok := cfg.DB.WorldDossier("e_body")
	if !ok {
		t.Fatal("fact holder has no world dossier")
	}
	var found bool
	for _, f := range world.KnowsAbout {
		if f == "f_ligature" {
			found = true
		}
	}
	if !found {
		t.Errorf("holder does not know its own fact: %v", world.KnowsAbout)
	}
}

// The world seed is an author-provided frame to hold onto without inventing
// details. Without it a character has nothing to say about daily routine and
// either stays silent or makes things up.
func TestSettingAndLifeReachTheGame(t *testing.T) {
	cfg, err := Load("harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(cfg.Setting) == "" {
		t.Error("case setting did not reach the config")
	}
	world, ok := cfg.DB.WorldDossier("e_bern")
	if !ok {
		t.Fatal("Bern has no world layer — fixture is broken")
	}
	if strings.TrimSpace(world.Life) == "" {
		t.Error("Bern's life routine did not reach the world layer")
	}
	// Routine is objective: a person has one, not one per party.
	if rel := cfg.DB.Dossiers[dossierKeyFor("e_bern")]; rel != nil && rel.Life != "" {
		t.Error("life routine duplicated into relational layer — two sources of truth")
	}
}

// Both fields are optional: an old case must load without them.
func TestSettingAndLifeAreOptional(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatalf("case without seed failed to load: %v", err)
	}
	if cfg.Setting != "" {
		t.Errorf("setting appeared from nowhere: %q", cfg.Setting)
	}
}

// Case items and starting inventory: without them the detective has no
// leverage — the genre's basic move is "I have a warrant, you must talk".
func TestItemsAndStartInventoryLoad(t *testing.T) {
	cfg, err := Load("testdata/items.json")
	if err != nil {
		t.Fatal(err)
	}
	writ, ok := cfg.DB.Items["i_writ"]
	if !ok {
		t.Fatal("item not loaded")
	}
	if writ.Kind != "credential" || writ.Name == "" {
		t.Errorf("item loaded incompletely: %+v", writ)
	}
	// CaseID is set by the loader, as for facts: an item belongs to the case,
	// not to the global namespace.
	if writ.CaseID != cfg.CaseID {
		t.Errorf("item case %q, but case is %q", writ.CaseID, cfg.CaseID)
	}
	if !cfg.DB.HasItem(defaultParty, "i_writ") {
		t.Error("start inventory did not reach the party")
	}
	if cfg.DB.HasItem(defaultParty, "i_lamp") {
		t.Error("item in inventory that was not in start_inventory")
	}
}

// A case without items loads as before: both fields are optional.
func TestItemsAreOptional(t *testing.T) {
	cfg, err := Load("testdata/minimal.json")
	if err != nil {
		t.Fatalf("case without items failed to load: %v", err)
	}
	if len(cfg.DB.Items) != 0 || len(cfg.DB.Inventory) != 0 {
		t.Errorf("items appeared from nowhere: %+v", cfg.DB.Items)
	}
}

// The starting inventory cannot name an item that is not in the case: that is
// an author typo, and it must be visible at load time, not mid-session.
func TestStartInventoryRejectsUnknownItem(t *testing.T) {
	if _, err := Load("testdata/items_broken.json"); err == nil {
		t.Fatal("case with non-existent item in start inventory loaded successfully")
	}
}

// A location named in the briefing must be known from the start: otherwise the
// player reads about the warehouse in the first line and cannot go there.
func TestStartPlacesReachTheGame(t *testing.T) {
	cfg, err := Load("harbour/case.json")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, n := range cfg.StartPlaces {
		if n == "n_warehouse" {
			found = true
		}
	}
	if !found {
		t.Error("warehouse not declared as known from the start")
	}
}
