// Package llm — gateway to language models: routing by role, spending limits,
// cost accounting. The domain (core, rules, store, cases, dice) knows nothing
// about it — the boundary is checked by architecture tests.
//
// The gateway exists before any role deliberately: without spending limits a
// single regeneration loop turns the bill into an order of magnitude. Limits
// are not an optimisation but a condition for enabling models at all.
package llm

import (
	"context"
	"errors"
)

// Role — what the model is called for. Routing and tiering follow the role,
// not the call site: that way the model changes in one place.
type Role string

const (
	RoleIntentParser Role = "intent_parser"
	RoleNarrator     Role = "narrator"
	RoleActor        Role = "actor"
	RoleCanonGuard   Role = "canon_guard"
	RoleModeration   Role = "moderation"
	RoleWorldsmith   Role = "worldsmith"
	// RoleChatMaster — one call that both parses the player's phrase and
	// answers with the Master's voice. It is a role of its own, not
	// RoleIntentParser, because routing and tiering follow the role: parsing
	// with speech costs differently from parsing silently, so the model for
	// them must be chosen separately.
	RoleChatMaster Role = "chat_master"
	// RoleOptions — words for the set of options. It is a role of its own,
	// because routing and tiering follow the role: naming four lines in the
	// player's words costs differently from describing a scene, and the model
	// for that must be chosen separately.
	RoleOptions Role = "options"
	// RoleRubricJudge — judge of the soft items of the Master's Reference
	// Standard (docs/design/2026-09-02-master-reference-standard.md, A1, B5-B7,
	// C8-C12). It is a role of its own, because its scope is narrow and
	// static: it does NOT read the case truth and does NOT propose changes to
	// the core — it only judges someone else's prose against the rubric.
	RoleRubricJudge Role = "rubric_judge"
)

// AllRoles — all declared roles in a stable order. Needed so that wiring is
// checked exhaustively: a role that is declared and called but not routed is
// handed back by the gateway as ErrNoProvider, and the overlay's fallback is
// silent — and that has twice looked like a bad model instead of a
// misconfigured route.
func AllRoles() []Role {
	return []Role{
		RoleIntentParser,
		RoleChatMaster,
		RoleNarrator,
		RoleOptions,
		RoleActor,
		RoleCanonGuard,
		RoleModeration,
		RoleWorldsmith,
		RoleRubricJudge,
	}
}

// RequiresStrictOutput reports whether only providers with a schema guarantee
// are acceptable for the role. The answer is DERIVED from the capability
// registry, not given as a list: a list of roles would drift away from the
// permissions.
//
// The rule: a role proposes something to the core — then its output reaches
// state, and a parsed "almost valid" JSON mutates canon. Advice (guard,
// moderation) and plain speech (actor) do not require a strict provider: a
// bad parse there costs a pale remark, not corrupted state.
func RequiresStrictOutput(r Role) bool {
	return len(Capabilities[r].Proposes) > 0
}

// MutatesState — the former name of the same question.
//
// Deprecated: call RequiresStrictOutput. Kept as a wrapper because
// "mutates" is no longer true: a role mutates nothing, it proposes, and the
// core applies (ADR-0001).
func (r Role) MutatesState() bool { return RequiresStrictOutput(r) }

type Usage struct {
	InputTokens  int
	OutputTokens int
}

// Tier — the level of the action, not of the role. A turn that does not change
// the world must not cost like a turn that does: greetings and farewells go
// through a cheap model with a short output. The level is known BEFORE the
// call — otherwise choosing it would be too late.
type Tier string

const (
	TierMain  Tier = ""
	TierCheap Tier = "cheap"
)

type Request struct {
	Role      Role
	Tier      Tier
	System    string
	Input     string
	MaxTokens int

	// Who pays. Empty fields mean "this level's limit does not apply", except
	// for the global one — it always applies.
	UserID  string
	PartyID string
	TurnID  string

	// Schema is non-empty when the output must match a schema.
	Schema string
}

type Response struct {
	Text         string
	Model        string
	Provider     string
	FinishReason string
	Usage        Usage
	CostMicro    int64 // microdollars, whole
}

// Provider — one supplier of models. Implementations live in this same package.
type Provider interface {
	Name() string
	// StrictOutput — whether the provider guarantees the output matches the
	// schema. A provider without the guarantee is not admitted to roles that
	// mutate state.
	StrictOutput() bool
	Complete(ctx context.Context, model string, r Request) (Response, error)
}

var (
	ErrKillSwitch   = errors.New("llm: daily spend limit exceeded, gateway closed")
	ErrUserBudget   = errors.New("llm: daily user budget exceeded")
	ErrPartyBudget  = errors.New("llm: daily party budget exceeded")
	ErrTurnCalls    = errors.New("llm: per-turn call limit exceeded")
	ErrNoProvider   = errors.New("llm: no providers available for the role")
	ErrSchemaUnsafe = errors.New("llm: role proposes a core change but the provider does not guarantee schema")
	ErrUnknownModel = errors.New("llm: model has no price in the table")
)

// turnKey — the turn key in the context. The per-turn call limit guards
// against a regeneration loop, but only if the turn is recognised at all.
// Passing it through every interface would be noise, so it rides in the
// context and the gateway picks it up itself.
type turnKey struct{}

// WithTurnID marks the context with a turn identifier.
func WithTurnID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, turnKey{}, id)
}

// TurnIDFrom returns the turn identifier from the context, if it is there.
func TurnIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(turnKey{}).(string)
	return id
}
