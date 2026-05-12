package image

import (
	"context"
	"encoding/json"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// ----- Seedream 4.5 ----------------------------------------------------

// Seedream45Request mirrors the documented body of POST /v3/seedream-4.5.
//
// Reference: https://docs.jiekou.ai/docs/models/reference-seedream-4.5
type Seedream45Request struct {
	// Image dimensions; either a preset ("2K", "4K") or "WxH" pixels.
	// Default "2048x2048". Pixel range [3686400, 16777216].
	Size string `json:"size,omitempty"`

	// Up to 14 reference images as URLs or base64-encoded data.
	Image []string `json:"image,omitempty"`

	// Prompt text (required). Up to 300 Chinese chars or 600 English words.
	Prompt string `json:"prompt"`

	// Watermark toggle. Default true.
	Watermark *bool `json:"watermark,omitempty"`

	// Prompt optimization configuration.
	OptimizePromptOptions *Seedream45OptimizeOptions `json:"optimize_prompt_options,omitempty"`

	// Sequential image (group) generation mode: "auto" or "disabled".
	SequentialImageGeneration string `json:"sequential_image_generation,omitempty"`

	// Sequential image generation options (only honored when above is "auto").
	SequentialImageGenerationOptions *Seedream45SequentialOptions `json:"sequential_image_generation_options,omitempty"`
}

// Seedream45OptimizeOptions configures the prompt-optimization step.
type Seedream45OptimizeOptions struct {
	Mode string `json:"mode,omitempty"` // "standard" (default; only one supported)
}

// Seedream45SequentialOptions tunes group-image generation.
type Seedream45SequentialOptions struct {
	MaxImages int `json:"max_images,omitempty"` // 1-15
}

// Seedream45Response is the response shape of /v3/seedream-4.5.
//
// The platform returns an array of image objects; the schema is loose so
// we model it as ImageOutput which can hold either a URL or base64 data.
type Seedream45Response struct {
	Images []ImageOutput `json:"images,omitempty"`
}

// ImageOutput is a single image entry in a sync response. The platform
// typically returns either an image URL with a TTL, or base64-encoded
// bytes; both shapes are accepted. Some endpoints (e.g. Seedream 4.5)
// flatten the entry to a bare URL string instead of an object —
// UnmarshalJSON below handles both forms transparently.
type ImageOutput struct {
	URL    string `json:"url,omitempty"`
	URLAlt string `json:"image_url,omitempty"` // older field name
	URLTTL int    `json:"url_ttl,omitempty"`
	B64    string `json:"b64_json,omitempty"`
	Type   string `json:"image_type,omitempty"`
	Size   string `json:"size,omitempty"`
}

// UnmarshalJSON accepts both shapes the platform uses:
//
//	"https://...signed-url..."                          (bare URL string)
//	{"url":"https://...","url_ttl":3600, "b64_json":...} (object)
//
// Seedream 4.5 returns the string form; FLUX / GPT-Image / Gemini etc.
// typically return the object form. Without this shim, a bare-string
// response decodes as: "cannot unmarshal string into Go struct field".
func (o *ImageOutput) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*o = ImageOutput{URL: s}
		return nil
	}
	type alias ImageOutput
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*o = ImageOutput(a)
	return nil
}

// Seedream45 calls POST /v3/seedream-4.5.
func (s *Service) Seedream45(ctx context.Context, req *Seedream45Request) (*Seedream45Response, error) {
	var out Seedream45Response
	if err := s.Sync(ctx, SlugSeedream45, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ----- Flux 1 Kontext --------------------------------------------------

// FluxKontextRequest is a generic body shape for the FLUX.1 Kontext
// endpoints (Dev, Pro, Max).
type FluxKontextRequest struct {
	Prompt           string   `json:"prompt"`
	Image            []string `json:"image,omitempty"` // reference images, URL or base64
	AspectRatio      string   `json:"aspect_ratio,omitempty"`
	OutputFormat     string   `json:"output_format,omitempty"` // "jpeg", "png"
	PromptUpsampling *bool    `json:"prompt_upsampling,omitempty"`
	Seed             *int64   `json:"seed,omitempty"`
	SafetyTolerance  *int     `json:"safety_tolerance,omitempty"`
}

// FluxKontextResponse holds the array of generated images.
type FluxKontextResponse struct {
	Images []ImageOutput `json:"images,omitempty"`
}

// FluxKontextDev calls POST /v3/flux-1-kontext-dev.
func (s *Service) FluxKontextDev(ctx context.Context, req *FluxKontextRequest) (*FluxKontextResponse, error) {
	var out FluxKontextResponse
	if err := s.Sync(ctx, SlugFlux1KontextDev, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FluxKontextPro calls POST /v3/flux-1-kontext-pro.
func (s *Service) FluxKontextPro(ctx context.Context, req *FluxKontextRequest) (*FluxKontextResponse, error) {
	var out FluxKontextResponse
	if err := s.Sync(ctx, SlugFlux1KontextPro, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FluxKontextMax calls POST /v3/flux-1-kontext-max.
func (s *Service) FluxKontextMax(ctx context.Context, req *FluxKontextRequest) (*FluxKontextResponse, error) {
	var out FluxKontextResponse
	if err := s.Sync(ctx, SlugFlux1KontextMax, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ----- Midjourney (async) ---------------------------------------------

// MidjourneyText2ImageRequest is the body for POST /v3/async/mj-txt2img.
type MidjourneyText2ImageRequest struct {
	// Free-form prompt. 1-8192 characters.
	Text string `json:"text"`
}

// MidjourneyText2Image calls POST /v3/async/mj-txt2img.
func (s *Service) MidjourneyText2Image(ctx context.Context, req *MidjourneyText2ImageRequest) (*jiekou.AsyncResponse, error) {
	return s.Async(ctx, SlugMidjourneyText2Image, req)
}

// ----- Image utilities (sync) -----------------------------------------

// ImageEraserRequest is the body for POST /v3/image-eraser.
type ImageEraserRequest struct {
	Image string `json:"image"` // URL or base64
	Mask  string `json:"mask"`  // URL or base64 mask
}

// ImageEraserResponse is the response.
type ImageEraserResponse struct {
	Images []ImageOutput `json:"images,omitempty"`
}

// ImageEraser calls POST /v3/image-eraser.
func (s *Service) ImageEraser(ctx context.Context, req *ImageEraserRequest) (*ImageEraserResponse, error) {
	var out ImageEraserResponse
	if err := s.Sync(ctx, SlugImageEraser, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ImageUpscalerRequest is the body for POST /v3/image-upscaler.
type ImageUpscalerRequest struct {
	Image string `json:"image"`
	Scale int    `json:"scale,omitempty"` // 2 or 4
}

// ImageUpscaler calls POST /v3/image-upscaler.
func (s *Service) ImageUpscaler(ctx context.Context, req *ImageUpscalerRequest) (*ImageEraserResponse, error) {
	var out ImageEraserResponse
	if err := s.Sync(ctx, SlugImageUpscaler, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ImageRemoveBackgroundRequest is the body for POST /v3/image-remove-background.
type ImageRemoveBackgroundRequest struct {
	Image string `json:"image"`
}

// ImageRemoveBackground calls POST /v3/image-remove-background.
func (s *Service) ImageRemoveBackground(ctx context.Context, req *ImageRemoveBackgroundRequest) (*ImageEraserResponse, error) {
	var out ImageEraserResponse
	if err := s.Sync(ctx, SlugImageRemoveBackground, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
