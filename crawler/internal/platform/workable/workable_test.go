package workable

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestPublicWidgetPaginationAnd304(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("missing honest UA")
		}
		if r.URL.Path == "/robots.txt" {
			return
		}
		if r.Header.Get("If-None-Match") == "etag" {
			w.WriteHeader(304)
			return
		}
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"B","title":"RTL Design Engineer","country":"India","description":"<p>Verilog</p>"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"A","code":"REQ1","title":"Software Engineer","employment_type":"Full-time","telecommuting":true,"locations":[{"countryCode":"IN","city":"Bengaluru"}],"application_url":"https://apply.workable.com/j/A/apply","published_on":"2026-11-01","description":"<p>Build Go APIs.</p>"}],"paging":{"next":"/api/v1/widget/accounts/acme?page=2"}}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Token: "acme"})
	if err != nil || len(res.Postings) != 2 || res.Truncated || res.ETag != "" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	p := res.Postings[0]
	if p.RequisitionID != "REQ1" || p.Locations[0].Country != "IN" || p.Workplace != "remote" || !strings.Contains(p.DescriptionPlain, "Build Go APIs") || p.NeedsDetail {
		t.Fatalf("%+v", p)
	}
	res, err = Source{}.Fetch(ctx, c, platform.Board{Token: "acme", ETag: "etag"})
	if err != nil || !res.NotModified {
		t.Fatalf("304 %+v %v", res, err)
	}
	res, err = Source{}.Fetch(ctx, c, platform.Board{Token: "acme", PageCap: 1})
	if err != nil || !res.Truncated {
		t.Fatalf("cap %+v %v", res, err)
	}
}
func TestWidgetRejectsBrokenAndUnsafePagination(t *testing.T) {
	for _, body := range []string{`{`, `{}`, `{"jobs":null}`, `{"jobs":[{"title":"Software Engineer"}]}`, `{"jobs":[],"paging":{"next":"https://other.test/api/v1/widget/accounts/acme?page=2"}}`, `{"jobs":[],"paging":{"next":"/api/v1/widget/accounts/acme?details=true"}}`} {
		t.Run(fmt.Sprint(len(body)), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/robots.txt" {
					_, _ = w.Write([]byte(body))
				}
			}))
			defer srv.Close()
			_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000}), platform.Board{Token: "acme"})
			if err == nil {
				t.Fatalf("accepted %s", body)
			}
		})
	}
}

func TestCityRowsAcrossPagesFormOneIndiaEligibleJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"A","title":"Software Engineer","locations":[{"countryCode":"IN","city":"Bengaluru"},{"countryCode":"IN","city":"Pune"}]},{"shortcode":"A","title":"Software Engineer","locations":[{"countryCode":"IN","city":"Pune"}]}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"A","title":"Software Engineer","locations":[{"countryCode":"US","city":"Boston"}]}],"paging":{"next":"/api/v1/widget/accounts/acme?page=2"}}`))
	}))
	defer srv.Close()
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000}), platform.Board{Token: "acme"})
	if err != nil || len(res.Postings) != 1 || len(res.Postings[0].Locations) != 3 {
		t.Fatalf("%+v %v", res, err)
	}
}
