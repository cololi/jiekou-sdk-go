package llm

import "encoding/json"

// ----- Tool calling -----------------------------------------------------

// Tool describes a function the model may invoke.
type Tool struct {
	Type     string      `json:"type"` // "function"
	Function FunctionDef `json:"function"`
}

// FunctionDef defines a callable function for tool calling.
type FunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"` // JSON Schema
	Strict      bool           `json:"strict,omitempty"`
}

// ToolCall is a function invocation requested by the assistant.
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"` // "function"
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction is the function-name + argument-string for a tool call.
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON-encoded string
}

// ToolChoice may be "none", "auto", "required", or a specific function
// selector object. Use NewToolChoiceFunction for the latter.
type ToolChoice struct {
	value any
}

// NewToolChoiceMode wraps "none" / "auto" / "required".
func NewToolChoiceMode(mode string) ToolChoice { return ToolChoice{value: mode} }

// NewToolChoiceFunction selects a specific function.
func NewToolChoiceFunction(name string) ToolChoice {
	return ToolChoice{
		value: map[string]any{
			"type":     "function",
			"function": map[string]string{"name": name},
		},
	}
}

// MarshalJSON implements json.Marshaler.
func (t ToolChoice) MarshalJSON() ([]byte, error) { return json.Marshal(t.value) }

// ----- Response format --------------------------------------------------

// ResponseFormatType describes the output coercion mode.
type ResponseFormatType string

const (
	ResponseFormatText       ResponseFormatType = "text"
	ResponseFormatJSONObject ResponseFormatType = "json_object"
	ResponseFormatJSONSchema ResponseFormatType = "json_schema"
)

// ResponseFormat specifies a structured-output coercion.
type ResponseFormat struct {
	Type       ResponseFormatType `json:"type"`
	JSONSchema *JSONSchemaSpec    `json:"json_schema,omitempty"`
}

// JSONSchemaSpec describes the schema for json_schema response format.
type JSONSchemaSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Schema      map[string]any `json:"schema,omitempty"`
	Strict      bool           `json:"strict,omitempty"`
}

// ----- Stream options ---------------------------------------------------

// StreamOptions tunes streaming responses.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}
