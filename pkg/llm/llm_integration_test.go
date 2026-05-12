//go:build integration

package llm_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/llm"
	"github.com/cololi/jiekou-go/internal/testutil"
)

const (
	// Cheap defaults used by the live tests.
	defaultChatModel  = "gpt-4o-mini"
	defaultEmbedModel = "bge-m3"
	defaultRerankMod  = "bge-reranker-v2-m3"
)

func TestLLM_ChatCompletion(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 60*time.Second)

	resp, err := llm.New(client).ChatCompletion(ctx, &llm.ChatCompletionRequest{
		Model:     defaultChatModel,
		MaxTokens: 16,
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: llm.NewTextContent("Reply with the single word PONG.")},
			{Role: llm.RoleUser, Content: llm.NewTextContent("ping")},
		},
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("ChatCompletion: %v", err)
	}
	if resp.ID == "" {
		t.Fatalf("empty ID")
	}
	if len(resp.Choices) == 0 {
		t.Fatalf("no choices")
	}
	if resp.FirstText() == "" {
		t.Fatalf("FirstText empty: %+v", resp.Choices[0])
	}
}

func TestLLM_ChatCompletionStream(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 90*time.Second)

	stream, err := llm.New(client).ChatCompletionStream(ctx, &llm.ChatCompletionRequest{
		Model:     defaultChatModel,
		MaxTokens: 32,
		Messages: []llm.Message{
			{Role: llm.RoleUser, Content: llm.NewTextContent("Count: 1, 2, 3.")},
		},
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("ChatCompletionStream: %v", err)
	}
	t.Cleanup(func() { _ = stream.Close() })

	var (
		chunks    int
		gotText   strings.Builder
		gotEOF    bool
		firstID   string
		firstErr  error
		firstSeen bool
	)
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			gotEOF = true
			break
		}
		if err != nil {
			firstErr = err
			break
		}
		chunks++
		if !firstSeen {
			firstID = chunk.ID
			firstSeen = true
		}
		if len(chunk.Choices) > 0 {
			gotText.WriteString(chunk.Choices[0].Delta.Content)
		}
	}
	if firstErr != nil {
		t.Fatalf("Recv: %v", firstErr)
	}
	if !gotEOF {
		t.Fatalf("never reached EOF")
	}
	if chunks == 0 {
		t.Fatalf("no chunks decoded")
	}
	if firstID == "" {
		t.Fatalf("first chunk had empty ID")
	}
	if gotText.Len() == 0 {
		t.Fatalf("no text accumulated across %d chunks", chunks)
	}
}

func TestLLM_Embeddings(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	resp, err := llm.New(client).Embeddings(ctx, &llm.EmbeddingRequest{
		Model: defaultEmbedModel,
		Input: []string{"hi"},
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("Embeddings: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("want 1 datum, got %d", len(resp.Data))
	}
	if len(resp.Data[0].Embedding) == 0 {
		t.Fatalf("embedding vector empty")
	}
}

func TestLLM_Rerank(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	topN := 2
	resp, err := llm.New(client).Rerank(ctx, &llm.RerankRequest{
		Model: defaultRerankMod,
		Query: "What is the capital of Japan?",
		Documents: []string{
			"Tokyo is the capital of Japan.",
			"Paris is the capital of France.",
		},
		TopN: &topN,
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("Rerank: %v", err)
	}
	if len(resp.Results) == 0 {
		t.Fatalf("no rerank results")
	}
	// We don't assert WHICH document wins (model behaviour); just that the
	// top result has a sensible relevance score in [0,1].
	top := resp.Results[0]
	if top.RelevanceScore < 0 || top.RelevanceScore > 1 {
		t.Fatalf("relevance_score out of range: %v", top.RelevanceScore)
	}
}

func TestLLM_ListModels(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	list, err := llm.New(client).ListModels(ctx)
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(list.Data) == 0 {
		t.Fatalf("model list empty")
	}
	if list.Data[0].ID == "" {
		t.Fatalf("first model has empty ID")
	}
}

func TestLLM_GetModel(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	m, err := llm.New(client).GetModel(ctx, defaultChatModel)
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("GetModel: %v", err)
	}
	if m.ID == "" {
		t.Fatalf("model ID empty")
	}
}

// TestLLM_GetModel_NotFound exercises the error path for a deliberately
// retired slug. We expect MODEL_NOT_FOUND or a 404 status — either is fine.
func TestLLM_GetModel_NotFound(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	_, err := llm.New(client).GetModel(ctx, "this-model-does-not-exist-zzz")
	if err == nil {
		t.Fatalf("expected error for bogus model id")
	}
	var apiErr *jiekou.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != jiekou.ErrCodeModelNotFound && apiErr.StatusCode != 404 {
		t.Fatalf("unexpected error: code=%q status=%d", apiErr.Code, apiErr.StatusCode)
	}
}

// TestLLM_Completion is best-effort. The /completions endpoint is largely
// retired by upstreams; if the platform doesn't carry a compatible model
// we skip rather than fail the suite.
func TestLLM_Completion(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	resp, err := llm.New(client).Completion(ctx, &llm.CompletionRequest{
		Model:     "gpt-3.5-turbo-instruct",
		Prompt:    "Say PONG.",
		MaxTokens: 8,
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		// Some gateways return 400 for retired endpoints rather than 404.
		var apiErr *jiekou.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 400 {
			t.Skipf("completion endpoint unavailable: %v", apiErr)
		}
		t.Fatalf("Completion: %v", err)
	}
	if len(resp.Choices) == 0 {
		t.Fatalf("no choices")
	}
}
