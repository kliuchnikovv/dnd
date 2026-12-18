package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const openRouterBase = "https://openrouter.ai/api/v1"

// openRouter — a provider through OpenRouter. Implemented with raw HTTP on
// purpose: OpenRouter has no official Go SDK, and pulling in an
// OpenAI-compatible library for a single endpoint costs more than forty
// lines.
//
// The value of OpenRouter here is that it gives a sweep of models behind one
// interface — that is needed for eval comparisons and for changing the model
// without editing the code. The price is a weaker schema guarantee than a
// grammar gives: see StrictOutput.
type openRouter struct {
	key     string
	baseURL string
	client  *http.Client
	strict  bool
	// title and referer are the optional app attribution in OpenRouter.
	title string
}

type OROption func(*openRouter)

func ORWithAPIKey(key string) OROption         { return func(o *openRouter) { o.key = key } }
func ORWithBaseURL(url string) OROption        { return func(o *openRouter) { o.baseURL = url } }
func ORWithHTTPClient(c *http.Client) OROption { return func(o *openRouter) { o.client = c } }
func ORWithTitle(t string) OROption            { return func(o *openRouter) { o.title = t } }

// ORWithStrictOutput declares whether we trust the schema guarantee of this
// route. It affects admission to roles that mutate state.
func ORWithStrictOutput(v bool) OROption { return func(o *openRouter) { o.strict = v } }

// NewOpenRouter builds the provider. By default the key is taken from
// OPENROUTER_API_KEY — it must not be present in the code or in the
// repository.
func NewOpenRouter(opts ...OROption) Provider {
	o := &openRouter{
		key:     os.Getenv("OPENROUTER_API_KEY"),
		baseURL: openRouterBase,
		client:  &http.Client{Timeout: 90 * time.Second},
		strict:  true,
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

func (o *openRouter) Name() string { return "openrouter" }

// StrictOutput. OpenRouter accepts response_format with json_schema and
// strict:true, but the actual strictness depends on the model it routes to —
// that is weaker than a grammar restricting the sampling.
//
// Here it defaults to true, and here is why that is not reckless: the intent
// layer checks EVERY value of the answer against the scene and the registry
// of verbs, and turns an invalid answer into a question to the player, not
// into a mutation. That is, the schema guarantee is not load-bearing for us —
// the checking of the values is.
// Those who want the previous rigidity set ORWithStrictOutput(false).
func (o *openRouter) StrictOutput() bool { return o.strict }

type orMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type orRequest struct {
	Model          string        `json:"model"`
	Messages       []orMessage   `json:"messages"`
	MaxTokens      int           `json:"max_tokens,omitempty"`
	ResponseFormat *orRespFormat `json:"response_format,omitempty"`
	Usage          *orUsageOpt   `json:"usage,omitempty"`
	Stream         bool          `json:"stream,omitempty"`
}

type orUsageOpt struct {
	Include bool `json:"include"`
}

type orRespFormat struct {
	Type       string       `json:"type"`
	JSONSchema orJSONSchema `json:"json_schema"`
}

type orJSONSchema struct {
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

type orResponse struct {
	Choices []struct {
		Message      orMessage `json:"message"`
		FinishReason string    `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func (o *openRouter) Complete(ctx context.Context, model string, r Request) (Response, error) {
	if o.key == "" {
		return Response{}, fmt.Errorf("llm: OPENROUTER_API_KEY is not set")
	}

	body := orRequest{
		Model:     model,
		MaxTokens: r.MaxTokens,
		// We ask for the actual cost: OpenRouter routes to different
		// providers, so the static price table lies here.
		Usage: &orUsageOpt{Include: true},
	}
	if r.System != "" {
		body.Messages = append(body.Messages, orMessage{Role: "system", Content: r.System})
	}
	body.Messages = append(body.Messages, orMessage{Role: "user", Content: r.Input})

	if r.Schema != "" {
		var schema map[string]any
		if err := json.Unmarshal([]byte(r.Schema), &schema); err != nil {
			return Response{}, fmt.Errorf("llm: schema could not be parsed: %w", err)
		}
		body.ResponseFormat = &orRespFormat{
			Type:       "json_schema",
			JSONSchema: orJSONSchema{Name: "intent", Strict: true, Schema: schema},
		}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return Response{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		o.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Authorization", "Bearer "+o.key)
	req.Header.Set("Content-Type", "application/json")
	if o.title != "" {
		req.Header.Set("X-Title", o.title)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return Response{}, fmt.Errorf("llm: request to openrouter: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf("llm: openrouter returned %d: %s",
			resp.StatusCode, truncate(string(payload), 300))
	}

	var parsed orResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return Response{}, fmt.Errorf("llm: openrouter response could not be parsed: %w", err)
	}
	if parsed.Error != nil {
		return Response{}, fmt.Errorf("llm: openrouter: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return Response{}, fmt.Errorf("llm: openrouter returned no choices")
	}

	out := Response{
		Text:         parsed.Choices[0].Message.Content,
		FinishReason: parsed.Choices[0].FinishReason,
		Usage: Usage{
			InputTokens:  parsed.Usage.PromptTokens,
			OutputTokens: parsed.Usage.CompletionTokens,
		},
	}
	// The cost from the router is more authoritative than our table: it knows
	// who the request actually went to.
	if parsed.Usage.Cost > 0 {
		out.CostMicro = int64(parsed.Usage.Cost * 1_000_000)
	}
	return out, nil
}

// Stream — streaming generation from OpenRouter (OpenAI-compatible SSE). The
// schema is never streamed: the gateway calls Stream only with an empty
// Schema. The deltas come from choices[].delta.content, the final usage —
// from the chunk with the usage field (we ask for it with the same Include as
// in Complete).
func (o *openRouter) Stream(ctx context.Context, model string, r Request) (Stream, error) {
	if o.key == "" {
		return nil, fmt.Errorf("llm: OPENROUTER_API_KEY is not set")
	}
	body := orRequest{
		Model:     model,
		MaxTokens: r.MaxTokens,
		Stream:    true,
		Usage:     &orUsageOpt{Include: true},
	}
	if r.System != "" {
		body.Messages = append(body.Messages, orMessage{Role: "system", Content: r.System})
	}
	body.Messages = append(body.Messages, orMessage{Role: "user", Content: r.Input})

	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		o.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+o.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if o.title != "" {
		req.Header.Set("X-Title", o.title)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm: request to openrouter: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		payload, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("llm: openrouter returned %d: %s",
			resp.StatusCode, truncate(string(payload), 300))
	}
	return &orStream{resp: resp, br: bufio.NewReader(resp.Body)}, nil
}

// orStreamChunk — one SSE chunk of OpenRouter. Either a text increment in
// delta, or the final usage (in a separate chunk, often with empty choices).
type orStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// orStream parses the SSE lazily: every Recv reads lines up to the next text
// delta, [DONE] or the end of the body. The final usage accumulates in final
// along the way.
type orStream struct {
	resp  *http.Response
	br    *bufio.Reader
	final Response
}

func (s *orStream) Recv() (Delta, error) {
	for {
		line, readErr := s.br.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return Delta{}, readErr
		}
		trimmed := strings.TrimSpace(line)
		// Empty lines are event separators; lines with ':' are OpenRouter
		// comments/keepalives. We skip both.
		if trimmed == "" || strings.HasPrefix(trimmed, ":") {
			if readErr == io.EOF {
				if s.final.FinishReason != "" {
					return Delta{}, io.EOF
				}
				return Delta{}, io.ErrUnexpectedEOF
			}
			continue
		}
		if !strings.HasPrefix(trimmed, "data:") {
			if readErr == io.EOF {
				if s.final.FinishReason != "" {
					return Delta{}, io.EOF
				}
				return Delta{}, io.ErrUnexpectedEOF
			}
			continue
		}
		data := strings.TrimSpace(trimmed[len("data:"):])
		if data == "[DONE]" {
			return Delta{}, io.EOF
		}
		var chunk orStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			// A broken chunk does not break the stream: we skip it and keep
			// reading.
			if readErr == io.EOF {
				if s.final.FinishReason != "" {
					return Delta{}, io.EOF
				}
				return Delta{}, io.ErrUnexpectedEOF
			}
			continue
		}
		if chunk.Error != nil {
			return Delta{}, fmt.Errorf("llm: openrouter stream error: %s", chunk.Error.Message)
		}
		if chunk.Usage != nil {
			s.final.Usage = Usage{
				InputTokens:  chunk.Usage.PromptTokens,
				OutputTokens: chunk.Usage.CompletionTokens,
			}
			if chunk.Usage.Cost > 0 {
				s.final.CostMicro = int64(chunk.Usage.Cost * 1_000_000)
			}
		}
		if len(chunk.Choices) > 0 {
			if fr := chunk.Choices[0].FinishReason; fr != "" {
				s.final.FinishReason = fr
				if fr == "error" {
					return Delta{}, fmt.Errorf("llm: openrouter stream error: finish_reason=error")
				}
			}
			if chunk.Choices[0].Delta.Content != "" {
				return Delta{Text: chunk.Choices[0].Delta.Content}, nil
			}
		}
		if readErr == io.EOF {
			if s.final.FinishReason != "" {
				return Delta{}, io.EOF
			}
			return Delta{}, io.ErrUnexpectedEOF
		}
		// A chunk without text (role, usage-only) — read the next one.
	}
}

func (s *orStream) Response() Response { return s.final }
func (s *orStream) Close() error       { return s.resp.Body.Close() }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
