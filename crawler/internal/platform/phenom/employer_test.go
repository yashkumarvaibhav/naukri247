package phenom

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestMatchedEmployer(t *testing.T) {
	const page = "https://careers.acme.test/us/en/job/J7"
	const canonical = `<link rel="canonical" href="https://careers.acme.test/us/en/job/J7/Engineer">`
	const embedded = `<script>phApp.ddo={"jobDetail":{"status":200,"data":{"job":{"jobId":"J7","reqId":"R7","companyName":"Niveus","postingStatus":"OPEN","visibilityType":"External"}}}};</script>`
	node := func(id, name string) string {
		return fmt.Sprintf(`<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","description":"Design components","identifier":{"value":%q,"name":"Ignored"},"hiringOrganization":{"name":%q},"jobLocation":{"address":{"addressLocality":"Udupi"}}}</script>`, id, name)
	}
	good := node("R7", "Niveus")
	for _, tc := range []struct {
		body, name, company string
		rejected            bool
	}{
		{node("R8", "Other") + good + embedded, "Niveus", "Niveus", false},
		{node("R8", "Other") + embedded, "", "", true},
		{good + node("R7", "Other"), "", "", false},
		{good + node("R7", ""), "", "", false},
		{node("R7", "  "), "", "", false},
		{strings.ReplaceAll(good, "hiringOrganization", "unrelated"), "", "", false},
		{node("", "Other") + canonical + embedded, "", "Niveus", false},
		{good + strings.ReplaceAll(embedded, "Niveus", "Other"), "Niveus", "Other", false},
		{good + strings.ReplaceAll(embedded, "OPEN", "CLOSED"), "Niveus", "", false},
		{good + strings.ReplaceAll(embedded, "R7", "R8"), "Niveus", "", false},
		{node("R7", "United Airlines"), "United Airlines", "", false},
	} {
		p := platform.Posting{SourceJobID: "J7", RequisitionID: "R7", Title: "Engineer", ApplyURL: page}
		err := applyDetail([]byte(tc.body), page, &p)
		if (err != nil) != tc.rejected || p.Evidence.HiringOrganization != tc.name || p.Evidence.CompanyName != tc.company || p.Title != "Engineer" || p.SourceJobID != "J7" || p.RequisitionID != "R7" || p.ApplyURL != page || p.PostedAt != nil || len(p.Locations) != 0 {
			t.Errorf("got %+v err %v want %q/%q", p.Evidence, err, tc.name, tc.company)
		}
	}
}
