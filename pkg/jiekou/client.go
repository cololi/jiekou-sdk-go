package jiekou

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/cololi/jiekou-go/internal/transport"
)

// Client is the entry point for the SDK. It is safe for concurrent use.
//
// Construct with New, then use the field-level subclients:
//
//	c, _ := jiekou.New(jiekou.WithAPIKey("..."))
//	resp, err := c.LLM().ChatCompletion(ctx, &llm.ChatCompletionRequest{...})
type Client struct {
	cfg config
	t   *transport.Transport
}

// New constructs a Client from the supplied options.
//
// At minimum an API key is required, either via WithAPIKey or the
// JIEKOU_API_KEY environment variable.
func New(opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("JIEKOU_API_KEY")
	}
	if cfg.apiKey == "" {
		return nil, ErrNoAPIKey
	}
	cfg.baseURL = strings.TrimRight(cfg.baseURL, "/")

	hc := cfg.httpClient
	if hc == nil {
		hc = defaultHTTPClient()
	}

	t := transport.New(transport.Config{
		APIKey:       cfg.apiKey,
		BaseURL:      cfg.baseURL,
		UserAgent:    cfg.userAgent,
		HTTPClient:   hc,
		Timeout:      cfg.timeout,
		MaxRetries:   cfg.maxRetries,
		RetryWait:    cfg.retryWait,
		RetryMaxWait: cfg.retryMaxWait,
		Logger:       cfg.logger,
		Debug:        cfg.debug,
		Headers:      cfg.headers,
		ErrorParser:  parseAPIErrorAsError,
		IsRetryable:  IsRetryable,
	})
	return &Client{cfg: cfg, t: t}, nil
}

// MustNew is like New but panics on error. Useful in tests and small
// programs where the API key is known to be present.
func MustNew(opts ...Option) *Client {
	c, err := New(opts...)
	if err != nil {
		panic(err)
	}
	return c
}

// BaseURL returns the base URL the client targets.
func (c *Client) BaseURL() string { return c.t.BaseURL() }

// HTTPClient returns the underlying *http.Client.
func (c *Client) HTTPClient() *http.Client { return c.t.HTTPClient() }

// APIKey returns a redacted form of the configured API key (for logs).
func (c *Client) APIKey() string { return c.t.APIKey() }

// RequestParams describes a single HTTP request.
//
// It is the public mirror of internal transport.Params, kept here so the
// public Do / DoStream signatures don't leak the internal package.
type RequestParams struct {
	Method      string
	Path        string
	Query       url.Values
	Body        any
	RawBody     io.Reader
	Headers     http.Header
	ContentType string
	NoRetry     bool
}

// Do executes a request, marshals JSON body in, unmarshals JSON body out.
// out may be nil to ignore the response body. If out is *[]byte the raw
// response bytes are returned.
func (c *Client) Do(ctx context.Context, p RequestParams, out any) error {
	return c.t.Do(ctx, paramsToTransport(p), out)
}

// DoStream executes a request and returns the raw response. The caller is
// responsible for closing resp.Body. Retries are disabled.
func (c *Client) DoStream(ctx context.Context, p RequestParams) (*http.Response, error) {
	return c.t.DoStream(ctx, paramsToTransport(p))
}

// Get is a convenience wrapper for GET requests.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.Do(ctx, RequestParams{Method: http.MethodGet, Path: path, Query: query}, out)
}

// Post is a convenience wrapper for POST JSON requests.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, RequestParams{Method: http.MethodPost, Path: path, Body: body}, out)
}

// PostStream POSTs a JSON body and returns the response stream.
// Used for SSE chat/completion streaming.
func (c *Client) PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error) {
	return c.DoStream(ctx, RequestParams{Method: http.MethodPost, Path: path, Body: body, Headers: headers})
}

func paramsToTransport(p RequestParams) transport.Params {
	return transport.Params{
		Method:      p.Method,
		Path:        p.Path,
		Query:       p.Query,
		Body:        p.Body,
		RawBody:     p.RawBody,
		Headers:     p.Headers,
		ContentType: p.ContentType,
		NoRetry:     p.NoRetry,
	}
}

// parseAPIErrorAsError adapts parseAPIError (which returns *APIError) to
// the error-typed callback expected by transport.Config.ErrorParser.
func parseAPIErrorAsError(resp *http.Response) error {
	return parseAPIError(resp)
}

