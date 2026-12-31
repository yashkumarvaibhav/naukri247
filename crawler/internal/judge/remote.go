package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Remote is used serially for one locked RunJudge invocation.
type Remote struct {
	endpoint, dir, key, secret string
	limit, sequence            int
	state                      runState
	client                     *http.Client
	now                        func() time.Time
	wait                       func(context.Context, time.Duration) bool
}

// NewRemote uses the operator-supplied endpoint. For production, configure
// the Modal deployment in the European Union named in the privacy notice.
func NewRemote(base, dir string, limit int) (*Remote, error) {
	u, err := url.Parse(base)
	key, secret := os.Getenv("NAUKRI247_JUDGE_MODAL_KEY"), os.Getenv("NAUKRI247_JUDGE_MODAL_SECRET")
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(base, "?#") || dir == "" || limit < 1 || strings.TrimSpace(key) == "" || strings.TrimSpace(secret) == "" {
		return nil, errModel
	}
	return &Remote{
		endpoint: strings.TrimRight(base, "/") + "/grade", dir: dir, key: key, secret: secret, limit: limit,
		client: &http.Client{
			Transport:     &http.Transport{DisableCompression: true, IdleConnTimeout: 30 * time.Second},
			Timeout:       2 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now: time.Now,
		wait: func(ctx context.Context, d time.Duration) bool {
			select {
			case <-ctx.Done():
				return false
			case <-time.After(d):
				return true
			}
		},
	}, nil
}

func (*Remote) GPUReady(context.Context) bool { return true }
func (m *Remote) Close()                      { m.client.CloseIdleConnections() }

type Status int

func (s Status) Error() string { return strconv.Itoa(int(s)) }

func (m *Remote) Grade(ctx context.Context, inputs []Input) ([]float64, error) {
	if len(inputs) == 0 || len(inputs) > BatchSize || ctx.Err() != nil {
		return nil, errModel
	}
	if m.sequence == 0 {
		if err := m.reserve(m.now()); err != nil {
			return nil, err
		}
	}
	m.sequence++
	body, err := json.Marshal(struct {
		Version string
		Batch   int
		Inputs  []Input
	}{Version, m.sequence, inputs})
	if err != nil {
		return nil, errModel
	}
	const startup = 6 * time.Minute
	deadline := m.now().Add(startup)
	ctx, cancel := context.WithTimeout(ctx, startup)
	defer cancel()
	for m.now().Before(deadline) && ctx.Err() == nil {
		grades, status, err := m.post(ctx, body, len(inputs))
		switch status {
		case 503:
			if !m.wait(ctx, 3*time.Second) {
				return nil, errModel
			}
		case 401, 402, 403, 429:
			m.state.resume = m.now().Add(time.Hour).UnixNano()
			if m.save() != nil {
				return nil, ErrState
			}
			return nil, Status(status)
		default:
			return grades, err
		}
	}
	return nil, errModel
}

func (m *Remote) post(ctx context.Context, body []byte, count int) ([]float64, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, errModel
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Modal-Key", m.key)
	req.Header.Set("Modal-Secret", m.secret)
	resp, err := m.client.Do(req) // #nosec G704 -- operator-configured HTTPS endpoint only, redirects disabled
	if err != nil {
		return nil, 0, errModel
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, errModel
	}
	const maxReply = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil || len(data) > maxReply {
		return nil, 0, errModel
	}
	grades, err := decodeGrades(data, m.sequence, count)
	return grades, resp.StatusCode, err
}

// Tokenize keys to reject duplicates and case aliases accepted by struct decoding.
func decodeGrades(data []byte, batch, count int) ([]float64, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil, errModel
	}
	var version string
	var number int
	var values []*float64
	fields := map[string]any{"Version": &version, "Batch": &number, "Grades": &values}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || fields[key] == nil || d.Decode(fields[key]) != nil {
			return nil, errModel
		}
		delete(fields, key)
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') || d.Decode(new(any)) != io.EOF || len(fields) != 0 || version != Version || number != batch || len(values) != count {
		return nil, errModel
	}
	grades := make([]float64, count)
	for i, v := range values {
		if v == nil || *v < 0 || *v > 3 {
			return nil, errModel
		}
		grades[i] = *v
	}
	return grades, nil
}
