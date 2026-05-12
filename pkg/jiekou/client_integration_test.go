//go:build integration

package jiekou_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/internal/testutil"
)

// TestClient_New_NoAPIKey verifies the documented ErrNoAPIKey path. We must
// scrub the env var before constructing — otherwise New picks it up.
func TestClient_New_NoAPIKey(t *testing.T) {
	prev := os.Getenv(testutil.EnvAPIKey)
	if err := os.Unsetenv(testutil.EnvAPIKey); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	t.Cleanup(func() {
		if prev != "" {
			_ = os.Setenv(testutil.EnvAPIKey, prev)
		}
	})

	if _, err := jiekou.New(); !errors.Is(err, jiekou.ErrNoAPIKey) {
		t.Fatalf("want ErrNoAPIKey, got %v", err)
	}
}

// TestClient_New_FromEnv exercises the implicit env-var path. testutil.Client
// already does this; we re-verify here so a regression is loud.
func TestClient_New_FromEnv(t *testing.T) {
	c := testutil.Client(t)
	if c.BaseURL() == "" {
		t.Fatalf("BaseURL empty")
	}
}

// TestClient_APIKeyRedaction asserts the client never echoes the full key.
func TestClient_APIKeyRedaction(t *testing.T) {
	c, err := jiekou.New(jiekou.WithAPIKey("sk-this-is-a-fake-secret-key-1234"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := c.APIKey()
	if strings.Contains(got, "secret") {
		t.Fatalf("APIKey leaked secret: %q", got)
	}
	if !strings.Contains(got, "...") {
		t.Fatalf("APIKey not redacted: %q", got)
	}
}

// TestClient_BadAPIKey hits the live API with a bogus token and expects an
// auth error. The platform may use either FAILED_TO_AUTH (401) or
// INVALID_API_KEY (403); both are acceptable.
//
// We must hit an endpoint that actually requires auth: the model catalog
// (/openai/v1/models) is served as a public listing on this platform and
// happily returns 200 for any bearer. Chat completions is gated.
func TestClient_BadAPIKey(t *testing.T) {
	if os.Getenv(testutil.EnvAPIKey) == "" {
		t.Skipf("skipping: %s not set (need network access)", testutil.EnvAPIKey)
	}
	c, err := jiekou.New(jiekou.WithAPIKey("sk-definitely-not-a-real-key"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var out map[string]any
	err = c.Post(ctx, "/openai/v1/chat/completions", map[string]any{
		"model":      "gpt-4o-mini",
		"max_tokens": 1,
		"messages": []map[string]any{
			{"role": "user", "content": "hi"},
		},
	}, &out)
	if err == nil {
		t.Fatalf("expected auth error, got nil (resp=%v)", out)
	}
	var apiErr *jiekou.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	switch apiErr.Code {
	case jiekou.ErrCodeFailedToAuth, jiekou.ErrCodeInvalidAPIKey, jiekou.ErrCodeAccessDeny:
		// expected
	default:
		// Some gateways simply 401 without a documented code; tolerate.
		if apiErr.StatusCode != 401 && apiErr.StatusCode != 403 {
			t.Fatalf("unexpected error: code=%q status=%d msg=%s",
				apiErr.Code, apiErr.StatusCode, apiErr.Message)
		}
	}
}

// TestClient_WithBaseURL exercises the option that points the SDK at a
// different host. We don't actually hit a separate gateway; we just verify
// the option mutates the client's BaseURL.
func TestClient_WithBaseURL(t *testing.T) {
	c, err := jiekou.New(
		jiekou.WithAPIKey("sk-x"),
		jiekou.WithBaseURL("https://example.invalid/v3/"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := c.BaseURL(); got != "https://example.invalid/v3" {
		t.Fatalf("BaseURL: %q (trailing / should be trimmed)", got)
	}
}
