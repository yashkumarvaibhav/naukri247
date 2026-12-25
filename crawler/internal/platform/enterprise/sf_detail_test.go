package enterprise

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestSFForwardTitle(t *testing.T) {
	b := platform.Board{Token: "jobs.fable.test"}
	for _, tc := range []struct {
		slug, title string
		accept      bool
	}{
		{"Chennai-Solution-Architect-L1-IND-600119", "Solution Architect - L1", true},
		{"Hyderabad-SAP-TM-Consultant-%28mfd%29", "SAP TM Consultant (m/f/d)", true},
		{"Pune-C%2B%2B-Developer-MH", "C++ Developer", true},
		{"Pune-C%2B%2B-Developer-MH", "C Developer", false},
		{"New-Delhi-Software-Engineer", "Senior Software Engineer", false},
	} {
		original := "https://jobs.fable.test/brand/job/" + tc.slug + "/123/"
		final := "https://jobs.fable.test/job/Role/456-en_US/"
		p := platform.Posting{ApplyURL: original, SourceJobID: "123", NeedsDetail: true}
		err := sfDetail(b, &p, func(string, []byte) ([]byte, error) {
			return []byte(`<h1>` + tc.title + `</h1><span itemprop="jobid">R999</span><span itemprop="jobLocation">London, GB</span><div itemprop="description">Write code</div>`), nil
		}, &final)
		if tc.accept {
			if err != nil || p.RequisitionID != "R999" || p.SourceJobID != "123" || p.ApplyURL != final || len(p.Locations) != 1 || p.Locations[0].Country != "GB" {
				t.Errorf("%s: %v %+v", tc.slug, err, p)
			}
		} else if err == nil || errors.Is(err, ErrJobGone) || p.ApplyURL != original || !p.NeedsDetail {
			t.Errorf("mismatch %s: %v %+v", tc.slug, err, p)
		}
	}
}

func TestSFListStops(t *testing.T) {
	for _, tc := range []struct {
		err   error
		calls int
		issue string
	}{
		{httpclient.ErrForbidden, 1, ""}, {httpclient.ErrRobotsDisallowed, 1, ""}, {httpclient.ErrRetriesExhausted, 1, ""},
		{&httpclient.StatusError{Status: 429}, 1, ""}, {&httpclient.ChallengeError{}, 1, ""},
		{httpclient.ErrResponseTooLarge, 1, "too_large"}, {io.ErrUnexpectedEOF, 2, "connection"}, {context.DeadlineExceeded, 2, "timeout"},
	} {
		calls := 0
		_, err := successFactors(platform.Board{Token: "jobs.fable.test"}, func(string, []byte) ([]byte, error) { calls++; return nil, tc.err })
		if !errors.Is(err, tc.err) || calls != tc.calls || SFPageIssue(err) != tc.issue {
			t.Errorf("%T calls=%d issue=%s", err, calls, SFPageIssue(err))
		}
	}
}
