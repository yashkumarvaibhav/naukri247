package httpclient

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"syscall"
)

// RobotsFailure carries only controlled text into reports. The cause preserves
// the existing status, timeout and retry signals without formatting a URL
// error, curl stderr, or any other wire error into the message.
type RobotsFailure struct {
	category string
	detail   string
	cause    error
}

func (e *RobotsFailure) Error() string        { return ErrRobotsUnavailable.Error() + ": " + e.detail }
func (e *RobotsFailure) Is(target error) bool { return target == ErrRobotsUnavailable }
func (e *RobotsFailure) Unwrap() error        { return e.cause }

// Category is a single safe token for the board log.
func (e *RobotsFailure) Category() string { return e.category }

// Transient reports whether a failed robots fetch qualifies for the late pass.
func (e *RobotsFailure) Transient() bool {
	var status *StatusError
	return transientCategory(e.category) || e.category == "http" && errors.As(e.cause, &status) &&
		status.Status >= 500 && status.Status < 600 && !errors.Is(e.cause, ErrRetryAfterTooLong)
}

func transientCategory(category string) bool {
	switch category {
	case "tls", "connection", "dns", "timeout":
		return true
	}
	return false
}

// Use typed evidence only. For example, a DNS timeout is a timeout, and
// unknown send/receive errors don't establish a failed connection attempt.
func transportCategory(err error) string {
	var network net.Error
	var curl *CurlError
	var dns *net.DNSError
	var op *net.OpError
	var cert *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	var alert tls.AlertError
	var authority x509.UnknownAuthorityError
	var invalid x509.CertificateInvalidError
	var hostname x509.HostnameError
	switch {
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, syscall.ETIMEDOUT),
		errors.As(err, &network) && network.Timeout():
		return "timeout"
	case errors.As(err, &curl):
		switch curl.Code {
		case 5, 6:
			return "dns"
		case 7:
			return "connection"
		case 28:
			return "timeout"
		case 35, 51, 53, 54, 58, 59, 60, 66, 77, 80, 82, 83, 90, 91, 98:
			return "tls"
		}
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert), errors.As(err, &record), errors.As(err, &alert),
		errors.As(err, &authority), errors.As(err, &invalid), errors.As(err, &hostname):
		return "tls"
	case errors.As(err, &op) && op.Op == "dial", errors.Is(err, syscall.ECONNREFUSED),
		errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.ECONNABORTED),
		errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		return "connection"
	}
	return "unknown"
}
