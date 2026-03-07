package bessai

import (
	"fmt"
	"net/http"
)

// BessAIError is the base error type for all SDK errors.
type BessAIError struct {
	Message    string
	StatusCode int
	Body       map[string]interface{}
}

func (e *BessAIError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("BessAIError %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("BessAIError: %s", e.Message)
}

// AuthenticationError (401).
type AuthenticationError struct{ BessAIError }

// PermissionDeniedError (403).
type PermissionDeniedError struct{ BessAIError }

// NotFoundError (404).
type NotFoundError struct{ BessAIError }

// ValidationError (422).
type ValidationError struct {
	BessAIError
	Errors []interface{}
}

// RateLimitError (429).
type RateLimitError struct {
	BessAIError
	RetryAfter float64 // seconds
}

// InternalServerError (500).
type InternalServerError struct{ BessAIError }

// ConnectionError represents a network connectivity failure.
type ConnectionError struct{ BessAIError }

// TimeoutError represents a request timeout.
type TimeoutError struct{ BessAIError }

// raiseForStatus maps HTTP status codes to typed errors.
func raiseForStatus(statusCode int, body map[string]interface{}) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}

	msg := http.StatusText(statusCode)
	if detail, ok := body["detail"]; ok {
		switch v := detail.(type) {
		case string:
			msg = v
		case []interface{}:
			if len(v) > 0 {
				msg = fmt.Sprintf("%v", v)
			}
		}
	}

	base := BessAIError{Message: msg, StatusCode: statusCode, Body: body}

	switch statusCode {
	case 401:
		return &AuthenticationError{BessAIError: base}
	case 403:
		return &PermissionDeniedError{BessAIError: base}
	case 404:
		return &NotFoundError{BessAIError: base}
	case 422:
		ve := &ValidationError{BessAIError: base}
		if detail, ok := body["detail"]; ok {
			if arr, ok := detail.([]interface{}); ok {
				ve.Errors = arr
			}
		}
		return ve
	case 429:
		return &RateLimitError{BessAIError: base}
	case http.StatusInternalServerError:
		return &InternalServerError{BessAIError: base}
	default:
		return &base
	}
}
