package llm_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/llm"
)

// TestChatCompletionStream_RecvUntilDone is an end-to-end smoke test for
// the streaming pipeline: an httptest server emits a small canned SSE
// stream, the client consumes it via Recv, and the test verifies that the
// expected chunks come through and that termination is via io.EOF on the
// [DONE] sentinel.
func TestChatCompletionStream_RecvUntilDone(t *testing.T) {
	body := strings.Join([]string{
		`data: {"id":"c1","object":"chat.completion.chunk","model":"m","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello"}}]}`,
		``,
		`data: {"id":"c1","object":"chat.completion.chunk","model":"m","choices":[{"index":0,"delta":{"content":" world"}}]}`,
		``,
		`data: {"id":"c1","object":"chat.completion.chunk","model":"m","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		``,
		`data: [DONE]`,
		``,
		``,
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("path=%q", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("Accept=%q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	c, err := jiekou.New(jiekou.WithAPIKey("k"), jiekou.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	svc := llm.New(c)

	stream, err := svc.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{
		Model:    "m",
		Messages: []llm.Message{{Role: llm.RoleUser, Content: llm.NewTextContent("hi")}},
	})
	if err != nil {
		t.Fatalf("ChatCompletionStream: %v", err)
	}
	defer stream.Close()

	var got []string
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
		if len(chunk.Choices) > 0 {
			got = append(got, chunk.Choices[0].Delta.Content)
		}
	}
	want := []string{"Hello", " world", ""}
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d (%q)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("chunk[%d]=%q want %q", i, got[i], want[i])
		}
	}
}

// TestChatCompletionStream_ValidatesRequest covers the small set of input
// guards on the streaming entry point.
func TestChatCompletionStream_ValidatesRequest(t *testing.T) {
	c, err := jiekou.New(jiekou.WithAPIKey("k"), jiekou.WithBaseURL("http://invalid.invalid"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	svc := llm.New(c)

	if _, err := svc.ChatCompletionStream(context.Background(), nil); err == nil {
		t.Fatalf("nil req: want error")
	}
	if _, err := svc.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{}); err == nil {
		t.Fatalf("missing model: want error")
	}
	if _, err := svc.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{Model: "m"}); err == nil {
		t.Fatalf("missing messages: want error")
	}
}
