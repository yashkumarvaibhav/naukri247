package httpclient

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

// curlClient sends every hop, including 127.0.0.1 test servers, through the
// real curl wire so the whole polite client runs on top of curl.
func curlClient(t *testing.T, opt Options) *Client {
	t.Helper()
	opt.UserAgent = version.UserAgent
	if opt.HostRPS == 0 {
		opt.HostRPS = 1000
	}
	if opt.Timeout == 0 {
		opt.Timeout = 10 * time.Second
	}
	c := New(opt)
	if err := c.curl.ready(); err != nil {
		t.Fatalf("these tests need the curl program: %v", err)
	}
	c.http.Transport = politeTransport{client: c, next: c.curl, workday: c.curl}
	return c
}

func robotsAllowAll(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/robots.txt" {
		return false
	}
	_, _ = io.WriteString(w, "User-agent: *\nDisallow:\n")
	return true
}

func headerNames(h http.Header) []string {
	var names []string
	for name := range h {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func TestNewSendsWorkdayThroughCurlAndOthersThroughGo(t *testing.T) {
	c := New(Options{})
	pt, ok := c.http.Transport.(politeTransport)
	if !ok {
		t.Fatalf("transport %T", c.http.Transport)
	}
	if wire, ok := pt.workday.(*curlTransport); !ok || wire != c.curl || c.CurlVersion() != "" {
		t.Fatalf("workday wire %T, version %q before any request", pt.workday, c.CurlVersion())
	}
	if _, ok := pt.next.(*http.Transport); !ok {
		t.Fatalf("go wire %T", pt.next)
	}
}

func TestOnlyWorkdayHopsUseTheCurlWire(t *testing.T) {
	c := New(Options{WorkdayGap: time.Millisecond, EightfoldGap: time.Millisecond, HostRPS: 1000})
	var mu sync.Mutex
	var viaCurl, viaGo []string
	record := func(list *[]string) roundTripFunc {
		return func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			*list = append(*list, req.Method+" "+req.URL.String())
			mu.Unlock()
			if req.URL.String() == "https://beta.wd5.myworkdayjobs.com/robots.txt" {
				return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://policy.example/rules.txt"}}, Body: http.NoBody}, nil
			}
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}, nil
		}
	}
	c.http.Transport = politeTransport{client: c, next: record(&viaGo), workday: record(&viaCurl)}
	ctx := context.Background()
	const alpha = "https://alpha.wd1.myworkdayjobs.com/wday/cxs/alpha/External"
	if _, err := c.PostJSON(ctx, alpha+"/jobs", []byte(`{"limit":20}`), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, alpha+"/job/Pune/Engineer_R1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "https://beta.wd5.myworkdayjobs.com/wday/cxs/beta/Careers/jobs", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "https://boards-api.greenhouse.io/v1/boards/acme/jobs", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(WithEightfoldRequests(ctx), "https://careers.acme.example/api/pcsx/search", nil); err != nil {
		t.Fatal(err)
	}
	wantCurl := []string{
		"GET https://alpha.wd1.myworkdayjobs.com/robots.txt",
		"POST " + alpha + "/jobs",
		"GET " + alpha + "/job/Pune/Engineer_R1",
		"GET https://beta.wd5.myworkdayjobs.com/robots.txt",
		"GET https://policy.example/rules.txt",
		"GET https://beta.wd5.myworkdayjobs.com/wday/cxs/beta/Careers/jobs",
	}
	wantGo := []string{
		"GET https://boards-api.greenhouse.io/robots.txt",
		"GET https://boards-api.greenhouse.io/v1/boards/acme/jobs",
		"GET https://careers.acme.example/robots.txt",
		"GET https://careers.acme.example/api/pcsx/search",
	}
	if !slices.Equal(viaCurl, wantCurl) || !slices.Equal(viaGo, wantGo) {
		t.Fatalf("curl wire %q\ngo wire %q", viaCurl, viaGo)
	}
	metrics := c.Metrics()
	if metrics["alpha.wd1.myworkdayjobs.com"].Via != "curl" || metrics["policy.example"].Via != "curl" ||
		metrics["boards-api.greenhouse.io"].Via != "" {
		t.Fatalf("metrics %+v", metrics)
	}
}

func TestMissingOrImpersonatingCurlFailsClosed(t *testing.T) {
	dir := t.TempDir()
	script := func(name, out string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\necho '"+out+"'\n"), 0o700); err != nil { // #nosec G306 -- test helper script.
			t.Fatal(err)
		}
		return path
	}
	for name, path := range map[string]string{
		"missing":     filepath.Join(dir, "no-curl-here"),
		"impersonate": script("curl-imp", "curl 8.1.1 (x86_64-pc-linux-gnu) libcurl/8.1.1 BoringSSL curl-impersonate-chrome"),
		"not curl":    script("wget", "GNU Wget 1.21.2 built on linux-gnu."),
	} {
		t.Run(name, func(t *testing.T) {
			c := New(Options{CurlPath: path, WorkdayGap: time.Millisecond, HostRPS: 1000})
			pt := c.http.Transport.(politeTransport)
			var goCalls []string
			pt.next = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				goCalls = append(goCalls, req.URL.Host)
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}, nil
			})
			c.http.Transport = pt
			var starts atomic.Int64
			ctx := WithRequestCount(context.Background(), &starts)
			_, err := c.PostJSON(ctx, "https://alpha.wd1.myworkdayjobs.com/wday/cxs/alpha/External/jobs", []byte(`{}`), nil)
			if !errors.Is(err, ErrCurlUnavailable) || !errors.Is(err, ErrRobotsUnavailable) {
				t.Fatalf("workday with %s curl: %v", name, err)
			}
			_, err = c.Get(ctx, "https://alpha.wd1.myworkdayjobs.com/robots.txt", nil)
			if !errors.Is(err, ErrCurlUnavailable) {
				t.Fatalf("second workday request: %v", err)
			}
			if starts.Load() != 0 || len(goCalls) != 0 || len(c.Metrics()) != 0 {
				t.Fatalf("requests=%d go wire=%q metrics=%+v", starts.Load(), goCalls, c.Metrics())
			}
			if _, err := c.Get(ctx, "https://other.example/jobs", nil); err != nil || len(goCalls) != 2 {
				t.Fatalf("other platform: %v, go wire %q", err, goCalls)
			}
		})
	}
}

func TestCurlArgumentsStayHonestAndLiteral(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "https://alpha.wd1.myworkdayjobs.com/wday/cxs/alpha/External/jobs?q=[1]{a,b}", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", version.UserAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("If-None-Match", "")
	args, _, err := curlArgs(req, 2500*time.Millisecond, true)
	if err != nil {
		t.Fatal(err)
	}
	if args[0] != "-q" || args[len(args)-2] != "--url" || args[len(args)-1] != req.URL.String() {
		t.Fatalf("args %q", args)
	}
	joined := strings.Join(args, "\x00")
	for _, want := range []string{
		"--include", "--http1.1", "--globoff", "--noproxy\x00*", "--proto\x00=http,https", "--max-time\x003",
		"--request\x00POST", "--header\x00Expect:", "--header\x00User-Agent: " + version.UserAgent,
		"--header\x00Content-Type: application/json", "--header\x00If-None-Match;", "--data-binary\x00@-",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, args)
		}
	}
	for _, banned := range []string{
		"-L", "--location", "-b", "--cookie", "-c", "--cookie-jar", "-j", "--junk-session-cookies", "--compressed",
		"-x", "--proxy", "--socks5", "--preproxy", "-k", "--insecure", "--resolve", "--connect-to", "--interface",
		"-A", "--user-agent", "-e", "--referer", "-K", "--config", "--impersonate",
	} {
		if slices.Contains(args, banned) {
			t.Errorf("banned curl flag %s in %q", banned, args)
		}
	}
	for _, bad := range []struct{ method, name, value string }{
		{http.MethodPut, "Accept", "x"},
		{http.MethodGet, "X-Test", "a\r\nCookie: b"},
		{http.MethodGet, "Bad:Name", "x"},
	} {
		r, _ := http.NewRequest(bad.method, "https://example.com/", nil)
		r.Header[bad.name] = []string{bad.value}
		if _, _, err := curlArgs(r, time.Second, false); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if args, _, err := curlArgs(httptest.NewRequest(http.MethodGet, "https://example.com/", nil), time.Second, false); err != nil ||
		slices.Contains(args, "--data-binary") {
		t.Fatalf("get args %q: %v", args, err)
	}
}

func TestReadCurlHeadSkipsInformationalBlocks(t *testing.T) {
	raw := "HTTP/1.1 100 Continue\r\n\r\nHTTP/1.1 429 Too Many Requests\r\nRetry-After: 7\r\ncf-mitigated: challenge\r\n" +
		"Transfer-Encoding: chunked\r\n\r\nbody"
	br := bufio.NewReader(strings.NewReader(raw))
	res, err := readCurlHead(br)
	if err != nil || res.StatusCode != 429 || res.Status != "429 Too Many Requests" || res.Proto != "HTTP/1.1" ||
		res.Header.Get("Retry-After") != "7" || res.Header.Get("Cf-Mitigated") != "challenge" || res.ContentLength != -1 {
		t.Fatalf("%+v %v", res, err)
	}
	if rest, _ := io.ReadAll(br); string(rest) != "body" {
		t.Fatalf("body %q", rest)
	}
	for _, bad := range []string{"", "garbage\r\n\r\n", "HTTP/1.1 2000 OK\r\n\r\n", "HTTP/1.1 200 OK\r\nBroken header\r\n\r\n"} {
		if _, err := readCurlHead(bufio.NewReader(strings.NewReader(bad))); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestCurlSendsHonestHeadersPostBodyAndNoCookies(t *testing.T) {
	const payload = `{"limit":20,"offset":0,"searchText":"","appliedFacets":{}}`
	const answer = `{"total":1,"jobPostings":[]}`
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write([]byte(answer))
	_ = zw.Close()
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Proto != "HTTP/1.1" || r.Header.Get("User-Agent") != version.UserAgent || r.Header.Get("Cookie") != "" {
			t.Errorf("%s %s proto=%s ua=%q cookie=%q", r.Method, r.URL.Path, r.Proto, r.Header.Get("User-Agent"), r.Header.Get("Cookie"))
		}
		if r.URL.Path == "/robots.txt" {
			if got := headerNames(r.Header); !slices.Equal(got, []string{"Accept", "Accept-Encoding", "User-Agent"}) {
				t.Errorf("robots headers %q", got)
			}
			http.SetCookie(w, &http.Cookie{Name: "__cf_bm", Value: "fixture"})
			_, _ = io.WriteString(w, "User-agent: *\nDisallow:\n")
			return
		}
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || string(body) != payload || r.Header.Get("Content-Type") != "application/json" ||
			r.Header.Get("Accept-Encoding") != "gzip" {
			t.Errorf("post %s %q %v", r.Method, body, r.Header)
		}
		if got := headerNames(r.Header); !slices.Equal(got, []string{"Accept", "Accept-Encoding", "Content-Length", "Content-Type", "User-Agent"}) {
			t.Errorf("post headers %q", got)
		}
		posts.Add(1)
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "fixture"})
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(gz.Bytes())
	}))
	defer srv.Close()
	c := curlClient(t, Options{})
	for range 2 {
		res, err := c.PostJSON(context.Background(), srv.URL+"/wday/cxs/t/s/jobs", []byte(payload), nil)
		if err != nil || res.Status != http.StatusOK || string(res.Body) != answer {
			t.Fatalf("status=%d body=%q err=%v", res.Status, res.Body, err)
		}
	}
	host := strings.TrimPrefix(srv.URL, "http://")
	m := c.Metrics()[host]
	if posts.Load() != 2 || m.Via != "curl" || m.Requests != 3 || m.Statuses[200] != 3 || !strings.HasPrefix(c.CurlVersion(), "curl ") {
		t.Fatalf("posts=%d metrics=%+v", posts.Load(), m)
	}
	if c.BytesDownloaded() != int64(2*gz.Len()+len("User-agent: *\nDisallow:\n")) {
		t.Fatalf("wire bytes %d", c.BytesDownloaded())
	}
}

func TestCurlIgnoresCurlrcAndProxySettings(t *testing.T) {
	home := t.TempDir()
	rc := "header = \"X-Curlrc: yes\"\nproxy = \"http://127.0.0.1:9\"\ncookie = \"rc=1\"\n"
	if err := os.WriteFile(filepath.Join(home, ".curlrc"), []byte(rc), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("CURL_HOME", home)
	for _, name := range []string{"http_proxy", "HTTP_PROXY", "https_proxy", "HTTPS_PROXY", "ALL_PROXY", "all_proxy"} {
		t.Setenv(name, "http://127.0.0.1:9")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Curlrc") != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("curlrc leaked into %s: %v", r.URL.Path, r.Header)
		}
		if !robotsAllowAll(w, r) {
			_, _ = io.WriteString(w, "direct")
		}
	}))
	defer srv.Close()
	res, err := curlClient(t, Options{}).Get(context.Background(), srv.URL+"/jobs", nil)
	if err != nil || string(res.Body) != "direct" {
		t.Fatalf("%q %v", res.Body, err)
	}
}

func TestCurlConditionalRequest304(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		w.Header().Set("ETag", `"v1"`)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = io.WriteString(w, "[]")
	}))
	defer srv.Close()
	c := curlClient(t, Options{})
	res, err := c.Get(context.Background(), srv.URL+"/jobs", map[string]string{"If-None-Match": `"v1"`})
	host := strings.TrimPrefix(srv.URL, "http://")
	if err != nil || res.Status != http.StatusNotModified || res.ETag != `"v1"` || len(res.Body) != 0 || c.Metrics()[host].NotModified != 1 {
		t.Fatalf("%+v %v %+v", res, err, c.Metrics()[host])
	}
}

func TestCurlBodySizeCapStopsTheTransfer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		_, _ = io.CopyN(w, zeros{}, maxBody+1)
	}))
	defer srv.Close()
	_, err := curlClient(t, Options{}).Get(context.Background(), srv.URL+"/huge", nil)
	if err == nil || !strings.Contains(err.Error(), "response larger than") {
		t.Fatalf("size cap: %v", err)
	}
	robots := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.CopyN(w, zeros{}, maxRobotsBody+1)
	}))
	defer robots.Close()
	if _, err := curlClient(t, Options{}).Get(context.Background(), robots.URL+"/jobs", nil); !errors.Is(err, ErrRobotsUnavailable) {
		t.Fatalf("robots cap: %v", err)
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestCurlRedirectsAreFollowedByGoOnTheSameHostOnly(t *testing.T) {
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { otherHits.Add(1) }))
	defer other.Close()
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		switch {
		case robotsAllowAll(w, r):
		case r.URL.Path == "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case r.URL.Path == "/away":
			http.Redirect(w, r, other.URL+"/jobs", http.StatusFound)
		default:
			_, _ = io.WriteString(w, "moved")
		}
	}))
	defer srv.Close()
	c := curlClient(t, Options{})
	var starts atomic.Int64
	ctx := WithRequestCount(context.Background(), &starts)
	res, err := c.Get(ctx, srv.URL+"/old", nil)
	if err != nil || string(res.Body) != "moved" || starts.Load() != 3 {
		t.Fatalf("same host: %q %v requests=%d", res.Body, err, starts.Load())
	}
	if _, err := c.Get(ctx, srv.URL+"/away", nil); err == nil || !strings.Contains(err.Error(), "different host") {
		t.Fatalf("cross host: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if otherHits.Load() != 0 || !slices.Equal(paths, []string{"/robots.txt", "/old", "/new", "/away"}) {
		t.Fatalf("other=%d paths=%q", otherHits.Load(), paths)
	}
}

func TestCurl429HonoursRetryAfter(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		switch {
		case r.URL.Path == "/long":
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
		case hits.Add(1) == 1:
			w.Header().Set("Retry-After", "4")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			_, _ = io.WriteString(w, "ok")
		}
	}))
	defer srv.Close()
	var slept []time.Duration
	c := curlClient(t, Options{MaxRetries: 3, RetryAfterMax: time.Minute, Sleep: func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}})
	res, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if err != nil || string(res.Body) != "ok" || hits.Load() != 2 || len(slept) != 1 || slept[0] < 4*time.Second {
		t.Fatalf("%q %v hits=%d slept=%v", res.Body, err, hits.Load(), slept)
	}
	if _, err := c.Get(context.Background(), srv.URL+"/long", nil); !errors.Is(err, ErrRetryAfterTooLong) || len(slept) != 1 {
		t.Fatalf("long retry-after: %v, slept=%v", err, slept)
	}
}

func TestCurlChallengeClosesTheHost(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		hits.Add(1)
		w.Header().Set("cf-mitigated", "challenge")
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "<title>Just a moment...</title>")
	}))
	defer srv.Close()
	c := curlClient(t, Options{MaxRetries: 3})
	for range 2 {
		var challenge *ChallengeError
		if _, err := c.Get(context.Background(), srv.URL+"/jobs", nil); !errors.As(err, &challenge) || challenge.Status != http.StatusForbidden {
			t.Fatalf("challenge: %v", err)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("challenged host was requested %d times", hits.Load())
	}
}

func TestCurlTimeoutAndConnectionFailures(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if robotsAllowAll(w, r) {
			return
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	defer close(release)
	c := curlClient(t, Options{Timeout: time.Second})
	start := time.Now()
	_, err := c.Get(context.Background(), slow.URL+"/jobs", nil)
	var network net.Error
	timedOut := errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &network) && network.Timeout())
	if !timedOut || time.Since(start) > 8*time.Second {
		t.Fatalf("timeout after %s: %v", time.Since(start), err)
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	addr := closed.URL
	closed.Close()
	if _, err = c.Get(context.Background(), addr+"/jobs", nil); !errors.Is(err, ErrRobotsUnavailable) {
		t.Fatalf("closed port: %v", err)
	}
	if m := c.Metrics()[strings.TrimPrefix(addr, "http://")]; m.TransportErrors != 1 || m.Via != "curl" {
		t.Fatalf("closed port metrics %+v", m)
	}
	// curl's own exit code survives at the wire: 7 is "failed to connect".
	req, err := http.NewRequest(http.MethodGet, addr+"/robots.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	var curlErr *CurlError
	if _, err := newCurlTransport("", time.Second).RoundTrip(req); !errors.As(err, &curlErr) || curlErr.Code != 7 || curlErr.Timeout() {
		t.Fatalf("connection refused: %v", err)
	}
}
