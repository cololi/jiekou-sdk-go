//go:build integration

// Package testutil holds shared helpers for the SDK's integration tests.
//
// Every integration test file in this module carries the `integration` build
// tag, so this package does too — that way `go test ./...` (without the tag)
// still has a clean compile graph.
package testutil

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// EnvAPIKey is the env var the SDK itself reads when WithAPIKey is omitted.
const EnvAPIKey = "JIEKOU_API_KEY"

// Client constructs a *jiekou.Client backed by the API key in JIEKOU_API_KEY.
// If the env var is unset the test is skipped — callers don't have to repeat
// the boilerplate.
func Client(t *testing.T) *jiekou.Client {
	t.Helper()
	if os.Getenv(EnvAPIKey) == "" {
		t.Skipf("skipping: %s not set", EnvAPIKey)
	}
	c, err := jiekou.New() // picks up env var
	if err != nil {
		t.Fatalf("client init: %v", err)
	}
	return c
}

// RequireEnv skips the test unless the named env var is set to a non-empty
// value. Use this to gate expensive opt-in tests like JIEKOU_TEST_VIDEO.
func RequireEnv(t *testing.T, name string) {
	t.Helper()
	if os.Getenv(name) == "" {
		t.Skipf("skipping: %s not set (opt-in)", name)
	}
}

// Context returns a context bound to the supplied timeout. The cleanup is
// registered via t.Cleanup so callers don't need a defer.
func Context(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

// SkipIfModelMissing converts the documented "this catalog entry is gone"
// errors into t.Skip. The spec calls for resilience to upstream churn:
// retired slugs shouldn't fail the SDK suite.
func SkipIfModelMissing(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		return
	}
	var apiErr *jiekou.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case jiekou.ErrCodeModelNotFound:
			t.Skipf("model not found upstream: %v", apiErr)
		case jiekou.ErrCodeNotEnoughBalance:
			t.Skipf("account out of balance: %v", apiErr)
		}
		// Some gateway path renames surface as plain 404 with
		// {"error":"route not found"} and no documented error code.
		// Treat that as upstream churn rather than an SDK failure.
		if apiErr.StatusCode == 404 && strings.Contains(apiErr.Message, "route not found") {
			t.Skipf("route not found upstream (likely platform path rename): %v", apiErr)
		}
	}
}
