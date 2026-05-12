package jiekou

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fastRetry is the option pair used by retry tests so they don't actually
// wait the full default backoff window.
func fastRetry() []Option {
	return []Option{
		WithRetryBackoff(1*time.Millisecond, 10*time.Millisecond),
	}
}

func newTestClient(t *testing.T, srv *httptest.Server, extra ...Option) *Client {
	t.Helper()
	opts := append([]Option{
		WithAPIKey("test-key-1234567890"),
		WithBaseURL(srv.URL),
	}, extra...)
	c, err := New(opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestClient_AuthHeader(t *testing.T) {
	var gotAuth, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if want := "Bearer test-key-1234567890"; gotAuth != want {
		t.Fatalf("Authorization=%q want %q", gotAuth, want)
	}
	if !strings.HasPrefix(gotUA, "jiekou-go/") {
		t.Fatalf("User-Agent=%q want jiekou-go/...", gotUA)
	}
}

func TestClient_BaseURLOverride(t *testing.T) {
	var gotHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if err := c.Get(context.Background(), "/ping", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !strings.Contains(srv.URL, gotHost) {
		t.Fatalf("Host=%q not in srv.URL=%q", gotHost, srv.URL)
	}
}

func TestClient_JSONRoundtrip(t *testing.T) {
	type req struct {
		Greeting string `json:"greeting"`
	}
	type resp struct {
		Echo string `json:"echo"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type=%q", got)
		}
		var in req
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Fatalf("decode: %v", err)
		}
		_ = json.NewEncoder(w).Encode(resp{Echo: in.Greeting})
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	var out resp
	if err := c.Post(context.Background(), "/echo", req{Greeting: "hi"}, &out); err != nil {
		t.Fatalf("Post: %v", err)
	}
	if out.Echo != "hi" {
		t.Fatalf("Echo=%q", out.Echo)
	}
}

func TestClient_RetryOn429(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"code":"RATE_LIMIT_EXCEEDED","message":"slow down"}}`)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, fastRetry()...)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("hits=%d want 2", got)
	}
}

func TestClient_RetryOn503(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"error":{"code":"SERVICE_NOT_AVAILABLE","message":"down"}}`)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, fastRetry()...)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("hits=%d want 2", got)
	}
}

func TestClient_NoRetryOn400(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"code":"INVALID_REQUEST_BODY","message":"bad"}}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv, fastRetry()...)
	err := c.Get(context.Background(), "/x", nil, nil)
	if err == nil {
		t.Fatalf("want error, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 {
		t.Fatalf("err=%v", err)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("hits=%d want 1 (no retry)", got)
	}
}

func TestClient_BackoffJitter(t *testing.T) {
	var stamps []time.Time
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stamps = append(stamps, time.Now())
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	// initial = 20ms, max = 200ms. The retry window for attempt 0 is
	// [20ms, 25ms) (initial + up to 25% jitter).
	c := newTestClient(t, srv, WithRetryBackoff(20*time.Millisecond, 200*time.Millisecond))
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(stamps) != 2 {
		t.Fatalf("len(stamps)=%d want 2", len(stamps))
	}
	gap := stamps[1].Sub(stamps[0])
	// Allow a generous upper bound for slow CI; tight lower bound proves
	// the backoff actually fired.
	if gap < 18*time.Millisecond {
		t.Fatalf("gap=%v too short — backoff did not run", gap)
	}
	if gap > 250*time.Millisecond {
		t.Fatalf("gap=%v too long — exceeds initial+jitter band", gap)
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Hold the request open until the client's context expires.
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	c := newTestClient(t, srv, fastRetry()...)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	err := c.Get(ctx, "/slow", nil, nil)
	if err == nil {
		t.Fatalf("want error, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}
