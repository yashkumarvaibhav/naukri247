package jsonld

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

func TestParadoxListRetriesATransient500Only(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		retryAfter string
		wantCalls  int32
	}{
		{"temporary_500", 500, "", 2},
		{"500_with_server_delay", 500, "30", 1},
		{"rate_limit", 429, "30", 1},
		{"forbidden", 403, "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				if calls.Add(1) == 1 {
					if tc.retryAfter != "" {
						w.Header().Set("Retry-After", tc.retryAfter)
					}
					w.WriteHeader(tc.status)
					return
				}
				_, _ = io.WriteString(w, "public list")
			}))
			defer server.Close()
			c := httpclient.New(httpclient.Options{HostRPS: 1000, MaxRetries: 3})
			body, err := readParadoxListPage(httpclient.WithCareerRequests(context.Background()), c, server.URL+"/jobs")
			if calls.Load() != tc.wantCalls || (err == nil) != (tc.wantCalls == 2) ||
				tc.wantCalls == 2 && string(body) != "public list" {
				t.Fatalf("calls=%d body=%q err=%v", calls.Load(), body, err)
			}
		})
	}
}
