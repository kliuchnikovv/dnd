package core

import (
	"sort"

	"github.com/kliuchnikovv/dnd/store"
)

// Clocks — pressure clocks. Filling is not a loss: it changes the world through
// Consequence, and a mandatory path to every fact is preserved by case construction.
type Clocks struct {
	db    *store.DB
	fired map[store.ClockID]bool
}

func NewClocks(db *store.DB) *Clocks {
	return &Clocks{db: db, fired: map[store.ClockID]bool{}}
}

// Tick advances the clock by n segments and returns the consequences that fired
// right now. Filled clocks no longer fire.
func (c *Clocks) Tick(id store.ClockID, n int) []store.Consequence {
	cl, ok := c.db.Clocks[id]
	if !ok {
		return nil
	}
	if cl.Filled >= cl.Segments {
		return nil
	}
	cl.Filled += n
	if cl.Filled > cl.Segments {
		cl.Filled = cl.Segments
	}
	if cl.Filled < cl.Segments || c.fired[id] {
		return nil
	}
	c.fired[id] = true
	return []store.Consequence{cl.OnFill}
}

// TickAll advances all clocks with policy on_cost — the failure cost hits
// each of them unless the case specified otherwise.
func (c *Clocks) TickAll(n int) []store.Consequence {
	var out []store.Consequence
	for _, cl := range c.Snapshot() {
		if cl.TickPolicy == "on_cost" {
			out = append(out, c.Tick(cl.ID, n)...)
		}
	}
	return out
}

func (c *Clocks) Filled(id store.ClockID) bool {
	cl, ok := c.db.Clocks[id]
	return ok && cl.Filled >= cl.Segments
}

// Snapshot returns clocks in stable ID order — for display and deterministic
// traversal.
func (c *Clocks) Snapshot() []store.Clock {
	out := make([]store.Clock, 0, len(c.db.Clocks))
	for _, cl := range c.db.Clocks {
		out = append(out, *cl)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Stalled — pressure clocks have run out and no correct accusation was made.
// This is a cold case: the run ends, but with narrative, not silence. A solved
// case never becomes a cold case no matter how many ticks follow.
func (g *Game) Stalled() bool {
	if g.solved {
		return false
	}
	any := false
	for _, c := range g.C.Snapshot() {
		if c.TickPolicy != "on_cost" {
			continue
		}
		any = true
		if c.Filled < c.Segments {
			return false
		}
	}
	return any
}
