package intent

import "github.com/kliuchnikovv/dnd/naming"

// resolveByName looks in the player's phrase for whoever is in the scene. The
// logic lives in naming: both the command parser and the free-text
// translation need it, and a divergence between the two entry points would be
// a bug.
func resolveByName(text string, list []Named) (string, bool) {
	candidates := make([]naming.Candidate, 0, len(list))
	for _, n := range list {
		candidates = append(candidates, naming.Candidate{ID: n.ID, Name: n.Name})
	}
	return naming.Resolve(text, candidates)
}
