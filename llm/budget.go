package llm

import (
	"sync"
	"time"
)

// Caps — the spending limits. Zero means "this limit does not apply", so that
// tests and offline runs do not have to be littered with numbers.
type Caps struct {
	PerUserDailyMicro  int64
	PerPartyDailyMicro int64
	GlobalDailyMicro   int64
	// PerTurnCalls — how many calls are allowed per turn. It guards against a
	// regeneration loop: without it the loop is limited by nothing.
	PerTurnCalls int
	// ForecastDailyMicro — the expected daily spending. Exceeding it twofold
	// triggers Alert. The threshold is relative on purpose: an absolute
	// threshold stays quiet at a small scale and screams at a large one.
	ForecastDailyMicro int64
}

// Ledger — accounting of the spending. It keeps the sums per day; a day
// change zeroes the counters.
type Ledger struct {
	mu sync.Mutex

	now   func() time.Time
	day   string
	caps  Caps
	alert func(spentMicro, forecastMicro int64)

	global      int64
	byUser      map[string]int64
	byParty     map[string]int64
	turnCalls   map[string]int
	byRole      map[Role]int64
	callsByRole map[Role]int
	byTier      map[Tier]int64
	callsByTier map[Tier]int
	bits        int
	alerted     bool
	killed      bool
}

type LedgerOption func(*Ledger)

// WithClock substitutes the clock — tests must be deterministic.
func WithClock(now func() time.Time) LedgerOption {
	return func(l *Ledger) { l.now = now }
}

// WithAlert sets the handler for a twofold exceeding of the forecast.
func WithAlert(f func(spentMicro, forecastMicro int64)) LedgerOption {
	return func(l *Ledger) { l.alert = f }
}

func NewLedger(caps Caps, opts ...LedgerOption) *Ledger {
	l := &Ledger{
		now: time.Now, caps: caps,
		byUser: map[string]int64{}, byParty: map[string]int64{},
		turnCalls: map[string]int{}, byRole: map[Role]int64{},
		callsByRole: map[Role]int{},
		byTier:      map[Tier]int64{},
		callsByTier: map[Tier]int{},
	}
	for _, o := range opts {
		o(l)
	}
	l.day = l.today()
	return l
}

func (l *Ledger) today() string { return l.now().UTC().Format("2006-01-02") }

// rollover zeroes the counters when the day changes. It is called under the
// mutex. The kill-switch is lifted too: it is daily, not eternal.
func (l *Ledger) rollover() {
	if d := l.today(); d != l.day {
		l.day = d
		l.global = 0
		l.byUser = map[string]int64{}
		l.byParty = map[string]int64{}
		l.turnCalls = map[string]int{}
		l.byRole = map[Role]int64{}
		l.callsByRole = map[Role]int{}
		l.byTier = map[Tier]int64{}
		l.callsByTier = map[Tier]int{}
		l.bits = 0
		l.alerted = false
		l.killed = false
	}
}

// Admit checks the limits BEFORE calling the provider. A refusal costs
// nothing.
func (l *Ledger) Admit(r Request) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rollover()

	if l.killed {
		return ErrKillSwitch
	}
	if c := l.caps.PerTurnCalls; c > 0 && r.TurnID != "" && l.turnCalls[r.TurnID] >= c {
		return ErrTurnCalls
	}
	if c := l.caps.PerUserDailyMicro; c > 0 && r.UserID != "" && l.byUser[r.UserID] >= c {
		return ErrUserBudget
	}
	if c := l.caps.PerPartyDailyMicro; c > 0 && r.PartyID != "" && l.byParty[r.PartyID] >= c {
		return ErrPartyBudget
	}
	if c := l.caps.GlobalDailyMicro; c > 0 && l.global >= c {
		l.killed = true
		return ErrKillSwitch
	}
	return nil
}

// Record accounts for a call that took place. It is called after the provider
// succeeded: what was spent has to be written down even if this crosses the
// limit — otherwise the overspend stays invisible.
func (l *Ledger) Record(r Request, resp Response) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rollover()

	l.global += resp.CostMicro
	l.byRole[r.Role] += resp.CostMicro
	l.callsByRole[r.Role]++
	l.byTier[r.Tier] += resp.CostMicro
	l.callsByTier[r.Tier]++
	if r.UserID != "" {
		l.byUser[r.UserID] += resp.CostMicro
	}
	if r.PartyID != "" {
		l.byParty[r.PartyID] += resp.CostMicro
	}
	if r.TurnID != "" {
		l.turnCalls[r.TurnID]++
	}
	// A bit is one call of the full narrator. It is the unit in which the
	// whole unit economics is counted, so the counter lives here rather than
	// in the analytics.
	if r.Role == RoleNarrator {
		l.bits++
	}
	if c := l.caps.GlobalDailyMicro; c > 0 && l.global >= c {
		l.killed = true
	}
	if f := l.caps.ForecastDailyMicro; f > 0 && !l.alerted && l.global >= 2*f {
		l.alerted = true
		if l.alert != nil {
			l.alert(l.global, f)
		}
	}
}

type Stats struct {
	SpentMicro int64
	Bits       int
	ByRole     map[Role]int64
	// CallsByRole — how many times each role reached the provider. It is
	// separate from the spending: two parser calls on one input mean a repair
	// round fired, and the spending does not show that.
	CallsByRole map[Role]int
	// ByTier and CallsByTier answer the question "how much went into turns
	// that changed nothing in the world". The role does not answer it: the
	// actor speaks there too.
	ByTier          map[Tier]int64
	CallsByTier     map[Tier]int
	Killed          bool
	CostPerBitMicro int64
}

func (l *Ledger) Stats() Stats {
	l.mu.Lock()
	defer l.mu.Unlock()
	byRole := make(map[Role]int64, len(l.byRole))
	for k, v := range l.byRole {
		byRole[k] = v
	}
	calls := make(map[Role]int, len(l.callsByRole))
	for k, v := range l.callsByRole {
		calls[k] = v
	}
	byTier := make(map[Tier]int64, len(l.byTier))
	for k, v := range l.byTier {
		byTier[k] = v
	}
	tierCalls := make(map[Tier]int, len(l.callsByTier))
	for k, v := range l.callsByTier {
		tierCalls[k] = v
	}
	s := Stats{SpentMicro: l.global, Bits: l.bits, ByRole: byRole,
		CallsByRole: calls, ByTier: byTier, CallsByTier: tierCalls, Killed: l.killed}
	if l.bits > 0 {
		s.CostPerBitMicro = l.global / int64(l.bits)
	}
	return s
}

// Kill closes the gateway by hand — a breaker for the operator.
func (l *Ledger) Kill() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.killed = true
}
