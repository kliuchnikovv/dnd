package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/store"
)

// Characters are created on the server, not on the device.
//
// The sheet is the rule's own language — fivee's ability scores, the
// threshold's four attributes — and a client that built one would be
// computing a rule the server then has to parse. The client picks an
// archetype by id and shows what the server says about it; the server
// resolves the id against the catalogue the ruleset publishes and keeps the
// sheet.
//
// The device used to keep the character in its own storage and send only the
// id, which the server had never heard of: the session could not start. Now
// the character lives where the session is created.

// createCharacterRequest — the body of POST /characters.
//
// The archetype is an id, not a sheet. A sheet in the request would be a
// client deciding what a character is, and the server would have to trust it.
type createCharacterRequest struct {
	Name      string `json:"name"`
	Ruleset   string `json:"ruleset"`
	Archetype string `json:"archetype"`
}

// characterResponse — what the client gets back: the id it will send with
// the session, and what it needs to show the character.
type characterResponse struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Ruleset   string          `json:"ruleset"`
	Archetype string          `json:"archetype"`
	Stats     []core.Stat     `json:"stats"`
	Tags      []string        `json:"tags"`
	Sheet     json.RawMessage `json:"sheet,omitempty"`
}

// handleCreateCharacter — POST /characters: создать персонажа.
//
// Требования: правило, у которого есть каталог архетипов, и архетип из
// него. Имя — для показа, а не для выбора: лист определяется архетипом.
func (s *Server) handleCreateCharacter(w http.ResponseWriter, r *http.Request) {
	if s.characters == nil {
		writeError(w, http.StatusBadRequest, "the character store is not wired")
		return
	}
	var req createCharacterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "the request body did not parse")
		return
	}
	ruleset := core.RulesetKind(req.Ruleset)
	if ruleset == "" {
		writeError(w, http.StatusBadRequest, "ruleset is required")
		return
	}
	if req.Archetype == "" {
		writeError(w, http.StatusBadRequest, "archetype is required")
		return
	}
	arch, ok := core.ArchetypeByID(ruleset, req.Archetype)
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf(
			"unknown archetype %q for the ruleset %q", req.Archetype, req.Ruleset))
		return
	}
	name := req.Name
	if name == "" {
		name = arch.Name
	}
	ch := &store.Character{
		ID:      store.CharacterID(uuid.NewString()),
		Sheet:   arch.Sheet,
		Ruleset: req.Ruleset,
		// Grit — запас прочности. Пять: у человека он есть, у следователя
		// тоже, и разница между ними — в листе, а не в запасе.
		Grit: defaultGrit,
	}
	userID := userIDFrom(r.Context())
	s.characters.SaveFull(userID, name, arch.ID, ch)
	writeJSON(w, http.StatusOK, characterResponse{
		ID:        string(ch.ID),
		Name:      name,
		Ruleset:   ch.Ruleset,
		Archetype: arch.ID,
		Stats:     arch.Stats,
		Tags:      arch.Tags,
		Sheet:     arch.Sheet,
	})
}

// defaultGrit — запас прочности нового персонажа.
//
// Пять — как у человека из дела: ядро ставит три по умолчанию, но
// персонаж, созданный игроком, начинает с пяти.
const defaultGrit = 5

// handleListCharacters — GET /characters: список персонажей текущего
// пользователя. Возвращает только тех, кого пользователь создал сам (по user_id).
func (s *Server) handleListCharacters(w http.ResponseWriter, r *http.Request) {
	if s.characters == nil {
		writeJSON(w, http.StatusOK, []characterResponse{})
		return
	}
	userID := userIDFrom(r.Context())
	stored := s.characters.ByUser(userID)
	resp := make([]characterResponse, 0, len(stored))
	for _, sc := range stored {
		resp = append(resp, characterResponse{
			ID:        string(sc.Character.ID),
			Name:      sc.Name,
			Ruleset:   sc.Character.Ruleset,
			Archetype: sc.Archetype,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleGetCharacter — GET /characters/{id}: лист одного персонажа.
//
// Нужен экрану «Персонаж», чтобы показать героя: имя, архетип, характеристики,
// лист. Характеристики и теги берутся из каталога правила по архетипу, лист —
// из самого персонажа: он и есть то, чем персонаж является.
//
// Владелец обязателен: чужой персонаж не читается (404, а не 403 — иначе
// подтверждается само существование).
func (s *Server) handleGetCharacter(w http.ResponseWriter, r *http.Request) {
	if s.characters == nil {
		writeError(w, http.StatusBadRequest, "the character store is not wired")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "the character id is required")
		return
	}
	userID := userIDFrom(r.Context())
	sc, ok := s.characters.OwnedBy(id, userID)
	if !ok {
		writeError(w, http.StatusNotFound, "no such character")
		return
	}
	resp := characterResponse{
		ID:        string(sc.Character.ID),
		Name:      sc.Name,
		Ruleset:   sc.Character.Ruleset,
		Archetype: sc.Archetype,
		Sheet:     sc.Character.Sheet,
	}
	// Характеристики и теги — язык правила: их знает каталог архетипов.
	// Персонаж без архетипа (или с архетипом, которого правило больше не
	// публикует) отдаётся без них — лист всё равно приедет.
	if arch, ok := core.ArchetypeByID(core.RulesetKind(sc.Character.Ruleset), sc.Archetype); ok {
		resp.Stats = arch.Stats
		resp.Tags = arch.Tags
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleListArchetypes — GET /rulesets/{kind}/archetypes: каталог
// архетипов правила.
//
// Экран создания персонажа берёт его отсюда, а не из своей фикстуры: список
// архетипов и лист, который из него получится, — одно и то же знание, и
// разойтись они не должны.
func (s *Server) handleListArchetypes(w http.ResponseWriter, r *http.Request) {
	kind := core.RulesetKind(r.PathValue("kind"))
	c, ok := core.Catalogue(kind)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("the ruleset %q has no archetypes", kind))
		return
	}
	writeJSON(w, http.StatusOK, c)
}
