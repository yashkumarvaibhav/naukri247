package careerpage

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

const (
	avHeading = "article__header__text__title"
	avField   = "article__content__view__field"
	avValue   = avField + "__value"
)

type avSchema struct {
	Type        string `json:"@type"`
	DatePosted  string
	Identifier  struct{ Value json.Number }
	JobLocation struct {
		Address struct{ AddressLocality, AddressCountry string }
	}
}

func avDescription(n *html.Node) string {
	var buf bytes.Buffer
	// Preserve paragraph and list breaks without importing controls or adjacent panels.
	var write func(*html.Node)
	write = func(v *html.Node) {
		if ignored(v) || v.Data == "button" || v.Data == "form" || avClass(v, "visibility--hidden") || avClass(v, "article__content--share") || avClass(v, "article--result") {
			return
		}
		if v.Type == html.TextNode {
			buf.WriteString(html.EscapeString(v.Data))
			return
		}
		block := v.Data == "br" || v.Data == "li" || v.Data == "p" || v.Data == "div" || v.Data == "h3"
		if block {
			buf.WriteString("<br>")
		}
		for ch := v.FirstChild; ch != nil; ch = ch.NextSibling {
			write(ch)
		}
		if block {
			buf.WriteString("<br>")
		}
	}
	write(n)
	return htmltext.ToText(buf.String())
}

func avDetail(p *platform.Posting, body []byte) bool {
	return avProveDetail(p, body, platform.AvaturePortal{}, false)
}

func avProveDetail(p *platform.Posting, body []byte, portal platform.AvaturePortal, fromFeed bool) bool {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return false
	}
	// A page layout flag on the body describes the presence of a related
	// jobs panel. Only the actual panel should be removed.
	relatedLayout := false
	canonical := false
	for n := range root.Descendants() {
		if n.Data == "body" && avClass(n, "body--related-jobs") {
			relatedLayout = true
			for i, a := range n.Attr {
				if a.Key == "class" {
					n.Attr[i].Val = strings.ReplaceAll(a.Val, "body--related-jobs", "")
				}
			}
		}
		if fromFeed && n.Data == "link" && attr(n, "rel") == "canonical" {
			if canonical || avDetailID(attr(n, "href"), portal) != p.SourceJobID {
				return false
			}
			canonical = true
		}
	}
	if fromFeed && !canonical {
		return false
	}
	stripRelated(root)
	title := avText(root, "banner__text__title")
	if title == "" {
		title = avText(root, "banner__title")
	}
	p.Locations = nil
	add := func(place string) {
		if place = clean(place); place != "" && !strings.EqualFold(place, "Multiple Locations") {
			p.Locations = append(p.Locations, platform.Location{Text: place})
		}
	}
	var schema avSchema
	fields := map[string]string{}
	var description *html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "script" && attr(n, "type") == "application/ld+json" && n.FirstChild != nil {
			var job avSchema
			if json.Unmarshal([]byte(n.FirstChild.Data), &job) == nil && job.Type == "JobPosting" {
				if schema.Type != "" || job.Identifier.Value != "" && job.Identifier.Value.String() != p.SourceJobID {
					return false
				}
				schema = job
			}
		}
		if !avClass(n, "article--details") {
			continue
		}
		heading := avText(n, avHeading)
		content := avFind(n, "article__content")
		if locs := avFind(n, "article__header--locations"); locs != nil {
			title = heading
			for v := range locs.Descendants() {
				if v.Data == "p" {
					add(visible(v))
				}
			}
		}
		if content == nil {
			continue
		}
		if avClass(n, "js_collapsible") && avFind(content, avValue) != nil && avFind(content, avField+"__label") == nil {
			description = content
		}
		if avFind(content, "fieldSet") != nil {
			for f := range content.Descendants() {
				if !avClass(f, "fieldSet") {
					continue
				}
				label := strings.TrimSpace(strings.TrimSuffix(avText(f, "fieldSetLabel"), ":"))
				value := avFind(f, "fieldSetValue")
				if value == nil {
					continue
				}
				switch label {
				case "Location":
					add(visible(value))
				case "Description & Requirements":
					description = value
				}
				if strings.EqualFold(visible(value), "Our Opening and Your Responsibilities") {
					description = content
					title = avText(root, "section__header__text__title")
				}
			}
		}
		if font := avText(content, avValue+"--font"); font != "" {
			title = font
		}
		if heading == "Position Summary" || heading == "Description & Requirements" || heading == "Description and Requirements" {
			description = content
		}
		for f := range content.Descendants() {
			if !avClass(f, avField) {
				continue
			}
			label := strings.TrimSuffix(avText(f, avField+"__label"), ":")
			value := avText(f, avValue)
			if heading == "General Information" && label == "" {
				if loc, ok := strings.CutPrefix(value, "Location "); ok {
					add(loc)
				}
			}
			if label != "" {
				fields[label] = value
			}
			switch {
			case avClass(f, "field--locations"):
				if _, places, ok := strings.Cut(value, ":"); ok {
					add(places)
				}
			case label == "Location(s)" || label == "Location":
				if avClass(f, "tf_locations") {
					for li := range f.Descendants() {
						if li.Data == "li" {
							add(visible(li))
						}
					}
				} else {
					add(value)
				}
			case label == "About the role":
				description = content
			case avClass(f, "tf_replaceFieldVideoTokens"):
				description = f
				if h := avText(root, "section__header__text__title"); h != "" && (title == "" || strings.EqualFold(title, "Job details")) {
					title = h
				}
			}
		}
	}
	if title == "" || !strings.EqualFold(title, p.Title) || description == nil {
		return false
	}
	if relatedLayout && fields["Job ID"] != p.SourceJobID {
		return false
	}
	if id := fields["Job ID"]; id != "" && id != p.SourceJobID {
		return false
	}
	if id := fields["Role ID"]; id != "" && id != p.SourceJobID {
		return false
	}
	if a := schema.JobLocation.Address; len(p.Locations) == 0 && a.AddressLocality != "" {
		place := a.AddressLocality
		if a.AddressCountry != "" && !strings.HasSuffix(place, a.AddressCountry) {
			place += ", " + a.AddressCountry
		}
		add(place)
	}
	if len(p.Locations) == 0 {
		country := fields["Country"]
		if country == "" {
			country = fields["Country/Region"]
		}
		var parts []string
		for _, key := range []string{"City", "State", "State/Province"} {
			if v := fields[key]; v != "" {
				parts = append(parts, v)
			}
		}
		if country != "" {
			parts = append(parts, country)
		}
		add(strings.Join(parts, ", "))
	}
	if len(p.Locations) == 0 {
		return false
	}
	p.Title = title
	p.DescriptionPlain = strings.TrimSpace(beforeRelatedJobs(avDescription(description)))
	p.ClosingText = p.DescriptionPlain
	p.Closed = ClosedStatus(p.ClosingText)
	p.OfferDate("jsonld.datePosted", schema.DatePosted)
	for _, label := range []string{"Posted since", "Date Published"} {
		if raw := fields[label]; raw != "" {
			p.OfferDate("careerpage.label", raw)
		}
	}
	return p.DescriptionPlain != ""
}
