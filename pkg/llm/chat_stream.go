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

// ChatCompletionChunk is a single delta chunk of a streaming response.
type ChatCompletionChunk struct {
	ID                string            `json:"id"`
	Object            string            `json:"object"` // "chat.completion.chunk"
	Created           int64             `json:"created"`
	Model             string            `json:"model"`
	SystemFingerprint string            `json:"system_fingerprint,omitempty"`
	Choices           []ChatChunkChoice `json:"choices"`

	// Populated only on the final chunk when stream_options.include_usage
	// is true.
	Usage *Usage `json:"usage,omitempty"`
}

// ChatChunkChoice is one element of a chunk's Choices.
type ChatChunkChoice struct {
	Index        int       `json:"index"`
	Delta        ChatDelta `json:"delta"`
	FinishReason string    `json:"finish_reason,omitempty"`
	LogProbs     *LogProbs `json:"logprobs,omitempty"`
}

// ChatDelta is the incremental update for a streaming chat choice.
type ChatDelta struct {
	Role             Role            `json:"role,omitempty"`
	Content          string          `json:"content,omitempty"`
	ReasoningContent string          `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCallDelta `json:"tool_calls,omitempty"`
}

// ToolCallDelta is the streaming update for a tool call.
type ToolCallDelta struct {
	Index    int                `json:"index"`
	ID       string             `json:"id,omitempty"`
	Type     string             `json:"type,omitempty"`
	Function *ToolCallFuncDelta `json:"function,omitempty"`
}

// ToolCallFuncDelta is the function-name + argument-fragment for a streamed
// tool call. Arguments arrive as concatenated JSON fragments and must be
// reassembled by the caller.
type ToolCallFuncDelta struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// ChatCompletionStream is a typed iterator over chat-completion chunks.
//
// Always call Close to release the underlying connection, even after
// Recv returns io.EOF.
type ChatCompletionStream struct {
	resp   *http.Response
	reader *sse.Reader
	done   bool
}

// Recv returns the next chunk, or io.EOF when the stream completes
// gracefully. Network errors and malformed chunks bubble up unchanged.
func (s *ChatCompletionStream) Recv() (*ChatCompletionChunk, error) {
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
		var chunk ChatCompletionChunk
		if err := json.Unmarshal(ev.Data, &chunk); err != nil {
			return nil, fmt.Errorf("llm: decode chunk: %w (data=%q)", err, string(ev.Data))
		}
		return &chunk, nil
	}
}

// Close releases the underlying HTTP response.
func (s *ChatCompletionStream) Close() error {
	if s.resp != nil {
		return s.resp.Body.Close()
	}
	return nil
}

// ChatCompletionStream calls POST /chat/completions in streaming mode.
//
// The returned stream owns the underlying HTTP response; the caller must
// call Close on it when done. Cancelling ctx is the recommended way to
// abort an in-progress stream.
func (s *Service) ChatCompletionStream(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionStream, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: ChatCompletionRequest.Model is required")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("llm: ChatCompletionRequest.Messages is required")
	}
	req.Stream = true

	headers := http.Header{}
	headers.Set("Accept", "text/event-stream")
	headers.Set("Cache-Control", "no-cache")

	resp, err := s.doer.PostStream(ctx, PathChatCompletions, req, headers)
	if err != nil {
		return nil, err
	}
	return &ChatCompletionStream{
		resp:   resp,
		reader: sse.NewReader(resp.Body),
	}, nil
}
