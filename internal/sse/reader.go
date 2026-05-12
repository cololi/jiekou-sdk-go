// Package sse implements a minimal Server-Sent Events parser sufficient
// for OpenAI-compatible streaming responses.
//
// The parser is intentionally permissive: it accepts CR, LF, or CRLF line
// endings, ignores SSE fields the OpenAI protocol does not use (id, retry),
// and surfaces only "data:" payloads. The "[DONE]" sentinel produced by
// OpenAI-style streams is reported as ErrEOF so callers can stop their
// loop without inspecting the payload.
package sse

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

// ErrEOF marks a clean end-of-stream (server sent "data: [DONE]").
var ErrEOF = errors.New("sse: stream complete")

// Event is a parsed SSE event. For OpenAI-compatible streams only Data is
// meaningful; Event and ID are kept for completeness.
type Event struct {
	Event string
	ID    string
	Data  []byte
}

// Reader reads SSE events from an underlying io.Reader. It is not safe
// for concurrent use.
type Reader struct {
	br *bufio.Reader
	// pending fields for the current event.
	data  []byte
	event string
	id    string
}

// NewReader constructs an SSE Reader. The buffer size is sized for
// large LLM token chunks (some models emit base64-encoded reasoning).
func NewReader(r io.Reader) *Reader {
	return &Reader{br: bufio.NewReaderSize(r, 64<<10)}
}

// Read returns the next event, or ErrEOF on graceful completion, or any
// underlying I/O error.
func (r *Reader) Read() (Event, error) {
	for {
		line, err := r.br.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) == 0 && len(r.data) == 0 {
				return Event{}, io.EOF
			}
			if !errors.Is(err, io.EOF) {
				return Event{}, err
			}
			// Final line without trailing newline: process it.
		}
		line = strings.TrimRight(line, "\r\n")

		// Blank line: end of an event. Dispatch if we have anything.
		if line == "" {
			if len(r.data) == 0 && r.event == "" && r.id == "" {
				continue
			}
			data := r.data
			ev := Event{Event: r.event, ID: r.id, Data: data}
			r.data, r.event, r.id = nil, "", ""

			// OpenAI-style sentinel.
			if string(ev.Data) == "[DONE]" {
				return Event{}, ErrEOF
			}
			return ev, nil
		}

		// Comment lines start with ':' per spec; ignore.
		if strings.HasPrefix(line, ":") {
			continue
		}

		// Field parsing: "field" or "field:value" or "field: value".
		field, value, hasColon := strings.Cut(line, ":")
		if !hasColon {
			field = line
			value = ""
		}
		// One leading space after the colon is consumed per spec.
		value = strings.TrimPrefix(value, " ")

		switch field {
		case "data":
			if len(r.data) > 0 {
				r.data = append(r.data, '\n')
			}
			r.data = append(r.data, value...)
		case "event":
			r.event = value
		case "id":
			r.id = value
		case "retry":
			// not used for chat streams
		default:
			// unknown field: ignore per spec
		}
	}
}
