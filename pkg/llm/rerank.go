package llm

import (
	"context"
	"errors"
)

// RerankRequest is the body for POST /rerank.
type RerankRequest struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      *int     `json:"top_n,omitempty"`
}

// RerankResponse is the body returned by POST /rerank.
type RerankResponse struct {
	ID      string         `json:"id"`
	Results []RerankResult `json:"results"`
	Usage   *Usage         `json:"usage,omitempty"`
}

// RerankResult is a single ranked document.
type RerankResult struct {
	Index          int             `json:"index"`
	RelevanceScore float64         `json:"relevance_score"`
	Document       *RerankDocument `json:"document,omitempty"`
}

// RerankDocument carries the original document text echoed back.
type RerankDocument struct {
	Text string `json:"text"`
}

// Rerank calls POST /rerank.
func (s *Service) Rerank(ctx context.Context, req *RerankRequest) (*RerankResponse, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: RerankRequest.Model is required")
	}
	if req.Query == "" {
		return nil, errors.New("llm: RerankRequest.Query is required")
	}
	if len(req.Documents) == 0 {
		return nil, errors.New("llm: RerankRequest.Documents is required")
	}
	var out RerankResponse
	if err := s.doer.Post(ctx, PathRerank, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
