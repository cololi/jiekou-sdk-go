//go:build integration

package billing_test

import (
	"errors"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/billing"
	"github.com/cololi/jiekou-go/internal/testutil"
)

// TestBilling_List requests a small recent window. We don't assume any
// records exist for the test account — an empty list is also valid.
func TestBilling_List(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	now := time.Now().Unix()
	weekAgo := time.Now().Add(-7 * 24 * time.Hour).Unix()

	out, err := billing.New(client).List(ctx, &billing.ListBillsOptions{
		CycleType:       billing.CycleDay,
		ProductCategory: billing.CategorySummary,
		StartTime:       weekAgo,
		EndTime:         now,
	})
	if err != nil {
		// Some accounts don't have access to the billing endpoint at all;
		// document and skip rather than fail.
		var apiErr *jiekou.APIError
		if errors.As(err, &apiErr) && (apiErr.StatusCode == 403 || apiErr.StatusCode == 404) {
			t.Skipf("billing endpoint unavailable for this account: %v", apiErr)
		}
		t.Fatalf("List: %v", err)
	}
	// Empty list is fine — the assertion is that we deserialised successfully.
	t.Logf("billing returned %d records", len(out.Bills))
}

// TestBilling_List_NilOpts checks that the package tolerates a nil options
// pointer. The platform may reject the call (missing required filter) but
// the SDK shouldn't panic.
func TestBilling_List_NilOpts(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	_, err := billing.New(client).List(ctx, nil)
	// Either nil error or a documented APIError is acceptable; what we want
	// to rule out is a panic / non-API error.
	if err != nil {
		var apiErr *jiekou.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("want *APIError or nil, got %T: %v", err, err)
		}
	}
}
