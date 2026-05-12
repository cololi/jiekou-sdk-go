package tasks

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
)

// Path is the GET endpoint for fetching async task results.
const Path = "/v3/async/task-result"

// Doer is the minimum interface from the root package the service uses.
type Doer interface {
	Get(ctx context.Context, path string, query url.Values, out any) error
	Post(ctx context.Context, path string, body, out any) error
	PostStream(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error)
}

// Service queries async task state and waits for completion.
//
// All methods are safe for concurrent use.
type Service struct {
	doer Doer
}

// New constructs a Service bound to the given client.
func New(d Doer) *Service { return &Service{doer: d} }

// Get fetches the current state of an async task.
//
// Pass the task_id returned by any async endpoint such as POST
// /v3/async/veo-3.1-generate-text2video.
func (s *Service) Get(ctx context.Context, taskID string) (*jiekou.TaskResult, error) {
	if taskID == "" {
		return nil, errors.New("tasks: taskID is required")
	}
	q := url.Values{"task_id": []string{taskID}}
	var out jiekou.TaskResult
	if err := s.doer.Get(ctx, Path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WaitOptions tunes Service.Wait.
type WaitOptions struct {
	// Initial polling interval. Default 2s.
	InitialInterval time.Duration

	// Maximum polling interval. Default 15s.
	MaxInterval time.Duration

	// Multiplier applied to the interval after each poll. Default 1.5.
	BackoffFactor float64

	// Maximum total wait. Zero means rely solely on ctx.
	Timeout time.Duration

	// OnPoll is invoked for each fetched result. Useful for surfacing
	// progress_percent to a UI. May be nil.
	OnPoll func(*jiekou.TaskResult)
}

func (o *WaitOptions) normalize() WaitOptions {
	out := WaitOptions{}
	if o != nil {
		out = *o
	}
	if out.InitialInterval <= 0 {
		out.InitialInterval = 2 * time.Second
	}
	if out.MaxInterval <= 0 {
		out.MaxInterval = 15 * time.Second
	}
	if out.BackoffFactor < 1 {
		out.BackoffFactor = 1.5
	}
	return out
}

// Wait polls the task-result endpoint until the task reaches a terminal
// state or the deadline elapses.
//
// On TASK_STATUS_FAILED, Wait returns a non-nil result and a wrapped
// jiekou.ErrTaskFailed error so callers can both inspect the failure and
// match the sentinel via errors.Is.
//
// On timeout, Wait returns the most recently fetched result (may be nil
// if the very first poll failed) and jiekou.ErrTaskTimeout.
func (s *Service) Wait(ctx context.Context, taskID string, opts *WaitOptions) (*jiekou.TaskResult, error) {
	o := opts.normalize()

	if o.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, o.Timeout)
		defer cancel()
	}

	interval := o.InitialInterval
	var last *jiekou.TaskResult

	for {
		res, err := s.Get(ctx, taskID)
		if err != nil {
			// Surface most context cancellations directly.
			if ctxErr := ctx.Err(); ctxErr != nil {
				if errors.Is(ctxErr, context.DeadlineExceeded) {
					return last, fmt.Errorf("%w: last error: %v", jiekou.ErrTaskTimeout, err)
				}
				return last, ctxErr
			}
			return last, err
		}
		last = res

		if o.OnPoll != nil {
			o.OnPoll(res)
		}

		switch res.Task.Status {
		case jiekou.TaskStatusSucceeded:
			return res, nil
		case jiekou.TaskStatusFailed:
			return res, fmt.Errorf("%w: %s", jiekou.ErrTaskFailed, res.Task.Reason)
		}

		// Sleep, growing the interval up to the cap.
		select {
		case <-time.After(interval):
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return last, jiekou.ErrTaskTimeout
			}
			return last, ctx.Err()
		}
		next := time.Duration(float64(interval) * o.BackoffFactor)
		if next > o.MaxInterval {
			next = o.MaxInterval
		}
		interval = next
	}
}
