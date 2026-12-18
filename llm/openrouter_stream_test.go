package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// sseReply — записанный поток OpenRouter: два текстовых чанка, затем usage и
// [DONE]. Пустая строка разделяет события, как в SSE.
const sseReply = "data: {\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\n\n" +
	"data: {\"choices\":[{\"delta\":{\"content\":\"Прич\"}}]}\n\n" +
	": keepalive\n\n" +
	"data: {\"choices\":[{\"delta\":{\"content\":\"ал в тумане\"}}]}\n\n" +
	"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":120,\"completion_tokens\":8,\"cost\":0.00042}}\n\n" +
	"data: [DONE]\n\n"

func TestOpenRouterStream(t *testing.T) {
	var gotStream bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Убедимся, что запросили именно поток.
		var body struct {
			Stream bool `json:"stream"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotStream = body.Stream
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, sseReply)
	}))
	defer srv.Close()

	p := NewOpenRouter(ORWithAPIKey("test-key"), ORWithBaseURL(srv.URL))
	sp, ok := p.(StreamProvider)
	if !ok {
		t.Fatal("openRouter не реализует StreamProvider")
	}
	st, err := sp.Stream(context.Background(), "some/model", Request{Input: "опиши причал"})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	defer st.Close()

	var b strings.Builder
	for {
		d, err := st.Recv()
		b.WriteString(d.Text)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
	}
	if !gotStream {
		t.Error("запрос ушёл без stream:true")
	}
	if got := b.String(); got != "Причал в тумане" {
		t.Fatalf("склейка дельт %q", got)
	}
	resp := st.Response()
	if resp.Usage.InputTokens != 120 || resp.Usage.OutputTokens != 8 {
		t.Fatalf("usage из потока: %+v", resp.Usage)
	}
	if resp.CostMicro != 420 {
		t.Fatalf("стоимость из потока %d мкд, ждали 420", resp.CostMicro)
	}
}

func streamFromSSE(t *testing.T, body string) Stream {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	p := NewOpenRouter(ORWithAPIKey("test-key"), ORWithBaseURL(srv.URL))
	st, err := p.(StreamProvider).Stream(context.Background(), "some/model", Request{Input: "test"})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestOpenRouterStreamErrorChunk(t *testing.T) {
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"Причал\"}}]}\n\n" +
		"data: {\"error\":{\"message\":\"upstream failure\",\"code\":500}}\n\n"
	st := streamFromSSE(t, sse)

	d, err := st.Recv()
	if err != nil || d.Text != "Причал" {
		t.Fatalf("first delta = (%q, %v)", d.Text, err)
	}
	_, err = st.Recv()
	if err == nil || !strings.Contains(err.Error(), "upstream failure") {
		t.Fatalf("expected error chunk to fail Recv, got %v", err)
	}
}

func TestOpenRouterStreamUnexpectedEOFWithoutDoneOrFinishReason(t *testing.T) {
	sse := "data: {\"choices\":[{\"delta\":{\"content\":\"уходит узкая, ско\"}}]}\n\n"
	st := streamFromSSE(t, sse)

	d, err := st.Recv()
	if err != nil || d.Text != "уходит узкая, ско" {
		t.Fatalf("first delta = (%q, %v)", d.Text, err)
	}
	_, err = st.Recv()
	if err != io.ErrUnexpectedEOF {
		t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
	}
}

func TestOpenRouterStreamCapturesFinishReasonAndRejectsErrorFinishReason(t *testing.T) {
	sseOK := "data: {\"choices\":[{\"delta\":{\"content\":\"Готово.\"},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]\n\n"
	st := streamFromSSE(t, sseOK)
	for {
		_, err := st.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
	}
	if got := st.Response().FinishReason; got != "stop" {
		t.Fatalf("FinishReason = %q, want stop", got)
	}

	sseErr := "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"error\"}]}\n\n"
	stErr := streamFromSSE(t, sseErr)
	if _, err := stErr.Recv(); err == nil {
		t.Fatal("expected finish_reason=error to fail Recv")
	}
}
