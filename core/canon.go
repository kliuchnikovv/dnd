package core

import (
	"strings"

	"github.com/kliuchnikovv/dnd/store"
)

// World canon — ambient details not present in the authored case seed. The
// master resolves them on demand; the engine only remembers.
//
// The core decides nothing here and calls nobody: it keeps its word. A detail
// resolved once is always returned the same way, so "world expansion" does not
// become a contradiction generator. Case facts never enter here — they are
// gated by fact_holders and cannot be canonised through improvisation.

// canonPut canonises a detail and returns the active canon for the topic.
//
// Unexported intentionally: outside the domain, canon is written only through
// ProposeMutation, where the topic is checked against the case's fact namespace
// and a conflict with an already-resolved detail is refused. An exported writer
// would be a second door — without either check.
//
// First answer wins: overwriting would mean the world changes under every
// question, which is exactly what canon protects against.
func (g *Game) canonPut(topic, text string, turn int) string {
	key := canonTopic(topic)
	text = strings.TrimSpace(text)
	if key == "" || text == "" {
		return ""
	}
	if have, ok := g.DB.Canon[store.CanonKey{CaseID: g.CaseID, Topic: key}]; ok {
		return have.Text
	}
	g.DB.Canon[store.CanonKey{CaseID: g.CaseID, Topic: key}] = store.CanonFact{
		CaseID: g.CaseID, Topic: key, Text: text, Turn: turn,
	}
	return text
}

// CanonGet reads the canon for a topic. Exact match: normalised topic equality,
// not semantic search.
func (g *Game) CanonGet(topic string) (string, bool) {
	f, ok := g.DB.Canon[store.CanonKey{CaseID: g.CaseID, Topic: canonTopic(topic)}]
	return f.Text, ok
}

// Canon — the full canon of this case in stable order.
func (g *Game) Canon() []store.CanonFact { return g.DB.CanonOf(g.CaseID) }

// canonTopic normalises a topic: case and extra whitespace are the same
// question, and a second answer to it would be a second canon entry.
func canonTopic(topic string) string {
	return strings.Join(strings.Fields(strings.ToLower(topic)), " ")
}
