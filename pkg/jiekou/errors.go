package jiekou

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ErrorCode is the canonical error name returned by the platform.
// See https://docs.jiekou.ai/docs/models/reference-error-code.
type ErrorCode string

// Documented error codes.
const (
	ErrCodeInvalidAPIKey      ErrorCode = "INVALID_API_KEY"       // 403 - missing API key
	ErrCodeModelNotFound      ErrorCode = "MODEL_NOT_FOUND"       // 404 - model does not exist
	ErrCodeFailedToAuth       ErrorCode = "FAILED_TO_AUTH"        // 401 - authentication failed
	ErrCodeNotEnoughBalance   ErrorCode = "NOT_ENOUGH_BALANCE"    // 403 - insufficient balance
	ErrCodeInvalidRequestBody ErrorCode = "INVALID_REQUEST_BODY"  // 400 - malformed request body
	ErrCodeRateLimitExceeded  ErrorCode = "RATE_LIMIT_EXCEEDED"   // 429 - too many requests
	ErrCodeTokenLimitExceeded ErrorCode = "TOKEN_LIMIT_EXCEEDED"  // 429 - token quota exceeded
	ErrCodeServiceUnavailable ErrorCode = "SERVICE_NOT_AVAILABLE" // 503 - service unavailable
	ErrCodeAccessDeny         ErrorCode = "ACCESS_DENY"           // 403 - access denied
)

// APIError is the structured error returned by the JieKou platform.
//
// Most error responses follow either of two shapes:
//
//	{"error": {"code": "RATE_LIMIT_EXCEEDED", "message": "..."}}
//	{"code": "INVALID_REQUEST_BODY", "message": "..."}
//
// APIError.Body retains the raw response body for debugging.
type APIError struct {
	StatusCode int         // HTTP status
	Code       ErrorCode   // Documented error code (may be empty)
	Message    string      // Human-readable message
	RequestID  string      // Optional, from x-request-id / x-trace-id
	Body       []byte      // Raw response body
	Header     http.Header // Response headers
}

// Error implements the error interface.
func (e *APIError) Error() string {
	switch {
	case e.Code != "" && e.Message != "":
		return fmt.Sprintf("jiekou: %s (status %d): %s", e.Code, e.StatusCode, e.Message)
	case e.Message != "":
		return fmt.Sprintf("jiekou: status %d: %s", e.StatusCode, e.Message)
	case e.Code != "":
		return fmt.Sprintf("jiekou: %s (status %d)", e.Code, e.StatusCode)
	default:
		return fmt.Sprintf("jiekou: status %d", e.StatusCode)
	}
}

// IsCode reports whether the error is an APIError with the given code.
func IsCode(err error, code ErrorCode) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == code
	}
	return false
}

// IsStatus reports whether the error is an APIError with the given HTTP status.
func IsStatus(err error, status int) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == status
	}
	return false
}

// IsRetryable reports whether the platform error is generally retryable.
// 5xx, 429, and certain transient codes are considered retryable.
func IsRetryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode >= 500 || apiErr.StatusCode == http.StatusTooManyRequests {
			return true
		}
		switch apiErr.Code {
		case ErrCodeRateLimitExceeded, ErrCodeTokenLimitExceeded, ErrCodeServiceUnavailable:
			return true
		}
	}
	return false
}

// Sentinel errors.
var (
	// ErrTaskFailed is returned by tasks.Wait when the async task ends in
	// TASK_STATUS_FAILED. The reason is wrapped in the APIError.Message.
	ErrTaskFailed = errors.New("jiekou: async task failed")

	// ErrTaskTimeout is returned by tasks.Wait when the polling deadline
	// elapses before the task reaches a terminal state.
	ErrTaskTimeout = errors.New("jiekou: async task polling timeout")

	// ErrNoAPIKey indicates the client was constructed without an API key
	// and no JIEKOU_API_KEY environment variable was set.
	ErrNoAPIKey = errors.New("jiekou: no API key (set via WithAPIKey or JIEKOU_API_KEY)")
)

// parseAPIError extracts a structured error from a non-2xx response.
func parseAPIError(resp *http.Response) *APIError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Body:       body,
		Header:     resp.Header.Clone(),
		RequestID:  firstNonEmpty(resp.Header.Get("X-Request-Id"), resp.Header.Get("X-Trace-Id")),
	}

	// Try the common shapes. Order matters: nested first, then flat.
	var nested struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &nested); err == nil && (nested.Error.Code != "" || nested.Error.Message != "") {
		apiErr.Code = ErrorCode(nested.Error.Code)
		apiErr.Message = nested.Error.Message
		return apiErr
	}

	// Flat shape. Some gateway responses put a numeric HTTP status in "code"
	// and the documented error code string in "reason":
	//
	//   {"code":404,"reason":"MODEL_NOT_FOUND","message":"...","metadata":{...}}
	//
	// Treat "code" as RawMessage so we accept either a string or a number,
	// then prefer "reason" when present.
	var flat struct {
		Code    json.RawMessage `json:"code"`
		Reason  string          `json:"reason"`
		Message string          `json:"message"`
		Msg     string          `json:"msg"`
		Detail  string          `json:"detail"`
	}
	if err := json.Unmarshal(body, &flat); err == nil {
		code := flat.Reason
		if code == "" && len(flat.Code) > 0 {
			// Only adopt "code" when it's already a string; numeric "code"
			// in this shape is the HTTP status, not the error code.
			var s string
			if err := json.Unmarshal(flat.Code, &s); err == nil {
				code = s
			}
		}
		apiErr.Code = ErrorCode(code)
		apiErr.Message = firstNonEmpty(flat.Message, flat.Msg, flat.Detail)
		if apiErr.Code != "" || apiErr.Message != "" {
			return apiErr
		}
	}

	// Fall back to the raw body, truncated.
	snippet := string(body)
	if len(snippet) > 512 {
		snippet = snippet[:512] + "..."
	}
	apiErr.Message = strings.TrimSpace(snippet)
	return apiErr
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}
