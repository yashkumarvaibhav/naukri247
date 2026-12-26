package enterprise

import (
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type capture struct {
	File, URL string
	Post      json.RawMessage
}

// Capture keys account for the recorder omitting the initial Oracle sort
// and retaining HTML entities in job hrefs. POST pages share a URL.
func captureKey(raw string, post []byte) (string, error) {
	u, err := url.Parse(html.UnescapeString(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" {
		return "", errInvalid
	}
	if _, _, ok := sfJobPathParts(u.Path); ok {
		return u.Host + "/job/" + path.Base(u.Path), nil
	}
	raw = strings.TrimSuffix(raw, ",sortBy=POSTING_DATES_DESC")
	if len(post) > 0 && string(post) != "null" {
		var obj map[string]any
		if json.Unmarshal(post, &obj) != nil {
			return "", errInvalid
		}
		key, err := json.Marshal(obj)
		if err != nil {
			return "", err
		}
		raw += " " + string(key)
	}
	return raw, nil
}

// Inspect uses only the supplied directory, even when a page is missing.
// Job rows go to stdout and the list receipt goes to stderr.
func Inspect(kind, folder string, rows, receipt io.Writer) error {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := root.ReadFile("index.json")
	if err != nil {
		return err
	}
	if Supports(kind) && kind != platform.Oracle && kind != platform.SuccessFactors {
		return inspectSmall(kind, root, data, rows, receipt)
	}
	var index []capture
	if json.Unmarshal(data, &index) != nil || len(index) == 0 {
		return errInvalid
	}
	files := map[string][]string{}
	var b platform.Board
	for i, entry := range index {
		key, err := captureKey(entry.URL, entry.Post)
		if err != nil {
			return err
		}
		u, err := url.Parse(entry.URL)
		if err != nil {
			return err
		}
		if i == 0 {
			b.Token = u.Host
			if kind == platform.Oracle {
				_, site, _ := strings.Cut(u.RawQuery, "siteNumber=")
				b.Site, _, _ = strings.Cut(site, ",")
			}
		}
		if u.Host != b.Token {
			return errInvalid
		}
		files[key] = append(files[key], entry.File)
	}
	read := func(raw string, body []byte) ([]byte, error) {
		key, err := captureKey(raw, body)
		if err != nil {
			return nil, err
		}
		names := files[key]
		if len(names) == 0 {
			return nil, errMissingPage
		}
		files[key] = names[1:]
		return root.ReadFile(names[0])
	}
	var res platform.Result
	if kind == platform.SuccessFactors {
		if !b.Valid(kind) {
			return errInvalid
		}
		origin := "https://" + b.Token
		open := func(raw string, consume func(io.Reader) error) error {
			names := files[raw]
			if len(names) == 0 {
				return errMissingPage
			}
			files[raw] = names[1:]
			f, err := root.Open(names[0])
			if err != nil {
				return err
			}
			defer f.Close()
			return consume(f)
		}
		if len(files[origin+search]) == 0 {
			res, err = sfReadDocument(b, read, open)
		} else {
			res, err = sfSearch(b, read, open)
		}
	} else {
		res, err = list(kind, b, read)
	}
	if err != nil && !errors.Is(err, errMissingPage) {
		return err
	}
	complete := err == nil && !res.Truncated
	enc := json.NewEncoder(rows)
	unavailable := 0
	for _, p := range res.Postings {
		if p.NeedsDetail {
			if err := detail(kind, b, &p, read); err != nil {
				if !errors.Is(err, errMissingPage) && !errors.Is(err, errInvalid) {
					return err
				}
				unavailable++
			}
		}
		var locs []filter.Loc
		for _, l := range p.Locations {
			locs = append(locs, filter.Loc{Text: l.Text, Country: l.Country})
		}
		if err := enc.Encode(struct {
			platform.Posting
			India    bool `json:"india"`
			Complete bool `json:"complete"`
		}{p, filter.DecidePosting(p.Title, locs, false).Keep, complete}); err != nil {
			return err
		}
	}
	return json.NewEncoder(receipt).Encode(map[string]any{"complete": complete, "details_missing": unavailable, "listed": len(res.Postings), "total": res.ListedTotal})
}
