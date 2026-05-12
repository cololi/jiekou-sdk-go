package jiekou

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAPIError_Error_Format(t *testing.T) {
	cases := []struct {
		name string
		e    *APIError
		want string
	}{
		{
			"code+msg",
			&APIError{StatusCode: 429, Code: ErrCodeRateLimitExceeded, Message: "slow down"},
			"jiekou: RATE_LIMIT_EXCEEDED (status 429): slow down",
		},
		{
			"msg-only",
			&APIError{StatusCode: 500, Message: "boom"},
			"jiekou: status 500: boom",
		},
		{
			"code-only",
			&APIError{StatusCode: 403, Code: ErrCodeAccessDeny},
			"jiekou: ACCESS_DENY (status 403)",
		},
		{
			"bare",
			&APIError{StatusCode: 502},
			"jiekou: status 502",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.e.Error(); got != tc.want {
				t.Fatalf("Error()=%q want %q", got, tc.want)
			}
		})
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	cases := []struct {
		name string
		e    *APIError
		want bool
	}{
		{"500", &APIError{StatusCode: 500}, true},
		{"502", &APIError{StatusCode: 502}, true},
		{"503", &APIError{StatusCode: 503}, true},
		{"429", &APIError{StatusCode: 429}, true},
		{"400", &APIError{StatusCode: 400}, false},
		{"401", &APIError{StatusCode: 401}, false},
		{"403", &APIError{StatusCode: 403}, false},
		{"404", &APIError{StatusCode: 404}, false},
		{"code-RATE_LIMIT", &APIError{StatusCode: 200, Code: ErrCodeRateLimitExceeded}, true},
		{"code-TOKEN_LIMIT", &APIError{StatusCode: 200, Code: ErrCodeTokenLimitExceeded}, true},
		{"code-SERVICE_NA", &APIError{StatusCode: 200, Code: ErrCodeServiceUnavailable}, true},
		{"code-INVALID_KEY", &APIError{StatusCode: 200, Code: ErrCodeInvalidAPIKey}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRetryable(tc.e); got != tc.want {
				t.Fatalf("IsRetryable=%v want %v", got, tc.want)
			}
		})
	}
}

func TestAPIError_ErrorsAs(t *testing.T) {
	base := &APIError{StatusCode: 404, Code: ErrCodeModelNotFound, Message: "missing"}
	wrapped := errors.Join(errors.New("outer"), base)

	var got *APIError
	if !errors.As(wrapped, &got) {
		t.Fatalf("errors.As failed")
	}
	if got.Code != ErrCodeModelNotFound {
		t.Fatalf("Code=%q", got.Code)
	}
	if !IsCode(wrapped, ErrCodeModelNotFound) {
		t.Fatalf("IsCode(MODEL_NOT_FOUND) = false")
	}
	if !IsStatus(wrapped, 404) {
		t.Fatalf("IsStatus(404) = false")
	}
	if IsCode(wrapped, ErrCodeAccessDeny) {
		t.Fatalf("IsCode(ACCESS_DENY) unexpectedly true")
	}
}

// TestAPIError_ParsedFromNestedShape exercises parseAPIError indirectly via
// the client: a server returns a nested {error:{code,message}} body and the
// client surfaces it as a typed *APIError.
func TestAPIError_ParsedFromNestedShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-abc")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":{"code":"NOT_ENOUGH_BALANCE","message":"top up"}}`)
	}))
	defer srv.Close()

	c, err := New(WithAPIKey("k"), WithBaseURL(srv.URL),
		WithRetryBackoff(1*time.Millisecond, 5*time.Millisecond))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = c.Get(context.Background(), "/x", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("not *APIError: %v", err)
	}
	if apiErr.Code != ErrCodeNotEnoughBalance {
		t.Fatalf("Code=%q", apiErr.Code)
	}
	if !strings.Contains(apiErr.Message, "top up") {
		t.Fatalf("Message=%q", apiErr.Message)
	}
	if apiErr.RequestID != "req-abc" {
		t.Fatalf("RequestID=%q", apiErr.RequestID)
	}
}

// TestAPIError_ParsedFromFlatShape covers the flat {code,message} variant.
func TestAPIError_ParsedFromFlatShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"code":"INVALID_REQUEST_BODY","message":"bad json"}`)
	}))
	defer srv.Close()

	c, _ := New(WithAPIKey("k"), WithBaseURL(srv.URL),
		WithRetryBackoff(1*time.Millisecond, 5*time.Millisecond))
	err := c.Get(context.Background(), "/x", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("not *APIError: %v", err)
	}
	if apiErr.Code != ErrCodeInvalidRequestBody {
		t.Fatalf("Code=%q", apiErr.Code)
	}
}

// TestAPIError_ParsedFromNumericCodeReasonShape covers the live-platform
// shape where "code" is the HTTP status as a number and the documented error
// code string lives in "reason":
//
//	{"code":404,"reason":"MODEL_NOT_FOUND","message":"model not found","metadata":{...}}
//
// Regression: prior to the fix, json.Unmarshal failed (string field /
// numeric value) and Code was left empty, breaking IsCode and the
// SkipIfModelMissing helper used by integration tests.
func TestAPIError_ParsedFromNumericCodeReasonShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":404,"reason":"MODEL_NOT_FOUND","message":"model not found","metadata":{"reason":"model: foo not found"}}`)
	}))
	defer srv.Close()

	c, _ := New(WithAPIKey("k"), WithBaseURL(srv.URL),
		WithRetryBackoff(1*time.Millisecond, 5*time.Millisecond))
	err := c.Get(context.Background(), "/x", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("not *APIError: %v", err)
	}
	if apiErr.Code != ErrCodeModelNotFound {
		t.Fatalf("Code=%q want MODEL_NOT_FOUND", apiErr.Code)
	}
	if !strings.Contains(apiErr.Message, "model not found") {
		t.Fatalf("Message=%q", apiErr.Message)
	}
	if !IsCode(err, ErrCodeModelNotFound) {
		t.Fatalf("IsCode(MODEL_NOT_FOUND) = false")
	}
}

// TestClient_DoDecodeBeyondBufferedFrame guards against the transport
// regression where doRaw's deferred cancel fired before the response body
// finished streaming, killing decodes of any payload larger than the first
// HTTP frame. The fix moved the timeout/cancel to Do() so the body stays
// readable for the full decode window.
func TestClient_DoDecodeBeyondBufferedFrame(t *testing.T) {
	// Force the body to be streamed in multiple Write calls with a small
	// delay between them; if Do() were still cancelling early, the second
	// half of the JSON object would never arrive.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		_, _ = io.WriteString(w, `{"data":[`)
		if flusher != nil {
			flusher.Flush()
		}
		for i := 0; i < 50; i++ {
			if i > 0 {
				_, _ = io.WriteString(w, `,`)
			}
			_, _ = io.WriteString(w, `{"id":"row","val":12345}`)
			if flusher != nil {
				flusher.Flush()
			}
			time.Sleep(2 * time.Millisecond)
		}
		_, _ = io.WriteString(w, `]}`)
	}))
	defer srv.Close()

	c, err := New(
		WithAPIKey("k"),
		WithBaseURL(srv.URL),
		WithTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var out struct {
		Data []struct {
			ID  string `json:"id"`
			Val int    `json:"val"`
		} `json:"data"`
	}
	if err := c.Get(context.Background(), "/x", nil, &out); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(out.Data) != 50 {
		t.Fatalf("len(Data)=%d want 50", len(out.Data))
	}
}

// TestClient_DoStreamBodyOutlivesReturn guards against the streaming side of
// the same regression: DoStream returned a response whose underlying request
// context was already cancelled by doRaw's defer. After the fix, the stream
// stays readable until the caller decides to close it.
func TestClient_DoStreamBodyOutlivesReturn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		for i := 0; i < 5; i++ {
			_, _ = io.WriteString(w, "data: chunk\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			time.Sleep(5 * time.Millisecond)
		}
	}))
	defer srv.Close()

	c, err := New(
		WithAPIKey("k"),
		WithBaseURL(srv.URL),
		WithTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	resp, err := c.DoStream(context.Background(), RequestParams{
		Method: http.MethodGet,
		Path:   "/x",
	})
	if err != nil {
		t.Fatalf("DoStream: %v", err)
	}
	defer resp.Body.Close()

	// Read the full body well after DoStream returned; this fails with
	// "context canceled" under the pre-fix code path.
	time.Sleep(20 * time.Millisecond)
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !strings.Contains(string(got), "data: chunk") {
		t.Fatalf("body=%q", string(got))
	}
}
