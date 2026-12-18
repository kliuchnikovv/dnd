package llm

import (
	"context"
	"fmt"
	"io"
	"log"
)

// Gateway — the single point through which models are called.
type Gateway struct {
	router *Router
	ledger *Ledger
	debug  io.Writer
}

// WithDebug turns on the dump of the exchange with the model. It is needed
// exactly when the model's answer diverges from expectations, and guessing the
// cause costs more than looking.
func (g *Gateway) WithDebug(w io.Writer) *Gateway {
	g.debug = w
	return g
}

func NewGateway(r *Router, l *Ledger) *Gateway {
	return &Gateway{router: r, ledger: l}
}

// Do runs the request: checks the limits, walks the fallback chain, accounts
// for the spending. The order matters — the limits are checked BEFORE the
// first call, so a budget refusal costs nothing.
func (g *Gateway) Do(ctx context.Context, r Request) (Response, error) {
	// The turn is recognised from the context if the caller did not name it
	// explicitly: otherwise the per-turn call limit silently applies to
	// nothing.
	if r.TurnID == "" {
		r.TurnID = TurnIDFrom(ctx)
	}
	if err := g.ledger.Admit(r); err != nil {
		return Response{}, err
	}

	chain := g.router.ChainFor(r.Role, r.Tier)
	if len(chain) == 0 {
		if g.router.Declared(r.Role) {
			// The role is configured, but all targets were filtered out as
			// unsuitable.
			return Response{}, ErrSchemaUnsafe
		}
		return Response{}, ErrNoProvider
	}

	var lastErr error
	for _, t := range chain {
		resp, err := t.Provider.Complete(ctx, t.Model, r)
		if err != nil {
			log.Printf("llm role=%s model=%s error: %v", r.Role, t.Model, err)
			lastErr = err
			continue
		}
		resp, err = g.finalize(t, resp)
		if err != nil {
			log.Printf("llm role=%s model=%s error: %v", r.Role, t.Model, err)
			lastErr = err
			continue
		}
		g.ledger.Record(r, resp)
		g.dump(r, t, resp)
		logLLM(r.Role, resp)
		return resp, nil
	}
	if lastErr == nil {
		lastErr = ErrNoProvider
	}
	return Response{}, lastErr
}

// finalize fills in the cost, the model and the provider. The provider is
// allowed to report the actual cost itself — the router knows who the request
// actually went to, and the static price table does not. Spending silently is
// still not allowed: there is neither a price from the provider nor a row in
// the table — so the spending is unknown, and the call is not counted (error).
func (g *Gateway) finalize(t Target, resp Response) (Response, error) {
	if resp.CostMicro <= 0 {
		cost, err := CostMicro(t.Model, resp.Usage)
		if err != nil {
			return resp, err
		}
		resp.CostMicro = cost
	}
	resp.Model = t.Model
	resp.Provider = t.Provider.Name()
	return resp, nil
}

func logLLM(role Role, resp Response) {
	log.Printf("llm role=%s model=%s in=%d out=%d finish=%s cost_micro=%d",
		role, resp.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens, resp.FinishReason, resp.CostMicro)
	if resp.FinishReason == "length" {
		log.Printf("WARN llm truncated by max_tokens role=%s model=%s out=%d",
			role, resp.Model, resp.Usage.OutputTokens)
	}
}

func (g *Gateway) Stats() Stats { return g.ledger.Stats() }

// dump prints the exchange in full, including the schema: the divergence is
// most often in it.
//
// It is assembled into one string and written with a SINGLE Fprint call — not
// for looks, but because the dump reader (tui.Ring) counts entries, not
// lines: three separate Write calls for one exchange are three ring entries
// instead of one, and the evicted counter and the buffer limit start to lie.
// The text does not change by a single byte — only the number of Write calls
// changes.
func (g *Gateway) dump(r Request, t Target, resp Response) {
	if g.debug == nil {
		return
	}
	text := fmt.Sprintf("\n--- llm %s -> %s/%s ---\n", r.Role, t.Provider.Name(), t.Model)
	if r.Schema != "" {
		text += fmt.Sprintf("schema: %s\n", r.Schema)
	}
	text += fmt.Sprintf("input:\n%s\noutput:\n%s\ntokens: %d/%d, cost: %d microdollars\n",
		r.Input, resp.Text, resp.Usage.InputTokens, resp.Usage.OutputTokens, resp.CostMicro)
	fmt.Fprint(g.debug, text)
}
