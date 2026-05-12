package video

import (
	"context"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// ----- Veo 3.1 ---------------------------------------------------------

// Veo31Text2VideoRequest is the body for POST /v3/async/veo-3.1-generate-text2video.
//
// Reference: https://docs.jiekou.ai/docs/models/reference-veo-3.1-generate-text2video
type Veo31Text2VideoRequest struct {
	// Required. Text prompt describing the video.
	Prompt string `json:"prompt"`

	// "16:9" (default) or "9:16".
	AspectRatio string `json:"aspect_ratio,omitempty"`

	// Duration in seconds. Allowed: 4, 6, 8. Default 8.
	DurationSeconds int `json:"duration_seconds,omitempty"`

	// Whether to use Gemini to enhance the prompt. Only true is supported.
	EnhancePrompt *bool `json:"enhance_prompt,omitempty"`

	// Required. Whether to generate audio.
	GenerateAudio bool `json:"generate_audio"`

	// Optional negative prompt.
	NegativePrompt string `json:"negative_prompt,omitempty"`

	// Person generation policy: allow_adult (default), dont_allow, allow_all.
	PersonGeneration string `json:"person_generation,omitempty"`

	// Resolution: "720p" (default) or "1080p".
	Resolution string `json:"resolution,omitempty"`

	// Number of videos to generate (1-4).
	SampleCount int `json:"sample_count,omitempty"`

	// Random seed (0..4294967295) for reproducibility.
	Seed *uint32 `json:"seed,omitempty"`
}

// Veo31Text2Video calls POST /v3/async/veo-3.1-generate-text2video.
func (s *Service) Veo31Text2Video(ctx context.Context, req *Veo31Text2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugVeo31Text2Video, req)
}

// Veo31FastText2Video calls POST /v3/async/veo-3.1-fast-generate-text2video.
func (s *Service) Veo31FastText2Video(ctx context.Context, req *Veo31Text2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugVeo31FastText2Video, req)
}

// Veo31Img2VideoRequest is the body for image-to-video Veo endpoints.
type Veo31Img2VideoRequest struct {
	Prompt           string  `json:"prompt"`
	Image            string  `json:"image"` // URL or base64
	AspectRatio      string  `json:"aspect_ratio,omitempty"`
	DurationSeconds  int     `json:"duration_seconds,omitempty"`
	EnhancePrompt    *bool   `json:"enhance_prompt,omitempty"`
	GenerateAudio    bool    `json:"generate_audio"`
	NegativePrompt   string  `json:"negative_prompt,omitempty"`
	PersonGeneration string  `json:"person_generation,omitempty"`
	Resolution       string  `json:"resolution,omitempty"`
	SampleCount      int     `json:"sample_count,omitempty"`
	Seed             *uint32 `json:"seed,omitempty"`
}

// Veo31Img2Video calls POST /v3/async/veo-3.1-generate-img2video.
func (s *Service) Veo31Img2Video(ctx context.Context, req *Veo31Img2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugVeo31Img2Video, req)
}

// Veo31FastImg2Video calls POST /v3/async/veo-3.1-fast-generate-img2video.
func (s *Service) Veo31FastImg2Video(ctx context.Context, req *Veo31Img2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugVeo31FastImg2Video, req)
}

// ----- Kling V3.0 ------------------------------------------------------

// KlingT2VRequest is a generic body for Kling text-to-video endpoints.
//
// Different Kling tiers (Standard, Pro, 4K, Turbo, o1, V2.1, V2.6) accept
// slightly different parameter sets; consult the per-endpoint docs.
type KlingT2VRequest struct {
	Prompt         string  `json:"prompt"`
	NegativePrompt string  `json:"negative_prompt,omitempty"`
	Duration       int     `json:"duration,omitempty"` // seconds
	AspectRatio    string  `json:"aspect_ratio,omitempty"`
	CFGScale       float64 `json:"cfg_scale,omitempty"`
	Seed           *int64  `json:"seed,omitempty"`
}

// KlingI2VRequest is a generic body for Kling image-to-video endpoints.
type KlingI2VRequest struct {
	Image          string  `json:"image"`
	ImageTail      string  `json:"image_tail,omitempty"`
	Prompt         string  `json:"prompt,omitempty"`
	NegativePrompt string  `json:"negative_prompt,omitempty"`
	Duration       int     `json:"duration,omitempty"`
	CFGScale       float64 `json:"cfg_scale,omitempty"`
	Seed           *int64  `json:"seed,omitempty"`
}

// KlingV30StdT2V calls POST /v3/async/kling-v3.0-std-t2v.
func (s *Service) KlingV30StdT2V(ctx context.Context, req *KlingT2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugKlingV30StdT2V, req)
}

// KlingV30StdI2V calls POST /v3/async/kling-v3.0-std-i2v.
func (s *Service) KlingV30StdI2V(ctx context.Context, req *KlingI2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugKlingV30StdI2V, req)
}

// KlingV30ProT2V calls POST /v3/async/kling-v3.0-pro-t2v.
func (s *Service) KlingV30ProT2V(ctx context.Context, req *KlingT2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugKlingV30ProT2V, req)
}

// KlingV30ProI2V calls POST /v3/async/kling-v3.0-pro-i2v.
func (s *Service) KlingV30ProI2V(ctx context.Context, req *KlingI2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugKlingV30ProI2V, req)
}

// ----- Wan 2.7 ---------------------------------------------------------

// WanT2VRequest is a generic body for Wan text-to-video endpoints.
type WanT2VRequest struct {
	Prompt         string `json:"prompt"`
	NegativePrompt string `json:"negative_prompt,omitempty"`
	Duration       int    `json:"duration,omitempty"`
	AspectRatio    string `json:"aspect_ratio,omitempty"`
	Resolution     string `json:"resolution,omitempty"`
	Seed           *int64 `json:"seed,omitempty"`
}

// WanI2VRequest is a generic body for Wan image-to-video endpoints.
type WanI2VRequest struct {
	Image          string `json:"image"`
	Prompt         string `json:"prompt,omitempty"`
	NegativePrompt string `json:"negative_prompt,omitempty"`
	Duration       int    `json:"duration,omitempty"`
	Resolution     string `json:"resolution,omitempty"`
	Seed           *int64 `json:"seed,omitempty"`
}

// Wan27T2V calls POST /v3/async/wan2.7-t2v.
func (s *Service) Wan27T2V(ctx context.Context, req *WanT2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugWan27T2V, req)
}

// Wan27I2V calls POST /v3/async/wan2.7-i2v.
func (s *Service) Wan27I2V(ctx context.Context, req *WanI2VRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugWan27I2V, req)
}

// ----- OpenAI Sora 2 ---------------------------------------------------

// Sora2Text2VideoRequest is the body for POST /v3/async/sora-2-text2video.
type Sora2Text2VideoRequest struct {
	Prompt      string `json:"prompt"`
	AspectRatio string `json:"aspect_ratio,omitempty"`
	Duration    int    `json:"duration,omitempty"` // seconds
	Resolution  string `json:"resolution,omitempty"`
	Seed        *int64 `json:"seed,omitempty"`
}

// Sora2Text2Video calls POST /v3/async/sora-2-text2video.
func (s *Service) Sora2Text2Video(ctx context.Context, req *Sora2Text2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugSora2Text2Video, req)
}

// Sora2Img2VideoRequest is the body for POST /v3/async/sora-2-img2video.
type Sora2Img2VideoRequest struct {
	Prompt      string `json:"prompt,omitempty"`
	Image       string `json:"image"`
	AspectRatio string `json:"aspect_ratio,omitempty"`
	Duration    int    `json:"duration,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
	Seed        *int64 `json:"seed,omitempty"`
}

// Sora2Img2Video calls POST /v3/async/sora-2-img2video.
func (s *Service) Sora2Img2Video(ctx context.Context, req *Sora2Img2VideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugSora2Img2Video, req)
}

// ----- MiniMax Video / Hailuo ------------------------------------------

// MinimaxVideoRequest is a generic body for MiniMax video endpoints.
type MinimaxVideoRequest struct {
	Model           string `json:"model,omitempty"`
	Prompt          string `json:"prompt"`
	FirstFrameImage string `json:"first_frame_image,omitempty"`
	Duration        int    `json:"duration,omitempty"`
	Resolution      string `json:"resolution,omitempty"`
}

// MinimaxVideo01 calls POST /v3/async/minimax-video-01.
func (s *Service) MinimaxVideo01(ctx context.Context, req *MinimaxVideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugMinimaxVideo01, req)
}

// MinimaxHailuo23T2V calls POST /v3/async/minimax-hailuo-2.3-t2v.
func (s *Service) MinimaxHailuo23T2V(ctx context.Context, req *MinimaxVideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugMinimaxHailuo23T2V, req)
}

// MinimaxHailuo23I2V calls POST /v3/async/minimax-hailuo-2.3-i2v.
func (s *Service) MinimaxHailuo23I2V(ctx context.Context, req *MinimaxVideoRequest) (*jiekou.AsyncResponse, error) {
	return s.Submit(ctx, SlugMinimaxHailuo23I2V, req)
}
