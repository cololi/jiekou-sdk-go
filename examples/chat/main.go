// Example: non-streaming chat completion via the OpenAI-compatible LLM endpoint.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/chat
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := llm.New(client).ChatCompletion(ctx, &llm.ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: llm.NewTextContent("You are a concise assistant.")},
			{Role: llm.RoleUser, Content: llm.NewTextContent("Give me one sentence on the Riemann hypothesis.")},
		},
	})
	if err != nil {
		log.Fatalf("chat: %v", err)
	}

	fmt.Println(resp.FirstText())
	fmt.Printf("\nusage: prompt=%d completion=%d total=%d\n",
		resp.Usage.PromptTokens, resp.Usage.CompletionTokens, resp.Usage.TotalTokens)
}
