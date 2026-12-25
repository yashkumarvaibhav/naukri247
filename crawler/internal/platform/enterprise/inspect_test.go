package enterprise

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestInspectLocalOnly(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"index.json": `[{"file":"a.html","url":"https://jobs.fable.test/search/?q=&locationsearch=India","post":null},{"file":"b.html","url":"https://jobs.fable.test/job/Engineer/123/"}]`,
		"a.html":     `Page 1 of 2<table><tr><td><a href="/job/Engineer/123/">Software Engineer</a><span class="jobLocation">India Street, London, GB</span></td></tr></table>`,
		"b.html":     `<span class="joblayouttoken-label">Requisition ID:</span><span>F-42</span><span itemprop="description">Write Go</span>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var rows, summary bytes.Buffer
	if err := Inspect(platform.SuccessFactors, dir, &rows, &summary); err != nil {
		t.Fatal(err)
	}
	var row struct {
		platform.Posting
		India, Complete bool
	}
	if json.Unmarshal(rows.Bytes(), &row) != nil || row.Complete || row.India || row.RequisitionID != "F-42" || !strings.Contains(row.DescriptionHTML, "Write Go") || !strings.Contains(summary.String(), `"complete":false`) {
		t.Fatal(rows.String(), summary.String())
	}
}

func TestOracleIdentity(t *testing.T) {
	b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_4"}
	read := func(u string, _ []byte) ([]byte, error) {
		switch {
		case strings.Contains(u, "Details?"):
			return []byte(`{"items":[{"Id":"8_2","ExternalDescriptionStr":"Write Go","JobSchedule":"Full time","WorkplaceType":"Hybrid"}]}`), nil
		case strings.Contains(u, "selectedLocationsFacet"):
			return []byte(`{"items":[{"SelectedLocationsFacet":"123","TotalJobsCount":1,"requisitionList":[{"Id":"8_2","Title":"Software Engineer","PostedDate":"2026-11-12","PrimaryLocation":"London","PrimaryLocationCountry":"GB","secondaryLocations":[{"Name":"Pune","CountryCode":"IN"}]}]}]}`), nil
		default:
			return []byte(`{"items":[{"locationsFacet":[{"Name":"India","Id":123}]}]}`), nil
		}
	}
	var sig string
	for i := range 2 {
		res, err := list(platform.Oracle, b, read)
		if err != nil || res.Truncated || len(res.Postings) != 1 {
			t.Fatal(res, err)
		}
		p := res.Postings[0]
		if err := detail(platform.Oracle, b, &p, read); err != nil || p.NeedsDetail || p.SourceJobID != "8_2" || p.PostedAt == nil || len(p.Locations) != 2 || p.Workplace != "Hybrid" || p.Employment != "Full time" || p.ListSignature == "" || i > 0 && p.ListSignature != sig {
			t.Fatal(p, err)
		}
		sig = p.ListSignature
	}
}
func TestSeedBoundaries(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "[::1]", "x.local", "x.internal", "a-.test", "x.test:443", "x.test/", "u@x.test", "linkedin.com", "foo..test"} {
		if (platform.Board{Token: host}).Valid(platform.SuccessFactors) {
			t.Fatal(host)
		}
	}
	if (platform.Board{Token: "fakeoraclecloud.com", Site: "CX_1"}).Valid(platform.Oracle) {
		t.Fatal("suffix boundary")
	}
}
