package video

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// Path constants.
const (
	// PathUnifiedCreate is the unified video creation endpoint.
	PathUnifiedCreate = "/v3/video/create"
)

// Doer is the minimum interface from the root package the service uses.
type Doer interface {
	Get(ctx context.Context, path string, query url.Values, out any) error
	Post(ctx context.Context, path string, body, out any) error
	PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error)
}

// Service is the video-generation API surface.
type Service struct{ doer Doer }

// New constructs a Service bound to the given client.
func New(d Doer) *Service { return &Service{doer: d} }

// Submit invokes a per-model async endpoint at /v3/async/{slug} and
// returns the task envelope.
func (s *Service) Submit(ctx context.Context, slug Slug, body any) (*jiekou.AsyncResponse, error) {
	if slug == "" {
		return nil, errors.New("video: slug is required")
	}
	var out jiekou.AsyncResponse
	if err := s.doer.Post(ctx, slug.Path(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UnifiedCreateRequest is the body for POST /v3/video/create.
//
// The exact fields supported depend on the chosen model. Embed any
// provider-specific fields via the inline map under Extras (which is
// flattened into the JSON object via the custom marshaller).
type UnifiedCreateRequest struct {
	Model       string `json:"model"`
	Prompt      string `json:"prompt,omitempty"`
	Image       string `json:"image,omitempty"`
	Duration    int    `json:"duration,omitempty"`
	AspectRatio string `json:"aspect_ratio,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
	Seed        *int64 `json:"seed,omitempty"`

	// Extras carries any model-specific fields not enumerated above.
	// They are merged at the top level of the JSON object.
	Extras map[string]any `json:"-"`
}

// UnifiedCreate calls POST /v3/video/create.
//
// This is the recommended entry point when you don't need provider-
// specific parameters: pass {Model, Prompt, ...} and let the platform
// route to the underlying engine.
func (s *Service) UnifiedCreate(ctx context.Context, req *UnifiedCreateRequest) (*jiekou.AsyncResponse, error) {
	if req == nil || req.Model == "" {
		return nil, errors.New("video: UnifiedCreateRequest.Model is required")
	}
	body := mergeUnifiedRequest(req)
	var out jiekou.AsyncResponse
	if err := s.doer.Post(ctx, PathUnifiedCreate, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// mergeUnifiedRequest flattens UnifiedCreateRequest.Extras into the
// outer JSON object using a generic map representation.
func mergeUnifiedRequest(req *UnifiedCreateRequest) map[string]any {
	m := map[string]any{"model": req.Model}
	if req.Prompt != "" {
		m["prompt"] = req.Prompt
	}
	if req.Image != "" {
		m["image"] = req.Image
	}
	if req.Duration != 0 {
		m["duration"] = req.Duration
	}
	if req.AspectRatio != "" {
		m["aspect_ratio"] = req.AspectRatio
	}
	if req.Resolution != "" {
		m["resolution"] = req.Resolution
	}
	if req.Seed != nil {
		m["seed"] = *req.Seed
	}
	for k, v := range req.Extras {
		// Caller's keys win over our enumerated fields.
		m[k] = v
	}
	return m
}
