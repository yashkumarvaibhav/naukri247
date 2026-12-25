package enterprise

import (
	"bytes"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"golang.org/x/net/html"
)

var slugPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func kula(b platform.Board, read request) (platform.Result, error) {
	origin := "https://" + b.Token
	base := origin + "/" + b.Site
	data, err := read(base, nil)
	if err != nil {
		return platform.Result{}, err
	}
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return platform.Result{}, errInvalid
	}
	var rows []platform.Posting
	// html.Parse repairs missing end tags. A cut-off document can still
	// contain whole cards, which are useful evidence of presence only.
	lower := bytes.ToLower(data)
	more := bytes.Contains(lower, []byte("<html")) && !bytes.Contains(lower, []byte("</html>"))
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" && n.Data != "button" {
			continue
		}
		label := strings.ToLower(text(n))
		if attr(n, "rel") == "next" || label == "next" || label == "load more" || label == "show more" {
			more = true
		}
		path := strings.TrimPrefix(attr(n, "href"), origin)
		slug, ok := strings.CutPrefix(path, "/"+b.Site+"/")
		if !ok || !slugPattern.MatchString(slug) {
			if label == "apply now" {
				return platform.Result{}, errInvalid
			}
			continue
		}
		id, _, _ := strings.Cut(slug, "-")
		if !jobNumber.MatchString(id) {
			return platform.Result{}, errInvalid
		}
		p := platform.Posting{SourceJobID: id, ApplyURL: origin + path}
		if !kulaCard(n, &p) {
			return platform.Result{}, errInvalid
		}
		rows = append(rows, p)
	}
	if len(rows) == 0 {
		jobs, broken := jsonld.ParseJobPostings(string(data), base, time.Now())
		if broken || len(jobs) == 0 {
			return platform.Result{}, errInvalid
		}
		for _, j := range jobs {
			slug := strings.TrimPrefix(j.ApplyURL, base+"/")
			j.SourceJobID, _, _ = strings.Cut(slug, "-")
			if !jobNumber.MatchString(j.SourceJobID) || !jobAddress(platform.Kula, b, &j) {
				return platform.Result{}, errInvalid
			}
			j.DescriptionHTML, j.DescriptionPlain = "", ""
			rows = append(rows, j)
		}
	}
	out, err := single(rows, nil)
	out.Truncated = out.Truncated || more
	return out, err
}

// The nearest card contains either separate place and employment paragraphs
// or one line with department, place, employment and workplace separated by bullets.
func kulaCard(a *html.Node, p *platform.Posting) bool {
	for parent := a.Parent; parent != nil; parent = parent.Parent {
		var parts []string
		for n := range parent.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			if n.Data == "a" && n != a {
				return false
			}
			if n.Data == "p" || n.Data == "h3" || n.Data == "h4" {
				if s := text(n); s != "" {
					parts = append(parts, s)
				}
			}
		}
		if len(parts) < 2 {
			continue
		}
		p.Title = parts[0]
		loc := parts[1]
		var terms []string
		if len(parts) > 2 {
			terms = strings.Split(parts[2], "•")
		} else if fields := strings.Split(loc, "•"); len(fields) >= 3 {
			p.Department = strings.TrimSpace(fields[0])
			loc = fields[1]
			terms = fields[2:]
		}
		modernPlaces(p, loc)
		if len(terms) > 0 {
			p.Employment = strings.TrimSpace(terms[0])
		}
		if len(terms) > 1 {
			p.Workplace = strings.TrimSpace(terms[1])
		}
		return true
	}
	return false
}
