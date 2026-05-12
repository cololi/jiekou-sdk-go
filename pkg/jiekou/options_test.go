package jiekou

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnvAPIKeyFallback(t *testing.T) {
	t.Setenv("JIEKOU_API_KEY", "env-key")

	// No WithAPIKey: env wins.
	c, err := New()
	if err != nil {
		t.Fatalf("New (env-only): %v", err)
	}
	if !strings.Contains(c.cfg.apiKey, "env-key") {
		t.Fatalf("apiKey=%q want env-key", c.cfg.apiKey)
	}

	// Explicit WithAPIKey beats the env var.
	c, err = New(WithAPIKey("explicit"))
	if err != nil {
		t.Fatalf("New (explicit): %v", err)
	}
	if c.cfg.apiKey != "explicit" {
		t.Fatalf("apiKey=%q want explicit", c.cfg.apiKey)
	}
}

func TestEnvAPIKey_MissingReturnsErr(t *testing.T) {
	t.Setenv("JIEKOU_API_KEY", "")
	_, err := New()
	if err != ErrNoAPIKey {
		t.Fatalf("err=%v want ErrNoAPIKey", err)
	}
}

func TestWithHeader_CustomHeaderForwarded(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c, _ := New(
		WithAPIKey("k"),
		WithBaseURL(srv.URL),
		WithHeader("X-Foo", "bar"),
		WithHeader("X-Tenant", "acme"),
	)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Get("X-Foo") != "bar" {
		t.Fatalf("X-Foo=%q", got.Get("X-Foo"))
	}
	if got.Get("X-Tenant") != "acme" {
		t.Fatalf("X-Tenant=%q", got.Get("X-Tenant"))
	}
}

func TestWithHeader_DoesNotOverrideAuthorization(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c, _ := New(
		WithAPIKey("real-key"),
		WithBaseURL(srv.URL),
		WithHeader("Authorization", "Bearer impostor"),
	)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "Bearer real-key" {
		t.Fatalf("Authorization=%q want Bearer real-key", got)
	}
}

func TestUserAgentDefault(t *testing.T) {
	if !strings.HasPrefix(DefaultUserAgent, "jiekou-go/") {
		t.Fatalf("DefaultUserAgent=%q", DefaultUserAgent)
	}
	if !strings.Contains(DefaultUserAgent, "github.com/cololi/jiekou-go") {
		t.Fatalf("DefaultUserAgent missing module path: %q", DefaultUserAgent)
	}
}

func TestWithUserAgent_Override(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()

	c, _ := New(
		WithAPIKey("k"),
		WithBaseURL(srv.URL),
		WithUserAgent("custom/1.0"),
	)
	if err := c.Get(context.Background(), "/x", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "custom/1.0" {
		t.Fatalf("User-Agent=%q", got)
	}
}
