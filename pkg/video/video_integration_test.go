//go:build integration

package video_test

import (
	"errors"
	"testing"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/tasks"
	"github.com/cololi/jiekou-go/internal/testutil"
	"github.com/cololi/jiekou-go/pkg/video"
)

// TestVideo_Slug_Path is a no-network sanity check on Slug.Path.
func TestVideo_Slug_Path(t *testing.T) {
	if got, want := video.SlugWan26T2V.Path(), "/v3/async/wan2.6-t2v"; got != want {
		t.Errorf("Wan26T2V.Path() = %q, want %q", got, want)
	}
}

// TestVideo_Submit_RejectsEmptySlug exercises the local validation in
// Service.Submit.
func TestVideo_Submit_RejectsEmptySlug(t *testing.T) {
	c := testutil.Client(t)
	_, err := video.New(c).Submit(testutil.Context(t, 5*time.Second), "", map[string]any{})
	if err == nil {
		t.Fatalf("expected error for empty slug")
	}
}

// TestVideo_UnifiedCreate_RequiresModel exercises the validation in
// UnifiedCreate.
func TestVideo_UnifiedCreate_RequiresModel(t *testing.T) {
	c := testutil.Client(t)
	_, err := video.New(c).UnifiedCreate(testutil.Context(t, 5*time.Second), &video.UnifiedCreateRequest{})
	if err == nil {
		t.Fatalf("expected error for missing Model")
	}
}

// TestVideo_Wan26_E2E is the one truly expensive test in the suite. Gated
// behind JIEKOU_TEST_VIDEO=1. Submits the cheapest text-to-video slug we
// have, polls via tasks.Wait, and asserts a non-empty video URL.
//
// Budget: ~1–3 minutes of latency, plus whatever Wan 2.6 t2v costs per call.
func TestVideo_Wan26_E2E(t *testing.T) {
	testutil.RequireEnv(t, "JIEKOU_TEST_VIDEO")
	client := testutil.Client(t)
	ctx := testutil.Context(t, 10*time.Minute)

	submit, err := video.New(client).Submit(ctx, video.SlugWan26T2V, map[string]any{
		"prompt":      "A wide shot of a calm beach at sunrise, gentle waves.",
		"duration":    5,
		"resolution":  "720p",
		"aspect_ratio": "16:9",
	})
	if err != nil {
		testutil.SkipIfModelMissing(t, err)
		t.Fatalf("Submit Wan26T2V: %v", err)
	}
	if submit.TaskID == "" {
		t.Fatalf("empty task_id in submit response")
	}
	t.Logf("submitted Wan26T2V task_id=%s", submit.TaskID)

	result, err := tasks.New(client).Wait(ctx, submit.TaskID, &tasks.WaitOptions{
		InitialInterval: 5 * time.Second,
		MaxInterval:     20 * time.Second,
		OnPoll: func(r *jiekou.TaskResult) {
			t.Logf("  poll: status=%s progress=%.0f%%", r.Task.Status, r.Task.ProgressPercent)
		},
	})
	switch {
	case errors.Is(err, jiekou.ErrTaskFailed):
		t.Fatalf("task failed: reason=%q err=%v", result.Task.Reason, err)
	case errors.Is(err, jiekou.ErrTaskTimeout):
		t.Fatalf("polling timed out: %v", err)
	case err != nil:
		t.Fatalf("Wait: %v", err)
	}

	if result.Task.Status != jiekou.TaskStatusSucceeded {
		t.Fatalf("non-terminal status: %s", result.Task.Status)
	}
	if len(result.Videos) == 0 || result.Videos[0].URL == "" {
		t.Fatalf("no video URL in result: %+v", result)
	}
}
