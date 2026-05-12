package audio

// Slug identifies a specific audio model endpoint.
type Slug string

// Path returns the absolute API path for a slug, choosing sync or async
// routing based on the slug's IsAsync result.
func (s Slug) Path() string {
	if s.IsAsync() {
		return "/v3/async/" + string(s)
	}
	return "/v3/" + string(s)
}

// IsAsync reports whether the endpoint returns a task_id and must be polled.
func (s Slug) IsAsync() bool {
	_, ok := asyncSlugs[s]
	return ok
}

// MiniMax Speech (TTS) - both sync and async variants.
const (
	SlugMinimaxSpeech02HD                Slug = "minimax-speech-02-hd"
	SlugMinimaxSpeech02HDAsync           Slug = "minimax-speech-02-hd-async"
	SlugMinimaxSpeech02Turbo             Slug = "minimax-speech-02-turbo"
	SlugMinimaxSpeech02TurboAsync        Slug = "minimax-speech-02-turbo-async"
	SlugMinimaxSpeech25HDPreview         Slug = "minimax-speech-2.5-hd-preview"
	SlugMinimaxSpeech25HDPreviewAsync    Slug = "minimax-speech-2.5-hd-preview-async"
	SlugMinimaxSpeech25TurboPreview      Slug = "minimax-speech-2.5-turbo-preview"
	SlugMinimaxSpeech25TurboPreviewAsync Slug = "minimax-speech-2.5-turbo-preview-async"
	SlugMinimaxSpeech26HD                Slug = "minimax-speech-2.6-hd"
	SlugMinimaxSpeech26HDAsync           Slug = "minimax-speech-2.6-hd-async"
	SlugMinimaxSpeech26Turbo             Slug = "minimax-speech-2.6-turbo"
	SlugMinimaxSpeech26TurboAsync        Slug = "minimax-speech-2.6-turbo-async"
	SlugMinimaxSpeech28HD                Slug = "minimax-speech-2.8-hd"
	SlugMinimaxSpeech28HDAsync           Slug = "minimax-speech-2.8-hd-async"
	SlugMinimaxSpeech28Turbo             Slug = "minimax-speech-2.8-turbo"
	SlugMinimaxSpeech28TurboAsync        Slug = "minimax-speech-2.8-turbo-async"
)

// MiniMax voice cloning, music, and lyrics.
const (
	SlugMinimaxVoiceCloning Slug = "minimax-voice-cloning"
	SlugMinimaxMusic        Slug = "minimax-music"
	SlugMinimaxMusicLyrics  Slug = "minimax-music-lyrics"
	SlugMinimaxVoiceDesign  Slug = "minimax-voice-design"
)

// ElevenLabs.
const (
	SlugElevenLabsScribeV1          Slug = "elevenlabs-scribe-v1"
	SlugElevenLabsScribeV2          Slug = "elevenlabs-scribe-v2"
	SlugElevenLabsTTSFlashV2        Slug = "elevenlabs-tts-flash-v2"
	SlugElevenLabsTTSFlashV25       Slug = "elevenlabs-tts-flash-v2.5"
	SlugElevenLabsTTSMultilingualV2 Slug = "elevenlabs-tts-multilingual-v2"
	SlugElevenLabsTTSTurboV2        Slug = "elevenlabs-tts-turbo-v2"
	SlugElevenLabsTTSTurboV25       Slug = "elevenlabs-tts-turbo-v2.5"
	SlugElevenLabsTTSV3             Slug = "elevenlabs-tts-v3"
	SlugElevenLabsVoiceClone        Slug = "elevenlabs-voice-clone"
)

// GLM (Zhipu).
const (
	SlugGLMTTS           Slug = "glm-tts"
	SlugGLMASR           Slug = "glm-asr"
	SlugGLMTTSVoiceClone Slug = "glm-tts-voice-clone"
)

// Fish Audio.
const (
	SlugFishAudioTxt2Speech   Slug = "fish-audio-txt2speech"
	SlugFishAudioVoiceCloning Slug = "fish-audio-voice-cloning"
)

// Google Gemini.
const (
	SlugGemini25FlashTTS Slug = "gemini-2.5-flash-tts"
)

// asyncSlugs lists every audio Slug that is delivered through the
// /v3/async/{slug} channel. Membership is also surfaced via Slug.IsAsync.
var asyncSlugs = map[Slug]struct{}{
	SlugMinimaxSpeech02HDAsync:           {},
	SlugMinimaxSpeech02TurboAsync:        {},
	SlugMinimaxSpeech25HDPreviewAsync:    {},
	SlugMinimaxSpeech25TurboPreviewAsync: {},
	SlugMinimaxSpeech26HDAsync:           {},
	SlugMinimaxSpeech26TurboAsync:        {},
	SlugMinimaxSpeech28HDAsync:           {},
	SlugMinimaxSpeech28TurboAsync:        {},
	SlugMinimaxVoiceCloning:              {},
	SlugMinimaxMusic:                     {},
	SlugMinimaxMusicLyrics:               {},
	SlugMinimaxVoiceDesign:               {},
	SlugElevenLabsVoiceClone:             {},
	SlugGLMTTSVoiceClone:                 {},
	SlugFishAudioVoiceCloning:            {},
}
