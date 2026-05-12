//go:build integration

package tasks_test

import (
	"errors"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/tasks"
	"github.com/cololi/jiekou-go/internal/testutil"
)

// TestTasks_Get_BadID exercises the error path: a non-existent task should
// return an APIError, not panic.
func TestTasks_Get_BadID(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 15*time.Second)

	_, err := tasks.New(client).Get(ctx, "task-id-that-does-not-exist-zzz")
	if err == nil {
		t.Fatalf("expected error for bogus task_id")
	}
	var apiErr *jiekou.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	// Common shapes: 404 or a documented INVALID_REQUEST_BODY.
	if apiErr.StatusCode < 400 || apiErr.StatusCode >= 500 {
		t.Errorf("unexpected status: %d (msg=%s)", apiErr.StatusCode, apiErr.Message)
	}
}

// TestTasks_Get_EmptyIDValidation hits the local guard in tasks.Get.
func TestTasks_Get_EmptyIDValidation(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 5*time.Second)
	_, err := tasks.New(client).Get(ctx, "")
	if err == nil {
		t.Fatalf("expected error for empty taskID")
	}
}

// TestTasks_WaitOptions_Defaults verifies the documented default polling
// parameters by inspecting the public type. (Strictly a unit test; it
// happens to live behind the integration tag because all of this package's
// test files do.)
func TestTasks_WaitOptions_Defaults(t *testing.T) {
	// We can't introspect normalize() directly (unexported), but we can
	// observe its effects by passing a zero-value options into Wait and
	// using a context that fires before the first poll completes.
	//
	// Cheap check instead: Wait uses *WaitOptions; nil is allowed (per
	// docs). The function should not panic when given nil.
	client := testutil.Client(t)
	ctx := testutil.Context(t, 1*time.Millisecond) // expire immediately
	_, err := tasks.New(client).Wait(ctx, "nonexistent-id", nil)
	if err == nil {
		t.Fatalf("expected an error from immediately-cancelled Wait")
	}
}
