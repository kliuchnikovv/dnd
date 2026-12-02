package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/rules/dnd5e"
	"github.com/kliuchnikovv/dnd/rules/threshold"
	"github.com/kliuchnikovv/dnd/store"
)

// countChars — число персонажей в in-memory хранилище (только для тестов).
func countChars(cs CharacterStore) int {
	mem, ok := cs.(*memCharacterStore)
	if !ok {
		return -1
	}
	mem.mu.Lock()
	defer mem.mu.Unlock()
	return len(mem.byID)
}

// postJSON — POST с телом.
func postJSON(t *testing.T, srv *Server, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", path, bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// getJSON — GET без тела.
func getJSON(t *testing.T, srv *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// readCharacterID — идентификатор персонажа из ответа.
func readCharacterID(t *testing.T, body []byte) string {
	t.Helper()
	var got struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	return got.ID
}

// The character is created on the server: the sheet is the rule's own
// language, and a client that built one would be computing a rule the server
// then has to parse.
func TestCreateCharacterResolvesTheArchetype(t *testing.T) {
	cs := NewCharacterStore()
	srv := New(NewManager(casesRoot), WithCharacters(cs))

	rec := postJSON(t, srv, "/characters", map[string]string{
		"name": "Иван", "ruleset": "dnd5e", "archetype": "rogue",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	var got struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Ruleset   string          `json:"ruleset"`
		Archetype string          `json:"archetype"`
		Stats     []core.Stat     `json:"stats"`
		Sheet     json.RawMessage `json:"sheet"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID == "" {
		t.Error("the character has no id")
	}
	if got.Name != "Иван" || got.Ruleset != "dnd5e" || got.Archetype != "rogue" {
		t.Errorf("the character carries %+v", got)
	}
	if len(got.Stats) != 6 {
		t.Errorf("the character has %d stats, expected six", len(got.Stats))
	}
	// The sheet is the archetype's own — the rogue's dex, not the fighter's.
	if !strings.Contains(string(got.Sheet), `"dex":16`) {
		t.Errorf("the sheet is not the rogue's: %s", got.Sheet)
	}
	// The server kept the character, and the sheet with it.
	ch, ok := cs.ByID(got.ID)
	if !ok {
		t.Fatal("the character was not kept")
	}
	if ch.Ruleset != "dnd5e" {
		t.Errorf("the kept character carries the ruleset %q", ch.Ruleset)
	}
	if !strings.Contains(string(ch.Sheet), `"dex":16`) {
		t.Errorf("the kept sheet is not the rogue's: %s", ch.Sheet)
	}
}

// The archetype is an id, not a sheet. A sheet in the request would be a
// client deciding what a character is.
func TestCreateCharacterIgnoresASheetInTheRequest(t *testing.T) {
	cs := NewCharacterStore()
	srv := New(NewManager(casesRoot), WithCharacters(cs))

	rec := postJSON(t, srv, "/characters", map[string]any{
		"ruleset": "dnd5e", "archetype": "fighter",
		"sheet": map[string]any{"str": 20, "max_hp": 99},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	ch, ok := cs.ByID(readCharacterID(t, rec.Body.Bytes()))
	if !ok {
		t.Fatal("the character was not kept")
	}
	if strings.Contains(string(ch.Sheet), "99") {
		t.Errorf("the client's sheet was taken: %s", ch.Sheet)
	}
	if !strings.Contains(string(ch.Sheet), `"str":16`) {
		t.Errorf("the sheet is not the fighter's: %s", ch.Sheet)
	}
}

// An unknown archetype is refused. A sheet invented for a character nobody
// chose is a character the player did not create.
func TestCreateCharacterRefusesAnUnknownArchetype(t *testing.T) {
	cs := NewCharacterStore()
	srv := New(NewManager(casesRoot), WithCharacters(cs))

	rec := postJSON(t, srv, "/characters", map[string]string{
		"ruleset": "dnd5e", "archetype": "wizard",
	})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, an unknown archetype was accepted: %s", rec.Code, rec.Body.String())
	}
	if n := countChars(cs); n != 0 {
		t.Errorf("the character was kept anyway: %d", n)
	}
}

// An archetype of another ruleset is refused too: the archetype ids are
// namespaced by the rule that publishes them.
func TestCreateCharacterRefusesAnArchetypeOfAnotherRuleset(t *testing.T) {
	cs := NewCharacterStore()
	srv := New(NewManager(casesRoot), WithCharacters(cs))

	// "rogue" belongs to fivee, not to the threshold.
	rec := postJSON(t, srv, "/characters", map[string]string{
		"ruleset": "threshold", "archetype": "rogue",
	})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, a foreign archetype was accepted: %s", rec.Code, rec.Body.String())
	}
}

// The catalogue is published by the ruleset, and the creation screen reads it
// from there rather than from its own fixture.
func TestTheArchetypeCatalogueIsServed(t *testing.T) {
	srv := New(NewManager(casesRoot))

	rec := getJSON(t, srv, "/rulesets/dnd5e/archetypes")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	var got core.ArchetypeCatalogue
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.RuleName == "" {
		t.Error("the catalogue has no rule name")
	}
	if len(got.Archetypes) == 0 {
		t.Fatal("the catalogue is empty")
	}
	for _, a := range got.Archetypes {
		if a.ID == "" || a.Name == "" {
			t.Errorf("the archetype %+v is incomplete", a)
		}
		if len(a.Sheet) == 0 {
			t.Errorf("the archetype %q has no sheet", a.ID)
		}
	}
}

// A ruleset that publishes no catalogue says so. The vignette track has no
// sheet, and inventing one for it would be a rule the domain does not have.
func TestARulesetWithoutACatalogueSaysSo(t *testing.T) {
	srv := New(NewManager(casesRoot))

	rec := getJSON(t, srv, "/rulesets/vignette/archetypes")
	if rec.Code != http.StatusNotFound {
		t.Errorf("code = %d, expected 404: %s", rec.Code, rec.Body.String())
	}
}

// The two rulesets that have sheets publish their catalogues, and the
// catalogue is the same sheet the rules system reads.
func TestThePublishedCatalogueCarriesTheRuleOwnSheet(t *testing.T) {
	// The threshold sheet is the threshold's own language.
	arch, ok := core.ArchetypeByID(core.RulesetThreshold, "a.inspector")
	if !ok {
		t.Fatal("the threshold publishes no inspector")
	}
	sheet, err := threshold.ParseSheet(arch.Sheet)
	if err != nil {
		t.Fatalf("the threshold does not read its own sheet: %v", err)
	}
	if sheet.Attrs["mind"] != 3 {
		t.Errorf("the inspector's mind is %d, expected 3", sheet.Attrs["mind"])
	}
	if sheet.Archetype != "inspector" {
		t.Errorf("the sheet names the archetype %q", sheet.Archetype)
	}

	// And fivee's.
	arch5, ok := core.ArchetypeByID(core.RulesetDND5e, "fighter")
	if !ok {
		t.Fatal("fivee publishes no fighter")
	}
	sheet5, err := dnd5e.ParseSheet(arch5.Sheet)
	if err != nil {
		t.Fatalf("fivee does not read its own sheet: %v", err)
	}
	if sheet5.Str != 16 || sheet5.MaxHP == 0 {
		t.Errorf("the fighter's sheet is %+v", sheet5)
	}
}

// The character the endpoint creates is the character the session accepts:
// the id it returns is the one POST /sessions takes, and the ruleset matches
// the case's.
func TestTheCreatedCharacterStartsASession(t *testing.T) {
	cs := NewCharacterStore()
	srv := New(NewManager(casesRoot), WithCharacters(cs))

	rec := postJSON(t, srv, "/characters", map[string]string{
		"name": "Иван", "ruleset": "dnd5e", "archetype": "rogue",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	id := readCharacterID(t, rec.Body.Bytes())

	// The lighthouse case is fivee's.
	rec2 := postSession(t, srv, map[string]string{"case_id": "lighthouse", "character_id": id})
	if rec2.Code != http.StatusOK {
		t.Fatalf("the session did not start: code = %d, тело: %s", rec2.Code, rec2.Body.String())
	}
	var sess struct {
		ChatID string `json:"chat_id"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &sess); err != nil {
		t.Fatal(err)
	}
	rt, ok := srv.mgr.Get(sess.ChatID)
	if !ok {
		t.Fatalf("the session %q is not in the manager", sess.ChatID)
	}
	ch, ok := rt.game.DB.Characters[rt.game.Actor]
	if !ok {
		t.Fatal("the character is not in the game")
	}
	if ch.Ruleset != "dnd5e" {
		t.Errorf("the character in the game carries the ruleset %q", ch.Ruleset)
	}
	if !strings.Contains(string(ch.Sheet), `"dex":16`) {
		t.Errorf("the character in the game has a different sheet: %s", ch.Sheet)
	}
}

// The character's sheet must survive into the game — it is what the rules
// system reads when it resolves.
func TestTheSheetIsWhatTheGameCarries(t *testing.T) {
	db := store.NewDB()
	ch := &store.Character{ID: "pc", Ruleset: "dnd5e", Sheet: json.RawMessage(`{"str":16}`)}
	db.SaveCharacter(ch)
	got, ok := db.CharacterByID("pc")
	if !ok {
		t.Fatal("the character was not saved")
	}
	if string(got.Sheet) != `{"str":16}` {
		t.Errorf("the sheet is %s", got.Sheet)
	}
}
