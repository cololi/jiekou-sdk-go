package tasks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_Get_DecodesTaskResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/v3/async/task-result"; got != want {
			t.Errorf("path=%s, want %s", got, want)
		}
		if got := r.URL.Query().Get("task_id"); got != "tk_abc" {
			t.Errorf("task_id=%s, want tk_abc", got)
		}
		if r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("missing or wrong Authorization header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"task": map[string]any{
				"task_id":          "tk_abc",
				"status":           "TASK_STATUS_SUCCEED",
				"progress_percent": 100,
			},
			"videos": []map[string]string{{"video_url": "https://cdn.example/v.mp4"}},
		})
	}))
	defer server.Close()

	c, err := jiekou.New(
		jiekou.WithAPIKey("sk-test"),
		jiekou.WithBaseURL(server.URL),
		jiekou.WithMaxRetries(0),
		jiekou.WithTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	res, err := New(c).Get(context.Background(), "tk_abc")
	if err != nil {
		t.Fatal(err)
	}
	if res.Task.TaskID != "tk_abc" {
		t.Errorf("TaskID=%s", res.Task.TaskID)
	}
	if !res.Task.Status.IsTerminal() {
		t.Error("expected terminal status")
	}
	if len(res.Videos) != 1 || res.Videos[0].URL != "https://cdn.example/v.mp4" {
		t.Errorf("unexpected videos: %+v", res.Videos)
	}
}
