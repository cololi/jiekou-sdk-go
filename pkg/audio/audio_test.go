package audio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestService_MinimaxSpeech28HD_DecodesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method=%s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]string{"audio": "deadbeef"},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	resp, err := New(c).MinimaxSpeech28HD(context.Background(), &MinimaxSpeechRequest{
		Text: "hi",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Data.Audio != "deadbeef" {
		t.Errorf("audio=%s", resp.Data.Audio)
	}
}

func TestService_Sync_RejectsAsyncSlug(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("server should not be called when async slug is misused")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	var out MinimaxSpeechResponse
	err := New(c).Sync(context.Background(), SlugMinimaxSpeech28HDAsync, &MinimaxSpeechRequest{Text: "hi"}, &out)
	if err == nil {
		t.Fatal("expected error for async slug passed to Sync, got nil")
	}
}
