package careerpage

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Model an otherwise valid employer hostname resolving to loopback. A TLS
// certificate failure would be too late, so count connections before TLS.
func TestCareerPagePrivatePeer(t *testing.T) {
	var opened atomic.Int32
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			opened.Add(1)
		}
	}
	srv.StartTLS()
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	c := httpclient.New(httpclient.Options{})
	_, err := (Source{}).Fetch(ctx, c, board("links"))
	if err == nil || len(c.Findings()) != 1 || opened.Load() != 0 {
		t.Fatal("private peer reached or robots check skipped")
	}
}
