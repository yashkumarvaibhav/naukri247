package store

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"
)

// OpenError retains only fixed categories. In particular, do not wrap a pgx
// error: it can expose the connection configuration even without Error().
type OpenError struct {
	stage string
	cause string
}

// Error preserves the single-attempt messages used by other CLI commands.
func (e *OpenError) Error() string {
	switch e.stage {
	case "parse":
		return "parse database url"
	case "pool":
		return "connect to database"
	default:
		return "database ping failed"
	}
}

func (e *OpenError) Stage() string { return e.stage }
func (e *OpenError) Cause() string { return e.cause }

// PingFailure classifies the pool's initial acquire and ping. Pool construction
// itself only configures pgx and cannot establish a transient dial failure.
func PingFailure(err error) *OpenError {
	return &OpenError{stage: "ping", cause: DatabaseCause(err)}
}

func (e *OpenError) Transient() bool {
	return e.stage == "ping" && transientNetwork(e.cause)
}

// Refusal and unreachable routes can also indicate a wrong endpoint or
// network configuration. Diagnose them, but do not repeat the connection.
func transientNetwork(cause string) bool {
	switch cause {
	case "dns_temporary", "network_timeout", "connection_reset", "network_transient":
		return true
	}
	return false
}

// DatabaseCause never formats an error or matches message text. pgx joins
// multiple address/fallback failures, so every branch must establish a
// transient condition before another open is safe.
func DatabaseCause(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	}
	return databaseCause(err)
}

func databaseCause(err error) string {
	switch e := err.(type) {
	case *pgconn.ParseConfigError:
		return "configuration"
	case *pgconn.PgError:
		if strings.HasPrefix(e.Code, "28") {
			return "authentication"
		}
		return "server"
	case *tls.CertificateVerificationError, tls.RecordHeaderError, tls.AlertError,
		x509.UnknownAuthorityError, x509.CertificateInvalidError, x509.HostnameError,
		x509.SystemRootsError, x509.ConstraintViolationError, *x509.SystemRootsError,
		*x509.UnknownAuthorityError, *x509.CertificateInvalidError, *x509.HostnameError:
		return "tls"
	case *net.DNSError:
		if e.UnwrapErr == nil && !e.IsNotFound && (e.IsTimeout || e.IsTemporary) {
			return "dns_temporary"
		}
		return "dns"
	case *net.OpError:
		if e.Err == os.ErrDeadlineExceeded {
			return "network_timeout"
		}
		return databaseCause(e.Err)
	case interface{ Unwrap() []error }:
		var cause string
		for _, child := range e.Unwrap() {
			next := databaseCause(child)
			if !transientNetwork(next) {
				return next
			}
			if cause != "" && cause != next {
				next = "network_transient"
			}
			cause = next
		}
		if cause != "" {
			return cause
		}
	case interface{ Unwrap() error }:
		return databaseCause(e.Unwrap())
	case syscall.Errno:
		switch e {
		case syscall.ECONNRESET, syscall.ECONNABORTED:
			return "connection_reset"
		case syscall.ECONNREFUSED:
			return "connection_refused"
		case syscall.ENETUNREACH, syscall.EHOSTUNREACH:
			return "network_unreachable"
		case syscall.ETIMEDOUT:
			return "network_timeout"
		}
	}
	return "unknown"
}
