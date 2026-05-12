package llm

import (
	"context"
	"errors"
	"net/url"
)

// Model describes one entry returned by GET /models.
type Model struct {
	ID                   string `json:"id"`
	Object               string `json:"object"` // "model"
	Created              int64  `json:"created"`
	Title                string `json:"title,omitempty"`
	Description          string `json:"description,omitempty"`
	ContextSize          int    `json:"context_size,omitempty"`
	InputTokenPricePerM  int    `json:"input_token_price_per_m,omitempty"`
	OutputTokenPricePerM int    `json:"output_token_price_per_m,omitempty"`

	// OpenAI compatibility fields, often present.
	OwnedBy string `json:"owned_by,omitempty"`
}

// ModelList is the wrapper returned by GET /models.
type ModelList struct {
	Object string  `json:"object"` // "list"
	Data   []Model `json:"data"`
}

// ListModels calls GET /models.
func (s *Service) ListModels(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := s.doer.Get(ctx, PathModels, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetModel calls GET /models/{id}.
func (s *Service) GetModel(ctx context.Context, id string) (*Model, error) {
	if id == "" {
		return nil, errors.New("llm: GetModel id is required")
	}
	var out Model
	if err := s.doer.Get(ctx, PathModels+"/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
