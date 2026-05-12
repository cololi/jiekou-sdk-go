package audio

import "context"

// =====================================================================
// ElevenLabs TTS (sync)
// =====================================================================

// ElevenLabsTTSRequest is the body for ElevenLabs text-to-speech endpoints.
type ElevenLabsTTSRequest struct {
	Text                   string                   `json:"text"`
	VoiceID                string                   `json:"voice_id"`
	ModelID                string                   `json:"model_id,omitempty"`
	OutputFormat           string                   `json:"output_format,omitempty"`
	LanguageCode           string                   `json:"language_code,omitempty"`
	VoiceSettings          *ElevenLabsVoiceSettings `json:"voice_settings,omitempty"`
	Seed                   *int                     `json:"seed,omitempty"`
	PreviousText           string                   `json:"previous_text,omitempty"`
	NextText               string                   `json:"next_text,omitempty"`
	ApplyTextNormalization string                   `json:"apply_text_normalization,omitempty"`
}

// ElevenLabsVoiceSettings tunes ElevenLabs voice expressiveness.
type ElevenLabsVoiceSettings struct {
	Stability       *float64 `json:"stability,omitempty"`
	SimilarityBoost *float64 `json:"similarity_boost,omitempty"`
	Style           *float64 `json:"style,omitempty"`
	UseSpeakerBoost *bool    `json:"use_speaker_boost,omitempty"`
	Speed           *float64 `json:"speed,omitempty"`
}

// ElevenLabsTTSResponse holds the synthesised audio.
//
// The platform serves these endpoints as audio/mpeg with the raw MP3 stream
// as the response body — there is no JSON wrapper. The SDK captures the
// bytes verbatim into Audio. Format is fixed to "mp3" unless the upstream
// changes Content-Type.
type ElevenLabsTTSResponse struct {
	Audio  []byte
	Format string
}

// ElevenLabsTTSMultilingualV2 is a typed helper for elevenlabs-tts-multilingual-v2.
func (s *Service) ElevenLabsTTSMultilingualV2(ctx context.Context, req *ElevenLabsTTSRequest) (*ElevenLabsTTSResponse, error) {
	return s.elevenLabsTTS(ctx, SlugElevenLabsTTSMultilingualV2, req)
}

// ElevenLabsTTSV3 is a typed helper for elevenlabs-tts-v3.
func (s *Service) ElevenLabsTTSV3(ctx context.Context, req *ElevenLabsTTSRequest) (*ElevenLabsTTSResponse, error) {
	return s.elevenLabsTTS(ctx, SlugElevenLabsTTSV3, req)
}

func (s *Service) elevenLabsTTS(ctx context.Context, slug Slug, req *ElevenLabsTTSRequest) (*ElevenLabsTTSResponse, error) {
	var raw []byte
	if err := s.Sync(ctx, slug, req, &raw); err != nil {
		return nil, err
	}
	return &ElevenLabsTTSResponse{Audio: raw, Format: "mp3"}, nil
}
