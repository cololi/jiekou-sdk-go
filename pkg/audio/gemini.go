package audio

import "context"

// =====================================================================
// Gemini 2.5 Flash TTS (sync)
//
// The upstream contract is Vertex AI's generateContent shape, with one
// twist: contents is an *object* (single turn) rather than an array.
// Reference: https://ai.google.dev/api/generate-content
// =====================================================================

// GeminiTTSRequest is the body for gemini-2.5-flash-tts.
type GeminiTTSRequest struct {
	Contents         *GeminiContent          `json:"contents,omitempty"`
	GenerationConfig *GeminiGenerationConfig `json:"generation_config,omitempty"`
}

// GeminiContent is one conversation turn.
type GeminiContent struct {
	Parts *GeminiPart `json:"parts,omitempty"`
	Role  string      `json:"role,omitempty"` // typically "user"
}

// GeminiPart is the input chunk (text-only for TTS).
type GeminiPart struct {
	Text string `json:"text,omitempty"`
}

// GeminiGenerationConfig controls audio synthesis.
type GeminiGenerationConfig struct {
	ResponseModalities []string            `json:"response_modalities,omitempty"` // ["AUDIO"]
	SpeechConfig       *GeminiSpeechConfig `json:"speech_config,omitempty"`
}

// GeminiSpeechConfig configures the voice. LanguageCode is required by the
// upstream schema (BCP-47, case-insensitive).
type GeminiSpeechConfig struct {
	LanguageCode            string                          `json:"language_code,omitempty"`
	VoiceConfig             *GeminiVoiceConfig              `json:"voice_config,omitempty"`
	MultiSpeakerVoiceConfig *GeminiMultiSpeakerVoiceConfig  `json:"multi_speaker_voice_config,omitempty"`
}

// GeminiVoiceConfig selects a prebuilt single-speaker voice.
type GeminiVoiceConfig struct {
	PrebuiltVoiceConfig *GeminiPrebuiltVoiceConfig `json:"prebuilt_voice_config,omitempty"`
}

// GeminiPrebuiltVoiceConfig names a Google prebuilt voice (e.g. "Kore").
type GeminiPrebuiltVoiceConfig struct {
	VoiceName string `json:"voice_name,omitempty"`
}

// GeminiMultiSpeakerVoiceConfig is for two-or-more-speaker synthesis.
type GeminiMultiSpeakerVoiceConfig struct {
	SpeakerVoiceConfigs []GeminiSpeakerVoiceConfig `json:"speaker_voice_configs,omitempty"`
}

// GeminiSpeakerVoiceConfig pairs a named speaker with a prebuilt voice.
type GeminiSpeakerVoiceConfig struct {
	Speaker     string             `json:"speaker"`
	VoiceConfig *GeminiVoiceConfig `json:"voice_config,omitempty"`
}

// GeminiTTSResponse mirrors Vertex AI's generateContent response with the
// audio chunks delivered as base64 inlineData parts.
type GeminiTTSResponse struct {
	Candidates    []GeminiCandidate    `json:"candidates"`
	UsageMetadata *GeminiUsageMetadata `json:"usageMetadata,omitempty"`
	ModelVersion  string               `json:"modelVersion,omitempty"`
}

// GeminiCandidate is one synthesis candidate.
type GeminiCandidate struct {
	Content      GeminiResponseContent `json:"content"`
	FinishReason string                `json:"finishReason,omitempty"`
	Index        int                   `json:"index,omitempty"`
}

// GeminiResponseContent holds the model-side parts.
type GeminiResponseContent struct {
	Parts []GeminiResponsePart `json:"parts"`
	Role  string               `json:"role,omitempty"`
}

// GeminiResponsePart is one element of the model's response. For TTS this
// is typically an InlineData chunk carrying base64 PCM audio.
type GeminiResponsePart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *GeminiInlineData `json:"inlineData,omitempty"`
}

// GeminiInlineData wraps a base64-encoded blob with its MIME type.
type GeminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"` // base64
}

// GeminiUsageMetadata is the token accounting for the call.
type GeminiUsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount,omitempty"`
	CandidatesTokenCount int `json:"candidatesTokenCount,omitempty"`
	TotalTokenCount      int `json:"totalTokenCount,omitempty"`
}

// FirstAudio returns the first InlineData chunk in the first candidate, or
// nil if the response carries no audio. Convenient for the common single-
// candidate, single-speaker case.
func (r *GeminiTTSResponse) FirstAudio() *GeminiInlineData {
	if r == nil {
		return nil
	}
	for _, c := range r.Candidates {
		for i := range c.Content.Parts {
			if c.Content.Parts[i].InlineData != nil {
				return c.Content.Parts[i].InlineData
			}
		}
	}
	return nil
}

// Gemini25FlashTTS is a typed helper for gemini-2.5-flash-tts.
func (s *Service) Gemini25FlashTTS(ctx context.Context, req *GeminiTTSRequest) (*GeminiTTSResponse, error) {
	out := &GeminiTTSResponse{}
	if err := s.Sync(ctx, SlugGemini25FlashTTS, req, out); err != nil {
		return nil, err
	}
	return out, nil
}
