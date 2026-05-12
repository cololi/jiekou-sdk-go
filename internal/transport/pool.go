package transport

import (
	"bytes"
	"encoding/json"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// encodeJSONPooled marshals v into a buffer leased from a sync.Pool. The
// caller MUST invoke the returned release function after the request body
// has been fully read off the buffer. The encoder does not HTML-escape, to
// match json.Marshal output for backwards compatibility with downstream
// services that compare exact bytes.
//
// On marshal error, the buffer is released and (nil, noop) is returned.
func encodeJSONPooled(v any) (*bytes.Buffer, func()) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		bufPool.Put(buf)
		return nil, func() {}
	}
	// json.Encoder appends '\n'; trim it for parity with json.Marshal.
	if b := buf.Bytes(); len(b) > 0 && b[len(b)-1] == '\n' {
		buf.Truncate(buf.Len() - 1)
	}
	return buf, func() { bufPool.Put(buf) }
}
