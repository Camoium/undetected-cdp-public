package cdp

import (
	"errors"
	"fmt"
)

var (
	ErrTimeout          = errors.New("operation timed out")
	ErrElementNotFound  = errors.New("element not found")
	ErrConnectionClose  = errors.New("connection closed")
	ErrNavigation       = errors.New("navigation failed")
	ErrBrowserClosed    = errors.New("browser closed")
	ErrInvalidSelector  = errors.New("invalid selector")
	ErrJSException      = errors.New("javascript exception")
	ErrCaptchaNotSolved = errors.New("captcha detected but could not be solved")
)

type Error struct {
	Op      string
	URL     string
	Cause   error
	Details string
}

func (e *Error) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Op, e.Cause.Error(), e.Details)
	}
	if e.URL != "" {
		return fmt.Sprintf("%s at %s: %s", e.Op, e.URL, e.Cause.Error())
	}
	return fmt.Sprintf("%s: %s", e.Op, e.Cause.Error())
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func (e *Error) Is(target error) bool {
	return errors.Is(e.Cause, target)
}

func wrapError(op string, cause error) error {
	return &Error{Op: op, Cause: cause}
}

func wrapErrorWithURL(op, url string, cause error) error {
	return &Error{Op: op, URL: url, Cause: cause}
}

func wrapErrorWithDetails(op string, cause error, details string) error {
	return &Error{Op: op, Cause: cause, Details: details}
}
