package billing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_List_DecodesAndPassesQueryParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("cycleType") != "Day" {
			t.Errorf("cycleType=%s, want Day", q.Get("cycleType"))
		}
		if q.Get("productCategory") != "llm" {
			t.Errorf("productCategory=%s, want llm", q.Get("productCategory"))
		}
		if q.Get("productName") != "gpt-4o-mini" {
			t.Errorf("productName=%s, want gpt-4o-mini", q.Get("productName"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bills": []map[string]any{
				{
					"productName": "gpt-4o-mini",
					"amount":      "0.0012",
					"startTime":   "2026-01-15 00:00:00",
					"endTime":     "2026-01-15 23:59:59",
				},
			},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	bills, err := New(c).List(context.Background(), &ListBillsOptions{
		CycleType:       CycleDay,
		ProductCategory: CategoryLLM,
		ProductName:     "gpt-4o-mini",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bills.Bills) != 1 || bills.Bills[0].ProductName != "gpt-4o-mini" {
		t.Errorf("unexpected bills: %+v", bills)
	}
}
