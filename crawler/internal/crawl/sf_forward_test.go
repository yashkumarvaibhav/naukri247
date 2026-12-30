package crawl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestSFForwardQueue(t *testing.T) {
	const final = "/blue/job/Software-Engineer/987-en_US/"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprintln(w, "User-agent: *\nAllow: /")
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			fmt.Fprint(w, "<urlset>")
			for i := 1; i <= 6; i++ {
				fmt.Fprintf(w, "<url><loc>https://jobs.fable.test/blue/job/Bangalore-Software-Engineer-KA-560001/%d/</loc></url>", i)
			}
			fmt.Fprint(w, "</urlset>")
		case final:
			fmt.Fprint(w, `<h1>Software Engineer</h1><div itemprop="description">Build Go APIs.</div>`)
		case "/job/Other/988/":
			fmt.Fprint(w, `<h1>Cloud Engineer</h1><div itemprop="description">Build Go APIs.</div>`)
		default:
			switch {
			case strings.HasSuffix(r.URL.Path, "/1/"):
				http.Redirect(w, r, final, http.StatusFound)
			case strings.HasSuffix(r.URL.Path, "/2/"):
				http.Redirect(w, r, "/job/Other/988/", http.StatusFound)
			case strings.HasSuffix(r.URL.Path, "/3/"):
				http.Redirect(w, r, "/search/", http.StatusFound)
			case strings.HasSuffix(r.URL.Path, "/4/"):
				<-r.Context().Done()
			case strings.HasSuffix(r.URL.Path, "/5/"):
				fmt.Fprint(w, `<h1>Software Engineer</h1><span itemprop="location">London, GB</span><div itemprop="description">Build Go APIs.</div>`)
			case strings.HasSuffix(r.URL.Path, "/6/"):
				fmt.Fprint(w, `<h1>Software Engineer</h1><div itemprop="description">Build Go APIs.</div>`)
			default:
				http.NotFound(w, r)
			}
		}
	}))
	defer srv.Close()
	mem := newSFMemApplier()
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}
	var sig string
	for i := range 2 {
		var out strings.Builder
		client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, Timeout: 500 * time.Millisecond, EnterpriseGap: time.Nanosecond, HostRPS: 1000})
		sum, err := Run(context.Background(), Options{Client: client, Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL, Out: &out})
		if err != nil || sum.BoardsOK != 1 || len(mem.applied) != i+1 {
			t.Fatalf("%v %s", err, out.String())
		}
		if len(sum.DeferredTransport) != 0 || len(sum.BoardEffort) != 1 || !slices.Contains(sum.BoardEffort[0].DetailIssues, "timeout") {
			t.Fatalf("unexpected detail handling: %+v %s", sum.BoardEffort, out.String())
		}
		in := mem.applied[i]
		if in.Truncated || !slices.Equal(mem.waiting, []string{"2", "4"}) || !slices.Contains(in.PresentSourceIDs, "2") || slices.Contains(in.PresentSourceIDs, "3") || !strings.Contains(out.String(), "timeout") {
			t.Errorf("waiting=%v present=%v %s", mem.waiting, in.PresentSourceIDs, out.String())
		}
		p := mem.sources["1"].info
		if len(mem.sources) != 2 || !mem.sources["6"].info.Stored || p.ApplyURL != "https://jobs.fable.test"+final || p.ApplyNorm != "https://jobs.fable.test/blue/job/Bangalore-Software-Engineer-KA-560001/1" || p.RequisitionID != "987" || baseSig(p.ListSignature) == "" || i > 0 && baseSig(p.ListSignature) != sig {
			t.Errorf("run %d stored=%d link=%q req=%q sig=%q", i, len(mem.sources), p.ApplyURL, p.RequisitionID, p.ListSignature)
		}
		sig = baseSig(p.ListSignature)
	}
}

func TestSFQueue700(t *testing.T) {
	var xml strings.Builder
	xml.WriteString("<urlset>")
	for i := 1; i <= 700; i++ {
		title := "Pune-Consultant"
		if i%2 == 0 {
			title = "Pune-Software-Engineer"
		}
		if i%4 == 0 {
			title = "Backend-Developer"
		}
		fmt.Fprintf(&xml, "<url><loc>https://jobs.fable.test/job/%s/%d/</loc></url>", title, i)
	}
	xml.WriteString("</urlset>")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprintln(w, "User-agent: *\nAllow: /")
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			fmt.Fprint(w, xml.String())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	mem := newSFMemApplier()
	mem.waiting = []string{"699", "700", "698", "697"}
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}
	sum, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL})
	want := []string{}
	for i := 598; i <= 696; i += 2 {
		want = append(want, fmt.Sprint(i))
	}
	want = append(want, "699", "697")
	for i := 1; i <= 695; i += 2 {
		want = append(want, fmt.Sprint(i))
	}
	if err != nil || sum.BoardsOK != 1 || !slices.Equal(mem.waiting, want) {
		t.Fatalf("err=%v waiting=%d first=%v", err, len(mem.waiting), mem.waiting[:min(5, len(mem.waiting))])
	}
}
