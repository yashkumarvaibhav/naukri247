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

func TestAddressClaimOutsideCard(t *testing.T) {
	for _, extra := range []string{
		`<aside><a href="/atlas-engineer-maps-routing/?ref=sidebar">All teams</a></aside>`,
		`<div><a href="/atlas-engineer-maps-routing">Contact the team</a></div>`,
	} {
		r, _ := addressResult(t, Source{}, labelledApply+extra, &httpclient.StatusError{Status: 503}, "")
		if len(r.Postings) != 1 || !r.Postings[0].SharedApply {
			t.Fatal(r)
		}
	}
}

func TestSupplementalProofUsesSpareSlot(t *testing.T) {
	const extra = `<div><h3>Cloud Analyst</h3><p>Location: Pune</p><p>Posted on: 2024-02-01</p><p>Requirements: SQL</p><a href="/vacancy/37">→ Apply Now</a></div>`
	const known = `<div><h3>Map Developer</h3><p>Location: Pune</p><a href="/vacancy/45">Details</a></div>`
	budget := new(DetailBudget)
	budget.used.Store(MaxDetails - 1)
	var waiting []string
	src := Source{Budget: budget, Defer: func(id string) { waiting = append(waiting, id) }}
	r, calls := addressResult(t, src, extra+known, nil, fullRole("Map Developer"))
	if len(r.Postings) != 2 || r.Truncated || len(calls) != 1 || calls[0] != cardHost+"/vacancy/45" ||
		len(waiting) != 1 || waiting[0] != r.Postings[0].SourceJobID || r.Postings[1].SharedApply || !r.Postings[0].SharedApply {
		t.Fatalf("calls=%v waiting=%v result=%+v", calls, waiting, r)
	}
	previous := r.Postings[1]
	next := Source{Waiting: waiting, Known: func(p *platform.Posting) bool {
		return p.SourceJobID == previous.SourceJobID && p.ListSignature == previous.ListSignature
	}}
	updated, calls := addressResult(t, next, extra+known, nil, fullRole("Cloud Analyst"))
	if len(calls) != 1 || calls[0] != cardHost+"/vacancy/37" || len(updated.Postings) != 2 || updated.Truncated {
		t.Fatal(calls, updated)
	}
	old, improved := r.Postings[0], updated.Postings[0]
	if old.PostedAt == nil || improved.ListSignature == "" {
		t.Fatal(old, improved)
	}
	old.ApplyURL, old.SharedApply, old.ListSignature = calls[0], false, improved.ListSignature
	if !reflect.DeepEqual(old, improved) {
		t.Errorf("changed inline facts %+v vs %+v", old, improved)
	}
	for _, p := range updated.Postings {
		next.Remember(p.SourceJobID, p.ApplyURL)
	}
	next.Known = func(p *platform.Posting) bool {
		for _, saved := range updated.Postings {
			if p.SourceJobID == saved.SourceJobID && p.ListSignature == saved.ListSignature {
				return true
			}
		}
		return false
	}
	reordered, calls := addressResult(t, next, known+extra, ErrMissingFile, "")
	if len(calls) != 0 || len(reordered.Postings) != 2 || reordered.Postings[1].SourceJobID != improved.SourceJobID ||
		reordered.Postings[1].ApplyURL != improved.ApplyURL || !reordered.Postings[1].NeedsDetail {
		t.Fatal(calls, reordered)
	}
}

func TestSupplementalProofSafety(t *testing.T) {
	for _, ref := range []string{"/application", "mailto:roles@example.org", "https://other.example/job/1", "/job.pdf", "#apply"} {
		body := actionCard("Cloud Analyst", ref, "→ Apply")
		r, calls := addressResult(t, Source{}, body, nil, fullRole("Cloud Analyst"))
		if len(calls) != 0 || len(r.Postings) != 1 || !r.Postings[0].SharedApply {
			t.Fatal(ref, calls, r)
		}
	}
	a := actionCard("Cloud Analyst", "/single", "→ Apply")
	for _, b := range []string{actionCard("Map Developer", "/single", "→ Apply"), actionCard("Cloud Analyst", "/other", "→ Apply")} {
		r, calls := addressResult(t, Source{}, a+b, nil, fullRole("Cloud Analyst"))
		if len(calls) != 0 || !r.Postings[0].SharedApply {
			t.Fatal(calls, r)
		}
	}
}

func TestDiagnoseAddressProof(t *testing.T) {
	for _, tc := range []struct {
		body string
		want bool
	}{
		{labelledApply, true},
		{repeatedAction, true},
		{strings.Replace(labelledApply, "maps-routing/", "maps/", 1), false},
		{labelledApply + `<aside><a href="/atlas-engineer-maps-routing">Other</a></aside>`, false},
	} {
		rows, err := Diagnose(board("page"), []byte(tc.body))
		if err != nil || len(rows) != 1 || rows[0].Candidate == "" {
			t.Fatal(rows, err)
		}
		got := rows[0].Reason == "exact_address_pending_detail"
		if got != tc.want {
			t.Errorf("exact=%t want %t, %v", got, tc.want, rows)
		}
	}
}

// The list can prove where an opening points without proving what the
// destination currently says. An actual response must still be checked.
func TestAddressEvidenceDoesNotMaskLaterRejection(t *testing.T) {
	body := strings.ReplaceAll(repeatedAction, "/careers/753/", "/about/careers/753/")
	first, calls := addressResult(t, Source{}, body, &httpclient.StatusError{Status: 502}, "")
	if len(first.Postings) != 1 || len(calls) != 1 {
		t.Fatal(first, calls)
	}
	p := first.Postings[0]
	if p.SharedApply || p.ApplyURL != calls[0] || p.ListSignature != "" || p.NeedsDetail {
		t.Fatal(p)
	}

	var src Source
	src.Remember(p.SourceJobID, p.ApplyURL)
	src.Known = func(q *platform.Posting) bool {
		return q.SourceJobID == p.SourceJobID && q.ListSignature != "" && q.ListSignature == p.ListSignature
	}
	second, calls := addressResult(t, src, body, nil, fullRole("Senior Atlas Engineer (Maps / Routing)"))
	if len(second.Postings) != 1 || len(calls) != 1 || calls[0] != p.ApplyURL || second.Truncated != first.Truncated {
		t.Fatal(second, calls)
	}
	rejected := second.Postings[0]
	if !rejected.SharedApply || rejected.ApplyURL != base || rejected.ListSignature == "" ||
		rejected.SourceJobID != p.SourceJobID || rejected.DescriptionPlain != p.DescriptionPlain || rejected.PostedAt != nil {
		t.Fatal(rejected)
	}
	p = rejected
	third, calls := addressResult(t, src, body, &httpclient.StatusError{Status: 502}, "")
	if len(calls) != 0 || !reflect.DeepEqual(second, third) {
		t.Fatalf("cached negative changed: calls=%v result=%+v", calls, third)
	}
}
