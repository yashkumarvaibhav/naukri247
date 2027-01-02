package careerpage

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

func avClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), class)
}

func avFind(root *html.Node, class string) *html.Node {
	if root != nil {
		for n := range root.Descendants() {
			if n.Type == html.ElementNode && avClass(n, class) {
				return n
			}
		}
	}
	return nil
}

func avText(root *html.Node, class string) string {
	if n := avFind(root, class); n != nil {
		return visible(n)
	}
	return ""
}

var (
	avRange = regexp.MustCompile(`(?i)^(?:(\d+)\s*-\s*(\d+) of )?([0-9,]+) (?:jobs?|results?)$`)
	avPath  = regexp.MustCompile(`^(?:[a-zA-Z0-9_-]+/)?([1-9][0-9]*)$`)
)

func avCard(n *html.Node, portal platform.AvaturePortal) (platform.Posting, bool) {
	var p platform.Posting
	h := avFind(n, "article__header__text__title")
	if h == nil && n.Data == "li" {
		h = avFind(n, "list__item__text__title")
	}
	if h == nil {
		return p, false
	}
	for a := range h.Descendants() {
		if a.Data != "a" {
			continue
		}
		raw := attr(a, "href")
		id := avDetailID(raw, portal)
		if id == "" || p.SourceJobID != "" {
			return p, false
		}
		p.SourceJobID, p.ApplyURL, p.Title = id, raw, visible(a)
	}
	if p.Title == "" {
		return p, false
	}
	sub := avFind(n, "article__header__text__subtitle")
	place := avText(sub, "list-item-location")
	if sub != nil && place == "" {
		switch {
		case strings.Contains(portal.Root, "xerox.avature.net"):
			var parts []string
			for v := range sub.Descendants() {
				if v.Data == "p" {
					_, value, ok := strings.Cut(visible(v), ":")
					if ok {
						parts = append(parts, strings.TrimSpace(value))
					}
				}
			}
			place = strings.Join(parts, ", ")
		case portal.Detail == "FolderDetail":
			place = visible(sub)
		case strings.Contains(portal.Root, "usijobs.deloitte.com"), strings.Contains(portal.Root, "jobs.lenovo.com"):
			for v := range sub.Descendants() {
				if v.Data == "span" && v.Parent == sub {
					place = visible(v)
					if strings.Contains(portal.Root, "jobs.lenovo.com") {
						break
					}
				}
			}
		}
	}
	if place != "" && !strings.EqualFold(place, "Multiple Locations") {
		p.Locations = []platform.Location{{Text: place}}
	}
	p.ListSignature = decisionSignature("avature", p.ApplyURL, p.Title, place)
	return p, true
}

var errAvRange = errors.New("inconsistent Avature range")

// A page has to account for every slot, including foreign and nontechnical
// jobs. Only a complete sequence may supply negative evidence to expiry.
func avPage(body []byte, portal platform.AvaturePortal, offset int) ([]platform.Posting, int, int, int, error) {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, 0, 0, 0, err
	}
	total, width := -1, portal.Width
	var rows []platform.Posting
	skipped := 0
	inconsistent := false
	// A later non-list response ends pagination without discarding prior pages.
	noList := func() ([]platform.Posting, int, int, int, error) {
		if offset == 0 {
			return nil, 0, 0, skipped, platform.ErrInvalidPortal
		}
		return nil, 0, width, skipped, nil
	}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		var count string
		switch {
		case avClass(n, "list-controls__text__legend") || avClass(n, "list-controls__legend") || avClass(n, "pagination__legend") || n.Data == "h5" && avClass(n, "section__title--3") && avRange.MatchString(visible(n)):
			m := avRange.FindStringSubmatch(visible(n))
			if m == nil {
				return noList()
			}
			count = strings.ReplaceAll(m[3], ",", "")
			if m[1] != "" {
				start, _ := strconv.Atoi(m[1])
				end, _ := strconv.Atoi(m[2])
				if width == 0 {
					width = end - offset
				}
				size, _ := strconv.Atoi(count)
				if start != offset+1 || end != min(offset+width, size) || width <= 0 {
					inconsistent = true
				}
			}
		case n.Data == "article" && avClass(n, "article--result"), n.Data == "li" && avClass(n, "list__item") && avFind(n, "list__item__text__title") != nil:
			p, ok := avCard(n, portal)
			if ok {
				rows = append(rows, p)
			} else {
				skipped++
				if offset == 0 {
					return noList()
				}
			}
			count = attr(n, "data-total")
			if count == "" {
				continue
			}
		default:
			continue
		}
		number, e := strconv.Atoi(count)
		if e != nil || number < 0 {
			return noList()
		}
		if total != -1 && number != total {
			inconsistent = true
		}
		total = number
	}
	if width == 0 {
		width = total
	}
	slots := len(rows) + skipped
	if !inconsistent && total == 0 && offset == 0 && slots == 0 {
		return nil, 0, width, skipped, nil
	}
	if total < 0 || slots == 0 {
		return noList()
	}
	if inconsistent || total <= offset || slots != min(width, total-offset) {
		if offset == 0 {
			return nil, 0, 0, skipped, platform.ErrInvalidPortal
		}
		return rows, total, width, skipped, errAvRange
	}
	return rows, total, width, skipped, nil
}

func (s Source) avature(b platform.Board, body []byte, get loader) (platform.Result, error) {
	var out platform.Result
	portal, _ := platform.ReviewedAvature(b.Token)
	limit := b.PageCap
	if limit <= 0 {
		limit = 100
	}
	seen := map[string]bool{}
	var jobs []platform.Posting
	total, offset := 0, 0
	incomplete := func(page int, reason string) {
		if !out.Truncated {
			log.Printf("avature board=%s page=%d reason=%s", portal.Root, page+1, reason)
			out.Truncated = true
		}
	}
	fromFeed := false
	for page := 0; page < limit; page++ {
		if page > 0 {
			raw := fmt.Sprintf("%s/?%sRecordsPerPage=%d&%sOffset=%d", strings.TrimSuffix(b.Token, "/"), portal.Paging, portal.Width, portal.Paging, offset)
			if strings.Contains(b.Token, "?") {
				raw = fmt.Sprintf("%s&%sOffset=%d", strings.TrimSuffix(b.Token, "&"), portal.Paging, offset)
			}
			var err error
			body, err = get(raw)
			if err != nil {
				return out, err
			}
		}
		rows, count, width, skipped, err := avPage(body, portal, offset)
		if err != nil && page == 0 && portal.WidgetFeed && advertisedFeed(body, b.Token+"/feed/") {
			feed, feedErr := get(b.Token + "/feed/")
			if feedErr != nil {
				return out, feedErr
			}
			rows, err = avFeed(feed, portal)
			count = len(rows)
			fromFeed = true
		}
		if skipped > 0 && !fromFeed {
			incomplete(page, "unreadable_card")
		} else if err == platform.ErrInvalidPortal {
			incomplete(page, "invalid_list")
		}
		if err != nil && err != errAvRange {
			return platform.Result{}, err
		}
		if page > 0 {
			if len(rows) == 0 {
				incomplete(page, "missing_legend_or_cards")
				break
			}
			if total != count {
				incomplete(page, "total_changed")
			}
			if err == errAvRange {
				incomplete(page, "range_mismatch")
			}
		}
		total, portal.Width = count, width
		before := len(jobs)
		for _, p := range rows {
			if seen[p.SourceJobID] {
				incomplete(page, "duplicate_id")
				if page == 0 {
					return platform.Result{}, platform.ErrInvalidPortal
				}
				continue
			}
			seen[p.SourceJobID] = true
			jobs = append(jobs, p)
		}
		offset += width
		if fromFeed || len(jobs) == before || offset >= total {
			break
		}
	}
	out.Truncated = out.Truncated || fromFeed || len(jobs) != total
	attempts := 0
	for _, i := range s.requestOrder(jobs) {
		p := jobs[i]
		d := filter.ClassifyListing(p.Title, "")
		// An unspecified or multiple location needs the actual job page.
		if (!d.Keep && !d.NeedsJD) || (len(p.Locations) > 0 && !filter.DecidePosting(p.Title, []filter.Loc{{Text: p.Locations[0].Text}}, false).Keep) {
			// Preserve list counts, but never treat a screened card as a proved detail.
			p.NeedsDetail = true
			out.Postings = append(out.Postings, p)
			continue
		}
		if s.Known != nil && s.Known(&p) {
			p.NeedsDetail = true
		} else {
			if !s.reserve(&attempts, p.SourceJobID) {
				if s.Defer != nil {
					s.Defer(p.SourceJobID)
				}
				out.Truncated = true
				continue
			}
			detail, err := get(p.ApplyURL)
			if missingDetail(err) {
				continue
			}
			if err != nil {
				return platform.Result{}, s.detailError(err)
			}
			if !avProveDetail(&p, detail, portal, fromFeed) {
				out.Truncated = true
				continue
			}
		}
		out.Postings = append(out.Postings, p)
	}
	return out, nil
}
