package httpclient

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRobotsTransportDiagnostics(t *testing.T) {
	const private = "https://user:private@other.invalid/policy?token=private\nbody-private"
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"lookup", &net.OpError{Op: "dial", Err: &net.DNSError{Name: private, Err: "no such host"}}, "dns"},
		{"refused", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, "connection"},
		{"reset", syscall.ECONNRESET, "connection"},
		{"certificate", &tls.CertificateVerificationError{Err: errors.New(private)}, "tls"},
		{"authority", x509.UnknownAuthorityError{}, "tls"},
		{"record", tls.RecordHeaderError{Msg: private}, "tls"},
		{"deadline", context.DeadlineExceeded, "timeout"},
		{"lookup_timeout", &net.DNSError{Name: private, IsTimeout: true}, "timeout"},
		{"transport_cancel", context.Canceled, "cancelled"},
		{"untyped", errors.New("dial timeout tls dns " + private), "unknown"},
		{"curl_lookup", &CurlError{Code: 6, Message: private}, "dns"},
		{"curl_connect", &CurlError{Code: 7, Message: private}, "connection"},
		{"curl_handshake", &CurlError{Code: 35, Message: private}, "tls"},
		{"curl_certificate", &CurlError{Code: 60, Message: private}, "tls"},
		{"curl_timeout", &CurlError{Code: 28, Message: private}, "timeout"},
		{"curl_other", &CurlError{Code: 99, Message: "timeout " + private}, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := "board.invalid"
			via := ""
			if strings.HasPrefix(tc.name, "curl_") {
				host, via = "fake.wd1.myworkdayjobs.com", "curl"
			}
			dir := t.TempDir()
			c := New(Options{RobotsCacheDir: dir, MaxRetries: 3})
			calls := 0
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == "/other" {
					return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
				}
				calls++
				if req.URL.RequestURI() != "/robots.txt" {
					t.Fatal("unexpected job or query sent")
				}
				return nil, &url.Error{Op: "Get", URL: private, Err: tc.err}
			})
			for range 2 {
				_, err := c.Get(context.Background(), "https://user:private@"+host+"/jobs?token=private", nil)
				var failure *RobotsFailure
				if !errors.Is(err, ErrRobotsUnavailable) || !errors.As(err, &failure) || failure.Category() != tc.want ||
					err.Error() != "robots.txt unavailable: "+tc.want {
					t.Fatal("unexpected or unsafe robots failure")
				}
				var network net.Error
				if (errors.As(err, &network) && network.Timeout()) != (tc.want == "timeout") {
					t.Fatal("timeout contract changed")
				}
			}
			findings := c.Findings()
			if len(findings) != 1 || !findings[0].DisallowAll || findings[0].Status != 0 || findings[0].Error != tc.want ||
				findings[0].CacheError || findings[0].CacheHit || findings[0].RobotsURL != "https://"+host+"/robots.txt" {
				t.Fatal("wrong robots finding")
			}
			out, err := json.Marshal(findings)
			if err != nil || strings.Contains(string(out), "private") {
				t.Fatal("unsafe finding")
			}
			files, err := os.ReadDir(dir)
			m := c.Metrics()[host]
			if err != nil || len(files) > 1 || calls != 1 || m.Via != via || m.Requests != 1 || m.TransportErrors != 1 {
				t.Fatal("unexpected cache write, wire or request count")
			}
			c.RecheckLateRobots()
			for range 2 {
				if _, err := c.Get(context.Background(), "https://"+host+"/other", nil); (err == nil) != transientCategory(tc.want) {
					t.Fatalf("late lookup: %v", err)
				}
			}
			wantCalls := 2
			if tc.want == "unknown" || tc.want == "cancelled" {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Fatalf("robots requests=%d, want %d", calls, wantCalls)
			}
		})
	}
}

func TestRobotsCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{HostRPS: 1000})
	calls := 0
	c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.Path != "/robots.txt" {
			t.Fatal("unexpected job request")
		}
		if calls == 1 {
			cancel()
			return nil, req.Context().Err()
		}
		return nil, syscall.ECONNREFUSED
	})
	const jobs = "https://board.invalid/jobs"
	_, err := c.Get(ctx, jobs, nil)
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrRobotsUnavailable) || c.Findings()[0].Error != "cancelled" {
		t.Fatal("caller cancellation was lost")
	}
	_, err = c.Get(context.Background(), jobs, nil)
	if calls != 2 || !errors.Is(err, ErrRobotsUnavailable) || c.Findings()[0].Error != "connection" {
		t.Fatal("cancelled policy reused")
	}
}

func TestRobotsCacheDiagnostics(t *testing.T) {
	const origin = "https://board.invalid"
	for _, tc := range []struct {
		name                   string
		cacheError, fetchFails bool
	}{
		{"missing", false, true},
		{"expired", false, true},
		{"corrupt", true, true},
		{"replaced", true, false},
		{"unreadable", true, true},
		{"write", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(origin+"/robots.txt"))))
			var err error
			switch tc.name {
			case "expired":
				now := time.Now()
				err = saveRobotsRecord(path, robotsRecord{Status: 200, Fetched: now.Add(-2 * time.Hour), Expires: now.Add(-time.Hour)})
			case "corrupt", "replaced":
				err = os.WriteFile(path, []byte("private-cache"), 0600)
			case "unreadable":
				err = os.Mkdir(path, 0700)
			}
			if err != nil {
				t.Fatal(err)
			}
			c := New(Options{RobotsCacheDir: dir, HostRPS: 1000})
			calls := 0
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.Path != "/robots.txt" {
					if tc.fetchFails {
						t.Fatal("job sent without policy")
					}
				} else if tc.fetchFails {
					return nil, &net.DNSError{Err: "private-wire"}
				} else if tc.name == "write" {
					// Force rename to fail after an ordinary miss.
					if err := os.Mkdir(path, 0700); err != nil {
						t.Fatal(err)
					}
				}
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("User-agent: *\nAllow: /\n"))}, nil
			})
			_, err = c.Get(context.Background(), origin+"/jobs", nil)
			f := c.Findings()[0]
			if f.CacheHit || f.CacheError != tc.cacheError || f.DisallowAll != tc.fetchFails {
				t.Fatal("cache and fetch evidence conflated")
			}
			if tc.fetchFails {
				if calls != 1 || !errors.Is(err, ErrRobotsUnavailable) || f.Error != "dns" {
					t.Fatal("missing fetch failure")
				}
			} else if err != nil || calls != 2 || f.Error != "" || f.Status != 200 {
				t.Fatal("cache failure changed policy")
			}
		})
	}
}

func TestRobotsRedirectChallengeRedaction(t *testing.T) {
	c := New(Options{MaxRetries: 3})
	calls := 0
	c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
		calls++
		switch req.URL.Path {
		case "/robots.txt":
			return &http.Response{StatusCode: 302, Header: http.Header{
				"Location": {"https://user:private@policy.invalid/check?token=private"},
			}, Body: http.NoBody}, nil
		case "/check":
			return &http.Response{StatusCode: 403, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("private-body"))}, nil
		default:
			t.Fatal("job requested after robots challenge")
			return nil, nil
		}
	})
	for range 2 {
		_, err := c.Get(context.Background(), "https://board.invalid/jobs", nil)
		var challenge *ChallengeError
		if !errors.As(err, &challenge) || challenge.Status != 403 || strings.Contains(err.Error(), "private") {
			t.Fatal("challenge lost or unsafe error")
		}
	}
	f := c.Findings()[0]
	if calls != 2 || !f.DisallowAll || f.Status != 403 || f.Error != "host policy.invalid challenged (http 403)" {
		t.Fatal("unexpected challenge finding or retry")
	}
}
