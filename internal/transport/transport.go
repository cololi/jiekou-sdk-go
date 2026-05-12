// Package transport is the HTTP plumbing for the jiekou SDK. It is owned
// by pkg/jiekou and is not part of the public API.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config carries the per-transport settings owned by pkg/jiekou.
type Config struct {
	APIKey       string
	BaseURL      string
	UserAgent    string
	HTTPClient   *http.Client
	Timeout      time.Duration
	MaxRetries   int
	RetryWait    time.Duration
	RetryMaxWait time.Duration
	Logger       *slog.Logger
	Debug        bool
	Headers      http.Header
	// ErrorParser turns a non-2xx response into a typed error. The transport
	// has no knowledge of the SDK's error type; the caller injects this.
	ErrorParser func(*http.Response) error
	// IsRetryable inspects an error returned by ErrorParser and reports
	// whether the transport should retry. Network errors are always retried
	// (subject to MaxRetries) regardless of this hook.
	IsRetryable func(error) bool
}

// Params describes a single HTTP request.
type Params struct {
	Method      string
	Path        string
	Query       url.Values
	Body        any
	RawBody     io.Reader
	Headers     http.Header
	ContentType string
	NoRetry     bool
}

// Transport executes Params against the configured backend.
type Transport struct {
	cfg Config
}

// New constructs a Transport. Cfg.HTTPClient and Cfg.ErrorParser must be set.
func New(cfg Config) *Transport {
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.Headers == nil {
		cfg.Headers = http.Header{}
	}
	return &Transport{cfg: cfg}
}

// Do executes p, decoding a JSON response into out (nil to discard, *[]byte
// for raw bytes).
func (t *Transport) Do(ctx context.Context, p Params, out any) error {
	if t.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.cfg.Timeout)
		defer cancel()
	}
	resp, err := t.doRaw(ctx, p)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if v, ok := out.(*[]byte); ok {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("jiekou: read body: %w", err)
		}
		*v = b
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("jiekou: decode response: %w", err)
	}
	return nil
}

// DoStream executes p with retries disabled and returns the raw response.
//
// The transport-level Timeout is intentionally NOT applied here: a stream's
// lifetime is governed by the caller's context. If the caller wants a bound,
// they wrap their context with WithTimeout/WithDeadline before calling.
func (t *Transport) DoStream(ctx context.Context, p Params) (*http.Response, error) {
	p.NoRetry = true
	return t.doRaw(ctx, p)
}

// BaseURL returns the configured base URL.
func (t *Transport) BaseURL() string { return t.cfg.BaseURL }

// HTTPClient returns the underlying *http.Client.
func (t *Transport) HTTPClient() *http.Client { return t.cfg.HTTPClient }

// APIKey returns a redacted form of the API key.
func (t *Transport) APIKey() string {
	k := t.cfg.APIKey
	if len(k) <= 8 {
		return "***"
	}
	return k[:4] + "..." + k[len(k)-4:]
}

// doRaw is the request lifecycle: marshal body, retry loop. The timeout is
// applied by the caller (Do, DoStream) so that the cancel doesn't fire while
// the caller is still reading resp.Body.
func (t *Transport) doRaw(ctx context.Context, p Params) (*http.Response, error) {
	var bodyBytes []byte
	if p.RawBody == nil && p.Body != nil {
		buf, release := encodeJSONPooled(p.Body)
		if buf == nil {
			// Pool path returned nil only on encode error; surface the
			// original error from json.Marshal for a faithful message.
			b, err := json.Marshal(p.Body)
			if err != nil {
				return nil, fmt.Errorf("jiekou: marshal request body: %w", err)
			}
			bodyBytes = b
		} else {
			bodyBytes = append(bodyBytes, buf.Bytes()...)
			release()
		}
	}

	maxAttempts := 1
	if !p.NoRetry {
		maxAttempts = 1 + t.cfg.MaxRetries
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			wait := backoff(t.cfg.RetryWait, t.cfg.RetryMaxWait, attempt-1)
			if t.cfg.Debug {
				t.cfg.Logger.Debug("jiekou retry",
					"attempt", attempt,
					"wait", wait,
					"prev_err", lastErr,
				)
			}
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		req, err := t.buildRequest(ctx, p, bodyBytes)
		if err != nil {
			return nil, err
		}

		resp, err := t.cfg.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt < maxAttempts-1 && !isContextErr(err) {
				continue
			}
			return nil, fmt.Errorf("jiekou: http: %w", err)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		apiErr := t.cfg.ErrorParser(resp)
		_ = resp.Body.Close()
		lastErr = apiErr

		if attempt < maxAttempts-1 && t.cfg.IsRetryable != nil && t.cfg.IsRetryable(apiErr) {
			continue
		}
		return nil, apiErr
	}
	if lastErr == nil {
		lastErr = errors.New("jiekou: unknown error")
	}
	return nil, lastErr
}

func (t *Transport) buildRequest(ctx context.Context, p Params, bodyBytes []byte) (*http.Request, error) {
	full := p.Path
	if !strings.HasPrefix(full, "http://") && !strings.HasPrefix(full, "https://") {
		full = t.cfg.BaseURL + ensureLeadingSlash(p.Path)
	}
	if len(p.Query) > 0 {
		if strings.Contains(full, "?") {
			full = full + "&" + p.Query.Encode()
		} else {
			full = full + "?" + p.Query.Encode()
		}
	}

	var body io.Reader
	switch {
	case p.RawBody != nil:
		body = p.RawBody
	case bodyBytes != nil:
		body = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, p.Method, full, body)
	if err != nil {
		return nil, fmt.Errorf("jiekou: build request: %w", err)
	}

	for k, vs := range t.cfg.Headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	for k, vs := range p.Headers {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+t.cfg.APIKey)
	if p.Body != nil || p.RawBody != nil {
		ct := p.ContentType
		if ct == "" {
			ct = "application/json"
		}
		req.Header.Set("Content-Type", ct)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("User-Agent", t.cfg.UserAgent)
	return req, nil
}

func ensureLeadingSlash(p string) string {
	if strings.HasPrefix(p, "/") {
		return p
	}
	return "/" + p
}

func isContextErr(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
