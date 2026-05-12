package audio

import "context"

// =====================================================================
// GLM TTS / ASR (sync)
// =====================================================================

// GLMTTSRequest is the body for glm-tts.
type GLMTTSRequest struct {
	Model          string   `json:"model,omitempty"`
	Input          string   `json:"input"`
	Voice          string   `json:"voice,omitempty"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
	Stream         *bool    `json:"stream,omitempty"`
	UserID         string   `json:"user_id,omitempty"`
}

// GLMTTSResponse holds the synthesised audio for glm-tts.
//
// The platform serves this endpoint as audio/pcm with the raw PCM stream as
// the response body — there is no JSON wrapper. Format is the upstream
// Content-Type suffix ("pcm" by default); callers wrap the PCM in a WAV
// container or play it through a PCM-aware backend.
type GLMTTSResponse struct {
	Audio  []byte
	Format string
}

// GLMTTS is a typed helper for glm-tts.
func (s *Service) GLMTTS(ctx context.Context, req *GLMTTSRequest) (*GLMTTSResponse, error) {
	var raw []byte
	if err := s.Sync(ctx, SlugGLMTTS, req, &raw); err != nil {
		return nil, err
	}
	return &GLMTTSResponse{Audio: raw, Format: "pcm"}, nil
}

// GLMASRRequest is the body for glm-asr (speech-to-text).
type GLMASRRequest struct {
	Model          string   `json:"model,omitempty"`
	File           string   `json:"file,omitempty"` // base64 or URL
	FileURL        string   `json:"file_url,omitempty"`
	Stream         *bool    `json:"stream,omitempty"`
	UserID         string   `json:"user_id,omitempty"`
	Language       string   `json:"language,omitempty"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Temperature    *float64 `json:"temperature,omitempty"`
}

// GLMASRResponse holds the recognised transcript for glm-asr.
type GLMASRResponse struct {
	Text     string          `json:"text"`
	Language string          `json:"language,omitempty"`
	Duration float64         `json:"duration,omitempty"`
	Segments []GLMASRSegment `json:"segments,omitempty"`
}

// GLMASRSegment is a single timestamped chunk of recognised speech.
type GLMASRSegment struct {
	ID    int     `json:"id"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// GLMASR is a typed helper for glm-asr.
func (s *Service) GLMASR(ctx context.Context, req *GLMASRRequest) (*GLMASRResponse, error) {
	out := &GLMASRResponse{}
	if err := s.Sync(ctx, SlugGLMASR, req, out); err != nil {
		return nil, err
	}
	return out, nil
}
