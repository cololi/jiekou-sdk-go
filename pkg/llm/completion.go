package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/cololi/jiekou-go/internal/sse"
)

// CompletionRequest is the body for POST /completions.
//
// Prompt may be a single string or a []string for batched generation.
type CompletionRequest struct {
	Model     string `json:"model"`
	Prompt    any    `json:"prompt"` // string | []string
	MaxTokens int    `json:"max_tokens,omitempty"`

	Temperature       *float64 `json:"temperature,omitempty"`
	TopP              *float64 `json:"top_p,omitempty"`
	TopK              *int     `json:"top_k,omitempty"`
	MinP              *float64 `json:"min_p,omitempty"`
	FrequencyPenalty  *float64 `json:"frequency_penalty,omitempty"`
	PresencePenalty   *float64 `json:"presence_penalty,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`

	N    *int     `json:"n,omitempty"`
	Stop []string `json:"stop,omitempty"`
	Seed *int64   `json:"seed,omitempty"`

	LogProbs *int   `json:"logprobs,omitempty"`
	Echo     *bool  `json:"echo,omitempty"`
	BestOf   *int   `json:"best_of,omitempty"`
	Suffix   string `json:"suffix,omitempty"`

	Stream        bool           `json:"stream,omitempty"`
	StreamOptions *StreamOptions `json:"stream_options,omitempty"`

	User string `json:"user,omitempty"`
}

// CompletionResponse is the body returned in non-streaming mode.
type CompletionResponse struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"` // "text_completion"
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []CompletionChoice `json:"choices"`
	Usage   *Usage             `json:"usage,omitempty"`
}

// CompletionChoice is one element of Choices.
type CompletionChoice struct {
	Index        int       `json:"index"`
	Text         string    `json:"text"`
	FinishReason string    `json:"finish_reason"`
	LogProbs     *LogProbs `json:"logprobs,omitempty"`
}

// Completion calls POST /completions.
func (s *Service) Completion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: CompletionRequest.Model is required")
	}
	if req.Prompt == nil {
		return nil, errors.New("llm: CompletionRequest.Prompt is required")
	}
	req.Stream = false
	req.StreamOptions = nil

	var out CompletionResponse
	if err := s.doer.Post(ctx, PathCompletions, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CompletionStream is a typed iterator over completion chunks.
type CompletionStream struct {
	resp   *http.Response
	reader *sse.Reader
	done   bool
}

// CompletionChunk mirrors CompletionResponse for streaming mode. Each
// chunk contains incremental text in Choices[i].Text.
type CompletionChunk struct {
	ID      string                  `json:"id"`
	Object  string                  `json:"object"` // "text_completion"
	Created int64                   `json:"created"`
	Model   string                  `json:"model"`
	Choices []CompletionChunkChoice `json:"choices"`
	Usage   *Usage                  `json:"usage,omitempty"`
}

// CompletionChunkChoice is one element of CompletionChunk.Choices.
type CompletionChunkChoice struct {
	Index        int       `json:"index"`
	Text         string    `json:"text"`
	FinishReason string    `json:"finish_reason,omitempty"`
	LogProbs     *LogProbs `json:"logprobs,omitempty"`
}

// Recv returns the next chunk, or io.EOF on graceful end-of-stream.
func (s *CompletionStream) Recv() (*CompletionChunk, error) {
	if s.done {
		return nil, io.EOF
	}
	for {
		ev, err := s.reader.Read()
		if err != nil {
			if errors.Is(err, sse.ErrEOF) || errors.Is(err, io.EOF) {
				s.done = true
				return nil, io.EOF
			}
			return nil, err
		}
		if len(ev.Data) == 0 {
			continue
		}
		var chunk CompletionChunk
		if err := json.Unmarshal(ev.Data, &chunk); err != nil {
			return nil, fmt.Errorf("llm: decode completion chunk: %w (data=%q)", err, string(ev.Data))
		}
		return &chunk, nil
	}
}

// Close releases the underlying response.
func (s *CompletionStream) Close() error {
	if s.resp != nil {
		return s.resp.Body.Close()
	}
	return nil
}

// CompletionStream calls POST /completions in streaming mode.
func (s *Service) CompletionStream(ctx context.Context, req *CompletionRequest) (*CompletionStream, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: CompletionRequest.Model is required")
	}
	if req.Prompt == nil {
		return nil, errors.New("llm: CompletionRequest.Prompt is required")
	}
	req.Stream = true

	headers := http.Header{}
	headers.Set("Accept", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")

	resp, err := s.doer.PostStream(ctx, PathCompletions, req, headers)
	if err != nil {
		return nil, err
	}
	return &CompletionStream{
		resp:   resp,
		reader: sse.NewReader(resp.Body),
	}, nil
}
