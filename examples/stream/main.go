// Example: streaming chat completion via Server-Sent Events.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/stream
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/llm"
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

	stream, err := llm.New(client).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{
		Model:  "gpt-4o-mini",
		Stream: true,
		Messages: []llm.Message{
			{Role: llm.RoleUser, Content: llm.NewTextContent("Count slowly from 1 to 5, one number per line.")},
		},
	})
	if err != nil {
		log.Fatalf("stream open: %v", err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatalf("stream recv: %v", err)
		}
		if len(chunk.Choices) > 0 {
			fmt.Print(chunk.Choices[0].Delta.Content)
		}
	}
	fmt.Println()
}
