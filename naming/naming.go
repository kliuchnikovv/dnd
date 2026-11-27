// Package naming matches names from the player's text against the names in
// the scene.
//
// This is a substring search adjusted for inflection, not a semantic judgement —
// the same discipline as tag applicability by list. The package depends on
// neither the domain nor the models, because both entry points need it: the
// command parser and the free-text translation.
package naming

import (
	"strings"
	"unicode"
)

// Candidate — anything that can be mentioned: an entity, a node, anything with
// a name and an identifier.
type Candidate struct {
	ID   string
	Name string
}

// Resolve returns the single mentioned candidate. Two matches mean ambiguity,
// and it cannot be resolved by guesswork.
func Resolve(text string, list []Candidate) (string, bool) {
	lower := strings.ToLower(text)
	var found string
	for _, c := range list {
		if !Mentions(lower, c.Name) {
			continue
		}
		if found != "" && found != c.ID {
			return "", false
		}
		found = c.ID
	}
	return found, found != ""
}

// Mentions reports whether the name is mentioned. The significant words of the
// name are compared: «Берн, стражник» yields «берн» and «стражник», and either
// of them counts as a mention.
func Mentions(lowerText, name string) bool {
	words := splitWords(lowerText)
	for _, nameWord := range splitWords(strings.ToLower(name)) {
		if len([]rune(nameWord)) < 4 {
			continue // short words give false matches
		}
		for _, w := range words {
			if inflectionMatch(nameWord, w) {
				return true
			}
		}
	}
	return false
}

// inflectionMatch — a match accurate up to the ending. «кузницу» and
// «кузница» differ in the last letter, and so do «мальчишку» and «мальчишка».
// The rule: a common prefix covers the whole word except the last letter. For
// random sound-alikes that is not enough — «страна» and «стражник» share four
// letters out of six.
func inflectionMatch(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	shorter := min(len(ra), len(rb))
	if shorter < 4 {
		return false
	}
	common := 0
	for common < shorter && ra[common] == rb[common] {
		common++
	}
	return common >= shorter-1
}

func splitWords(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
