package store

import "encoding/json"

// The tables M1a does not reach. They are created now for one reason: an empty
// table costs nothing, a migration later costs a lot. None of them is read by
// the engine — they hold the shape of the future schema, so that the move to
// Postgres stays a mechanical INSERT.
//
// The world layer (store/world.go) has since filled in the rows the worker
// needs: WorldEvent, OutboxMessage and the world itself. What stays here is
// what the world worker does not own: the case row and the region.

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

// WorldEvent and OutboxMessage live in store/world.go — the worker owns them
// now, and their shape grew with it.
