// Package store holds table rows in memory. The shape mirrors the future
// Postgres schema: references go by identifier, there are no pointers between
// entities, so the move to a database is a mechanical INSERT.
package store

type (
	FactID      string
	EntityID    string
	NodeID      string
	ClockID     string
	CharacterID string
	PropID      string
	CaseID      string
	ItemID      string

	// Token — the value of an accusation slot (who / how / when / why).
	// A token is not a fact: a fact only opens the token for use.
	Token string
)
