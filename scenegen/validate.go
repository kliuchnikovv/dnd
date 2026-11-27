package scenegen

import "strings"

// Validate — жёсткие структурные инварианты. Пустой результат — сцена
// пригодна; иначе список ошибок, по которым вызывающий ретраит генерацию
// (≤3 раза). LLM даёт битые сцены — это обязательный барьер, не косметика.
func Validate(s *SceneSpec) []string {
	var e []string
	req := func(v, name string) {
		if strings.TrimSpace(v) == "" {
			e = append(e, "an empty field "+name)
		}
	}
	req(s.Title, "title")
	req(s.Intro, "intro")
	req(s.Truth, "truth")
	req(s.Ambient, "ambient")
	req(s.SafeNote, "safe_note")
	req(s.WinText, "win_text")

	switch s.Mode {
	case "traverse":
		if s.Goal < 1 {
			e = append(e, "traverse: goal must be ≥1")
		}
		if s.Hazard == nil {
			e = append(e, "traverse: a hazard is required (leaving the path means death)")
		}
	case "disable":
		if strings.TrimSpace(s.WinTarget) == "" {
			e = append(e, "disable: an empty win_target")
		}
		if s.Hazard == nil {
			e = append(e, "disable: a hazard is required (a danger zone)")
		}
	case "hold":
		if s.Goal < 1 {
			e = append(e, "hold: goal (turns until dawn) ≥1")
		}
		if len(s.Beats) == 0 {
			e = append(e, "hold: beats are required (escalation across turns)")
		}
		req(s.LoseText, "lose_text (hold: the fatal step)")
	default:
		e = append(e, "mode must be traverse|disable|hold, got: "+s.Mode)
	}

	if s.Hazard != nil {
		req(s.Hazard.EnterText, "hazard.enter_text")
		req(s.Hazard.LoseText, "hazard.lose_text")
		if len(s.Hazard.Depths) == 0 {
			e = append(e, "hazard.depths is empty (at least one depth is required)")
		}
	}

	if len(s.Objects) < 2 {
		e = append(e, "at least 2 objects are required")
	}
	ids := map[string]bool{}
	for _, o := range s.Objects {
		id := strings.TrimSpace(o.ID)
		if id == "" {
			e = append(e, "an object without an id")
			continue
		}
		if ids[id] {
			e = append(e, "a repeated object id: "+id)
		}
		ids[id] = true
		req(o.Surface, "the surface of the object "+id)
		if len(o.Tiers) == 0 {
			e = append(e, "on the object "+id+" has no tiers")
		}
	}
	if s.Mode == "disable" && s.WinTarget != "" && !ids[s.WinTarget] {
		e = append(e, "win_target refers to a non-existent object: "+s.WinTarget)
	}
	return e
}
