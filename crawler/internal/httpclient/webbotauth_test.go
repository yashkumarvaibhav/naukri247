package httpclient

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func rfc8037Signer(t *testing.T) *WebBotAuth {
	t.Helper()
	// Publicly documented test-only seed from RFC 8037 A.1.
	seed, err := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc4" + "4449c5697b326919703bac031cae7f60")
	if err != nil {
		t.Fatal(err)
	}
	private := ed25519.NewKeyFromSeed(seed)
	return &WebBotAuth{private: private, public: webBotPublicKey(private.Public().(ed25519.PublicKey))}
}

func signatureBytes(t *testing.T, headers http.Header) []byte {
	t.Helper()
	raw, ok := strings.CutPrefix(headers.Get("Signature"), "sig1=:")
	if !ok || !strings.HasSuffix(raw, ":") {
		t.Fatalf("bad signature field %q", headers.Get("Signature"))
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(raw, ":"))
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

func TestWebBotAuthKnownAnswer(t *testing.T) {
	signer := rfc8037Signer(t)
	public := signer.PublicKey()
	const keyID = "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"
	if public.KeyID != keyID || public.JWK.X != "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo" {
		t.Fatalf("RFC 8037 A.3 mismatch: %+v", public)
	}
	req := httptest.NewRequest(http.MethodGet, "https://ExAmPlE.com:443/path", nil)
	authority, err := requestAuthority(req)
	if err != nil || authority != "example.com" {
		t.Fatalf("authority=%q err=%v", authority, err)
	}
	const created = 1735689600
	const nonce = "AAECAwQFBgcICQoLDA0ODw"
	const params = `("@authority" "signature-agent");created=1735689600;expires=1735689660;keyid="kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k";alg="ed25519";nonce="AAECAwQFBgcICQoLDA0ODw";tag="web-bot-auth"`
	const want = `"@authority": example.com
"signature-agent": "https://naukri247.tech"
"@signature-params": ` + params
	got, _ := webBotSignatureBase(authority, public.KeyID, nonce, created)
	if got != want {
		t.Fatalf("signature base\ngot  %q\nwant %q", got, want)
	}
	signer.signAt(req.Header, authority, nonce, created)
	if req.Header.Get("Signature-Input") != "sig1="+params || req.Header.Get("Signature-Agent") != `"https://naukri247.tech"` {
		t.Fatalf("wrong Web Bot Auth headers: %v", req.Header)
	}
	sig := signatureBytes(t, req.Header)
	pub := signer.private.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pub, []byte(want), sig) {
		t.Fatal("signature did not verify")
	}
	tampered := strings.Replace(want, "example.com", "other.example", 1)
	if ed25519.Verify(pub, []byte(tampered), sig) {
		t.Fatal("signature verified after tampering with the authority")
	}
}

func TestLoadWebBotAuthFailsClosed(t *testing.T) {
	if signer, err := LoadWebBotAuth(""); signer != nil || err != nil {
		t.Fatalf("empty path: signer present=%t err=%v", signer != nil, err)
	}
	path := filepath.Join(t.TempDir(), "test-key")
	if _, err := LoadWebBotAuth(path); err == nil {
		t.Fatal("accepted a nonexistent key")
	}
	if err := os.WriteFile(path, []byte("broken test key"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWebBotAuth(path); err == nil || strings.Contains(err.Error(), "broken test key") {
		t.Fatalf("invalid key error: %v", err)
	}
	expected := rfc8037Signer(t)
	der, err := x509.MarshalPKCS8PrivateKey(expected.private)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	signer, err := LoadWebBotAuth(path)
	if err != nil || signer.PublicKey() != expected.PublicKey() {
		t.Fatalf("cannot load test key: %v", err)
	}
	if err := os.Chmod(path, 0640); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWebBotAuth(path); err == nil {
		t.Fatal("accepted a group-readable key")
	}
}

func TestWebBotAuthResignsRobotsRedirectForBothWires(t *testing.T) {
	nonceField := regexp.MustCompile(`;nonce="([A-Za-z0-9_-]+)";`)
	signer := rfc8037Signer(t)
	for _, wire := range []string{"go", "curl"} {
		t.Run(wire, func(t *testing.T) {
			received := make(chan string, 3)
			verify := func(r *http.Request) {
				t.Helper()
				agent := r.Header.Get("Signature-Agent")
				params, ok := strings.CutPrefix(r.Header.Get("Signature-Input"), "sig1=")
				match := nonceField.FindStringSubmatch(params)
				if r.UserAgent() != version.UserAgent || agent != signatureAgent || !ok || len(match) != 2 {
					t.Error("request lacked the honest UA or a signed nonce")
					return
				}
				// httptest uses a different nondefault port for each authority.
				base := `"@authority": ` + r.Host + "\n" + `"signature-agent": ` + agent + "\n" + `"@signature-params": ` + params
				sig, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Signature"), "sig1=:"), ":"))
				if err != nil || !ed25519.Verify(signer.private.Public().(ed25519.PublicKey), []byte(base), sig) {
					t.Errorf("signature fails for %s%s", r.Host, r.URL.Path)
				}
				received <- match[1]
			}
			destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				verify(r)
				_, _ = io.WriteString(w, "User-agent: *\nDisallow:\n")
			}))
			defer destination.Close()
			source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				verify(r)
				if r.URL.Path == "/robots.txt" {
					http.Redirect(w, r, destination.URL+"/robots.txt", http.StatusFound)
					return
				}
				body, _ := io.ReadAll(r.Body)
				if r.Method != http.MethodPost || string(body) != `{"test":true}` {
					t.Error("signed POST body or method changed")
				}
			}))
			defer source.Close()
			options := Options{WebBotAuth: signer, UserAgent: version.UserAgent, HostRPS: 1000}
			client := New(options)
			if wire == "curl" {
				client = curlClient(t, options)
			}
			res, err := client.PostJSON(context.Background(), source.URL+"/jobs", []byte(`{"test":true}`), nil)
			if err != nil || res.Status != http.StatusOK || len(received) != 3 {
				t.Fatalf("status=%d err=%v signed hops=%d", res.Status, err, len(received))
			}
			first, redirected, post := <-received, <-received, <-received
			if first == redirected || first == post || redirected == post {
				t.Fatal("signature nonce reused across hops")
			}
		})
	}
}

func TestWebBotAuthReusesGoConnection(t *testing.T) {
	type request struct {
		remoteAddr string
		signature  string
	}
	requests := make(chan request, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		requests <- request{r.RemoteAddr, r.Header.Get("Signature")}
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	client := New(Options{WebBotAuth: rfc8037Signer(t), UserAgent: version.UserAgent, HostRPS: 1000})
	for _, path := range []string{"/jobs/first", "/jobs/second"} {
		res, err := client.Get(context.Background(), server.URL+path, nil)
		if err != nil || res.Status != http.StatusOK || string(res.Body) != "ok" {
			t.Fatalf("%s: status=%d body=%q err=%v", path, res.Status, res.Body, err)
		}
	}
	if len(requests) != 2 {
		t.Fatalf("received %d job requests, want 2", len(requests))
	}
	first, second := <-requests, <-requests
	if first.signature == "" || second.signature == "" || first.signature == second.signature {
		t.Fatal("expected a fresh signature on each job request")
	}
	if first.remoteAddr != second.remoteAddr {
		t.Fatalf("job requests used different TCP connections: %s and %s", first.remoteAddr, second.remoteAddr)
	}
}

func TestCurlOmitsSignatureHeadersFromArgs(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "https://example.com/jobs", nil)
	signer := rfc8037Signer(t)
	if err := signer.sign(req); err != nil {
		t.Fatal(err)
	}
	args, file, err := curlArgs(req, time.Second, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Signature", "Signature-Agent", "Signature-Input"} {
		value := req.Header.Get(name)
		for _, arg := range args {
			if strings.Contains(arg, name) || strings.Contains(arg, value) {
				t.Fatalf("%s appeared in curl argv", name)
			}
		}
		if value == "" || !strings.Contains(file, name+": "+value+"\n") {
			t.Fatalf("%s missing from curl's private headers", name)
		}
	}
}
