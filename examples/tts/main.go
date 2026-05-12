// Example: synchronous text-to-speech with MiniMax Speech 2.8 HD.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/tts
package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/audio"
)

func main() {
	apiKey := os.Getenv("JIEKOU_API_KEY")
	if apiKey == "" {
		log.Fatal("JIEKOU_API_KEY is required")
	}

	client, err := jiekou.New(jiekou.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("client init: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := audio.New(client).MinimaxSpeech28HD(ctx, &audio.MinimaxSpeechRequest{
		Text:         "Hello from JieKou. This audio was synthesised through the Go SDK.",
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
		log.Fatalf("tts: %v", err)
	}

	if resp.Data.Audio == "" {
		log.Fatalf("empty audio (status_msg=%s)", resp.BaseResp.StatusMsg)
	}

	raw, err := hex.DecodeString(resp.Data.Audio)
	if err != nil {
		log.Fatalf("decode hex audio: %v", err)
	}

	const out = "tts.mp3"
	if err := os.WriteFile(out, raw, 0o644); err != nil {
		log.Fatalf("write %s: %v", out, err)
	}
	fmt.Printf("wrote %s (%d bytes, %d chars)\n", out, len(raw), resp.ExtraInfo.UsageCharacters)
}
