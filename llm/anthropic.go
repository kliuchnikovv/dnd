package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/packages/ssestream"
)

// anthropicProvider — the only place in the project where the network call to
// a model lives. The schema guarantee comes from strict tool use: a tool with
// strict:true and additionalProperties:false plus the forced choice of that
// tool. This is not "we asked it to return JSON", it is a restriction on
// sampling.
type anthropicProvider struct {
	client anthropic.Client
	// toolName — the name of the tool through which the structured answer
	// leaves. Stable: the name is part of the cacheable grammar.
	toolName string
}

// NewAnthropic builds the provider. Without options the key is taken from the
// environment by the SDK's rules, so the caller does not need to know where it
// came from.
func NewAnthropic(opts ...option.RequestOption) Provider {
	return &anthropicProvider{client: anthropic.NewClient(opts...), toolName: "emit"}
}

func (a *anthropicProvider) Name() string { return "anthropic" }

// StrictOutput is true: the SDK restricts sampling with the schema grammar,
// so the provider is admissible for roles that mutate state.
func (a *anthropicProvider) StrictOutput() bool { return true }

func (a *anthropicProvider) Complete(ctx context.Context, model string, r Request) (Response, error) {
	maxTokens := int64(r.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(r.Input)),
		},
	}
	if r.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: r.System}}
	}
	if r.Schema != "" {
		tool, err := a.schemaTool(r.Schema)
		if err != nil {
			return Response{}, err
		}
		params.Tools = []anthropic.ToolUnionParam{{OfTool: tool}}
		params.ToolChoice = anthropic.ToolChoiceParamOfTool(a.toolName)
	}

	msg, err := a.client.Messages.New(ctx, params)
	if err != nil {
		return Response{}, fmt.Errorf("llm: model call %s: %w", model, err)
	}

	resp := Response{Usage: Usage{
		InputTokens:  int(msg.Usage.InputTokens),
		OutputTokens: int(msg.Usage.OutputTokens),
	}}

	// With a schema declared, the answer is the tool input, not the prose:
	// it is the one restricted by the grammar.
	if r.Schema != "" {
		for _, block := range msg.Content {
			if use, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
				resp.Text = string(use.Input)
				return resp, nil
			}
		}
		return Response{}, fmt.Errorf("llm: model %s returned no structured response", model)
	}

	var b strings.Builder
	for _, block := range msg.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			b.WriteString(text.Text)
		}
	}
	resp.Text = b.String()
	return resp, nil
}

// Stream — streaming generation from Anthropic via the SDK. Text only: the
// schema is never streamed (the gateway calls Stream with an empty Schema),
// structured output arrives whole through Complete. The deltas come from
// content_block_delta, usage from message_start (input) and message_delta
// (output).
func (a *anthropicProvider) Stream(ctx context.Context, model string, r Request) (Stream, error) {
	maxTokens := int64(r.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(r.Input)),
		},
	}
	if r.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: r.System}}
	}
	return &anthropicStream{stream: a.client.Messages.NewStreaming(ctx, params)}, nil
}

// anthropicStream turns SDK events into deltas. Recv spins the stream until
// the next text increment, collecting usage along the way; the final state is
// returned by Response().
type anthropicStream struct {
	stream *ssestream.Stream[anthropic.MessageStreamEventUnion]
	final  Response
}

func (s *anthropicStream) Recv() (Delta, error) {
	for s.stream.Next() {
		ev := s.stream.Current()
		switch ev.Type {
		case "message_start":
			s.final.Usage.InputTokens = int(ev.Message.Usage.InputTokens)
		case "content_block_delta":
			if ev.Delta.Text != "" {
				return Delta{Text: ev.Delta.Text}, nil
			}
		case "message_delta":
			// The output tokens arrive cumulatively in message_delta.
			s.final.Usage.OutputTokens = int(ev.Usage.OutputTokens)
		}
	}
	if err := s.stream.Err(); err != nil {
		return Delta{}, fmt.Errorf("llm: model stream: %w", err)
	}
	return Delta{}, io.EOF
}

func (s *anthropicStream) Response() Response { return s.final }
func (s *anthropicStream) Close() error       { return s.stream.Close() }

// schemaTool turns a JSON schema into a tool definition. The schema arrives
// as a string, because its author is the calling layer, not this package.
func (a *anthropicProvider) schemaTool(schema string) (*anthropic.ToolParam, error) {
	var s struct {
		Properties any      `json:"properties"`
		Required   []string `json:"required"`
	}
	if err := json.Unmarshal([]byte(schema), &s); err != nil {
		return nil, fmt.Errorf("llm: schema could not be parsed: %w", err)
	}
	if s.Properties == nil {
		return nil, fmt.Errorf("llm: schema has no properties")
	}
	return &anthropic.ToolParam{
		Name:   a.toolName,
		Strict: anthropic.Bool(true),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: s.Properties,
			Required:   s.Required,
			// Without this, strict gives no guarantee: the model is allowed to
			// add a field.
			ExtraFields: map[string]any{"additionalProperties": false},
		},
	}, nil
}
