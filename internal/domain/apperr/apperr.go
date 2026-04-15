package apperr

import (
	"errors"
	"fmt"
)

// Kind classifies failures into stable categories for exit-code mapping.
type Kind string

const (
	KindInvalidUsage   Kind = "invalid_usage"
	KindPrecondition   Kind = "precondition_failed"
	KindNetworkAuth    Kind = "network_auth_error"
	KindGitFailure     Kind = "git_failure"
	KindInterruptedTxn Kind = "interrupted_transaction"
	KindInternal       Kind = "internal_error"
)

// Error is a normalized application error.
type Error struct {
	Kind    Kind
	Message string
	Hint    string
	Cause   error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause == nil {
		return fmt.Sprintf("%s: %s", e.Kind, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Kind, e.Message, e.Cause)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func New(kind Kind, message string, hint string) *Error {
	return &Error{
		Kind:    kind,
		Message: message,
		Hint:    hint,
		Cause:   nil,
	}
}

func Wrap(kind Kind, message string, hint string, cause error) *Error {
	return &Error{
		Kind:    kind,
		Message: message,
		Hint:    hint,
		Cause:   cause,
	}
}

func Normalize(err error) *Error {
	if err == nil {
		return nil
	}

	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}

	return Wrap(KindInternal, "unexpected failure", "Run with --debug and inspect logs.", err)
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}

	kind := Normalize(err).Kind
	switch kind {
	case KindInvalidUsage:
		return 2
	case KindPrecondition:
		return 3
	case KindNetworkAuth:
		return 4
	case KindGitFailure:
		return 5
	case KindInterruptedTxn:
		return 6
	default:
		return 1
	}
}
