package filter

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestRelevanceAuditRegressions(t *testing.T) {
	type auditCase struct {
		ID          int
		Company     string
		Title       string
		Department  string
		Description string
		Label       string `json:"orchestrator_label"`
		Before      string `json:"branch_decision"`
	}
	cases := readJSONL[auditCase](t, "testdata/catalog_relevance/audit_misses.jsonl")
	if len(cases) != 39 {
		t.Fatalf("expected 39 audit cases, got %d", len(cases))
	}
	cohorts := map[string]jd.Boilerplate{}
	ids := map[int]bool{}
	for _, tc := range cases {
		if tc.ID <= 0 || ids[tc.ID] || tc.Company == "" || tc.Description == "" {
			t.Fatalf("invalid audit case %d", tc.ID)
		}
		ids[tc.ID] = true
		if cohorts[tc.Company] == nil {
			cohorts[tc.Company] = jd.Boilerplate{}
		}
		cohorts[tc.Company].Observe(tc.Description)
	}
	var beforeKeep, beforeDrop, afterKeep, afterDrop, unsure, goldKeep int
	for _, tc := range cases {
		if tc.Label != "keep" && tc.Label != "drop" {
			t.Fatalf("case %d: invalid label %q", tc.ID, tc.Label)
		}
		wantKeep := tc.Label == "keep"
		if wantKeep {
			goldKeep++
		}
		switch {
		case wantKeep && tc.Before == "keep":
			beforeKeep++
		case !wantKeep && strings.HasPrefix(tc.Before, "drop/"):
			beforeDrop++
		}
		got := ClassifyWithBoilerplate(tc.Title, tc.Department, tc.Description, cohorts[tc.Company])
		switch {
		case got.Keep != wantKeep:
			t.Errorf("case %d %s: want %s, got keep=%t unsure=%t reason=%s labels=%v", tc.ID, tc.Title, tc.Label, got.Keep, got.Unsure, got.Reason, got.Subdomains)
		case wantKeep:
			afterKeep++
			if got.Unsure {
				unsure++
			}
		default:
			afterDrop++
		}
	}
	fmt.Printf("audit_regressions cases=%d gold_keep=%d gold_drop=%d before_correct_keep=%d before_correct_drop=%d after_correct_keep=%d after_correct_drop=%d after_unsure_keep=%d\n",
		len(cases), goldKeep, len(cases)-goldKeep, beforeKeep, beforeDrop, afterKeep, afterDrop, unsure)
}
