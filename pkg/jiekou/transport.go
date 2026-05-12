package jiekou

import (
	"net"
	"net/http"
	"time"
)

// defaultHTTPClient returns the SDK-managed *http.Client used when the
// caller doesn't supply one via WithHTTPClient. Defaults are tuned for
// production use: HTTP/2 enabled, generous idle pool, sensible dial and
// TLS handshake timeouts. Per-request deadlines are applied via context
// from the transport, not via http.Client.Timeout.
func defaultHTTPClient() *http.Client {
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{Transport: tr}
}
