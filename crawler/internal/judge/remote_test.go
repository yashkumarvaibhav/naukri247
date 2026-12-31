package judge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const validReply = `{"Version":"` + Version + `","Batch":1,"Grades":[1.75]}`

func testRemote(t *testing.T, server *httptest.Server, dir string, limit int) *Remote {
	t.Helper()
	t.Setenv("NAUKRI247_JUDGE_MODAL_KEY", "key-canary")
	t.Setenv("NAUKRI247_JUDGE_MODAL_SECRET", "secret-canary")
	m, err := NewRemote(server.URL+"/", dir, limit)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	tr := m.client.Transport.(*http.Transport)
	if tr.Proxy != nil || m.client.Timeout != 2*time.Minute || !m.GPUReady(t.Context()) {
		t.Fatal("remote defaults")
	}
	tr.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	return m
}

func TestRemoteWire(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		b, err := io.ReadAll(r.Body)
		// Exact allowlist, including values. No queue token, account number, name,
		// contact, credentials or identifiers from the private account.
		want := fmt.Sprintf(`{"Version":"%s","Batch":%d,"Inputs":[{"facts":"Skills: Go","title":"Engineer","experience_min":1,"experience_max":3,"locations":["Pune"],"work_mode":"remote","text":"Build tools"}]}`, Version, n)
		if err != nil || string(b) != want || r.Method != "POST" || r.RequestURI != "/grade" || r.Header.Get("Modal-Key") != "key-canary" || r.Header.Get("Modal-Secret") != "secret-canary" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected outbound data")
		}
		fmt.Fprintf(w, `{"Version":"%s","Batch":%d,"Grades":[1.75]}`, Version, n)
	}))
	defer server.Close()
	dir := t.TempDir()
	m := testRemote(t, server, dir, 1)
	lo, hi, mode := 1, 3, "remote"
	in := []Input{{"Skills: Go", "Engineer", &lo, &hi, []string{"Pune"}, &mode, "Build tools"}}
	for _, bad := range [][]Input{nil, make([]Input, 33)} {
		if _, err := m.Grade(t.Context(), bad); err == nil {
			t.Fatal("batch size")
		}
	}
	for range 2 {
		g, err := m.Grade(t.Context(), in)
		if err != nil || len(g) != 1 || g[0] != 1.75 {
			t.Fatal("valid batch")
		}
	}
	if _, err := testRemote(t, server, dir, 1).Grade(t.Context(), in); err == nil || calls.Load() != 2 {
		t.Fatal("daily limit")
	}
}

func TestRemoteReply(t *testing.T) {
	for _, body := range []string{
		strings.Replace(validReply, Version, "other", 1), strings.Replace(validReply, ":1,", ":2,", 1),
		strings.Replace(validReply, "1.75", "1,2", 1), validReply[:len(validReply)-1],
		validReply + "{}", validReply + strings.Repeat(" ", 65536),
		`{"extra":true,` + validReply[1:], `{"Batch":1,` + validReply[1:],
		strings.Replace(validReply, "Grades", "grades", 1),
		strings.Replace(validReply, "1.75", "3.1", 1), strings.Replace(validReply, "1.75", "null", 1),
		strings.Replace(validReply, "1.75", "-1", 1),
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, body) }))
		m := testRemote(t, server, t.TempDir(), 12)
		g, err := m.Grade(t.Context(), []Input{{}})
		server.Close()
		if err != errModel || g != nil {
			t.Fatal("invalid answer accepted")
		}
	}
}

func TestRemoteColdStart(t *testing.T) {
	for _, ready := range []bool{true, false} {
		var calls atomic.Int32
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) <= 2 || !ready {
				w.WriteHeader(503)
				return
			}
			io.WriteString(w, validReply)
		}))
		defer server.Close()
		m := testRemote(t, server, t.TempDir(), 1)
		now := time.Now()
		m.now = func() time.Time { return now }
		m.wait = func(_ context.Context, d time.Duration) bool {
			if d != 3*time.Second {
				t.Fatal("retry interval")
			}
			now = now.Add(d)
			return true
		}
		_, err := m.Grade(t.Context(), []Input{{}})
		if ready && (err != nil || calls.Load() != 3) || !ready && (err == nil || calls.Load() != 120) {
			t.Fatalf("cold start calls %d", calls.Load())
		}
	}
}

func TestRemotePause(t *testing.T) {
	for _, code := range []int{401, 402, 403, 429, 307, 500} {
		var calls atomic.Int32
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Location", "/redirect")
				http.Error(w, "private", code)
				return
			}
			io.WriteString(w, validReply)
		}))
		defer server.Close()
		dir := t.TempDir()
		now := time.Date(2027, 1, 1, 23, 30, 0, 0, time.UTC)
		run := func() error {
			m := testRemote(t, server, dir, 12)
			m.now = func() time.Time { return now }
			_, err := m.Grade(t.Context(), []Input{{Facts: "private"}})
			return err
		}
		err := run()
		if err == nil || calls.Load() != 1 {
			t.Fatal("unexpected retry or redirect")
		}
		if code >= 400 && code < 500 {
			if err.Error() != fmt.Sprint(code) {
				t.Fatal("unsafe status")
			}
			now = now.Add(time.Hour - time.Second)
			if run() == nil || calls.Load() != 1 {
				t.Fatal("lost pause")
			}
			now = now.Add(time.Second)
		} else if err != errModel {
			t.Fatal("unsafe error")
		}
		if run() != nil || calls.Load() != 2 {
			t.Fatal("unexpected pause")
		}
	}
}

func TestRemoteSlowAndDamagedState(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		time.Sleep(300 * time.Millisecond)
		io.WriteString(w, validReply)
	}))
	defer server.Close()
	dir := t.TempDir()
	m := testRemote(t, server, dir, 12)
	m.client.Timeout = 150 * time.Millisecond
	if _, err := m.Grade(t.Context(), []Input{{}}); err != errModel {
		t.Fatal("slow reply")
	}
	if err := os.WriteFile(filepath.Join(dir, stateFile), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := testRemote(t, server, dir, 12).Grade(t.Context(), []Input{{}}); err == nil || calls.Load() != 1 {
		t.Fatal("corrupt state reset")
	}
}
