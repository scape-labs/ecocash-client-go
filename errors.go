package ecocash

import (
	"fmt"
	"strings"
)

// ErrorKind classifies failures so payment processors can decide whether to
// retry, decline, or surface validation feedback to callers.
type ErrorKind string

const (
	ErrorKindNetwork  ErrorKind = "network"
	ErrorKindHTTP     ErrorKind = "http"
	ErrorKindProvider ErrorKind = "provider"
)

// APIError is returned for network, HTTP, and provider-level failures.
type APIError struct {
	Op           string
	Kind         ErrorKind
	StatusCode   int
	ResponseCode string
	Message      string
	Body         []byte
	Err          error
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	parts := []string{}
	if e.Op != "" {
		parts = append(parts, e.Op)
	}
	if e.Kind != "" {
		parts = append(parts, string(e.Kind))
	}
	if e.StatusCode != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.ResponseCode != "" {
		parts = append(parts, fmt.Sprintf("response_code=%s", e.ResponseCode))
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	if len(parts) == 0 {
		return "ecocash api error"
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns the underlying transport error when one is present.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ValidationError is returned before any HTTP request is made when input is
// missing or malformed.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s %s", e.Field, e.Message)
}
