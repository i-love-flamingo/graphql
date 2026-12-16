// Package safe marks errors whose message may be shown to GraphQL clients.
package safe

import "errors"

// Error is an error with a client-safe message.
type Error interface {
	error
	Safe() string
}

type safeError struct {
	err      error
	msg      string
	verbatim bool
}

// New returns a client-safe sentinel; clients receive the full text of the outermost error wrapping it.
func New(msg string) error {
	return &safeError{err: errors.New(msg), msg: msg, verbatim: true} //nolint:err113 // sentinel constructor
}

// Expose wraps err and shows clients exactly msg; err stays available for logs and errors.Is/As.
func Expose(err error, msg string) error {
	if err == nil {
		return nil
	}

	return &safeError{err: err, msg: msg}
}

// IsVerbatim reports whether the chain contains a sentinel created by New.
func IsVerbatim(err error) bool {
	var se *safeError

	return errors.As(err, &se) && se.verbatim
}

func (e *safeError) Error() string {
	return e.err.Error()
}

func (e *safeError) Unwrap() error {
	return e.err
}

func (e *safeError) Safe() string {
	return e.msg
}
