package store

// Dossier — the diary of an entity: what it has to talk about in a
// conversation, and how it feels about the party.
//
// Two layers, and the split is mandatory (§6.5). The world layer (empty
// PartyID) holds the objective: the voice, the role. The relational layer
// (PartyID set) holds what has built up between this entity and THIS party:
// disposition, impressions, unfinished business. A blacksmith can love one
// party and hate another, and that is two different rows, not one field.
//
// The dossier is NEVER the source of truth for facts. Debts, wounds,
// inventory and flags live in the canon; the dossier holds impressions, tone
// and what the person is willing to talk about. Retelling drift is then
// harmless: if the dossier forgot the amount of the debt, the canon still
// remembers it.
type Dossier struct {
	EntityID EntityID `json:"entity_id"`
	// PartyID is empty for the world layer.
	PartyID string `json:"party_id"`
	Kind    string `json:"kind"` // npc | location | character | faction

	// Voice overrides the voice of the entity, if set.
	Voice string `json:"voice"`
	// Life — the daily life of this person: the shift, the habits, what they
	// grumble about. World layer: a person has one daily life, shared by all
	// parties.
	//
	// This is the author's seed, not the impressions (Summary) and not the
	// case facts. Written in the second person: the character reads it
	// himself. Without it a character has nothing to say about himself, and
	// either stays silent or starts making things up.
	Life string `json:"life"`
	// Disposition — the disposition towards the party. Relational layer.
	Disposition int `json:"disposition"`
	// KnowsAbout — the KEYS of the facts this entity knows. Keys, not prose:
	// "does the blacksmith know we killed the sheriff" is a mechanical
	// question, it gates the dialogue, and the engine rather than the model
	// has to check it.
	//
	// Knowing is not telling: fact_holders.gate sets the conditions of
	// handing a fact over.
	KnowsAbout []FactID `json:"knows_about"`
	// Wants — what the character wants from the party. World layer: a wish
	// belongs to a person, not to a relationship with a particular party.
	// This is what separates a character from a reference sheet: they not
	// only answer, they also ask.
	Wants []string `json:"wants"`
	// OpenThreads — unfinished business with this party: promises, debts,
	// threats. This is where a conversation gets its continuation.
	OpenThreads []string `json:"open_threads"`
	// TalksAbout — harmless topics the entity brings up by itself. This is
	// the fuel of small talk: without it a character has nothing to say, and
	// either stays silent or starts making things up.
	TalksAbout []string `json:"talks_about"`
	// Presented — the items this party has ALREADY shown to this entity.
	// Relational layer: a paper shown to the guard is not shown to the
	// clerk.
	//
	// A flag, not a counter: the disposition shift applies once per item,
	// otherwise a paper is shown ten times and buys friendship out of
	// nothing.
	Presented []ItemID `json:"presented"`
	// Told — the topics this party has already been told about. A repeated
	// topic sounds like a jammed jukebox, so what was told is subtracted
	// from what is available.
	Told []string `json:"told"`
	// Summary — the impressions from past meetings. Prose, and therefore not
	// the truth.
	Summary string `json:"summary"`
	// History — the running transcript of the conversation with THIS party,
	// the last N replies. Relational layer: what a person said to one party
	// they did not say to another.
	//
	// Without the transcript a reply is a single frame: the character does
	// not remember that the player introduced themselves a turn ago, and
	// "keeping the context" is impossible in principle for them. What was
	// pushed out is folded into Summary — the impression stays, the
	// word-for-word wording goes.
	History []Exchange `json:"history"`

	Version int `json:"version"`
}

// Exchange — one round of conversation: what the player said and what the
// character answered. The turn number is needed so that the transcript reads
// as a conversation rather than a list.
type Exchange struct {
	Player string `json:"player"`
	Reply  string `json:"reply"`
	Turn   int    `json:"turn"`
}

// DossierKey — the composite key of the table. An empty party means the
// world layer.
type DossierKey struct {
	EntityID EntityID
	PartyID  string
}

func (d Dossier) Key() DossierKey {
	return DossierKey{EntityID: d.EntityID, PartyID: d.PartyID}
}
