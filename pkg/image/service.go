package image

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// Doer is the minimum interface from the root package the service uses.
type Doer interface {
	Get(ctx context.Context, path string, query url.Values, out any) error
	Post(ctx context.Context, path string, body, out any) error
	PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error)
}

// Service is the image-generation API surface.
//
// All methods are safe for concurrent use.
type Service struct{ doer Doer }

// New constructs a Service bound to the given client.
func New(d Doer) *Service { return &Service{doer: d} }

// Sync invokes a synchronous endpoint at /v3/{slug}.
//
// body is marshaled to JSON; out (if non-nil) is unmarshaled from the JSON
// response. Pass *[]byte to read raw bytes.
func (s *Service) Sync(ctx context.Context, slug Slug, body, out any) error {
	if slug == "" {
		return errors.New("image: slug is required")
	}
	return s.doer.Post(ctx, "/v3/"+string(slug), body, out)
}

// Async invokes an asynchronous endpoint at /v3/async/{slug} and returns
// the task envelope. Use the tasks subpackage to poll for completion.
func (s *Service) Async(ctx context.Context, slug Slug, body any) (*jiekou.AsyncResponse, error) {
	if slug == "" {
		return nil, errors.New("image: slug is required")
	}
	var out jiekou.AsyncResponse
	if err := s.doer.Post(ctx, "/v3/async/"+string(slug), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Auto dispatches via Sync or Async based on the slug's IsAsync flag.
//
// For async dispatch, out should be *jiekou.AsyncResponse.
func (s *Service) Auto(ctx context.Context, slug Slug, body, out any) error {
	if slug.IsAsync() {
		return s.doer.Post(ctx, "/v3/async/"+string(slug), body, out)
	}
	return s.doer.Post(ctx, "/v3/"+string(slug), body, out)
}
