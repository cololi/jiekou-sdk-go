package llm

// ----- Usage ------------------------------------------------------------

// Usage is the per-request token accounting block.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ----- Logprobs ---------------------------------------------------------

// LogProbs reports per-token log probabilities when requested.
type LogProbs struct {
	Content []TokenLogProb `json:"content,omitempty"`
}

// TokenLogProb is a single token logprob entry.
type TokenLogProb struct {
	Token       string       `json:"token"`
	LogProb     float64      `json:"logprob"`
	Bytes       []int        `json:"bytes,omitempty"`
	TopLogProbs []TopLogProb `json:"top_logprobs,omitempty"`
}

// TopLogProb is one of the top-k alternatives at a position.
type TopLogProb struct {
	Token   string  `json:"token"`
	LogProb float64 `json:"logprob"`
	Bytes   []int   `json:"bytes,omitempty"`
}
