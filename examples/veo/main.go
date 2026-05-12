// Example: async video generation with Veo 3.1, polled to completion.
//
// Usage:
//
//	export JIEKOU_API_KEY="sk-..."
//	go run ./examples/veo
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/tasks"
	"github.com/cololi/jiekou-go/pkg/video"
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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	submit, err := video.New(client).Veo31FastText2Video(ctx, &video.Veo31Text2VideoRequest{
		Prompt:          "A wide cinematic shot of a single sailboat crossing a calm dawn ocean, golden hour, slow camera dolly.",
		AspectRatio:     "16:9",
		DurationSeconds: 6,
		GenerateAudio:   true,
		Resolution:      "720p",
	})
	if err != nil {
		log.Fatalf("submit: %v", err)
	}
	fmt.Printf("submitted task_id=%s\n", submit.TaskID)

	result, err := tasks.New(client).Wait(ctx, submit.TaskID, &tasks.WaitOptions{
		InitialInterval: 5 * time.Second,
		MaxInterval:     20 * time.Second,
		OnPoll: func(r *jiekou.TaskResult) {
			fmt.Printf("  status=%s progress=%.0f%%\n", r.Task.Status, r.Task.ProgressPercent)
		},
	})
	switch {
	case errors.Is(err, jiekou.ErrTaskFailed):
		log.Fatalf("task failed: %v (reason=%q)", err, result.Task.Reason)
	case errors.Is(err, jiekou.ErrTaskTimeout):
		log.Fatalf("task timed out: %v", err)
	case err != nil:
		log.Fatalf("wait: %v", err)
	}

	for i, v := range result.Videos {
		fmt.Printf("video[%d]: url=%s ttl=%s type=%s\n", i, v.URL, v.URLTTL, v.Type)
	}
}
