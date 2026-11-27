package world

import (
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/propose"
	"github.com/kliuchnikovv/dnd/store"
)

// The bridge from a proposal to the world.
//
// A world event is proposed by somebody the core does not trust — the
// curator, a second party — and it goes through the same two gates as every
// other untrusted proposal: the capability gate first, the core's invariant
// second. Both must pass, and they are gathered into one function because
// two calls in the calling code would drift apart.
//
// What the core does with it is record, not apply: the event is a record of
// something that happened, and the worker decides what it means for the
// world. Between the two, the world moves between turns.

// Curator — the steward of the environment.
//
// It is the only one who proposes world events, and it does so through the
// capability gate: the core's registry says which role may propose what, and
// the curator's authority over world mutations is in it.
//
// The curator is a narrator with a narrow right. It does not decide the
// case: the core refuses a world event about a case fact, and the curator
// has no way around that.
type Curator struct {
	Game *core.Game
	// World — the world the curator acts in. A curator without a world has
	// nowhere to put what it decides.
	World store.WorldID
}

// Propose — the curator proposes a world event.
//
// The capability gate comes first: a forbidden proposal must not even have
// a chance to reach the core's invariant, or the core would be doing the
// gate's work for it.
//
// The verdict is returned as it is. A refusal by either gate is a refusal,
// and the caller may say so out loud or not — the audit holds the reason.
func (c *Curator) Propose(topic, text string, turn int) (core.Applied, core.Refusal) {
	m := core.Mutation{
		Kind:    core.MutWorldEvent,
		Target:  string(c.World),
		Text:    topic,
		Payload: text,
		Delta:   turn,
	}
	return propose.Mutation(c.Game, llm.RoleWorldsmith, m)
}

// Admitted — whether the curator's proposal was accepted for the record.
//
// "Accepted for the record" is the honest phrase: the core recorded the
// event, but whether the world takes it is the worker's judgement and has
// not happened yet.
func Admitted(app core.Applied, ref core.Refusal) bool { return !ref.Refused() }
