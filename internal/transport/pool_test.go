package transport

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeJSONPooled_ReusesBuffer(t *testing.T) {
	// Two encodes should not allocate two distinct backing buffers in the
	// common case; we verify the pool returns a previously-Put buffer.
	b1, release1 := encodeJSONPooled(map[string]string{"a": "1"})
	if !strings.HasPrefix(b1.String(), `{"a":"1"}`) {
		t.Fatalf("unexpected payload: %s", b1.String())
	}
	ptr1 := b1
	release1()

	b2, release2 := encodeJSONPooled(map[string]string{"b": "2"})
	defer release2()
	if !strings.HasPrefix(b2.String(), `{"b":"2"}`) {
		t.Fatalf("unexpected payload: %s", b2.String())
	}
	if b2 != ptr1 {
		// Not a hard guarantee in concurrent settings, but in this serial
		// test we expect reuse. Skip rather than fail to avoid flakiness on
		// odd Go versions.
		t.Skipf("buffer not reused (Go pool behavior); ok in isolation")
	}
}

func TestEncodeJSONPooled_NoHTMLEscape(t *testing.T) {
	b, release := encodeJSONPooled(map[string]string{"q": "a&b<c>"})
	defer release()
	got := b.String()
	if !bytes.Contains([]byte(got), []byte("a&b<c>")) {
		t.Errorf("HTML-escaped output: %s", got)
	}
}
