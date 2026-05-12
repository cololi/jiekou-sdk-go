//go:build integration

package audio_test

import (
	"encoding/hex"
	"errors"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/audio"
	"github.com/cololi/jiekou-go/internal/testutil"
)

const audioTimeout = 60 * time.Second

func TestAudio_MinimaxSpeech28HD(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, audioTimeout)

	resp, err := audio.New(client).MinimaxSpeech28HD(ctx, &audio.MinimaxSpeechRequest{
		Text:         "Hi.",
		OutputFormat: "hex",
		VoiceSetting: &audio.MinimaxVoiceSetting{
			VoiceID: "Wise_Woman",
		},
		AudioSetting: &audio.MinimaxAudioSetting{
			Format:     "mp3",
			SampleRate: 32000,
			Bitrate:    128000,
			Channel:    2,
		},
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("MinimaxSpeech28HD: %v", err)
	}
	if resp.Data.Audio == "" && resp.Data.AudioURL == "" {
		t.Fatalf("no audio: status=%d msg=%q", resp.BaseResp.StatusCode, resp.BaseResp.StatusMsg)
	}
	if resp.Data.Audio != "" {
		// Should decode as hex bytes.
		if _, err := hex.DecodeString(resp.Data.Audio); err != nil {
			t.Fatalf("audio not valid hex: %v", err)
		}
	}
}

func TestAudio_ElevenLabsTTSMultilingualV2(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, audioTimeout)

	resp, err := audio.New(client).ElevenLabsTTSMultilingualV2(ctx, &audio.ElevenLabsTTSRequest{
		Text:    "Hi.",
		VoiceID: "21m00Tcm4TlvDq8ikWAM", // ElevenLabs default "Rachel"
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		// VoiceID may not be authorised on this account — skip rather than fail.
		var apiErr *jiekou.APIError
		if errors.As(err, &apiErr) && (apiErr.StatusCode == 400 || apiErr.StatusCode == 403) {
			t.Skipf("ElevenLabs not available on this account: %v", apiErr)
		}
		t.Fatalf("ElevenLabsTTSMultilingualV2: %v", err)
	}
	if len(resp.Audio) == 0 {
		t.Fatalf("no audio bytes returned (format=%q)", resp.Format)
	}
	// MP3 stream starts with either an ID3 tag or a 0xFF frame sync.
	if b := resp.Audio; !(len(b) >= 3 && (string(b[:3]) == "ID3" || b[0] == 0xFF)) {
		t.Fatalf("audio doesn't look like MP3: %x...", b[:min(8, len(b))])
	}
}

func TestAudio_GLMTTS(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, audioTimeout)

	resp, err := audio.New(client).GLMTTS(ctx, &audio.GLMTTSRequest{
		Input: "Hi.",
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("GLMTTS: %v", err)
	}
	if len(resp.Audio) == 0 {
		t.Fatalf("no audio bytes returned (format=%q)", resp.Format)
	}
}

func TestAudio_FishAudioTxt2Speech(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, audioTimeout)

	resp, err := audio.New(client).FishAudioTxt2Speech(ctx, &audio.FishAudioTTSRequest{
		Text: "Hi.",
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("FishAudioTxt2Speech: %v", err)
	}
	if resp.Audio == "" && resp.AudioURL == "" {
		t.Fatalf("no audio in response: %+v", resp)
	}
}

func TestAudio_Gemini25FlashTTS(t *testing.T) {
	client := testutil.Client(t)
	ctx := testutil.Context(t, audioTimeout)

	resp, err := audio.New(client).Gemini25FlashTTS(ctx, &audio.GeminiTTSRequest{
		Contents: &audio.GeminiContent{
			Role:  "user",
			Parts: &audio.GeminiPart{Text: "Hello."},
		},
		GenerationConfig: &audio.GeminiGenerationConfig{
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &audio.GeminiSpeechConfig{
				LanguageCode: "en-US",
				VoiceConfig: &audio.GeminiVoiceConfig{
					PrebuiltVoiceConfig: &audio.GeminiPrebuiltVoiceConfig{
						VoiceName: "Kore",
					},
				},
			},
		},
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("Gemini25FlashTTS: %v", err)
	}
	audioChunk := resp.FirstAudio()
	if audioChunk == nil {
		t.Fatalf("no inline audio data in response: %+v", resp)
	}
	if audioChunk.Data == "" {
		t.Fatalf("inlineData.data empty (mime=%q)", audioChunk.MimeType)
	}
	if audioChunk.MimeType == "" {
		t.Fatalf("inlineData.mimeType empty")
	}
}

// TestAudio_Slug_PathRouting exercises the sync/async slug metadata.
func TestAudio_Slug_PathRouting(t *testing.T) {
	if audio.SlugMinimaxSpeech28HD.IsAsync() {
		t.Errorf("MinimaxSpeech28HD should be sync")
	}
	if got, want := audio.SlugMinimaxSpeech28HD.Path(), "/v3/minimax-speech-2.8-hd"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if !audio.SlugMinimaxVoiceCloning.IsAsync() {
		t.Errorf("MinimaxVoiceCloning should be async")
	}
	if got, want := audio.SlugMinimaxVoiceCloning.Path(), "/v3/async/minimax-voice-cloning"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

// TestAudio_Sync_RejectsAsyncSlug verifies the misuse guard from service.go.
func TestAudio_Sync_RejectsAsyncSlug(t *testing.T) {
	c := testutil.Client(t)
	err := audio.New(c).Sync(testutil.Context(t, 5*time.Second),
		audio.SlugMinimaxVoiceCloning, map[string]any{}, nil)
	if err == nil {
		t.Fatalf("expected error for async slug")
	}
	var apiErr *jiekou.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != jiekou.ErrCodeInvalidRequestBody {
		t.Errorf("Code: %q want %q", apiErr.Code, jiekou.ErrCodeInvalidRequestBody)
	}
}

// TestAudio_Async_RejectsSyncSlug verifies the symmetric misuse guard.
func TestAudio_Async_RejectsSyncSlug(t *testing.T) {
	c := testutil.Client(t)
	_, err := audio.New(c).Async(testutil.Context(t, 5*time.Second),
		audio.SlugMinimaxSpeech28HD, map[string]any{})
	if err == nil {
		t.Fatalf("expected error for sync slug")
	}
	var apiErr *jiekou.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != jiekou.ErrCodeInvalidRequestBody {
		t.Errorf("Code: %q want %q", apiErr.Code, jiekou.ErrCodeInvalidRequestBody)
	}
}
