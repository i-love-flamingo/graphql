package safe

import "errors"

type Error interface {
	error
	Safe() string
}

type safeError struct {
	err      error
	msg      string
	verbatim bool
}

func New(msg string) error {
	return &safeError{err: errors.New(msg), msg: msg, verbatim: true} //nolint:err113 // sentinel constructor
}

func Expose(err error, msg string) error {
	if err == nil {
		return nil
	}

	return &safeError{err: err, msg: msg}
}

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
