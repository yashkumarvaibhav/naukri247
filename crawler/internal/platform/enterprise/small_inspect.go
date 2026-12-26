package enterprise

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type smallIndex struct {
	Host, Site string
	Answers    []struct {
		File, URL string
		Form      map[string]string
	}
}

func inspectSmall(kind string, root *os.Root, data []byte, rows, receipt io.Writer) error {
	var index smallIndex
	if json.Unmarshal(data, &index) != nil || len(index.Answers) == 0 {
		return errInvalid
	}
	b := platform.Board{Token: index.Host, Site: index.Site}
	if kind == platform.Radancy {
		// The recorder stores the language and company number only in the list URL.
		b.Site = ""
		for _, a := range index.Answers {
			path, ok := strings.CutPrefix(a.URL, "https://"+b.Token)
			if m := radancyIndexPath.FindStringSubmatch(path); ok && m != nil {
				b.Site = m[1] + m[2]
				break
			}
		}
	}
	if !b.Valid(kind) {
		return errInvalid
	}
	files := map[string]string{}
	for _, a := range index.Answers {
		if !strings.HasPrefix(a.URL, "https://"+b.Token+"/") {
			return errInvalid
		}
		if a.Form == nil {
			files[a.URL] = a.File
		}
	}
	read := func(u string, _ []byte) ([]byte, error) {
		name, ok := files[u]
		if !ok {
			return nil, errMissingPage
		}
		return root.ReadFile(name)
	}
	var res platform.Result
	var err error
	if kind == platform.RippleHire {
		res, err = savedRipple(root, b, index)
	} else {
		res, err = list(kind, b, read)
	}
	if err != nil {
		return err
	}
	enc := json.NewEncoder(rows)
	missing := 0
	for _, p := range res.Postings {
		err := detail(kind, b, &p, read)
		if err != nil {
			if !errors.Is(err, errMissingPage) && !errors.Is(err, errInvalid) {
				return err
			}
			missing++
		}
		if kind == platform.Radancy {
			if err := enc.Encode(map[string]any{"id": p.SourceJobID, "title": p.Title, "address": p.ApplyURL, "places": p.Locations, "date": p.PostedAt, "number": p.RequisitionID, "text_found": p.DescriptionPlain != ""}); err != nil {
				return err
			}
			continue
		}
		if err := enc.Encode(map[string]any{"title": p.Title, "places": p.Locations, "experience": p.Experience, "number": p.SourceJobID, "requisition": p.RequisitionID, "address": p.ApplyURL, "text_found": err == nil, "posted_at": p.PostedAt}); err != nil {
			return err
		}
	}
	return json.NewEncoder(receipt).Encode(map[string]any{"complete": !res.Truncated, "listed": len(res.Postings), "total": res.ListedTotal, "details_missing": missing})
}

// The recorder can skip straight from page two to the last page. Report all
// observed rows without inventing the intervening requests or their results.
func savedRipple(root *os.Root, b platform.Board, index smallIndex) (platform.Result, error) {
	var rows []platform.Posting
	var total *int
	gap := false
	next := 0
	for _, a := range index.Answers {
		if a.URL != "https://"+b.Token+"/candidate/candidatejobsearch" {
			continue
		}
		var q rippleQuery
		if json.Unmarshal([]byte(a.Form["careerSiteUrlParams"]), &q) != nil || q.Token != b.Site || q.Source != "CAREERSITE" || q.Search != "*:*" || a.Form["lang"] != "en" {
			return platform.Result{}, errInvalid
		}
		data, err := root.ReadFile(a.File)
		if err != nil {
			return platform.Result{}, err
		}
		pg, err := ripplePage(b, data)
		if err != nil {
			return platform.Result{}, err
		}
		if total == nil {
			total = &pg.total
		}
		gap = gap || q.Page != next || *total != pg.total
		next++
		rows = append(rows, pg.rows...)
	}
	if total == nil {
		return platform.Result{}, errInvalid
	}
	out, err := single(rows, total)
	out.Truncated = out.Truncated || gap
	return out, err
}
