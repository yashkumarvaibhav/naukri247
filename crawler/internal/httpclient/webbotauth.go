package httpclient

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/net/idna"
)

const signatureAgent = `"https://naukri247.tech"`

// WebBotAuth holds one Ed25519 key for the lifetime of a crawler invocation.
type WebBotAuth struct {
	private ed25519.PrivateKey
	public  WebBotPublicKey
}

// WebBotPublicKey contains only public values, suitable for sharing.
type WebBotPublicKey struct {
	JWK struct {
		Crv string `json:"crv"`
		Kty string `json:"kty"`
		X   string `json:"x"`
	} `json:"jwk"`
	KeyID string `json:"keyid"`
}

func webBotPublicKey(key ed25519.PublicKey) WebBotPublicKey {
	var public WebBotPublicKey
	public.JWK.Crv = "Ed25519"
	public.JWK.Kty = "OKP"
	public.JWK.X = base64.RawURLEncoding.EncodeToString(key)
	// RFC 7638 and RFC 8037 require just the public members in sorted order.
	canonical := `{"crv":"Ed25519","kty":"OKP","x":"` + public.JWK.X + `"}`
	digest := sha256.Sum256([]byte(canonical))
	public.KeyID = base64.RawURLEncoding.EncodeToString(digest[:])
	return public
}

// LoadWebBotAuth reads a private PKCS#8 Ed25519 PEM. An empty path disables
// signing. Error messages deliberately omit the path and all key contents.
func LoadWebBotAuth(path string) (*WebBotAuth, error) {
	if path == "" {
		return nil, nil
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("configured Web Bot Auth key must be a readable regular file")
	}
	file, err := os.Open(path) // #nosec G304 G703 -- explicitly configured local key file.
	if err != nil {
		return nil, errors.New("cannot open Web Bot Auth key file")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("configured Web Bot Auth key must be a regular file with owner-only permissions (0600 recommended)")
	}
	data, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil || len(data) > 4096 {
		return nil, errors.New("cannot read Web Bot Auth key file")
	}
	block, rest := pem.Decode(bytes.TrimSpace(data))
	if block == nil || block.Type != "PRIVATE KEY" || len(block.Headers) != 0 ||
		!bytes.HasPrefix(bytes.TrimSpace(data), []byte("-----BEGIN "+block.Type+"-----")) ||
		len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("configured Web Bot Auth key must be a PKCS#8 Ed25519 PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	private, ok := key.(ed25519.PrivateKey)
	if err != nil || !ok {
		return nil, errors.New("configured Web Bot Auth key must be a PKCS#8 Ed25519 PEM")
	}
	public := webBotPublicKey(private.Public().(ed25519.PublicKey))
	return &WebBotAuth{private: private, public: public}, nil
}

func (s *WebBotAuth) PublicKey() WebBotPublicKey { return s.public }

func requestAuthority(req *http.Request) (string, error) {
	rawHost := req.Host
	if rawHost == "" {
		rawHost = req.URL.Host
	}
	u := url.URL{Host: rawHost}
	host := strings.ToLower(u.Hostname())
	if !strings.HasPrefix(rawHost, "[") {
		var err error
		host, err = idna.ToASCII(host)
		if err != nil {
			return "", errors.New("cannot normalize Web Bot Auth request authority")
		}
	}
	port := u.Port()
	if port != "" && !(req.URL.Scheme == "https" && port == "443") && !(req.URL.Scheme == "http" && port == "80") {
		return net.JoinHostPort(host, port), nil
	}
	if strings.HasPrefix(rawHost, "[") {
		return "[" + host + "]", nil
	}
	return host, nil
}

func webBotSignatureBase(authority, keyID, nonce string, created int64) (string, string) {
	params := fmt.Sprintf(`("@authority" "signature-agent");created=%d;expires=%d;keyid="%s";alg="ed25519";nonce="%s";tag="web-bot-auth"`,
		created, created+60, keyID, nonce)
	base := `"@authority": ` + authority + "\n" +
		`"signature-agent": ` + signatureAgent + "\n" +
		`"@signature-params": ` + params
	return base, params
}

func (s *WebBotAuth) sign(req *http.Request) error {
	if s == nil {
		return nil
	}
	authority, err := requestAuthority(req)
	if err != nil {
		return err
	}
	var nonce [16]byte
	_, _ = rand.Read(nonce[:]) // crypto/rand.Read always fills the buffer or terminates.
	s.signAt(req.Header, authority, base64.RawURLEncoding.EncodeToString(nonce[:]), time.Now().Unix())
	return nil
}

func (s *WebBotAuth) signAt(headers http.Header, authority, nonce string, created int64) {
	base, params := webBotSignatureBase(authority, s.public.KeyID, nonce, created)
	headers.Set("Signature-Agent", signatureAgent)
	headers.Set("Signature-Input", "sig1="+params)
	sig := ed25519.Sign(s.private, []byte(base))
	headers.Set("Signature", "sig1=:"+base64.StdEncoding.EncodeToString(sig)+":")
}

// Transport signs a copy of each request for a caller outside the crawl
// scheduler, such as the optional Healthchecks heartbeat.
func (s *WebBotAuth) Transport(next http.RoundTripper) http.RoundTripper {
	if s == nil {
		return next
	}
	return webBotTransport{signer: s, next: next}
}

type webBotTransport struct {
	signer *WebBotAuth
	next   http.RoundTripper
}

func (t webBotTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	if err := t.signer.sign(req); err != nil {
		closeRequestBody(req)
		return nil, err
	}
	return t.next.RoundTrip(req)
}
