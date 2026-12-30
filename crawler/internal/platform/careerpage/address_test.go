package careerpage

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const labelledApply = `<div><h4>Atlas Engineer (Maps / Routing)</h4>
<div><p><strong>Experience</strong> – 4-6 Years<br><strong>Location</strong> – Pune</p></div>
<div><div><a title="Atlas Engineer (Maps / Routing)" href="/atlas-engineer-maps-routing/">Apply Now</a></div></div></div>`

const repeatedAction = `<role-card><wrap-card>
<role-link><a href="/careers/753/atlas-engineer-maps-routing"><label-text><span>Atlas Engineer (Maps / Routing)</span></label-text></a></role-link>
<div><div><h2>Job Category: Cartography</h2><p><a href="/careers/753/atlas-engineer-maps-routing">Learn More and Apply</a></p></div></div>
<hr><role-body><body-text><h3><span>Atlas Engineer (Maps / Routing)</span></h3><p>Location: Pune</p></body-text></role-body>
</wrap-card></role-card>`

func addressResult(t *testing.T, src Source, body string, failure error, detail string) (platform.Result, []string) {
	t.Helper()
	var calls []string
	r, err := src.read(board("page"), func(url string) ([]byte, error) {
		if url == base {
			return []byte(body), nil
		}
		calls = append(calls, url)
		return []byte(detail), failure
	})
	if err != nil {
		t.Fatal(err)
	}
	return r, calls
}

func TestExactCardAddressWhenUnavailable(t *testing.T) {
	for _, tc := range []struct{ body, path string }{
		{labelledApply, "/atlas-engineer-maps-routing/"},
		{repeatedAction, "/careers/753/atlas-engineer-maps-routing"},
	} {
		want, _ := addressResult(t, Source{}, tc.body, &httpclient.StatusError{Status: 404}, "")
		got, calls := addressResult(t, Source{}, tc.body, &httpclient.StatusError{Status: 503}, "")
		if len(want.Postings) != 1 || !want.Postings[0].SharedApply || len(calls) != 1 || calls[0] != cardHost+tc.path {
			t.Fatalf("unexpected baseline %+v, calls %v", want, calls)
		}
		want.Postings[0].ApplyURL = calls[0]
		want.Postings[0].SharedApply = false
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want URL-only improvement %+v", got, want)
		}
		// A completed refusal of proof always wins over list evidence.
		for _, bad := range []string{tc.body, fullRole("Atlas Engineer II"), "<h1>Atlas Engineer (Maps / Routing)</h1><p>This job has expired.</p>", "<form>Apply</form>"} {
			r, _ := addressResult(t, Source{}, tc.body, nil, bad)
			if len(r.Postings) != 1 || !r.Postings[0].SharedApply || r.Postings[0].ApplyURL != base {
				t.Fatal(r)
			}
		}
	}
}

func TestUnprovedAddressStaysInline(t *testing.T) {
	for _, body := range []string{
		strings.Replace(labelledApply, "maps-routing/", "maps-routing-ii/", 1),
		strings.Replace(labelledApply, "maps-routing/", "maps-routing/?job=8", 1),
		strings.Replace(labelledApply, "title=", "data-label=", 1),
		strings.Replace(labelledApply, "title=\"Atlas", "title=\"Senior Atlas", 1),
		strings.ReplaceAll(labelledApply, "Atlas Engineer", "Atlas C++ Engineer"),
		strings.Replace(labelledApply, "href=\"/", "href=\"https://elsewhere.example/", 1),
		strings.Replace(labelledApply, "href=\"/", "href=\"/apply/", 1),
		strings.Replace(labelledApply, "href=\"/", "href=\"/senior/", 1),
		strings.Replace(labelledApply, "href=\"/", "href=\"/careers/%2f", 1),
		labelledApply + strings.Replace(labelledApply, "Pune", "Delhi", 1),
	} {
		r, _ := addressResult(t, Source{}, body, &httpclient.StatusError{Status: 503}, "")
		for _, p := range r.Postings {
			if !p.SharedApply || p.ApplyURL != base {
				t.Error(body, p)
			}
		}
	}
	for _, failure := range []error{&httpclient.StatusError{Status: 410}, &cardRedirect{location: "/other"}, errors.New("unknown")} {
		r, _ := addressResult(t, Source{}, labelledApply, failure, "")
		if !r.Postings[0].SharedApply {
			t.Fatal(r)
		}
	}
}

func TestLeadingArrowApplyProof(t *testing.T) {
	const body = `<div class="accordion-item"><h2><button>Cartography (1)</button></h2>
<div><div><div class="job-row"><div class="job-title">Mapping / Support Engineer</div>
<div>2+ years of experience</div><div><a href="careers-mapping">→ Apply now</a></div>
</div></div></div></div>`
	baseline, _ := addressResult(t, Source{}, body, ErrMissingFile, "")
	got, calls := addressResult(t, Source{}, body, nil, fullRole("Mapping / Support Engineer"))
	if len(calls) != 1 || calls[0] != cardHost+"/careers-mapping" || len(got.Postings) != 1 || len(baseline.Postings) != 1 {
		t.Fatalf("calls=%v result=%+v", calls, got)
	}
	p, old := got.Postings[0], baseline.Postings[0]
	if p.SourceJobID != old.SourceJobID || p.SharedApply || p.ApplyURL != calls[0] || !old.SharedApply || got.Truncated != baseline.Truncated {
		t.Fatal(got, baseline)
	}
	bad, _ := addressResult(t, Source{}, body, nil, fullRole("Senior Mapping / Support Engineer"))
	if !bad.Postings[0].SharedApply || bad.Postings[0].DescriptionPlain != old.DescriptionPlain || bad.Postings[0].PostedAt != nil {
		t.Fatal(bad)
	}
}
