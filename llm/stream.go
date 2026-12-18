package llm

import (
	"context"
	"io"
	"log"
	"strings"
)

// Delta — an increment of a streaming response: a piece of text that arrived
// token by token.
type Delta struct {
	Text string
}

// Stream — a streaming model response. Recv yields deltas until io.EOF;
// after EOF, Response() carries the final state (usage/cost/model/provider)
// filled in by the gateway. Close releases resources and is safe to call
// again.
type Stream interface {
	Recv() (Delta, error)
	Response() Response
	Close() error
}

// StreamProvider — a provider with streaming generation. It is optional: the
// gateway checks for the implementation and falls back to Complete if there is
// none. The schema is never streamed — structured output has to arrive whole,
// only prose is streamed.
type StreamProvider interface {
	Stream(ctx context.Context, model string, r Request) (Stream, error)
}

// Stream runs the request in streaming mode: the same limits and the same
// fallback chain as Do, but the answer arrives as deltas. Spending is counted
// ONCE — at the end of the stream (usage is only known at the end). The order
// matters: limits are checked before the first call, so a budget refusal costs
// nothing.
//
// A provider without streaming generation (or a request with a schema) is
// served by the fallback: Complete, then a single frame — the calling code is
// the same for both.
func (g *Gateway) Stream(ctx context.Context, r Request) (Stream, error) {
	if r.TurnID == "" {
		r.TurnID = TurnIDFrom(ctx)
	}
	if err := g.ledger.Admit(r); err != nil {
		return nil, err
	}

	chain := g.router.ChainFor(r.Role, r.Tier)
	if len(chain) == 0 {
		if g.router.Declared(r.Role) {
			return nil, ErrSchemaUnsafe
		}
		return nil, ErrNoProvider
	}

	var lastErr error
	for _, t := range chain {
		if sp, ok := t.Provider.(StreamProvider); ok && r.Schema == "" {
			st, err := sp.Stream(ctx, t.Model, r)
			if err != nil {
				log.Printf("llm role=%s model=%s error: %v", r.Role, t.Model, err)
				lastErr = err
				continue
			}
			return &recordingStream{g: g, r: r, t: t, inner: st}, nil
		}
		// Fallback: a provider without streaming, or a request with a schema.
		// Accounting as in Do — spending is taken off at once, one frame is
		// delivered.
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
		return newStaticStream(resp), nil
	}
	if lastErr == nil {
		lastErr = ErrNoProvider
	}
	return nil, lastErr
}

// recordingStream wraps the provider's stream: it passes deltas through and,
// at EOF, pulls out the final state, fills in the cost and counts the
// spending EXACTLY ONCE.
type recordingStream struct {
	g     *Gateway
	r     Request
	t     Target
	inner Stream

	recorded bool
	final    Response
}

func (rs *recordingStream) Recv() (Delta, error) {
	d, err := rs.inner.Recv()
	if err != nil && err != io.EOF {
		log.Printf("llm role=%s model=%s stream error: %v", rs.r.Role, rs.t.Model, err)
	}
	if err == io.EOF && !rs.recorded {
		rs.recorded = true
		resp, ferr := rs.g.finalize(rs.t, rs.inner.Response())
		if ferr != nil {
			// The spending is unknown — the call is not counted (as in Do). The
			// text has already gone out as deltas, but honest accounting is
			// better than guessing a charge.
			log.Printf("llm role=%s model=%s error: %v", rs.r.Role, rs.t.Model, ferr)
			rs.final = resp
			return Delta{}, ferr
		}
		rs.final = resp
		rs.g.ledger.Record(rs.r, resp)
		rs.g.dump(rs.r, rs.t, resp)
		logLLM(rs.r.Role, resp)
	}
	return d, err
}

func (rs *recordingStream) Response() Response { return rs.final }
func (rs *recordingStream) Close() error       { return rs.inner.Close() }

// staticStream — a stream of one frame: all the text at once, then EOF. A
// wrapper for non-streaming providers so the calling code does not branch.
type staticStream struct {
	resp Response
	done bool
}

func newStaticStream(resp Response) *staticStream { return &staticStream{resp: resp} }

func (s *staticStream) Recv() (Delta, error) {
	if s.done {
		return Delta{}, io.EOF
	}
	s.done = true
	return Delta{Text: s.resp.Text}, nil
}

func (s *staticStream) Response() Response { return s.resp }
func (s *staticStream) Close() error       { return nil }

// NewTextStream hands out ready-made text as word-sized deltas — without
// calling the model and without accounting for spending. It is needed when
// the text has already been obtained and checked (guarded prose generated and
// checked by the guard) and the client wants a streaming delivery: no real
// leak happens in the deltas, the stream is cosmetic.
func NewTextStream(text string) Stream { return newChunkStream(Response{Text: text}) }

// chunkStream cuts ready-made text into word-sized deltas. Not a real stream —
// a stand-in for Fake and a cosmetic delivery of checked text.
type chunkStream struct {
	resp   Response
	pieces []string
	i      int
}

func newChunkStream(resp Response) *chunkStream {
	return &chunkStream{resp: resp, pieces: splitKeepingSpaces(resp.Text)}
}

func (s *chunkStream) Recv() (Delta, error) {
	if s.i >= len(s.pieces) {
		return Delta{}, io.EOF
	}
	d := Delta{Text: s.pieces[s.i]}
	s.i++
	return d, nil
}

func (s *chunkStream) Response() Response { return s.resp }
func (s *chunkStream) Close() error       { return nil }

// splitKeepingSpaces cuts text into words with their spaces, preserving them:
// gluing the deltas back together must give the original string byte for byte.
func splitKeepingSpaces(text string) []string {
	if text == "" {
		return nil
	}
	var out []string
	var b strings.Builder
	for _, r := range text {
		b.WriteRune(r)
		if r == ' ' {
			out = append(out, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}
