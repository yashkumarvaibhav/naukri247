package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJobResponseEncoding(t *testing.T) {
	const raw = "<h3>Technical\xa0Lead \x96 \x93IB Tech\x94</h3>"
	const want = "<h3>Technical\u00a0Lead – “IB Tech”</h3>"
	const meta = "<meta charset=windows-1252>"
	const hindi = "<h3>तकनीकी प्रमुख – भारत</h3>"
	for _, tc := range []struct{ typ, body, want string }{
		{"text/html; charset=windows-1252", raw, want},
		{"text/html; charset=ISO-8859-1", raw, want},
		{"text/html; charset=UTF-8", raw, want},
		{"text/html", raw, want},
		{"text/html", hindi, hindi},
		{"text/html", meta + "\xc3\xa9", meta + "Ã©"},
		{"text/html; charset=utf-8", meta + "é", meta + "é"},
		{"application/json", "{\"title\":\"भारत Lead \x96 IB Tech\"}", `{"title":"भारत Lead – IB Tech"}`},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				w.Header().Set("Content-Type", tc.typ)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			res, err := newClient(nil).Get(t.Context(), srv.URL+"/jobs", nil)
			if err != nil || string(res.Body) != tc.want {
				t.Fatalf("got %q, %v, want %q", res.Body, err, tc.want)
			}
		})
	}
}
