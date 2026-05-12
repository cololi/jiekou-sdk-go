// Example: synchronous image generation with Seedream 4.5.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/seedream
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/image"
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	resp, err := image.New(client).Seedream45(ctx, &image.Seedream45Request{
		Prompt: "A serene Japanese garden in early spring, cherry blossoms drifting onto a stone path, soft morning light, photorealistic.",
		Size:   "2048x2048",
	})
	if err != nil {
		log.Fatalf("seedream: %v", err)
	}

	for i, img := range resp.Images {
		url := img.URL
		if url == "" {
			url = img.URLAlt
		}
		fmt.Printf("image[%d]: url=%s b64_len=%d\n", i, url, len(img.B64))
	}
}
