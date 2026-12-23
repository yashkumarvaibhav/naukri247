package store

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

type startupPool struct {
	err           error
	pings, closes int
}

func (p *startupPool) Ping(context.Context) error {
	p.pings++
	return p.err
}

func (p *startupPool) Close() { p.closes++ }

func TestPingOrClose(t *testing.T) {
	const marker = "PRIVATE_MARKER"
	auth := &pgconn.PgError{Code: "28P01", Message: marker, Detail: marker}
	cert := &tls.CertificateVerificationError{Err: errors.New(marker)}
	reset := &net.OpError{Op: "read", Net: marker, Err: os.NewSyscallError(marker, syscall.ECONNRESET)}
	for _, tc := range []struct {
		name  string
		err   error
		cause string
		retry bool
	}{
		{"reset", reset, "connection_reset", true},
		{"refused", syscall.ECONNREFUSED, "connection_refused", false},
		{"unreachable", syscall.ENETUNREACH, "network_unreachable", false},
		{"timeout", &net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}, "network_timeout", true},
		{"dns temporary", &net.DNSError{IsTemporary: true, Name: marker}, "dns_temporary", true},
		{"fallbacks", errors.Join(reset, syscall.ETIMEDOUT, syscall.ECONNABORTED), "network_transient", true},
		{"missing", &net.DNSError{IsNotFound: true, Name: marker}, "dns", false},
		{"dns", &net.DNSError{Err: marker, Server: marker}, "dns", false},
		{"auth", auth, "authentication", false},
		{"server", &pgconn.PgError{Code: "08006", Message: marker}, "server", false},
		{"configuration", pgconn.NewParseConfigError(marker, marker, reset), "configuration", false},
		{"certificate", cert, "tls", false},
		{"roots", x509.SystemRootsError{Err: reset}, "tls", false},
		{"cancel", context.Canceled, "canceled", false},
		{"deadline", &net.DNSError{IsTimeout: true, UnwrapErr: context.DeadlineExceeded}, "deadline", false},
		{"opaque", errors.New("connection reset by peer " + marker), "unknown", false},
		{"unknown dial", &net.OpError{Op: "dial", Err: errors.New(marker)}, "unknown", false},
		{"mixed auth", errors.Join(reset, auth), "authentication", false},
		{"mixed tls", errors.Join(cert, reset), "tls", false},
		{"mixed deadline", errors.Join(reset, context.DeadlineExceeded), "deadline", false},
		{"mixed unknown", errors.Join(reset, errors.New(marker)), "unknown", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pool := &startupPool{err: fmt.Errorf(marker+": %w", tc.err)}
			err := pingOrClose(context.Background(), pool)
			failure, ok := err.(*OpenError)
			if !ok || failure.Stage() != "ping" || failure.Cause() != tc.cause || failure.Transient() != tc.retry {
				t.Fatal("wrong ping classification or retry decision")
			}
			if pool.pings != 1 || pool.closes != 1 {
				t.Fatal("failed pool must be pinged and closed once")
			}
			if err.Error() != "database ping failed" || errors.Unwrap(err) != nil ||
				strings.Contains(fmt.Sprintf("%#v", err), marker) {
				t.Fatal("open retained sensitive data or changed its public message")
			}
		})
	}
	pool := &startupPool{}
	if pingOrClose(context.Background(), pool) != nil || pool.pings != 1 || pool.closes != 0 {
		t.Fatal("successful pool must remain open")
	}
}

func TestOpenParseFailure(t *testing.T) {
	// Invalid syntax fails before pool creation.
	st, err := Open(context.Background(), "invalid PRIVATE_MARKER")
	failure, ok := err.(*OpenError)
	if st != nil || !ok || failure.Stage() != "parse" || failure.Cause() != "configuration" ||
		failure.Transient() || err.Error() != "parse database url" || errors.Unwrap(err) != nil {
		t.Fatal("expected a sanitized, permanent parse failure")
	}
}
