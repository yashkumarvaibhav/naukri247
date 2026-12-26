package platform

import (
	"encoding/json"
	"net/url"
	"path"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
)

// Explicit names shared by public JSON rows, JSON-LD and embedded job state.
// Keep order stable so the diagnostic field does not depend on map iteration.
var publicationKeys = []string{"firstPublished", "firstPublishedAt", "originalPostingDate", "originalDatePosted", "originalPublishedAt", "datePosted", "postedDate", "postedAt", "postedOn", "publishedAt", "publishedOn", "publishDate", "publishedDate", "postingDate", "postDate", "publicationDate", "jobPostingDate", "datePublished", "published"}

func (p *Posting) PublicationFields(prefix string, fields map[string]any) {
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
			}
		}
	}
}

func (p *Posting) stateDate(v any, depth int) {
	if depth > 18 {
		return
	}
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			p.stateDate(item, depth+1)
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
		typ := val("@type")
		title := val("jobTitle", "job_title", "title", "postingTitle", "Posting_Title")
		id := val("jobId", "jobID", "job_id", "id", "requisitionId", "reqId")
		addr := val("url", "jobUrl", "job_url")
		slug := val("slug", "jobSlug", "job_slug")
		matchURL, matchSlug := false, false
		matchID := id != "" && (id == p.SourceJobID || id == p.RequisitionID)
		if base, err := url.Parse(p.ApplyURL); err == nil {
			if addr != "" {
				if u, err := base.Parse(addr); err == nil {
					matchURL = normalize.ApplyURL(u.String()) == normalize.ApplyURL(p.ApplyURL)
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
		identified := matchID || matchURL || matchSlug && titleMatch || titleMatch && id == "" && addr == "" && slug == "" && (typ == "JobPosting" || val("jobTitle", "job_title") != "")
		if (typ == "" || typ == "JobPosting" || typ == "https://schema.org/JobPosting") && (title == "" || titleMatch) && (slug == "" || matchSlug) && (addr == "" || matchURL) && identified {
			p.PublicationFields("state.", x)
		}
		for key, child := range x {
			switch strings.ToLower(key) {
			case "relatedjobs", "recommendedjobs", "similarjobs", "recentjobs", "recommendations", "related", "articles", "footer":
				continue
			}
			p.stateDate(child, depth+1)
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
func (p *Posting) flightDates(stream string) {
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
					p.stateDate(data, 0)
				}
			}
		}
	}
}
