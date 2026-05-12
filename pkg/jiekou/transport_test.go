package jiekou

import (
	"net/http"
	"testing"
)

func TestDefaultHTTPClientHasTunedTransport(t *testing.T) {
	c := defaultHTTPClient()
	if c == nil {
		t.Fatal("defaultHTTPClient returned nil")
	}
	tr, ok := c.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", c.Transport)
	}
	if tr.MaxIdleConns < 100 {
		t.Errorf("MaxIdleConns=%d, want >=100", tr.MaxIdleConns)
	}
	if tr.MaxIdleConnsPerHost < 50 {
		t.Errorf("MaxIdleConnsPerHost=%d, want >=50", tr.MaxIdleConnsPerHost)
	}
	if !tr.ForceAttemptHTTP2 {
		t.Error("ForceAttemptHTTP2=false, want true")
	}
	if tr.IdleConnTimeout == 0 {
		t.Error("IdleConnTimeout not set")
	}
}
