package store

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
)

func TestOracleCountrySwitch(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	const host = "fable.fa.oraclecloud.com"
	company, board, err := s.EnsureBoard(ctx, "Fable", "fable.test", "oracle", host, "", "CX_7", "", false)
	if err != nil {
		t.Fatal(err)
	}
	const base = "https://" + host + "/hcmRestApi/resources/latest/recruitingCEJobRequisitions?onlyData=true&expand=requisitionList.secondaryLocations,flexFieldsFacet.values&finder=findReqs;siteNumber=CX_7"
	const probe = base + ",facetsList=LOCATIONS%3BTITLES%3BCATEGORIES,limit=25"
	const jobs = `"TotalJobsCount":2,"requisitionList":[
 {"Id":11,"Title":"Software Engineer","PrimaryLocation":"Berlin","PrimaryLocationCountry":"DE","secondaryLocations":[{"Name":"Pune","CountryCode":"IN"}]},
 {"Id":12,"Title":"Database Administrator","PrimaryLocation":"Chennai","PrimaryLocationCountry":"IN","secondaryLocations":[]}]`
	var first []platform.Posting
	for pass, selected := range []bool{false, true, false} {
		dir := t.TempDir()
		url, facet, echo := base+",limit=200", "[]", ""
		if selected {
			url = probe + ",selectedLocationsFacet=42"
			facet = `[{"Name":"India","Id":42}]`
			echo = `"SelectedLocationsFacet":42,`
		}
		for file, data := range map[string]string{
			"index.json": `[{"file":"a","url":"` + probe + `"},{"file":"b","url":"` + url + `"}]`,
			"a":          `{"items":[{"TotalJobsCount":2,"locationsFacet":` + facet + `}]}`,
			"b":          `{"items":[{` + echo + jobs + `}]}`,
		} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		var rows bytes.Buffer
		if err := enterprise.Inspect(platform.Oracle, dir, &rows, io.Discard); err != nil {
			t.Fatal(err)
		}
		in := ApplyInput{CompanyID: company, BoardID: board, Company: "Fable", Platform: "oracle"}
		dec := json.NewDecoder(&rows)
		var got []platform.Posting
		for dec.More() {
			var row struct {
				platform.Posting
				Complete bool
			}
			if err := dec.Decode(&row); err != nil || !row.Complete {
				t.Fatal(err, row)
			}
			got = append(got, row.Posting)
			p := sample(row.SourceJobID, row.ApplyURL, row.RequisitionID)
			p.Title, p.ApplyNorm, p.ListSignature = row.Title, row.ApplyURL, row.ListSignature
			p.Locations, p.CountryCodes = nil, nil
			for _, l := range row.Locations {
				p.Locations = append(p.Locations, l.Text)
				p.CountryCodes = append(p.CountryCodes, l.Country)
			}
			in.Postings = append(in.Postings, p)
			in.PresentSourceIDs = append(in.PresentSourceIDs, p.SourceJobID)
		}
		if len(got) != 2 || pass > 0 && !reflect.DeepEqual(first, got) {
			t.Fatal(pass, got)
		}
		if pass == 0 {
			first = got
		}
		result, err := s.ApplyBoard(ctx, in)
		if err != nil || result.Expired != 0 || pass > 0 && result.New != 0 {
			t.Fatal(pass, result, err)
		}
		var sources, distinct, misses int
		err = s.pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT job_id),sum(missed_runs) FROM jobs.job_sources WHERE board_id=$1`, board).Scan(&sources, &distinct, &misses)
		if err != nil || sources != 2 || distinct != 2 || misses != 0 {
			t.Fatal(pass, sources, distinct, misses, err)
		}
	}
}
