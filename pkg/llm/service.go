package llm

import (
	"context"
	"net/http"
	"net/url"
)

// Path constants for the OpenAI-compatible endpoints.
const (
	PathChatCompletions = "/openai/v1/chat/completions"
	PathCompletions     = "/openai/v1/completions"
	PathEmbeddings      = "/openai/v1/embeddings"
	PathRerank          = "/openai/v1/rerank"
	PathModels          = "/openai/v1/models"
)

// Doer is the minimum interface from the root package that the LLM
// service depends on. *jiekou.Client satisfies it. Defining the interface
// here (rather than importing the concrete type) makes the package easy
// to test in isolation.
type Doer interface {
	Get(ctx context.Context, path string, query url.Values, out any) error
	Post(ctx context.Context, path string, body, out any) error
	PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error)
}

// Service is the LLM API surface.
//
// Construct via New(client). All methods are safe for concurrent use.
type Service struct {
	doer Doer
}

// New builds an LLM service bound to the given client.
func New(d Doer) *Service { return &Service{doer: d} }
