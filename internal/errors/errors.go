package errors

type Unauthorized interface {
	Unauthorized() bool
}

func IsUnauthorized(err error) bool {
	_, ok := err.(Unauthorized)
	return ok
}

type ErrUnauthorized struct {
	err error
}

func (e ErrUnauthorized) Unauthorized() bool { return true }

func (e ErrUnauthorized) Error() string {
	return e.err.Error()
}

// NewErrUnauthorized returns nil when err is nil.  It returns
// error rather than *ErrUnauthorized so a nil result is a nil error.
func NewErrUnauthorized(err error) error {
	if err == nil {
		return nil
	}
	return &ErrUnauthorized{err: err}
}
