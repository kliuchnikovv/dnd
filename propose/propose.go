// Package propose — a capability gate above the domain. A thin layer between
// those who propose and the core, which lays out (ADR-0001).
//
// It lives in its own package rather than in the core for one reason: the core
// knows nothing about LLMs and must not. Roles, permissions and the capability
// registry are material of the layer above the domain, and the check "may this
// role propose that" must live here. The core checks something else — the
// change itself.
//
// The order is strict: capability first, invariant second. Both must pass, and
// they are gathered into one function precisely because of that — two calls in
// the calling code would drift apart eventually, and they would drift silently.
package propose

import (
	"github.com/kliuchnikovv/dnd/core"
	"github.com/kliuchnikovv/dnd/llm"
)

// RefusalNotAllowed — the capability gate's refusal. One line for all cases
// on purpose: the proposer has no need to know what exactly it did not get
// past, and the analysis is satisfied by the role and the kind taken from the
// refusal record itself.
const RefusalNotAllowed = "the role is not allowed to propose such a change"

// needs — which permission a mutation kind requires. The kinds absent here
// are proposed by nobody: numeric mutations are the prerogative of the rules
// system, and the absence of an entry means exactly that.
var needs = map[core.MutationKind]llm.ProposalKind{
	core.MutCanonAmbient: llm.ProposeCanonAmbient,
	core.MutWorldEvent:   llm.ProposeWorldMutation,
	core.MutPlaceKnown:   llm.ProposePlaceKnown,
}

// Allowed — whether the role may propose such a kind of change. The answer is
// derived from the capability registry, not from a second list of roles: a
// second list would lag behind the permissions.
//
// An undeclared role gets empty permissions — the registry's silence means
// "proposes nothing", not "may do everything".
func Allowed(role llm.Role, kind core.MutationKind) bool {
	need, ok := needs[kind]
	if !ok {
		return false
	}
	for _, have := range llm.Capabilities[role].Proposes {
		if have == need {
			return true
		}
	}
	return false
}

// Mutation runs a role's proposal through both gates and returns the core's
// verdict. A refusal by the capability gate does not reach the core: a
// forbidden proposal must not even have a chance to pass the invariant.
func Mutation(g *core.Game, role llm.Role, m core.Mutation) (core.Applied, core.Refusal) {
	if !Allowed(role, m.Kind) {
		return core.Applied{}, core.Refusal{Kind: m.Kind, Reason: RefusalNotAllowed}
	}
	return g.ProposeMutation(m)
}
