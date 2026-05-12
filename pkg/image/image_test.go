package image

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

func TestImageOutput_UnmarshalJSON_BareString(t *testing.T) {
	// Seedream 4.5 returns {"images":["url1","url2"]}; the bare-URL shape
	// must decode into ImageOutput.URL without erroring.
	const body = `{"images":["https://cdn.example/a.png","https://cdn.example/b.png"]}`
	var out Seedream45Response
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Images) != 2 {
		t.Fatalf("len(Images)=%d want 2", len(out.Images))
	}
	if out.Images[0].URL != "https://cdn.example/a.png" {
		t.Errorf("Images[0].URL=%q", out.Images[0].URL)
	}
	if out.Images[1].URL != "https://cdn.example/b.png" {
		t.Errorf("Images[1].URL=%q", out.Images[1].URL)
	}
}

func TestImageOutput_UnmarshalJSON_ObjectShape(t *testing.T) {
	// FLUX/GPT-Image-style: object with url + ttl.
	const body = `{"images":[{"url":"https://cdn.example/a.png","url_ttl":3600,"image_type":"png","size":"1024x1024"}]}`
	var out FluxKontextResponse
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Images) != 1 {
		t.Fatalf("len(Images)=%d want 1", len(out.Images))
	}
	got := out.Images[0]
	if got.URL != "https://cdn.example/a.png" || got.URLTTL != 3600 || got.Type != "png" || got.Size != "1024x1024" {
		t.Fatalf("got %+v", got)
	}
}

func TestService_Sync_RoundtripsBody(t *testing.T) {
	var seenBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		seenBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"images": []map[string]any{{"image_url": "https://cdn.example/i.png"}},
		})
	}))
	defer server.Close()

	c, _ := jiekou.New(jiekou.WithAPIKey("sk-test"), jiekou.WithBaseURL(server.URL), jiekou.WithMaxRetries(0))
	var out struct {
		Images []struct {
			URL string `json:"image_url"`
		} `json:"images"`
	}
	err := New(c).Sync(context.Background(), SlugSeedream45, map[string]any{"prompt": "hi"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seenBody, `"prompt":"hi"`) {
		t.Errorf("body did not include prompt: %s", seenBody)
	}
	if len(out.Images) != 1 || out.Images[0].URL == "" {
		t.Errorf("unexpected response: %+v", out)
	}
}
