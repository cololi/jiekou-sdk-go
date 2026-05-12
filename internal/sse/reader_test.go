package sse

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// drain reads every event until ErrEOF or io.EOF, returning the events and
// the terminating error.
func drain(t *testing.T, r *Reader) ([]Event, error) {
	t.Helper()
	var got []Event
	for {
		ev, err := r.Read()
		if err != nil {
			return got, err
		}
		got = append(got, ev)
	}
}

func TestReader_OpenAIStyleStream(t *testing.T) {
	body := "" +
		"data: {\"id\":\"1\",\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n" +
		"data: {\"id\":\"1\",\"choices\":[{\"delta\":{\"content\":\" world\"}}]}\n\n" +
		"data: [DONE]\n\n"
	r := NewReader(strings.NewReader(body))

	got, err := drain(t, r)
	if !errors.Is(err, ErrEOF) {
		t.Fatalf("want ErrEOF, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 events, got %d", len(got))
	}
	if !strings.Contains(string(got[0].Data), `"Hello"`) {
		t.Fatalf("event 0 missing Hello: %q", got[0].Data)
	}
	if !strings.Contains(string(got[1].Data), `" world"`) {
		t.Fatalf("event 1 missing world: %q", got[1].Data)
	}
}

func TestReader_CRLFLineEndings(t *testing.T) {
	body := "data: {\"x\":1}\r\n\r\ndata: [DONE]\r\n\r\n"
	r := NewReader(strings.NewReader(body))

	got, err := drain(t, r)
	if !errors.Is(err, ErrEOF) {
		t.Fatalf("want ErrEOF, got %v", err)
	}
	if len(got) != 1 || string(got[0].Data) != `{"x":1}` {
		t.Fatalf("unexpected events: %#v", got)
	}
}

func TestReader_MultilineDataConcatenation(t *testing.T) {
	body := "data: line1\ndata: line2\ndata: line3\n\n"
	r := NewReader(strings.NewReader(body))

	ev, err := r.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := string(ev.Data); got != "line1\nline2\nline3" {
		t.Fatalf("data: %q", got)
	}
}

func TestReader_CommentsAndUnknownFieldsIgnored(t *testing.T) {
	body := "" +
		": this is a heartbeat\n" +
		"event: ping\n" +
		"id: abc\n" +
		"retry: 1000\n" +
		"x-vendor: ignored\n" +
		"data: payload\n" +
		"\n"
	r := NewReader(strings.NewReader(body))
	ev, err := r.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(ev.Data) != "payload" {
		t.Fatalf("Data: %q", ev.Data)
	}
	if ev.Event != "ping" {
		t.Fatalf("Event: %q", ev.Event)
	}
	if ev.ID != "abc" {
		t.Fatalf("ID: %q", ev.ID)
	}
}

func TestReader_FieldWithoutColon(t *testing.T) {
	// Per spec, a field name with no colon is treated as having an empty
	// value. The reader doesn't dispatch an event whose only contribution
	// is an empty data field, so the first dispatched event here is "real".
	body := "data\n\n" + "data: real\n\n"
	r := NewReader(strings.NewReader(body))

	ev, err := r.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(ev.Data) != "real" {
		t.Fatalf("Data: %q", ev.Data)
	}
	if _, err := r.Read(); !errors.Is(err, io.EOF) {
		t.Fatalf("want io.EOF, got %v", err)
	}
}

func TestReader_DoneSentinelStopsStream(t *testing.T) {
	body := "data: {\"a\":1}\n\ndata: [DONE]\n\ndata: should-not-be-seen\n\n"
	r := NewReader(strings.NewReader(body))

	first, err := r.Read()
	if err != nil {
		t.Fatalf("read 1: %v", err)
	}
	if string(first.Data) != `{"a":1}` {
		t.Fatalf("Data: %q", first.Data)
	}

	if _, err := r.Read(); !errors.Is(err, ErrEOF) {
		t.Fatalf("want ErrEOF, got %v", err)
	}
}

func TestReader_EmptyBodyReturnsEOF(t *testing.T) {
	r := NewReader(strings.NewReader(""))
	if _, err := r.Read(); !errors.Is(err, io.EOF) {
		t.Fatalf("want io.EOF, got %v", err)
	}
}

func TestReader_LeadingSpaceAfterColonIsConsumed(t *testing.T) {
	// Per spec: ONE leading space after the colon is consumed; subsequent
	// spaces remain.
	body := "data:  two-spaces\n\n"
	r := NewReader(strings.NewReader(body))
	ev, err := r.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(ev.Data) != " two-spaces" {
		t.Fatalf("Data: %q", ev.Data)
	}
}

func TestReader_LargeChunk(t *testing.T) {
	// Exceed the default scanner line size to verify the bufio.Reader
	// constructor sized the buffer appropriately for big LLM payloads.
	big := strings.Repeat("x", 128<<10) // 128 KiB
	body := "data: " + big + "\n\n"
	r := NewReader(strings.NewReader(body))
	ev, err := r.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(ev.Data) != len(big) {
		t.Fatalf("len(Data)=%d want %d", len(ev.Data), len(big))
	}
}
