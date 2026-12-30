package careerpage

import (
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

// LinkDecision describes list evidence only. Candidate is never proof of a
// working detail. A cold pass assumes no history, other boards or redirects.
type LinkDecision struct {
	ID        string     `json:"source_id"`
	Title     string     `json:"title"`
	Candidate string     `json:"candidate"`
	Reason    string     `json:"reason"`
	Links     []LinkHint `json:"links"`
}

type LinkHint struct {
	Label  string `json:"label"`
	Ref    string `json:"ref"`
	Reason string `json:"reason"`
}

// Diagnose uses only the supplied bytes. Stop before the first detail or
// continuation page, even for modes which require proof to publish a job.
func Diagnose(b platform.Board, body []byte) ([]LinkDecision, error) {
	if !b.Valid(platform.CareerPage) {
		return nil, platform.ErrInvalidPortal
	}
	switch b.Site {
	case "json":
		return diagnoseRows(b, body)
	case "links":
		return diagnoseLinks(b.Token, body)
	}
	root, err := parseCareerHTML(body)
	if err != nil || nonCareer(root) {
		return nil, platform.ErrInvalidPortal
	}
	cards, extra := pageCards(root, b.Token)
	parts := sections(root, true, cards)
	var headings []*html.Node
	for _, s := range parts[1:] {
		headings = append(headings, s.heading)
	}
	near := nearby(root, headings)
	var rows []LinkDecision
	uses := addressUses(root, b.Token)
	out, pending := Source{}.listCards(parts, b.Token, extra, func(s *section, p platform.Posting) {
		c := s.card
		r := LinkDecision{ID: p.SourceJobID, Title: p.Title, Candidate: c.link, Reason: "no_link"}
		shared := c.link == "" && cards[c.heading].link != ""
		nodes := near[s.heading]
		if c.heading != nil && c.heading != s.heading {
			nodes = append(nodes, near[c.heading]...)
		}
		switch {
		case shared:
			r.Reason = "shared_destination"
		case c.link != "":
			r.Reason = "needs_detail"
			if exactAddress(c, p, uses) {
				r.Reason = "exact_address_pending_detail"
			}
		case len(nodes) > 0:
			r.Reason = "no_eligible_link"
		}
		for _, n := range nodes {
			h := linkHint(n, b.Token)
			if c.linkOnly && n.Data == "a" && resolve(b.Token, h.Ref) == c.link {
				h.Reason = "selected"
			} else if h.Reason == "" {
				match := findCard(n, b.Token, true)
				switch {
				case match.heading == nil || match.heading != c.heading:
					h.Reason = "no_unique_card_match"
				case match.alternate:
					h.Reason = "www_comparison_only"
				case shared && match.link == cards[c.heading].link:
					h.Reason = "shared_destination"
				case match.link == c.link && c.link != "" && match.optional == c.optional:
					h.Reason = "selected"
				default:
					h.Reason = "other_action_preferred"
				}
			}
			r.Links = append(r.Links, h)
		}
		rows = append(rows, r)
	})
	attempts := 0
	for _, i := range (Source{}).requestOrder(out.Postings, pending) {
		if rows[i].Candidate != "" {
			attempts++
			if attempts > MaxDetails {
				rows[i].Reason = "over_cold_budget"
			}
		}
	}
	if len(rows) == 0 && (len(parts) > 1 || !empty.MatchString(parts[0].body.String())) {
		return nil, platform.ErrInvalidPortal
	}
	return rows, nil
}

// Bind nearby controls to the smallest enclosing block with one heading,
// including overlays before the title. In flat lists use document order.
// This is display context only. findCard decides eligibility independently.
func nearby(root *html.Node, headings []*html.Node) map[*html.Node][]*html.Node {
	owners := map[*html.Node]*html.Node{}
	for _, h := range headings {
		for v := h; v != nil && v != root && v.Data != "body" && v.Data != "main"; v = v.Parent {
			if _, ok := owners[v]; ok {
				owners[v] = nil
			} else {
				owners[v] = h
			}
			if v.Data == "article" || v.Data == "li" || v.Data == "tr" {
				break
			}
		}
	}
	result := map[*html.Node][]*html.Node{}
	var last *html.Node
	walk(root, func(n *html.Node) bool {
		if ignored(n) {
			return false
		}
		if owners[n] == n {
			last = n
		}
		if n.Type != html.ElementNode {
			return true
		}
		if _, reason := controlTarget(n); n.Data != "a" && reason == "" {
			return true
		}
		h := last
		for v := n; v != nil; v = v.Parent {
			if target, ok := owners[v]; ok {
				if target != nil {
					h = target
				}
				break
			}
			if v.Data == "article" || v.Data == "li" || v.Data == "tr" {
				break
			}
		}
		if h != nil {
			result[h] = append(result[h], n)
		}
		return true
	})
	return result
}

func addressIssue(base, ref string) string {
	switch {
	case ref == "":
		return "missing_href"
	case strings.HasPrefix(ref, "#"):
		return "fragment"
	case strings.HasPrefix(strings.ToLower(ref), "mailto:"):
		return "email"
	case strings.HasPrefix(strings.ToLower(ref), "javascript:"):
		return "script"
	}
	target := resolve(base, ref)
	if target == "" {
		return "invalid_or_disallowed_url"
	}
	if normalize.ApplyURL(base) == normalize.ApplyURL(target) {
		return "same_page"
	}
	return ""
}

// Include non-link actions for inspection only. Never evaluate handlers,
// interpret selectors, or treat form submissions as detail addresses.
func controlTarget(n *html.Node) (string, string) {
	if n.Data == "a" && attr(n, "href") != "" {
		return "", ""
	}
	if n.Data == "form" && attr(n, "action") != "" {
		return attr(n, "action"), "form_action"
	}
	for _, key := range []string{"data-href", "data-url", "formaction"} {
		if v := attr(n, key); v != "" {
			return v, "non_anchor_control"
		}
	}
	for _, key := range []string{"data-bs-target", "data-target", "aria-controls"} {
		if v := attr(n, key); v != "" {
			return v, "panel_control"
		}
	}
	if attr(n, "onclick") != "" {
		return "", "script"
	}
	return "", ""
}

func linkHint(n *html.Node, base string) LinkHint {
	if ref, reason := controlTarget(n); reason != "" {
		return LinkHint{Label: visible(n), Ref: ref, Reason: reason}
	}
	h := LinkHint{Label: visible(n), Ref: attr(n, "href")}
	h.Reason = addressIssue(base, h.Ref)
	if h.Reason != "" {
		return h
	}
	u, _ := url.Parse(resolve(base, h.Ref))
	origin, _ := url.Parse(base)
	switch {
	case !strings.EqualFold(u.Host, origin.Host):
		h.Reason = "off_origin"
	case strings.EqualFold(u.Path, "/cdn-cgi/l/email-protection"):
		h.Reason = "email"
	case documentPath.MatchString(u.Path):
		h.Reason = "download"
	case badPath.MatchString(u.Path):
		h.Reason = "excluded_path"
	case formPath.MatchString(u.Path):
		h.Reason = "form_or_login"
	case filterHeading(n):
		h.Reason = "filter_control"
	case h.Label != "" && simple(n) && !detailButton.MatchString(h.Label) && !pageDetailButton.MatchString(h.Label) &&
		!applyButton.MatchString(h.Label) && parseTitle(h.Label).title == "":
		h.Reason = "unrecognized_label"
	}
	return h
}

func diagnoseRows(b platform.Board, body []byte) ([]LinkDecision, error) {
	var result []LinkDecision
	_, err := scanRows(body, b.Tenant, b.Token, nil, func(selected []any, wp bool) {
		seen := map[string]bool{}
		for _, value := range selected {
			m, ok := value.(map[string]any)
			if !ok {
				continue
			}
			p, valid := row(m, b.Tenant, wp)
			if !valid || seen[p.SourceJobID] {
				continue
			}
			seen[p.SourceJobID] = true
			f := jobFields(m)
			r := LinkDecision{ID: p.SourceJobID, Title: p.Title, Reason: "no_link"}
			for _, k := range addressFields {
				ref := scalar(f[k])
				if ref == "" {
					continue
				}
				h := LinkHint{Label: k, Ref: ref, Reason: "shadowed_field"}
				if len(r.Links) == 0 {
					if p.SharedApply {
						h.Reason = addressIssue(b.Tenant, ref)
						if h.Reason == "" {
							h.Reason = "form_or_placeholder"
						}
						r.Reason = h.Reason
					} else {
						h.Reason, r.Reason, r.Candidate = "selected", "row_address", p.ApplyURL
					}
				}
				r.Links = append(r.Links, h)
			}
			// Surface URL-like fields the row reader never consults. Do not
			// promote them, scan prose, or borrow values from sibling rows.
			for _, key := range slices.Sorted(maps.Keys(f)) {
				if slices.Contains(addressFields, key) {
					continue
				}
				ref, ok := f[key].(string)
				ref = strings.TrimSpace(ref)
				if !ok || ref == "" || strings.ContainsAny(ref, " \t\r\n") {
					continue
				}
				if strings.HasSuffix(key, "url") || strings.HasSuffix(key, "link") || strings.HasSuffix(key, "href") ||
					strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "/") {
					r.Links = append(r.Links, LinkHint{Label: key, Ref: ref, Reason: "unsupported_field"})
				}
			}
			if email := f.first("applyemail", "applicationemail", "contactmail", "pocemail"); !isPlaceholder(email) {
				r.Links = append(r.Links, LinkHint{Label: "email", Reason: "email"})
				if r.Reason == "no_link" {
					r.Reason = "email"
				}
			}
			if r.Reason == "no_link" && len(r.Links) > 0 {
				r.Reason = "no_eligible_link"
			}
			result = append(result, r)
		}
	})
	return result, err
}

func diagnoseLinks(raw string, body []byte) ([]LinkDecision, error) {
	var anchors []*html.Node
	var posts []platform.Posting
	list := scanLinks(body, raw, func(n *html.Node, p platform.Posting) {
		anchors = append(anchors, n)
		posts = append(posts, p)
	})
	if len(posts) == 0 {
		if list.empty {
			return nil, nil
		}
		return nil, platform.ErrInvalidPortal
	}
	root := anchors[0]
	for root.Parent != nil {
		root = root.Parent
	}
	near := nearby(root, anchors)
	winners := map[string]bool{}
	for _, p := range list.jobs {
		winners[p.ApplyURL] = true
	}
	var rows []LinkDecision
	for i, p := range posts {
		r := LinkDecision{ID: p.SourceJobID, Title: p.Title, Reason: "smaller_link_group"}
		if winners[p.ApplyURL] {
			r.Candidate, r.Reason = p.ApplyURL, "required_detail"
		}
		for _, n := range near[anchors[i]] {
			h := linkHint(n, raw)
			if n == anchors[i] {
				h.Reason = "selected"
				if r.Candidate == "" {
					h.Reason = r.Reason
				}
			} else if h.Reason == "" {
				h.Reason = "duplicate_or_no_title"
			}
			r.Links = append(r.Links, h)
		}
		rows = append(rows, r)
	}
	return rows, nil
}
