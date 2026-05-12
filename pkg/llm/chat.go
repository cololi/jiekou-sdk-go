package llm

import (
	"context"
	"errors"
)

// ChatCompletionRequest is the body for POST /chat/completions.
//
// Only Model, Messages, and MaxTokens are required by the platform.
//
// See https://docs.jiekou.ai/docs/models/reference-llm-create-chat-completion
// for full parameter semantics.
type ChatCompletionRequest struct {
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`

	// Optional sampling controls.
	Temperature       *float64 `json:"temperature,omitempty"`
	TopP              *float64 `json:"top_p,omitempty"`
	TopK              *int     `json:"top_k,omitempty"`
	MinP              *float64 `json:"min_p,omitempty"`
	FrequencyPenalty  *float64 `json:"frequency_penalty,omitempty"`
	PresencePenalty   *float64 `json:"presence_penalty,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`

	// Reproducibility.
	Seed *int64 `json:"seed,omitempty"`

	// Output controls.
	N    *int     `json:"n,omitempty"`
	Stop []string `json:"stop,omitempty"`

	// Streaming.
	Stream        bool           `json:"stream,omitempty"`
	StreamOptions *StreamOptions `json:"stream_options,omitempty"`

	// Bias / logprobs.
	LogitBias   map[string]int `json:"logit_bias,omitempty"`
	LogProbs    *bool          `json:"logprobs,omitempty"`
	TopLogProbs *int           `json:"top_logprobs,omitempty"`

	// Tool use.
	Tools      []Tool      `json:"tools,omitempty"`
	ToolChoice *ToolChoice `json:"tool_choice,omitempty"`

	// Structured outputs.
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`

	// Reasoning channel separation (deepseek-r1-turbo, etc.).
	SeparateReasoning *bool `json:"separate_reasoning,omitempty"`

	// Thinking-mode toggle (zai-org/glm-4.5).
	EnableThinking *bool `json:"enable_thinking,omitempty"`

	// User identifier for abuse tracking (optional, OpenAI-compatible).
	User string `json:"user,omitempty"`
}

// ChatCompletionResponse is the body returned by POST /chat/completions
// when Stream is false.
type ChatCompletionResponse struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"` // "chat.completion"
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
	Usage   *Usage                 `json:"usage,omitempty"`

	// Some servers attach a system fingerprint identifying the backend.
	SystemFingerprint string `json:"system_fingerprint,omitempty"`
}

// ChatCompletionChoice is one element of Choices.
type ChatCompletionChoice struct {
	Index        int       `json:"index"`
	Message      Message   `json:"message"`
	FinishReason string    `json:"finish_reason"` // "stop" | "length" | "tool_calls" | ...
	LogProbs     *LogProbs `json:"logprobs,omitempty"`
}

// ChatCompletion calls POST /chat/completions in non-streaming mode.
func (s *Service) ChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if req == nil {
		return nil, errors.New("llm: nil request")
	}
	if req.Model == "" {
		return nil, errors.New("llm: ChatCompletionRequest.Model is required")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("llm: ChatCompletionRequest.Messages is required")
	}
	// Force-disable streaming when invoked through this method.
	req.Stream = false
	req.StreamOptions = nil

	var out ChatCompletionResponse
	if err := s.doer.Post(ctx, PathChatCompletions, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FirstText is a small convenience: the textual content of the first
// choice's message, or empty if the response has no choices.
func (r *ChatCompletionResponse) FirstText() string {
	if r == nil || len(r.Choices) == 0 {
		return ""
	}
	c := r.Choices[0].Message.Content
	if len(c.Parts) > 0 {
		var s string
		for _, p := range c.Parts {
			if p.Type == ContentPartText {
				s += p.Text
			}
		}
		return s
	}
	return c.Text
}
