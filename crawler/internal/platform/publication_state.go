package platform

import (
	"encoding/json"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
)

// Explicit names shared by public JSON rows, JSON-LD and embedded job state.
// Keep order stable so the diagnostic field does not depend on map iteration.
var publicationKeys = []string{"firstPublished", "firstPublishedAt", "originalPostingDate", "originalDatePosted", "originalPublishedAt", "datePosted", "postedDate", "postedAt", "postedOn", "publishedAt", "publishedOn", "publishDate", "publishedDate", "postingDate", "postDate", "publicationDate", "jobPostingDate", "datePublished", "published"}

func (p *Posting) PublicationFields(prefix string, fields map[string]any) {
	if prefix == "jsonld." {
		for _, k := range []string{"createdAt", "created_at"} {
			switch raw := fields[k].(type) {
			case string:
				p.OfferDate(prefix+k, raw)
			case json.Number:
				p.OfferDate(prefix+k, raw.String())
			case float64:
				// JSON-LD uses the standard decoder. 10/13 digit integer epochs
				// are exactly representable. Fractional input stays invalid.
				p.OfferDate(prefix+k, strconv.FormatFloat(raw, 'f', -1, 64))
			}
		}
	}
	for _, key := range publicationKeys {
		var snake strings.Builder
		for _, r := range key {
			if r >= 'A' && r <= 'Z' {
				snake.WriteByte('_')
				r += 'a' - 'A'
			}
			snake.WriteRune(r)
		}
		for _, k := range []string{key, snake.String()} {
			v, ok := fields[k]
			if !ok {
				continue
			}
			kind := prefix + k
			if strings.HasPrefix(key, "original") || strings.HasPrefix(key, "first") {
				kind = "original." + kind
			}
			switch x := v.(type) {
			case string:
				p.OfferDate(kind, x)
			case json.Number:
				p.OfferDate(kind, x.String())
			case float64:
				p.OfferDate(kind, strconv.FormatFloat(x, 'f', -1, 64))
			}
		}
	}
}

// Carry the creation fallback only for matching employer career records.
// Generic ATS state and unrelated objects cannot grant it.
type jobState struct {
	*Posting
	ownCareer bool
	schema    *CareerPostings
	indian    bool
	gaps      *Posting // Hold newly bridged labels until established facts are resolved.
}

func (p jobState) stateDate(v any, depth int, jobRecord bool) {
	if depth > 18 {
		return
	}
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			p.stateDate(item, depth+1, false)
		}
	case map[string]any:
		val := func(keys ...string) string {
			for _, key := range keys {
				switch s := x[key].(type) {
				case string:
					if s != "" {
						return strings.TrimSpace(s)
					}
				case json.Number:
					return s.String()
				}
			}
			return ""
		}
		if p.schema != nil && schemaType(x["@type"]) && x["datePosted"] != nil {
			p.schema.add(x)
			return
		}
		typ := val("@type")
		title := val("jobTitle", "job_title", "title", "postingTitle", "Posting_Title")
		if p.ownCareer && title == "" {
			title = val("JobTitle", "Designation")
		}
		id := val("jobId", "jobID", "job_id", "id", "requisitionId", "reqId")
		addr := val("url", "jobUrl", "job_url")
		slug := val("slug", "jobSlug", "job_slug")
		if p.ownCareer && slug == "" {
			slug = val("Slug")
		}
		matchURL, matchSlug := false, false
		matchID := id != "" && (id == p.SourceJobID || id == p.RequisitionID)
		if base, err := url.Parse(p.ApplyURL); err == nil {
			if addr != "" {
				if u, err := base.Parse(addr); err == nil {
					matchURL = !p.SharedApply && normalize.ApplyURL(p.ApplyURL) != "" && normalize.ApplyURL(u.String()) == normalize.ApplyURL(p.ApplyURL)
				}
			}
			if slug != "" {
				matchSlug = strings.EqualFold(path.Base(base.Path), strings.Trim(slug, "/"))
			}
			for _, k := range []string{"id", "jobId", "job_id", "jid", "req", "posting"} {
				if q := base.Query().Get(k); q != "" && q == id {
					matchID = true
				}
			}
		}
		titleMatch := title != "" && strings.EqualFold(title, p.Title)
		if p.ownCareer && title != "" {
			titleMatch = strings.EqualFold(strings.Join(strings.Fields(title), " "), strings.Join(strings.Fields(p.Title), " "))
		}
		created, updated, published := val("createdAt", "created_at"), val("updatedAt", "updated_at"), val("publishedAt", "published_at")
		cms := p.ownCareer && created != "" && updated != "" && published != ""
		identified := matchID || matchURL || matchSlug && titleMatch || titleMatch && id == "" && addr == "" && slug == "" && (typ == "JobPosting" || val("jobTitle", "job_title") != "" || p.ownCareer && jobRecord)
		if (typ == "" || typ == "JobPosting" || typ == "https://schema.org/JobPosting") && (title == "" || titleMatch) && (slug == "" || matchSlug) && (addr == "" || matchURL) && identified {
			if cms {
				// A numeric CMS id can name both a job and its site settings.
				// Never let an unbound object, or a later edit, supply either clock.
				if titleMatch && !p.SharedApply && (matchURL || matchSlug || matchID) {
					if CMSPublication(created, updated, published) {
						p.OfferDate("state.publishedAt", published)
					}
					for _, key := range []string{"postedAt", "datePosted", "posted_at", "date_posted"} {
						p.OfferDate("state."+key, val(key))
					}
				}
			} else {
				p.PublicationFields("state.", x)
				if p.ownCareer && (titleMatch || matchID) && (id == "" || matchID || matchURL) {
					p.OfferDate("careerpage.createdAt", val("createdAt", "created_at"))
				} else if typ == "JobPosting" && (matchID || matchURL) {
					p.OfferDate("state.createdAt", val("createdAt", "created_at"))
				}
			}
		}
		for key, child := range x {
			switch strings.ToLower(key) {
			case "settings", "images", "image", "events", "event", "blog", "news", "article", "posts", "assets", "seo":
				continue
			case "company", "companies", "organization", "employer", "hiringorganization", "template", "pagetemplate", "site", "board", "author", "publisher", "department", "brand", "navigation", "menu":
				continue
			case "related_jobs", "recent_jobs", "similar_jobs", "recommended_jobs", "relatedjobs", "recommendedjobs", "similarjobs", "recentjobs", "recommendations", "related", "articles", "footer":
				continue
			}
			p.stateDate(child, depth+1, key == "job" || key == "jobDetail" || key == "jobPosting")
		}
	}
}

// Next.js serializes flight data as JSON string chunks. Concatenate only
// channel 1 in document order. Never execute scripts or fetch resources.
func appendFlight(buf *strings.Builder, script string) {
	const marker = "self.__next_f.push("
	for {
		_, rest, ok := strings.Cut(script, marker)
		if !ok {
			return
		}
		var chunk []json.RawMessage
		dec := json.NewDecoder(strings.NewReader(rest))
		if dec.Decode(&chunk) != nil {
			return
		}
		script = rest[dec.InputOffset():]
		if len(chunk) == 2 && string(chunk[0]) == "1" {
			var part string
			if json.Unmarshal(chunk[1], &part) == nil {
				buf.WriteString(part)
			}
		}
	}
}

// A stream may include arbitrary framing outside the serialized objects.
// Scan once for balanced objects, respecting escaped quotes inside strings.
func (p jobState) flightDates(stream string) {
	start, depth := 0, 0
	quoted, escaped := false, false
	for i, c := range stream {
		if quoted {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				quoted = false
			}
			continue
		}
		switch c {
		case '"':
			quoted = depth != 0
		case '{':
			if depth == 0 {
				start = i
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth == 0 {
				var data any
				dec := json.NewDecoder(strings.NewReader(stream[start : i+1]))
				dec.UseNumber()
				if dec.Decode(&data) == nil {
					p.stateDate(data, 0, false)
				}
			}
		}
	}
}

// PublicationAliases is embedded in typed job objects only. Omit empty
// fields so existing list signatures do not churn on boards without them.
// A reader's own field of the same JSON name takes precedence.
type PublicationAliases struct {
	JobCreated            FlexID `json:"createdAt,omitempty"`
	JobCreatedSnake       FlexID `json:"created_at,omitempty"`
	DatePublished         FlexID `json:"datePublished,omitempty"`
	DatePublishedSnake    FlexID `json:"date_published,omitempty"`
	PublishDate           FlexID `json:"publishDate,omitempty"`
	PublishDateSnake      FlexID `json:"publish_date,omitempty"`
	PublishedDate         FlexID `json:"publishedDate,omitempty"`
	PublishedDateSnake    FlexID `json:"published_date,omitempty"`
	PublicationDate       FlexID `json:"publicationDate,omitempty"`
	PublicationDateSnake  FlexID `json:"publication_date,omitempty"`
	PublishedAt           FlexID `json:"publishedAt,omitempty"`
	PublishedAtSnake      FlexID `json:"published_at,omitempty"`
	PublishedOn           FlexID `json:"publishedOn,omitempty"`
	PublishedOnSnake      FlexID `json:"published_on,omitempty"`
	PostedAt              FlexID `json:"postedAt,omitempty"`
	PostedAtSnake         FlexID `json:"posted_at,omitempty"`
	PostedOn              FlexID `json:"postedOn,omitempty"`
	PostedOnSnake         FlexID `json:"posted_on,omitempty"`
	DatePosted            FlexID `json:"datePosted,omitempty"`
	DatePostedSnake       FlexID `json:"date_posted,omitempty"`
	PostedDate            FlexID `json:"postedDate,omitempty"`
	PostedDateSnake       FlexID `json:"posted_date,omitempty"`
	PostingDate           FlexID `json:"postingDate,omitempty"`
	PostingDateSnake      FlexID `json:"posting_date,omitempty"`
	FirstPublishedAt      FlexID `json:"firstPublishedAt,omitempty"`
	FirstPublishedAtSnake FlexID `json:"first_published_at,omitempty"`
}

func (a PublicationAliases) ApplyDates(p *Posting) {
	p.OfferDate("createdAt", string(a.JobCreated))
	p.OfferDate("created_at", string(a.JobCreatedSnake))
	for _, field := range []struct {
		name         string
		camel, snake FlexID
	}{
		{"original.firstPublishedAt", a.FirstPublishedAt, a.FirstPublishedAtSnake},
		{"datePublished", a.DatePublished, a.DatePublishedSnake},
		{"publishDate", a.PublishDate, a.PublishDateSnake},
		{"publishedDate", a.PublishedDate, a.PublishedDateSnake},
		{"publicationDate", a.PublicationDate, a.PublicationDateSnake},
		{"publishedAt", a.PublishedAt, a.PublishedAtSnake},
		{"publishedOn", a.PublishedOn, a.PublishedOnSnake},
		{"postedAt", a.PostedAt, a.PostedAtSnake},
		{"postedOn", a.PostedOn, a.PostedOnSnake},
		{"datePosted", a.DatePosted, a.DatePostedSnake},
		{"postedDate", a.PostedDate, a.PostedDateSnake},
		{"postingDate", a.PostingDate, a.PostingDateSnake},
	} {
		if field.camel != "" {
			p.OfferDate(field.name, string(field.camel))
		}
		if field.snake != "" {
			p.OfferDate(field.name, string(field.snake))
		}
	}
}
