package video

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_Submit_ReturnsTaskID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method=%s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"task_id": "tk_video"})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	resp, err := New(c).Submit(context.Background(), SlugKlingV30StdT2V, map[string]any{
		"prompt": "neon alley",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.TaskID != "tk_video" {
		t.Errorf("task_id=%s", resp.TaskID)
	}
}
