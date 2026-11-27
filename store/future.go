package store

import "encoding/json"

// The tables M1a does not reach. They are created now for one reason: an empty
// table costs nothing, a migration later costs a lot. None of them is read by
// the engine — they hold the shape of the future schema, so that the move to
// Postgres stays a mechanical INSERT.

type (
	RegionID string
	EventID  string
	PartyID  string
)

// Case — a row of a case. The truth and the verdict are deliberately
// separate: the verdict reaches the world and may be wrong, the truth stays
// here and never leaves the database. A wrong verdict creates a false
// closure that another party overturns — that is the main hook of the shared
// world in a detective game.
type Case struct {
	ID        CaseID   `json:"id"`
	RegionID  RegionID `json:"region_id"`
	Archetype string   `json:"archetype"`
	// DeductionAxis, InfoChannel, Complexity — the axes along which the M1c
	// generator varies cases.
	DeductionAxis string `json:"deduction_axis"`
	InfoChannel   string `json:"info_channel"`
	Complexity    int    `json:"complexity"`
	// Truth — the truth of the case. NEVER reaches any prompt and never
	// reaches any output to the player.
	Truth          json.RawMessage `json:"truth"`
	Status         string          `json:"status"`
	Verdict        json.RawMessage `json:"verdict"`
	VerdictBy      PartyID         `json:"verdict_by_party"`
	VerdictCorrect bool            `json:"verdict_correct"`
}

type Region struct {
	ID   RegionID `json:"id"`
	Name string   `json:"name"`
	Kind string   `json:"kind"`
}

// WorldEvent — what happened in the shared world and is visible to other
// parties.
type WorldEvent struct {
	ID       EventID  `json:"id"`
	RegionID RegionID `json:"region_id"`
	Kind     string   `json:"kind"`
	Payload  json.RawMessage
	At       int `json:"at"`
}

// OutboxMessage — an outgoing effect waiting to be delivered. Transactional
// outbox: the record of an event and its publication must not diverge.
type OutboxMessage struct {
	ID        EventID `json:"id"`
	Topic     string  `json:"topic"`
	Payload   json.RawMessage
	Published bool `json:"published"`
}
