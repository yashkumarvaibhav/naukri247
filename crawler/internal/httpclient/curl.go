package httpclient

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/textproto"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrCurlUnavailable means no Workday request was sent because the system curl
// binary is missing or unusable. Workday never falls back to the Go client.
var ErrCurlUnavailable = errors.New("curl is unavailable; workday requests are not sent")

const (
	maxCurlHead        = 256 << 10
	maxCurlRequestBody = 1 << 20
	curlVersionTimeout = 10 * time.Second
	curlWaitDelay      = 5 * time.Second
)

// curlTransport sends one HTTP/1.1 hop through the standard curl program
// (D-089, D-099, D-100). It carries exactly the headers the polite client set,
// including the honest user agent. It never follows redirects, never reads or
// writes cookies, ignores ~/.curlrc and proxy settings, and returns the body as
// received so the Go client keeps its byte count, size caps, gzip handling,
// challenge detection, retries and redirect policy.
type curlTransport struct {
	path    string
	timeout time.Duration

	once    sync.Once
	binary  string
	err     error
	mu      sync.Mutex
	version string
}

// Version is curl's first --version line once a Workday request has run.
func (t *curlTransport) Version() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.version
}

func newCurlTransport(path string, timeout time.Duration) *curlTransport {
	return &curlTransport{path: path, timeout: timeout}
}

// ready resolves curl once and refuses curl-impersonate builds. It runs before
// a request is counted, so an unusable curl sends nothing.
func (t *curlTransport) ready() error {
	t.once.Do(func() {
		name := t.path
		if name == "" {
			name = "curl"
		}
		binary, err := exec.LookPath(name)
		if err != nil {
			t.err = fmt.Errorf("%w: %w", ErrCurlUnavailable, err)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), curlVersionTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, "-q", "--version") // #nosec G204 -- fixed arguments; binary is the resolved curl path.
		cmd.Env = curlEnv()
		cmd.WaitDelay = curlWaitDelay
		out, err := cmd.Output()
		first, _, _ := strings.Cut(string(out), "\n")
		switch {
		case err != nil:
			t.err = fmt.Errorf("%w: version check failed: %w", ErrCurlUnavailable, err)
		case !strings.HasPrefix(first, "curl "):
			t.err = fmt.Errorf("%w: %s is not curl", ErrCurlUnavailable, binary)
		case strings.Contains(strings.ToLower(string(out)), "impersonate"):
			t.err = fmt.Errorf("%w: curl-impersonate is not allowed", ErrCurlUnavailable)
		default:
			t.binary = binary
			t.mu.Lock()
			t.version = strings.TrimSpace(first)
			t.mu.Unlock()
		}
	})
	return t.err
}

// curlEnv keeps proxy variables, CURL_HOME and every other inherited setting
// away from curl. "-q" also stops it from reading a .curlrc file.
func curlEnv() []string { return []string{"LC_ALL=C"} }

func curlArgs(req *http.Request, timeout time.Duration, withBody bool) ([]string, string, error) {
	switch req.Method {
	case http.MethodGet, http.MethodPost:
	default:
		return nil, "", fmt.Errorf("curl transport: method %s is not supported", req.Method)
	}
	if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
		return nil, "", fmt.Errorf("curl transport: scheme %q is not supported", req.URL.Scheme)
	}
	seconds := max(1, int(math.Ceil(timeout.Seconds())))
	args := []string{
		"-q", // must stay first: ignore any .curlrc
		"--silent", "--show-error",
		"--include", // status line and headers before the body; no redirect following
		"--http1.1", // same protocol as the Go transport
		"--globoff", // URLs are literal, never [] or {} patterns
		"--noproxy", "*",
		"--proto", "=http,https",
		"--max-time", strconv.Itoa(seconds),
		"--request", req.Method,
		"--header", "Expect:",
	}
	headers := req.Header
	if req.Host != "" && req.Host != req.URL.Host {
		headers = headers.Clone()
		headers.Set("Host", req.Host)
	}
	var signatureHeaders strings.Builder
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	// Deterministic argument order makes the command line auditable.
	slices.Sort(names)
	for _, name := range names {
		if !validHeaderName(name) {
			return nil, "", fmt.Errorf("curl transport: invalid header name %q", name)
		}
		for _, value := range headers[name] {
			if !validHeaderValue(value) {
				return nil, "", fmt.Errorf("curl transport: invalid value for header %s", name)
			}
			line := name + ": " + value
			if value == "" {
				// "Name;" is curl's syntax for sending an empty header.
				line = name + ";"
			}
			switch strings.ToLower(name) {
			case "signature", "signature-input", "signature-agent":
				signatureHeaders.WriteString(line + "\n")
			default:
				args = append(args, "--header", line)
			}
		}
	}
	if withBody {
		args = append(args, "--data-binary", "@-")
	}
	return append(args, "--url", req.URL.String()), signatureHeaders.String(), nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r > 0x7e || r <= ' ' || strings.ContainsRune("\"(),/:;<=>?@[\\]{}", r) {
			return false
		}
	}
	return true
}

func validHeaderValue(value string) bool {
	for _, r := range value {
		if r == '\r' || r == '\n' || r == 0 {
			return false
		}
	}
	return true
}

// RoundTrip runs curl for one hop. The context (the polite transport's wire
// timeout) kills curl when it expires.
func (t *curlTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.ready(); err != nil {
		closeRequestBody(req)
		return nil, err
	}
	var body []byte
	if req.Body != nil && req.Body != http.NoBody {
		data, err := io.ReadAll(io.LimitReader(req.Body, maxCurlRequestBody+1))
		closeRequestBody(req)
		if err != nil {
			return nil, err
		}
		if len(data) > maxCurlRequestBody {
			return nil, errors.New("curl transport: request body too large")
		}
		body = data
	}
	args, signatureHeaders, err := curlArgs(req, t.timeout, body != nil)
	if err != nil {
		return nil, err
	}
	if signatureHeaders != "" {
		file, err := os.CreateTemp("", "naukri247-curl-headers-*") // 0600
		if err != nil {
			return nil, errors.New("cannot create private curl header file")
		}
		defer os.Remove(file.Name())
		_, writeErr := io.WriteString(file, signatureHeaders)
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			return nil, errors.New("cannot write private curl header file")
		}
		// curl reads the file before sending the request. It can be unlinked
		// when RoundTrip returns, even while the response body is streaming.
		args = append(args, "--header", "@"+file.Name())
	}
	ctx := req.Context()
	cmd := exec.CommandContext(ctx, t.binary, args...) // #nosec G204 -- no shell; arguments are a list and the URL follows --url.
	cmd.Env = curlEnv()
	cmd.WaitDelay = curlWaitDelay
	if body != nil {
		cmd.Stdin = bytes.NewReader(body)
	}
	stderr := &boundedBuffer{limit: 2048}
	cmd.Stderr = stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	check := workdayCheck(ctx)
	if check != nil {
		if check.Stopped() {
			return nil, errCheckStopped
		}
		check.Attempts++
	}
	if err := cmd.Start(); err != nil {
		if check != nil {
			check.Attempts--
		}
		return nil, fmt.Errorf("%w: %w", ErrCurlUnavailable, err)
	}
	if check != nil {
		noteRequest(ctx)
	}
	head := &io.LimitedReader{R: stdout, N: maxCurlHead}
	br := bufio.NewReaderSize(head, 64<<10)
	res, headErr := readCurlHead(br)
	if headErr != nil {
		// At a clean end of output curl is exiting; keep its exit code. Kill it
		// when the head is malformed or larger than the cap.
		ended := head.N > 0 && (errors.Is(headErr, io.EOF) || errors.Is(headErr, io.ErrUnexpectedEOF))
		if !ended {
			_ = cmd.Process.Kill()
		}
		waitErr := cmd.Wait()
		return nil, curlFailure(ctx, waitErr, stderr, headErr)
	}
	head.N = math.MaxInt64
	res.Request = req
	res.Body = &curlBody{reader: br, cmd: cmd, ctx: ctx, stderr: stderr}
	return res, nil
}

func closeRequestBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}

// readCurlHead parses the status line and headers curl printed with --include.
// Informational 1xx blocks are skipped.
func readCurlHead(br *bufio.Reader) (*http.Response, error) {
	tp := textproto.NewReader(br)
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return nil, fmt.Errorf("curl transport: reading status line: %w", err)
		}
		proto, rest, ok := strings.Cut(line, " ")
		if !ok || !strings.HasPrefix(proto, "HTTP/") {
			return nil, fmt.Errorf("curl transport: malformed status line %q", truncate(line, 80))
		}
		codeText, reason, _ := strings.Cut(rest, " ")
		code, err := strconv.Atoi(codeText)
		if err != nil || len(codeText) != 3 || code < 100 {
			return nil, fmt.Errorf("curl transport: malformed status code %q", truncate(codeText, 20))
		}
		header, err := tp.ReadMIMEHeader()
		if err != nil {
			return nil, fmt.Errorf("curl transport: reading headers: %w", err)
		}
		if code < 200 {
			continue
		}
		major, minor, ok := http.ParseHTTPVersion(proto)
		if !ok && proto == "HTTP/2" {
			major, minor, ok = 2, 0, true
		}
		if !ok {
			return nil, fmt.Errorf("curl transport: malformed protocol %q", truncate(proto, 20))
		}
		status := codeText
		if reason = strings.TrimSpace(reason); reason != "" {
			status += " " + reason
		}
		res := &http.Response{
			Status: status, StatusCode: code, Proto: proto, ProtoMajor: major, ProtoMinor: minor,
			Header: http.Header(header), ContentLength: -1,
		}
		// curl already removed chunked framing; the header stays as received.
		if cl := header.Get("Content-Length"); cl != "" && header.Get("Transfer-Encoding") == "" {
			if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n >= 0 {
				res.ContentLength = n
			}
		}
		return res, nil
	}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// CurlError is a curl exit before a complete response. Exit 28 is curl's
// timeout, reported as a network timeout.
type CurlError struct {
	Code    int
	Message string
}

func (e *CurlError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("curl exit %d", e.Code)
	}
	return fmt.Sprintf("curl exit %d: %s", e.Code, e.Message)
}

func (e *CurlError) Timeout() bool   { return e.Code == 28 }
func (e *CurlError) Temporary() bool { return false }

func curlFailure(ctx context.Context, waitErr error, stderr *boundedBuffer, cause error) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("curl transport: %w", err)
	}
	var exit *exec.ExitError
	if errors.As(waitErr, &exit) && exit.ExitCode() > 0 {
		return &CurlError{Code: exit.ExitCode(), Message: strings.TrimSpace(stderr.String())}
	}
	if waitErr != nil {
		return fmt.Errorf("curl transport: %w", waitErr)
	}
	return cause
}

type curlBody struct {
	reader *bufio.Reader
	cmd    *exec.Cmd
	ctx    context.Context
	stderr *boundedBuffer

	once sync.Once
	err  error
}

// Read returns the body and turns a curl failure after the headers (for example
// a truncated transfer) into an error instead of a clean EOF.
func (b *curlBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	if err == io.EOF {
		b.once.Do(func() {
			if waitErr := b.cmd.Wait(); waitErr != nil {
				b.err = curlFailure(b.ctx, waitErr, b.stderr, waitErr)
			}
		})
		if b.err != nil {
			return n, b.err
		}
	}
	return n, err
}

// Close stops curl if the caller did not read to the end (size cap, retry
// status, redirect) and reaps the process.
func (b *curlBody) Close() error {
	b.once.Do(func() {
		_ = b.cmd.Process.Kill()
		_ = b.cmd.Wait()
	})
	return nil
}

type boundedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if room := b.limit - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
