package audio

import "context"

// =====================================================================
// MiniMax Speech 2.x (sync TTS)
// =====================================================================

// MinimaxVoiceModify applies non-destructive pitch / timbre / intensity tweaks
// on top of the base voice.
type MinimaxVoiceModify struct {
	Pitch        *int   `json:"pitch,omitempty"`     // -12..12
	Timbre       *int   `json:"timbre,omitempty"`    // -12..12
	Intensity    *int   `json:"intensity,omitempty"` // -100..100
	SoundEffects string `json:"sound_effects,omitempty"`
}

// MinimaxAudioSetting controls the encoded audio container.
type MinimaxAudioSetting struct {
	Format     string `json:"format,omitempty"`  // mp3, pcm, flac, wav
	Bitrate    int    `json:"bitrate,omitempty"` // 32000..256000
	Channel    int    `json:"channel,omitempty"` // 1 or 2
	ForceCBR   *bool  `json:"force_cbr,omitempty"`
	SampleRate int    `json:"sample_rate,omitempty"` // 8000..44100
}

// MinimaxVoiceSetting controls voice selection and prosody.
type MinimaxVoiceSetting struct {
	Vol               *float64 `json:"vol,omitempty"`
	Pitch             *int     `json:"pitch,omitempty"`
	Speed             *float64 `json:"speed,omitempty"`
	Emotion           string   `json:"emotion,omitempty"`
	VoiceID           string   `json:"voice_id,omitempty"`
	LatexRead         *bool    `json:"latex_read,omitempty"`
	TextNormalization *bool    `json:"text_normalization,omitempty"`
}

// MinimaxStreamOptions toggles streaming-specific behaviour.
type MinimaxStreamOptions struct {
	ExcludeAggregatedAudio *bool `json:"exclude_aggregated_audio,omitempty"`
}

// MinimaxTimberWeight blends multiple voice IDs.
type MinimaxTimberWeight struct {
	VoiceID string `json:"voice_id"`
	Weight  int    `json:"weight"`
}

// MinimaxPronunciationDict overrides pronunciation for specific tokens.
type MinimaxPronunciationDict struct {
	Tone []string `json:"tone,omitempty"`
}

// MinimaxSpeechRequest is the body for minimax-speech-2.x sync and async TTS.
type MinimaxSpeechRequest struct {
	Text              string                    `json:"text"`
	Stream            *bool                     `json:"stream,omitempty"`
	VoiceModify       *MinimaxVoiceModify       `json:"voice_modify,omitempty"`
	AudioSetting      *MinimaxAudioSetting      `json:"audio_setting,omitempty"`
	OutputFormat      string                    `json:"output_format,omitempty"` // hex, url
	VoiceSetting      *MinimaxVoiceSetting      `json:"voice_setting,omitempty"`
	AIGCWatermark     *bool                     `json:"aigc_watermark,omitempty"`
	LanguageBoost     string                    `json:"language_boost,omitempty"`
	StreamOptions     *MinimaxStreamOptions     `json:"stream_options,omitempty"`
	TimberWeights     []MinimaxTimberWeight     `json:"timber_weights,omitempty"`
	SubtitleEnable    *bool                     `json:"subtitle_enable,omitempty"`
	ContinuousSound   *bool                     `json:"continuous_sound,omitempty"`
	PronunciationDict *MinimaxPronunciationDict `json:"pronunciation_dict,omitempty"`
}

// MinimaxBaseResp is the standard MiniMax status envelope.
type MinimaxBaseResp struct {
	StatusCode int    `json:"status_code"`
	StatusMsg  string `json:"status_msg"`
}

// MinimaxAudioData carries the synthesised audio payload. When OutputFormat
// is "hex" the audio is in Audio; when "url" it is in AudioURL. Any subtitle
// file URL goes into SubtitleFile.
type MinimaxAudioData struct {
	Audio        string `json:"audio,omitempty"`
	AudioURL     string `json:"audio_url,omitempty"`
	SubtitleFile string `json:"subtitle_file,omitempty"`
	Status       int    `json:"status,omitempty"`
	CKID         string `json:"ck_id,omitempty"`
}

// MinimaxExtraInfo reports usage stats for a synthesis call.
type MinimaxExtraInfo struct {
	AudioLength        int     `json:"audio_length,omitempty"`
	AudioSampleRate    int     `json:"audio_sample_rate,omitempty"`
	AudioSize          int     `json:"audio_size,omitempty"`
	Bitrate            int     `json:"bitrate,omitempty"`
	WordCount          int     `json:"word_count,omitempty"`
	InvisibleCharRatio float64 `json:"invisible_character_ratio,omitempty"`
	UsageCharacters    int     `json:"usage_characters,omitempty"`
}

// MinimaxSpeechResponse is the sync response for minimax-speech-2.x.
type MinimaxSpeechResponse struct {
	Data      MinimaxAudioData `json:"data"`
	TraceID   string           `json:"trace_id,omitempty"`
	BaseResp  MinimaxBaseResp  `json:"base_resp"`
	ExtraInfo MinimaxExtraInfo `json:"extra_info,omitempty"`
}

// MinimaxSpeech28HD is a typed helper for minimax-speech-2.8-hd (sync).
func (s *Service) MinimaxSpeech28HD(ctx context.Context, req *MinimaxSpeechRequest) (*MinimaxSpeechResponse, error) {
	out := &MinimaxSpeechResponse{}
	if err := s.Sync(ctx, SlugMinimaxSpeech28HD, req, out); err != nil {
		return nil, err
	}
	return out, nil
}

// MinimaxSpeech28HDAsync is a typed helper for the async variant.
func (s *Service) MinimaxSpeech28HDAsync(ctx context.Context, req *MinimaxSpeechRequest) (string, error) {
	resp, err := s.Async(ctx, SlugMinimaxSpeech28HDAsync, req)
	if err != nil {
		return "", err
	}
	return resp.TaskID, nil
}

// MinimaxSpeech28Turbo is a typed helper for minimax-speech-2.8-turbo (sync).
func (s *Service) MinimaxSpeech28Turbo(ctx context.Context, req *MinimaxSpeechRequest) (*MinimaxSpeechResponse, error) {
	out := &MinimaxSpeechResponse{}
	if err := s.Sync(ctx, SlugMinimaxSpeech28Turbo, req, out); err != nil {
		return nil, err
	}
	return out, nil
}

// MinimaxSpeech26HD is a typed helper for minimax-speech-2.6-hd.
func (s *Service) MinimaxSpeech26HD(ctx context.Context, req *MinimaxSpeechRequest) (*MinimaxSpeechResponse, error) {
	out := &MinimaxSpeechResponse{}
	if err := s.Sync(ctx, SlugMinimaxSpeech26HD, req, out); err != nil {
		return nil, err
	}
	return out, nil
}

// =====================================================================
// MiniMax voice cloning (async)
// =====================================================================

// MinimaxVoiceCloningRequest registers a custom voice from a sample file URL.
type MinimaxVoiceCloningRequest struct {
	FileID                  string   `json:"file_id,omitempty"`
	VoiceID                 string   `json:"voice_id"`
	NeedNoiseReduction      *bool    `json:"need_noise_reduction,omitempty"`
	Text                    string   `json:"text,omitempty"`
	ModelName               string   `json:"model_name,omitempty"`
	Accuracy                *float64 `json:"accuracy,omitempty"`
	NeedVolumeNormalization *bool    `json:"need_volume_normalization,omitempty"`
	AIGCWatermark           *bool    `json:"aigc_watermark,omitempty"`
	URL                     string   `json:"url,omitempty"`
}

// MinimaxVoiceCloning submits a voice cloning task. Poll the task_id via the
// tasks package.
func (s *Service) MinimaxVoiceCloning(ctx context.Context, req *MinimaxVoiceCloningRequest) (string, error) {
	resp, err := s.Async(ctx, SlugMinimaxVoiceCloning, req)
	if err != nil {
		return "", err
	}
	return resp.TaskID, nil
}

// =====================================================================
// MiniMax music (async)
// =====================================================================

// MinimaxMusicRequest generates a music track from lyrics + style description.
type MinimaxMusicRequest struct {
	Lyrics            string               `json:"lyrics,omitempty"`
	Prompt            string               `json:"prompt,omitempty"`
	RefVoiceID        string               `json:"ref_voice_id,omitempty"`
	RefInstrumentalID string               `json:"ref_instrumental_id,omitempty"`
	AudioSetting      *MinimaxAudioSetting `json:"audio_setting,omitempty"`
	AIGCWatermark     *bool                `json:"aigc_watermark,omitempty"`
	OutputFormat      string               `json:"output_format,omitempty"`
}

// MinimaxMusic submits a music generation task.
func (s *Service) MinimaxMusic(ctx context.Context, req *MinimaxMusicRequest) (string, error) {
	resp, err := s.Async(ctx, SlugMinimaxMusic, req)
	if err != nil {
		return "", err
	}
	return resp.TaskID, nil
}
