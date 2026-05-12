package jiekou

import (
	"log/slog"
	"net/http"
	"time"
)

// Default endpoints.
const (
	// DefaultBaseURL is the default base for v3 media endpoints.
	DefaultBaseURL = "https://api.jiekou.ai"

	// DefaultUserAgent identifies this SDK to the server.
	DefaultUserAgent = "jiekou-go/0.1 (+https://github.com/cololi/jiekou-go)"
)

// Option configures a Client.
type Option func(*config)

type config struct {
	apiKey       string
	baseURL      string
	httpClient   *http.Client
	userAgent    string
	timeout      time.Duration
	maxRetries   int
	retryWait    time.Duration
	retryMaxWait time.Duration
	logger       *slog.Logger
	debug        bool
	headers      http.Header
}

func defaultConfig() config {
	return config{
		baseURL:      DefaultBaseURL,
		userAgent:    DefaultUserAgent,
		timeout:      60 * time.Second,
		maxRetries:   2,
		retryWait:    500 * time.Millisecond,
		retryMaxWait: 8 * time.Second,
		logger:       slog.Default(),
		headers:      http.Header{},
	}
}

// WithAPIKey sets the bearer token used for Authorization.
// If unset, the client falls back to the JIEKOU_API_KEY env var.
func WithAPIKey(key string) Option {
	return func(c *config) { c.apiKey = key }
}

// WithBaseURL overrides the default base URL.
// Use this to point the SDK at a self-hosted gateway, a proxy, or a
// region-specific endpoint. The default is https://api.jiekou.ai.
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}

// WithHTTPClient injects a pre-configured *http.Client. The SDK will not
// modify the supplied client. This is the appropriate hook for adding
// custom transports, proxies, instrumentation, or mTLS settings.
func WithHTTPClient(h *http.Client) Option {
	return func(c *config) { c.httpClient = h }
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *config) { c.userAgent = ua }
}

// WithTimeout sets the per-request timeout. This is applied as a context
// deadline on each call, on top of any caller-supplied context. Use 0 to
// disable. Default is 60s.
//
// Note: this does not bound long-running stream reads; the caller's own
// context controls those.
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// WithMaxRetries configures retry behavior on transient failures.
// Retries occur on connection errors, 5xx, 429, and documented transient
// error codes (RATE_LIMIT_EXCEEDED, TOKEN_LIMIT_EXCEEDED, SERVICE_NOT_AVAILABLE).
//
// Default is 2. Set to 0 to disable retries.
func WithMaxRetries(n int) Option {
	return func(c *config) {
		if n < 0 {
			n = 0
		}
		c.maxRetries = n
	}
}

// WithRetryBackoff configures exponential backoff bounds for retries.
//
//	initial: starting wait between attempts
//	max:     upper bound for any single wait
func WithRetryBackoff(initial, max time.Duration) Option {
	return func(c *config) {
		if initial > 0 {
			c.retryWait = initial
		}
		if max > 0 {
			c.retryMaxWait = max
		}
	}
}

// WithLogger installs a slog.Logger used for retry/diagnostic logs.
func WithLogger(l *slog.Logger) Option {
	return func(c *config) {
		if l != nil {
			c.logger = l
		}
	}
}

// WithDebug enables verbose request/response logging via the configured logger.
func WithDebug(on bool) Option {
	return func(c *config) { c.debug = on }
}

// WithHeader sets an additional default header sent with every request.
// Repeated calls accumulate. Reserved headers (Authorization, Content-Type,
// User-Agent) are managed by the SDK and will be silently overridden.
func WithHeader(key, value string) Option {
	return func(c *config) { c.headers.Set(key, value) }
}
