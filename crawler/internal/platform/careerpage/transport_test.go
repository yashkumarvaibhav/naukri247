package careerpage

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestSignedAndPaced(t *testing.T) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "signer.pem")
	if err = os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	signer, err := httpclient.LoadWebBotAuth(file)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var times []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		times = append(times, time.Now())
		if r.Header.Get("Signature") == "" || r.Header.Get("User-Agent") != version.UserAgent || r.Method != http.MethodGet {
			t.Error("unsigned or unexpected request")
		}
		switch r.URL.RequestURI() {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/work?lang=en":
			_, _ = io.WriteString(w, `<a href="/jobs/1">Software Engineer</a>`)
		case "/jobs/1":
			_, _ = io.WriteString(w, proof)
		default:
			t.Error(r.URL)
		}
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, WebBotAuth: signer, HostRPS: 1000})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	if _, err = (Source{}).Fetch(ctx, c, board("links")); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(times) != 3 || times[2].Sub(times[0]) < 1800*time.Millisecond {
		t.Fatal(times)
	}
}
