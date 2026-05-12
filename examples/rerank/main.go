// Example: rerank a small candidate set with BGE.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/rerank
package main

import (
	"context"
	"fmt"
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

	topN := 3
	resp, err := llm.New(client).Rerank(context.Background(), &llm.RerankRequest{
		Model: "bge-reranker-v2-m3",
		Query: "What is the capital of Japan?",
		Documents: []string{
			"Tokyo is the capital and most populous city of Japan.",
			"Paris is the capital of France.",
			"The Tokyo metropolitan area is the most populous in the world.",
			"Mount Fuji is Japan's highest mountain.",
			"Kyoto was the capital of Japan from 794 to 1868.",
		},
		TopN: &topN,
	})
	if err != nil {
		log.Fatalf("rerank: %v", err)
	}

	fmt.Printf("ID: %s\n", resp.ID)
	for i, r := range resp.Results {
		fmt.Printf("#%d  index=%d  score=%.4f\n", i+1, r.Index, r.RelevanceScore)
	}
}
