package careerpage

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/smartrecruiters"
	"golang.org/x/net/html"
)

var groupedJobs = regexp.MustCompile(`^(/api/v[0-9]+/)careers/([a-zA-Z0-9_-]+)/groupByDepartment$`)
var itemCollection = regexp.MustCompile(`/(jobs|positions|openings|vacancies)/?$`)

type textTarget struct {
	address string
	ad      *smartrecruiters.LinkedAd
}

func targetFor(b platform.Board, p platform.Posting, f fields) textTarget {
	if f == nil || p.DescriptionPlain != "" {
		return textTarget{}
	}
	if !p.SharedApply {
		if ad, ok := smartrecruiters.Linked(p.ApplyURL); ok {
			return textTarget{ad.URL(), &ad}
		}
		u, err := url.Parse(p.ApplyURL)
		if err == nil && platform.ValidOwnPageURL(p.ApplyURL) && !badPath.MatchString(u.Path) && u.Path != "/" && u.Path != "" {
			for _, raw := range []string{b.Token, b.Tenant} {
				origin, _ := url.Parse(raw)
				if origin.Host == u.Host && u.Path != origin.Path && p.ApplyURL != b.Token && p.ApplyURL != b.Tenant {
					return textTarget{address: p.ApplyURL}
				}
			}
		}
		return textTarget{}
	}
	u, _ := url.Parse(b.Token)
	origin := "https://" + u.Host
	if m := groupedJobs.FindStringSubmatch(u.EscapedPath()); m != nil && bulkSlug.MatchString(f.first("uuid")) {
		return textTarget{address: origin + m[1] + "getJob/" + m[2] + "/" + f.first("uuid")}
	}
	if !itemCollection.MatchString(u.EscapedPath()) || u.RawQuery != "" {
		return textTarget{}
	}
	key := f.first("slug", "jobslug", "id", "jobid", "uuid", "jobcode", "code")
	if !bulkSlug.MatchString(key) || len(key) > 200 {
		return textTarget{}
	}
	if key == f.first("code") && u.Path == "/api/jobs" && strings.HasPrefix(b.Tenant, origin+"/") {
		return textTarget{address: origin + "/apply/" + key}
	}
	return textTarget{address: strings.TrimSuffix(b.Token, "/") + "/" + key}
}

func (s Source) enrichJSON(ctx context.Context, b platform.Board, out *platform.Result, records map[string]fields, get loader) error {
	if s.Budget == nil {
		s.Budget = new(DetailBudget)
	}
	targets := make([]textTarget, len(out.Postings))
	uses := map[string]int{}
	for i, p := range out.Postings {
		targets[i] = targetFor(b, p, records[p.SourceJobID])
		uses[targets[i].address]++
	}
	// A template may echo each requested ID but serve the same company
	// paragraph for distinct roles. Withhold both copies in that case.
	type result struct {
		index                int
		raw, plain, sig, key string
	}
	var proved []result
	owners := map[string]string{}
	attempts := 0
	for _, i := range s.requestOrder(out.Postings) {
		p, t := &out.Postings[i], targets[i]
		if t.address == "" || uses[t.address] != 1 || s.Eligible != nil && !s.Eligible(*p) {
			continue
		}
		f := records[p.SourceJobID]
		encoded, err := json.Marshal(f)
		if err != nil {
			continue
		}
		sig := decisionSignature("json-text-v1", p.SourceJobID, t.address, string(encoded))
		p.ListSignature = sig
		if s.Known != nil && s.Known(p) {
			continue
		}
		p.ListSignature = ""
		candidate := platform.Posting{ApplyURL: t.address, SourceJobID: p.SourceJobID}
		body, err := s.readCard(ctx, out, &candidate, b.Token, get, &attempts)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			continue
		}
		raw, valid := t.readText(body, *p, f)
		if !valid {
			continue
		}
		plain := htmltext.ToText(raw)
		if isPlaceholder(plain) {
			if s.EmptyText != nil {
				s.EmptyText(sig)
			}
			continue
		}
		key := digest(clean(plain))
		if title, seen := owners[key]; seen && title != p.Title {
			owners[key] = ""
		} else {
			owners[key] = p.Title
		}
		proved = append(proved, result{i, raw, plain, sig, key})
	}
	for _, r := range proved {
		if owners[r.key] == "" {
			continue
		}
		p := &out.Postings[r.index]
		p.DescriptionHTML, p.DescriptionPlain, p.ScopedDates = r.raw, r.plain, true
		p.ListSignature = r.sig
	}
	return nil
}

func (t textTarget) readText(body []byte, p platform.Posting, list fields) (string, bool) {
	if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) && t.ad == nil {
		return pageText(body, p)
	}
	if !(JSONReview{}).uniqueMembers(body) {
		return "", false
	}
	if t.ad != nil {
		return t.ad.Text(body)
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	var m map[string]any
	if d.Decode(&m) != nil || d.Decode(new(any)) != io.EOF {
		return "", false
	}
	for _, k := range []string{"data", "job", "posting"} {
		if inner, ok := m[k].(map[string]any); ok {
			if collection(m) {
				return "", false
			}
			m = inner
		}
	}
	f := keys(m)
	if collection(m) || len(f) != len(m) || !sameRecord(list, f, p) {
		return "", false
	}
	// A missing body field is not proof of an empty ad.
	for _, k := range []string{"jobdescription", "description", "content", "jd", "details", "desc"} {
		if raw, ok := f[k].(string); ok && !isPlaceholder(htmltext.ToText(raw)) {
			return raw, true
		}
	}
	if raw := jobProse(f, nil); raw != "" {
		return raw, true
	}
	for _, k := range []string{"jobdescription", "description", "jd"} {
		if raw, ok := f[k].(string); ok && strings.TrimSpace(raw) == "" {
			return "", true
		}
	}
	return "", false
}

// A matching ID in the response envelope must never authorize list copy.
func collection(m map[string]any) bool {
	for k, v := range m {
		switch fieldName(k) {
		case "jobs", "postings", "positions", "vacancies", "openings", "results", "items", "data":
			if _, ok := v.([]any); ok {
				return true
			}
		}
	}
	return false
}

func sameRecord(list, detail fields, p platform.Posting) bool {
	matched := false
	for _, k := range []string{"id", "jobid", "postingid", "uuid", "jobcode", "code", "requisitionid", "slug", "jobslug"} {
		a, b := directValue(list[k]), directValue(detail[k])
		if isPlaceholder(a) || isPlaceholder(b) {
			continue
		}
		if a != b {
			return false
		}
		// A slug can be shared across offices. It can veto a mismatch,
		// but it cannot substitute for an employer-issued ID.
		if k != "slug" && k != "jobslug" {
			matched = true
		}
	}
	if matched {
		return true
	}
	title := detail.first("jobtitle", "title", "positiontitle", "name")
	return strings.EqualFold(clean(title), clean(p.Title)) && samePlace(p, detail.first("location", "joblocation", "city"))
}

func samePlace(p platform.Posting, place string) bool {
	return len(p.Locations) == 1 && !isPlaceholder(place) && strings.EqualFold(clean(p.Locations[0].Text), clean(place))
}

// Limit application pages to the local duty section below a matching
// heading and office. A heading alone cannot distinguish two cities.
func pageText(body []byte, p platform.Posting) (string, bool) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return "", false
	}
	removeForms(root)
	stripRelated(root)
	var title, place bool
	var section *html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if isHeading(n) {
			text := visible(n)
			if strings.EqualFold(text, clean(p.Title)) {
				title = true
				place = false
				continue
			}
			if title && !duties.MatchString(text) {
				return "", false
			}
			if title && place && duties.MatchString(text) && len(text) < 70 {
				section = n
				break
			}
		}
		if title && n.FirstChild != nil && n.FirstChild == n.LastChild && n.FirstChild.Type == html.TextNode && samePlace(p, n.FirstChild.Data) {
			place = true
		}
	}
	if section == nil {
		return "", false
	}
	// A disclosure control may wrap the heading. Its sibling owns the
	// content, while the next control may belong to another role.
	for a := section.Parent; a != nil && a != root; a = a.Parent {
		if attr(a, "role") == "button" && attr(a, "aria-expanded") == "true" {
			section = a
			break
		}
		if a.Data == "main" || a.Data == "article" {
			break
		}
	}
	for n := section.NextSibling; n != nil; n = n.NextSibling {
		if n.Type != html.ElementNode {
			continue
		}
		if isHeading(n) || ignored(n) || n.Data == "a" || attr(n, "role") == "button" {
			return "", false
		}
		text := visible(n)
		if dutyContent(text) && !servicePitch.MatchString(text) {
			return text, true
		}
		return "", false
	}
	return "", false
}
