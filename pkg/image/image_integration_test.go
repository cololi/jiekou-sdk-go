//go:build integration

package image_test

import (
	"errors"
	"os"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/image"
	"github.com/cololi/jiekou-go/internal/testutil"
)

// imageGenTimeout is generous because some sync image endpoints can take
// 20–30 seconds.
const imageGenTimeout = 2 * time.Minute

// hasOutput reports whether any of the standard image-output fields look
// populated. The platform's response shape varies a bit per family.
func hasOutput(out []image.ImageOutput) bool {
	for _, o := range out {
		if o.URL != "" || o.URLAlt != "" || o.B64 != "" {
			return true
		}
	}
	return false
}

// genericImageResponse covers every response shape seen across the image
// catalogue. Endpoints vary on which key carries the result:
//
//	{"images":[{...}|"url"]}       — Seedream / FLUX / Eraser / etc.
//	{"image_urls":["...","..."]}   — Gemini *-image-* slugs
//	{"data":[{"b64_json":"...","url":"..."}]}  — OpenAI-style (NanoBanana, GPT-Image)
//
// We decode into all three and let the assertion code pick whichever was
// populated.
type genericImageResponse struct {
	Images    []image.ImageOutput `json:"images,omitempty"`
	ImageURLs []string            `json:"image_urls,omitempty"`
	Data      []image.ImageOutput `json:"data,omitempty"`
}

func (g *genericImageResponse) hasOutput() bool {
	if hasOutput(g.Images) || hasOutput(g.Data) {
		return true
	}
	for _, u := range g.ImageURLs {
		if u != "" {
			return true
		}
	}
	return false
}

// runImageHelper lets each test name a slug + body and apply a single
// assertion shape. We tolerate model retirement and balance issues via
// SkipIfModelMissing.
func runImageHelper(t *testing.T, label string, slug image.Slug, body any) {
	t.Helper()
	client := testutil.Client(t)
	ctx := testutil.Context(t, imageGenTimeout)

	var out genericImageResponse
	if err := image.New(client).Sync(ctx, slug, body, &out); err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("%s: %v", label, err)
	}
	if !out.hasOutput() {
		t.Fatalf("%s: no image output: %+v", label, out)
	}
}

func TestImage_Seedream45(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, imageGenTimeout)

	resp, err := image.New(client).Seedream45(ctx, &image.Seedream45Request{
		Prompt: "A small red apple on a wooden table, soft daylight.",
		Size:   "2048x2048", // upper bound of the documented pixel range minimum
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("Seedream45: %v", err)
	}
	if !hasOutput(resp.Images) {
		t.Fatalf("Seedream45: no image: %+v", resp)
	}
}

func TestImage_FluxKontextDev(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, imageGenTimeout)

	resp, err := image.New(client).FluxKontextDev(ctx, &image.FluxKontextRequest{
		Prompt:       "A green hill at sunset, oil painting.",
		AspectRatio:  "1:1",
		OutputFormat: "jpeg",
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("FluxKontextDev: %v", err)
	}
	if !hasOutput(resp.Images) {
		t.Fatalf("FluxKontextDev: no image")
	}
}

func TestImage_GeminiFlashImageT2I(t *testing.T) {
	runImageHelper(t, "gemini-2.5-flash-image-text-to-image",
		image.SlugGemini25FlashImageT2I,
		map[string]any{
			"prompt":       "A simple cartoon cat icon.",
			"aspect_ratio": "1:1",
		})
}

func TestImage_NanoBananaLightT2I(t *testing.T) {
	runImageHelper(t, "nano-banana-light-t2i",
		image.SlugNanoBananaLightT2I,
		map[string]any{
			"prompt": "A pixel-art tree.",
		})
}

func TestImage_QwenImageTxt2Img(t *testing.T) {
	runImageHelper(t, "qwen-image-txt2img",
		image.SlugQwenImageTxt2Img,
		map[string]any{
			"prompt": "An ink sketch of a koi fish.",
		})
}

func TestImage_ZImageTurbo(t *testing.T) {
	runImageHelper(t, "z-image-turbo",
		image.SlugZImageTurbo,
		map[string]any{
			"prompt": "A minimalist mountain logo.",
		})
}

func TestImage_GLMImage(t *testing.T) {
	runImageHelper(t, "glm-image",
		image.SlugGLMImage,
		map[string]any{
			"prompt": "A small wooden boat on a calm lake.",
		})
}

func TestImage_GrokImagineT2I(t *testing.T) {
	runImageHelper(t, "grok-imagine-image-t2i",
		image.SlugGrokImagineImageT2I,
		map[string]any{
			"prompt": "A neon sign saying HELLO.",
		})
}

// TestImage_GPTImageGenerations targets the OpenAI-style /v3/generations
// path. The body shape is OpenAI's generations schema.
func TestImage_GPTImageGenerations(t *testing.T) {
	runImageHelper(t, "generations",
		image.SlugGPTImageGenerations,
		map[string]any{
			"prompt": "A red cube.",
			"size":   "1024x1024",
			"n":      1,
		})
}

// TestImage_Slug_PathRouting exercises the static metadata methods on Slug
// (no network).
func TestImage_Slug_PathRouting(t *testing.T) {
	if image.SlugSeedream45.IsAsync() {
		t.Errorf("Seedream45 should be sync")
	}
	if got, want := image.SlugSeedream45.Path(), "/v3/seedream-4.5"; got != want {
		t.Errorf("Seedream45 path = %q, want %q", got, want)
	}
	if !image.SlugMidjourneyText2Image.IsAsync() {
		t.Errorf("Midjourney text2image should be async")
	}
	if got, want := image.SlugMidjourneyText2Image.Path(), "/v3/async/mj-txt2img"; got != want {
		t.Errorf("Midjourney path = %q, want %q", got, want)
	}
}

// TestImage_Midjourney_Async is opt-in (JIEKOU_TEST_MIDJOURNEY=1) because
// Midjourney calls cost more than the cheap sync image tests above.
func TestImage_Midjourney_Async(t *testing.T) {
	testutil.RequireEnv(t, "JIEKOU_TEST_MIDJOURNEY")
	client := testutil.Client(t)
	ctx := testutil.Context(t, 30*time.Second)

	submit, err := image.New(client).MidjourneyText2Image(ctx, &image.MidjourneyText2ImageRequest{
		Text: "A small mug on a desk, photorealistic.",
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("MidjourneyText2Image: %v", err)
	}
	if submit.TaskID == "" {
		t.Fatalf("empty task_id")
	}
	t.Logf("midjourney task_id=%s (caller may poll separately)", submit.TaskID)
}

// TestImage_Sync_RejectsEmptySlug guards the small validation we wrote into
// Service.Sync. It would normally be a unit test, but the package has no
// stand-alone test file; folding it in here keeps everything build-tagged.
func TestImage_Sync_RejectsEmptySlug(t *testing.T) {
	c := testutil.Client(t)
	err := image.New(c).Sync(testutil.Context(t, 5*time.Second), "", map[string]any{}, nil)
	if err == nil {
		t.Fatalf("expected error for empty slug")
	}
}

// Ensure the package compiles even if no env var is set: the unused imports
// guard rail.
var _ = os.Stdin
var _ = errors.New
var _ = jiekou.ErrCodeModelNotFound
