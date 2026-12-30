package httpclient

import "errors"

// Only a failed job wire hop or response read can create this marker.
// In particular, a dial error from a peer policy or a database is not one.
type jobTransportError struct {
	host, category string
	cause          error
}

func (e *jobTransportError) Error() string { return "job request: " + e.category }
func (e *jobTransportError) Unwrap() error { return e.cause }

// url.Error.Timeout delegates to its immediate cause.
func (e *jobTransportError) Timeout() bool { return e.category == "timeout" }

func jobTransportFailure(host string, err error) error {
	if errors.Is(err, ErrCareerRequest) || errors.Is(err, ErrCurlUnavailable) {
		return err
	}
	category := transportCategory(err)
	if !transientCategory(category) {
		return err
	}
	return &jobTransportError{host: host, category: category, cause: err}
}

// JobTransportCategory returns a safe diagnostic for a failed job request.
// Empty means the error supplies no evidence for a late transport retry.
func JobTransportCategory(err error) string {
	var failure *jobTransportError
	if errors.As(err, &failure) {
		return failure.category
	}
	return ""
}
