package llm

// Target — where a role goes: a provider plus a model.
type Target struct {
	Provider Provider
	Model    string
}

// Router holds a chain of targets per role: the first is primary, the rest
// are fallbacks.
type Router struct {
	chains map[Role][]Target
	cheap  map[Role][]Target
}

func NewRouter() *Router {
	return &Router{chains: map[Role][]Target{}, cheap: map[Role][]Target{}}
}

// Route sets the chain for a role. The order matters.
func (r *Router) Route(role Role, targets ...Target) *Router {
	r.chains[role] = targets
	return r
}

// RouteCheap sets the chain for the cheap tier of this role. It is optional:
// without it a cheap request goes through the main chain rather than failing.
func (r *Router) RouteCheap(role Role, targets ...Target) *Router {
	r.cheap[role] = targets
	return r
}

// ChainFor picks the chain by role and action tier.
func (r *Router) ChainFor(role Role, tier Tier) []Target {
	if tier == TierCheap && len(r.cheap[role]) > 0 {
		return r.filter(role, r.cheap[role])
	}
	return r.Chain(role)
}

// Chain returns the chain, dropping targets that are not admissible for this
// role: a role that proposes something to the core will not go to a provider
// without a schema guarantee. The capability registry decides suitability —
// here it is only carried out.
func (r *Router) Chain(role Role) []Target { return r.filter(role, r.chains[role]) }

func (r *Router) filter(role Role, in []Target) []Target {
	var out []Target
	for _, t := range in {
		if RequiresStrictOutput(role) && !t.Provider.StrictOutput() {
			continue
		}
		out = append(out, t)
	}
	return out
}

// Declared reports whether the role is declared at all — separately from
// whether it passed the suitability filter. It is needed to tell "not
// configured" from "configured unsafely".
func (r *Router) Declared(role Role) bool { return len(r.chains[role]) > 0 }
