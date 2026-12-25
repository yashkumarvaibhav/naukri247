package enterprise

import (
	"errors"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestOraclePublicText(t *testing.T) {
	for _, tc := range []struct {
		body, want string
		invalid    bool
	}{
		{`{"Id":"7","ShortDescriptionStr":"Build APIs."}`, "Build APIs.", false},
		{`{"Id":7,"ShortDescriptionStr":"Build APIs. Join as [Title] in [City, State]! Write tests."}`, "Build APIs. Write tests.", false},
		{`{"Id":7,"ShortDescriptionStr":"Apply in [City, State].","CorporateDescriptionStr":"Fable","InternalDescriptionStr":"Private"}`, "", false},
		{`{"Id":7}`, "", false},
		{`{"Id":7,"ExternalQualificationsStr":"Go","ShortDescriptionStr":"Skip"}`, "Go", false},
		{`{"Id":8,"ShortDescriptionStr":"Wrong"}`, "", true},
		{`{"Id":7`, "", true},
	} {
		p := platform.Posting{SourceJobID: "7", NeedsDetail: true}
		err := oracleDetail(platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}, &p, func(string, []byte) ([]byte, error) { return []byte(`{"items":[` + tc.body + `]}`), nil })
		if (err != nil) != tc.invalid || tc.invalid && !errors.Is(err, errInvalid) || p.NeedsDetail != tc.invalid || p.DescriptionHTML != tc.want {
			t.Errorf("%s: text=%q pending=%v err=%v", tc.body, p.DescriptionHTML, p.NeedsDetail, err)
		}
	}
}

func TestSuccessFactorsEmptyDetail(t *testing.T) {
	for _, tc := range []struct {
		title, id string
		ok        bool
	}{
		{"Software Engineer", "7", true}, {"Other", "7", false}, {"Software Engineer", "8", false}, {"Software Engineer", "", false}, {"", "7", false},
	} {
		p := platform.Posting{SourceJobID: "7", RequisitionID: "7", Title: "Software Engineer", NeedsDetail: true}
		err := htmlDetail([]byte(`<h1 itemprop="title">`+tc.title+`</h1><span data-careersite-propertyid="jobReqId">`+tc.id+`</span>`), &p)
		if (err == nil) != tc.ok || p.NeedsDetail == tc.ok {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestOracleReadFailure(t *testing.T) {
	p := platform.Posting{SourceJobID: "7", NeedsDetail: true}
	failed := errors.New("HTTP 503")
	err := oracleDetail(platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}, &p, func(string, []byte) ([]byte, error) { return nil, failed })
	if !errors.Is(err, failed) || !p.NeedsDetail {
		t.Fatal(err, p)
	}
}

func TestSuccessFactorsPublicLinkIdentity(t *testing.T) {
	for _, id := range []string{"7", "8"} {
		p := platform.Posting{Title: "Software Engineer", SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/", NeedsDetail: true}
		err := htmlDetail([]byte(`<link rel="canonical" href="https://jobs.fable.test/job/Engineer/`+id+`/"><h1>Software Engineer</h1><span itemprop="requisitionid">R42</span>`), &p)
		if (err == nil) != (id == "7") || err == nil && p.RequisitionID != "R42" {
			t.Fatal(id, p, err)
		}
	}
}
