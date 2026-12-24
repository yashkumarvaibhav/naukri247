package crawl

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestFillPrimaryAndStoredRole(t *testing.T) {
	for _, primary := range []string{"technical_program", "product_management", "backend", ""} {
		p := platform.Posting{Title: "Engineer", DescriptionPlain: "Required: Project management, Cybersecurity, SCADA\nPreferred: User stories"}
		d := filter.Decision{Keep: true, Secondary: []filter.RoleLabel{{ID: "product_management"}}, CoPrimary: []filter.RoleLabel{{ID: "technical_program"}}}
		if primary != "" {
			d.Primary = []filter.RoleLabel{{ID: primary}}
		}
		post := toStore(p, filter.Place{}, d, true)
		c, err := extract.ExtractStoredCoverage(post.Title, post.Plain, post.JobType, post.Details)
		if err != nil {
			t.Fatal(err)
		}
		stored, err := c.CoverageDetails(post.Details)
		if err != nil {
			t.Fatal(err)
		}
		for _, raw := range [][]byte{post.Details, stored} {
			var fields struct {
				Required  struct{ Value []string } `json:"skills_required"`
				Preferred struct{ Value []string } `json:"skills_preferred"`
			}
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatal(err)
			}
			req, pref := fields.Required.Value, fields.Preferred.Value
			core := primary == "product_management" || primary == "technical_program"
			if !slices.Contains(req, "SCADA") || !slices.Contains(pref, "Cybersecurity") || !slices.Contains(pref, "User stories") ||
				slices.Contains(req, "Project management") != core || slices.Contains(pref, "Project management") == core {
				t.Errorf("%s: required=%q preferred=%q", primary, req, pref)
			}
		}
	}
}

func TestIncomingTitleOnce(t *testing.T) {
	for input, want := range map[string]string{
		"R&amp;D &#38; QA &#x2013; L2": "R&D & QA – L2",
		"R&amp;amp;D":                  "R&amp;D", "R&D": "R&D", "C++ &amp; C#": "C++ & C#",
	} {
		for _, body := range []bool{false, true} {
			p := platform.Posting{Title: input, SourceJobID: "R&amp;D"}
			row := toStore(p, filter.Place{}, filter.Decision{}, body)
			if row.Title != want || row.SourceJobID != p.SourceJobID {
				t.Errorf("%q => %q, source=%q", input, row.Title, row.SourceJobID)
			}
		}
	}
}
