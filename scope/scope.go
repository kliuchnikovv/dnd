// Package scope — the read-scope of a role, enforced at runtime.
//
// The capability registry (llm.Capability) declares what each role may read.
// Until now that declaration was checked by tests and by eye: the prompts
// were assembled by hand, and a refactor that changed how a prompt was built
// could widen a role's knowledge silently. The only symptom would be a
// character that knows too much — caught, if at all, by a playthrough.
//
// This package makes the assembly a function of the registry instead of a
// separate assertion about it. A role cannot be handed a fact its scope does
// not allow, because the material it is given was filtered by that scope
// before it was written.
//
// Three rules hold the shape:
//
//  1. Material carries its scope. Every piece of material says which scope it
//     belongs to, so the filter has something to filter BY. A piece of
//     material without a scope cannot be given to anyone — an unlabelled
//     piece would be a hole in the scope of every role.
//
//  2. The filter is the only way out. A role's material is what
//     Select(role, ...) returned, and nothing else. There is no second path
//     to the prompt.
//
//  3. Absent scope, absent material. A role that is not declared in the
//     registry reads nothing. The registry's silence means "reads nothing",
//     not "may read everything" — the same rule the proposal side has always
//     had.
//
// The scope of the case truth is absent by construction: there is no
// ReadScope constant for it, so it cannot be declared for anyone, and
// material of that kind cannot be constructed at all.
package scope

import (
	"sort"
	"strings"

	"github.com/kliuchnikovv/dnd/llm"
)

// Entry — one piece of material, tagged with the scope it belongs to.
//
// The tag is what makes the filter possible. Material that is not tagged
// cannot be handed out: a role with no scope for it would be a hole.
type Entry struct {
	// Scope — what the material is. A role reads it only if the registry
	// gives it that scope.
	Scope llm.ReadScope
	// Text — the material itself.
	Text string
}

// Material — everything a role could be told, tagged by scope.
//
// The order is kept: the prompt reads in a fixed order, and a prompt whose
// order changes between two turns is a prompt whose diff is noise.
type Material []Entry

// Add — a piece of material under a scope.
//
// Empty text is dropped: a blank line in the prompt is noise, and the filter
// would have to special-case it everywhere.
func (m *Material) Add(s llm.ReadScope, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	*m = append(*m, Entry{Scope: s, Text: text})
}

// AddAll — several pieces under one scope.
func (m *Material) AddAll(s llm.ReadScope, texts ...string) {
	for _, t := range texts {
		m.Add(s, t)
	}
}

// Select — what the role may read, in the material's own order.
//
// The answer is the registry's: a role that is not declared reads nothing.
// This is the whole point of the package — the caller does not get to decide
// what to include, it gets to ask what fits and render that.
func Select(role llm.Role, m Material) []string {
	allowed := scopesOf(role)
	if len(allowed) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for _, e := range m {
		if allowed[e.Scope] {
			out = append(out, e.Text)
		}
	}
	return out
}

// Has — whether the role may read this scope at all.
//
// Some call sites need the answer about a single scope rather than about a
// list of texts: the actor's prompt names the pieces it has, and a piece it
// may not read must not be named either.
func Has(role llm.Role, s llm.ReadScope) bool {
	return scopesOf(role)[s]
}

// scopesOf — the scopes of a role, as a set.
func scopesOf(role llm.Role) map[llm.ReadScope]bool {
	out := map[llm.ReadScope]bool{}
	for _, s := range llm.Capabilities[role].Reads {
		out[s] = true
	}
	return out
}

// Missing — the scopes of the role that are NOT in the wanted set.
//
// The gap between what a role may read and what it was given. A non-empty
// result means the caller assembled material the role cannot see — either a
// mistake, or a scope that was widened and never noticed. It is a report,
// not a filter: the filter is Select, and the report is for the audit and
// for the tests.
func Missing(role llm.Role, wanted []llm.ReadScope) []llm.ReadScope {
	allowed := scopesOf(role)
	var out []llm.ReadScope
	for _, s := range wanted {
		if !allowed[s] {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
