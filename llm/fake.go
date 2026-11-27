package llm

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Fake — a deterministic provider: tests and offline runs must not depend on
// the network. Tokens are counted from the length of the text, so the cost is
// reproducible, like everything else in this project.
type Fake struct {
	name   string
	strict bool

	mu    sync.Mutex
	calls []Request
	err   error
	reply func(Request) string
}

func NewFake(name string, strict bool) *Fake {
	return &Fake{name: name, strict: strict}
}

// FailWith makes the provider fail — for testing fallbacks.
func (f *Fake) FailWith(err error) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
	return f
}

// ReplyWith sets the answer. By default the answer is derived from the role
// and the input.
func (f *Fake) ReplyWith(reply func(Request) string) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reply = reply
	return f
}

func (f *Fake) Name() string       { return f.name }
func (f *Fake) StrictOutput() bool { return f.strict }

func (f *Fake) Calls() []Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Request(nil), f.calls...)
}

func (f *Fake) Complete(_ context.Context, model string, r Request) (Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r)
	if f.err != nil {
		return Response{}, f.err
	}
	text := fmt.Sprintf("[%s/%s] %s", f.name, r.Role, r.Input)
	if f.reply != nil {
		text = f.reply(r)
	}
	// Four characters per token — rough but stable, and stability matters
	// more than accuracy here: the price in tests has to be predictable.
	return Response{
		Text: text,
		Usage: Usage{
			InputTokens:  tokens(r.System) + tokens(r.Input),
			OutputTokens: tokens(text),
		},
	}, nil
}

// Stream hands out the same answer as Complete, but as word-sized deltas —
// a deterministic stand-in for streaming generation, for wiring tests. The
// error and the call accounting are the same as in Complete.
func (f *Fake) Stream(ctx context.Context, model string, r Request) (Stream, error) {
	resp, err := f.Complete(ctx, model, r)
	if err != nil {
		return nil, err
	}
	return newChunkStream(resp), nil
}

func tokens(s string) int {
	n := len(strings.TrimSpace(s)) / 4
	if n == 0 && s != "" {
		return 1
	}
	return n
}
