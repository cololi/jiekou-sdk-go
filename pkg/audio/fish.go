package audio

import "context"

// =====================================================================
// Fish Audio TTS (sync)
// =====================================================================

// FishAudioTTSRequest is the body for fish-audio-txt2speech.
type FishAudioTTSRequest struct {
	Text        string            `json:"text"`
	ReferenceID string            `json:"reference_id,omitempty"`
	ChunkLength *int              `json:"chunk_length,omitempty"`
	Format      string            `json:"format,omitempty"`
	MP3Bitrate  *int              `json:"mp3_bitrate,omitempty"`
	Normalize   *bool             `json:"normalize,omitempty"`
	Latency     string            `json:"latency,omitempty"`
	Prosody     *FishAudioProsody `json:"prosody,omitempty"`
	Temperature *float64          `json:"temperature,omitempty"`
	TopP        *float64          `json:"top_p,omitempty"`
}

// FishAudioProsody tunes Fish Audio prosody.
type FishAudioProsody struct {
	Speed  *float64 `json:"speed,omitempty"`
	Volume *float64 `json:"volume,omitempty"`
}

// FishAudioTTSResponse holds Fish Audio output.
type FishAudioTTSResponse struct {
	Audio    string `json:"audio,omitempty"`
	AudioURL string `json:"audio_url,omitempty"`
	Format   string `json:"format,omitempty"`
}

// FishAudioTxt2Speech is a typed helper for fish-audio-txt2speech.
func (s *Service) FishAudioTxt2Speech(ctx context.Context, req *FishAudioTTSRequest) (*FishAudioTTSResponse, error) {
	out := &FishAudioTTSResponse{}
	if err := s.Sync(ctx, SlugFishAudioTxt2Speech, req, out); err != nil {
		return nil, err
	}
	return out, nil
}
