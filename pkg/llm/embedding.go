package llm

import (
	"context"
	"errors"
)

// EmbeddingEncodingFormat selects the encoding for the returned vector.
type EmbeddingEncodingFormat string

const (
	EmbeddingFloat  EmbeddingEncodingFormat = "float"
	EmbeddingBase64 EmbeddingEncodingFormat = "base64"
)

// EmbeddingRequest is the body for POST /embeddings.
//
// Input may be a single string or a []string for batched embedding.
type EmbeddingRequest struct {
	Model          string                  `json:"model"`
	Input          any                     `json:"input"` // string | []string
	EncodingFormat EmbeddingEncodingFormat `json:"encoding_format,omitempty"`
	User           string                  `json:"user,omitempty"`
}

// EmbeddingResponse is the body returned by POST /embeddings.
type EmbeddingResponse struct {
	Object string           `json:"object"` // "list"
	Data   []EmbeddingDatum `json:"data"`
	Model  string           `json:"model"`
	Usage  EmbeddingUsage   `json:"usage"`
}

// EmbeddingDatum is one embedding vector in the response.
//
// Embedding holds either a []float32 (when EncodingFormat=float) or the
// raw base64 bytes as a string (when EncodingFormat=base64). For maximum
// usability the SDK exposes both forms via decoding helpers, but for the
// common case Embedding is a float vector.
type EmbeddingDatum struct {
	Index     int       `json:"index"`
	Object    string    `json:"object"` // "embedding"
	Embedding []float32 `json:"embedding"`
}

// EmbeddingUsage is the usage block returned with embedding requests.
type EmbeddingUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

// Embeddings calls POST /embeddings.
func (s *Service) Embeddings(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: EmbeddingRequest.Model is required")
	}
	if req.Input == nil {
		return nil, errors.New("llm: EmbeddingRequest.Input is required")
	}
	var out EmbeddingResponse
	if err := s.doer.Post(ctx, PathEmbeddings, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
