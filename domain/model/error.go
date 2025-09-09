package model

import "fmt"

type DomainError struct {
	Code    string
	Message string
	Cause   error
}

func (e *DomainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Cause
}

const (
	ErrorCodeInvalidURL    = "INVALID_URL"
	ErrorCodeFetchError    = "FETCH_ERROR"
	ErrorCodeParseError    = "PARSE_ERROR"
	ErrorCodeTimeout       = "TIMEOUT"
	ErrorCodeJSError       = "JS_RENDERING_ERROR"
	ErrorCodeDocsifyError  = "DOCSIFY_PARSE_ERROR"
)

func NewInvalidURLError(message string) *DomainError {
	return &DomainError{
		Code:    ErrorCodeInvalidURL,
		Message: message,
	}
}

func NewFetchError(message string, cause error) *DomainError {
	return &DomainError{
		Code:    ErrorCodeFetchError,
		Message: message,
		Cause:   cause,
	}
}

func NewParseError(message string, cause error) *DomainError {
	return &DomainError{
		Code:    ErrorCodeParseError,
		Message: message,
		Cause:   cause,
	}
}

func NewTimeoutError(message string) *DomainError {
	return &DomainError{
		Code:    ErrorCodeTimeout,
		Message: message,
	}
}

func NewJSError(message string, cause error) *DomainError {
	return &DomainError{
		Code:    ErrorCodeJSError,
		Message: message,
		Cause:   cause,
	}
}

func NewDocsifyError(message string, cause error) *DomainError {
	return &DomainError{
		Code:    ErrorCodeDocsifyError,
		Message: message,
		Cause:   cause,
	}
}