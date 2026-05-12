package llm

import "encoding/json"

// Role is the author role of a chat message.
type Role string

// Documented roles.
const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message is a single chat message.
//
// Content may be either a plain string or a slice of ContentPart for
// multimodal inputs (text + image_url + video_url). The marshaller picks
// the appropriate JSON shape.
type Message struct {
	Role    Role           `json:"role"`
	Content MessageContent `json:"content"`
	Name    string         `json:"name,omitempty"`

	// Assistant tool-call output (function calling). Optional.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`

	// For role=tool messages, the call ID being responded to.
	ToolCallID string `json:"tool_call_id,omitempty"`

	// Models that support a separate reasoning channel populate this on
	// assistant messages. Only present when separate_reasoning is enabled.
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

// MessageContent is either a plain string or a list of ContentParts.
//
// Use NewTextContent or NewMultimodalContent to build values, or assign
// the .Text field directly for simple text-only messages.
type MessageContent struct {
	// Text holds the message text when the message is a single string.
	// If both Text and Parts are set, Parts wins.
	Text string

	// Parts holds the message body when it is a list of typed parts.
	Parts []ContentPart
}

// NewTextContent returns text-only content.
func NewTextContent(s string) MessageContent { return MessageContent{Text: s} }

// NewMultimodalContent returns content built from multiple parts.
func NewMultimodalContent(parts ...ContentPart) MessageContent {
	return MessageContent{Parts: parts}
}

// MarshalJSON implements json.Marshaler.
func (m MessageContent) MarshalJSON() ([]byte, error) {
	if len(m.Parts) > 0 {
		return json.Marshal(m.Parts)
	}
	return json.Marshal(m.Text)
}

// UnmarshalJSON implements json.Unmarshaler. The platform may return
// content as a string (typical) or as an array of parts (rare on
// responses but valid).
func (m *MessageContent) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		return json.Unmarshal(b, &m.Text)
	}
	return json.Unmarshal(b, &m.Parts)
}

// ContentPartType enumerates supported multimodal content types.
type ContentPartType string

const (
	ContentPartText     ContentPartType = "text"
	ContentPartImageURL ContentPartType = "image_url"
	ContentPartVideoURL ContentPartType = "video_url"
)

// ContentPart is a typed component of multimodal message content.
type ContentPart struct {
	Type     ContentPartType `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *MediaURL       `json:"image_url,omitempty"`
	VideoURL *MediaURL       `json:"video_url,omitempty"`
}

// MediaURL holds a URL or base64 data: URI. For Claude-family models, only
// base64-encoded data URIs are accepted for image content.
type MediaURL struct {
	URL string `json:"url"`
}

// TextPart is a convenience constructor for a text content part.
func TextPart(s string) ContentPart {
	return ContentPart{Type: ContentPartText, Text: s}
}

// ImagePart is a convenience constructor for an image_url content part.
func ImagePart(url string) ContentPart {
	return ContentPart{Type: ContentPartImageURL, ImageURL: &MediaURL{URL: url}}
}

// VideoPart is a convenience constructor for a video_url content part.
func VideoPart(url string) ContentPart {
	return ContentPart{Type: ContentPartVideoURL, VideoURL: &MediaURL{URL: url}}
}
