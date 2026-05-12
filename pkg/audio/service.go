package audio

import (
	"context"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// Doer is the minimal client surface required by this package.
// It is satisfied by *jiekou.Client.
type Doer interface {
	Post(ctx context.Context, path string, body, out any) error
}

// Service is the entry point for audio endpoints.
type Service struct {
	c Doer
}

// New returns a Service backed by the provided client.
func New(c Doer) *Service {
	return &Service{c: c}
}

// Sync invokes a synchronous audio endpoint. The body is sent as JSON and the
// response is decoded into out (typically a struct with audio bytes/URL fields).
func (s *Service) Sync(ctx context.Context, slug Slug, body any, out any) error {
	if slug.IsAsync() {
		return &jiekou.APIError{
			Code:    jiekou.ErrCodeInvalidRequestBody,
			Message: "slug " + string(slug) + " is async; use Async()",
		}
	}
	return s.c.Post(ctx, slug.Path(), body, out)
}

// Async invokes an asynchronous audio endpoint and returns the task_id.
// Use the tasks package to poll for completion.
func (s *Service) Async(ctx context.Context, slug Slug, body any) (*jiekou.AsyncResponse, error) {
	if !slug.IsAsync() {
		return nil, &jiekou.APIError{
			Code:    jiekou.ErrCodeInvalidRequestBody,
			Message: "slug " + string(slug) + " is sync; use Sync()",
		}
	}
	var resp jiekou.AsyncResponse
	if err := s.c.Post(ctx, slug.Path(), body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Auto dispatches to Sync or Async based on the slug.
//
// For synchronous slugs, the response is decoded into syncOut and the returned
// AsyncResponse is nil. For asynchronous slugs, syncOut is ignored, the
// returned AsyncResponse holds the task_id, and the caller must poll with
// tasks.Service.Wait.
func (s *Service) Auto(ctx context.Context, slug Slug, body any, syncOut any) (*jiekou.AsyncResponse, error) {
	if slug.IsAsync() {
		return s.Async(ctx, slug, body)
	}
	return nil, s.Sync(ctx, slug, body, syncOut)
}

