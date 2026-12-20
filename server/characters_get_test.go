package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kliuchnikovv/dnd/core"
)

// devToken — вход через POST /auth/dev (сервер поднят с DEV_AUTH=1) и токен
// этого пользователя.
func devToken(t *testing.T, srv *Server, email string) string {
	t.Helper()
	req := httptest.NewRequest("POST", "/auth/dev", strings.NewReader(`{"email":"`+email+`"}`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dev-вход: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Access string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Access == "" {
		t.Fatal("dev-вход не вернул токен")
	}
	return out.Access
}

// postJSONAs — POST с Bearer-токеном.
func postJSONAs(t *testing.T, srv *Server, token, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(string(raw)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// getCharacterAs — GET /characters/{id} с Bearer-токеном.
func getCharacterAs(t *testing.T, srv *Server, token, id string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "/characters/"+id, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// The sheet screen needs the character's own sheet: GET /characters/{id}
// answers it, with the stats and tags the rule publishes for the archetype.
func TestGetCharacterReturnsTheSheet(t *testing.T) {
	srv, _ := testServerWithAuth(t)
	tok := devToken(t, srv, "owner@example.com")

	rec := postJSONAs(t, srv, tok, "/characters", map[string]string{
		"name": "Иван", "ruleset": "dnd5e", "archetype": "rogue",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	id := readCharacterID(t, rec.Body.Bytes())

	rec2 := getCharacterAs(t, srv, tok, id)
	if rec2.Code != http.StatusOK {
		t.Fatalf("чтение персонажа: код %d, тело %s", rec2.Code, rec2.Body.String())
	}
	var got struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Ruleset   string          `json:"ruleset"`
		Archetype string          `json:"archetype"`
		Stats     []core.Stat     `json:"stats"`
		Tags      []string        `json:"tags"`
		Sheet     json.RawMessage `json:"sheet"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &got); err != nil {
		t.Fatalf("ответ не JSON: %v (%q)", err, rec2.Body.String())
	}
	if got.ID != id {
		t.Errorf("id = %q, ждали %q", got.ID, id)
	}
	if got.Name != "Иван" {
		t.Errorf("имя = %q", got.Name)
	}
	if got.Ruleset != "dnd5e" {
		t.Errorf("ruleset = %q", got.Ruleset)
	}
	if got.Archetype != "rogue" {
		t.Errorf("архетип = %q", got.Archetype)
	}
	// Характеристики — язык правила: у пятерки это Str/Dex/…
	if len(got.Stats) == 0 {
		t.Fatal("характеристики не приехали")
	}
	if len(got.Sheet) == 0 {
		t.Error("лист не приехал")
	}
}

// The sheet belongs to its owner: another user's token reads 404, not the
// sheet. 404 rather than 403 — otherwise the answer would confirm the
// character exists.
func TestGetCharacterRefusesAnotherUser(t *testing.T) {
	srv, _ := testServerWithAuth(t)
	owner := devToken(t, srv, "owner@example.com")

	rec := postJSONAs(t, srv, owner, "/characters", map[string]string{
		"name": "Иван", "ruleset": "dnd5e", "archetype": "rogue",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	id := readCharacterID(t, rec.Body.Bytes())

	other := devToken(t, srv, "stranger@example.com")
	rec2 := getCharacterAs(t, srv, other, id)
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("чужой персонаж: код %d (ждали 404), тело %s", rec2.Code, rec2.Body.String())
	}
}

// Without a token the gate stands: the sheet is not public.
func TestGetCharacterRequiresAuth(t *testing.T) {
	srv, _ := testServerWithAuth(t)
	owner := devToken(t, srv, "owner@example.com")

	rec := postJSONAs(t, srv, owner, "/characters", map[string]string{
		"name": "Иван", "ruleset": "dnd5e", "archetype": "rogue",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, тело: %s", rec.Code, rec.Body.String())
	}
	id := readCharacterID(t, rec.Body.Bytes())

	rec2 := getCharacterAs(t, srv, "", id)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("без токена: код %d (ждали 401), тело %s", rec2.Code, rec2.Body.String())
	}
}

// A character that does not exist is 404, not an empty sheet: the screen must
// not show a blank hero for a mistyped id.
func TestGetCharacterUnknownID(t *testing.T) {
	srv, _ := testServerWithAuth(t)
	tok := devToken(t, srv, "owner@example.com")

	rec := getCharacterAs(t, srv, tok, "chr_nonexistent")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("несуществующий персонаж: код %d (ждали 404), тело %s", rec.Code, rec.Body.String())
	}
}
