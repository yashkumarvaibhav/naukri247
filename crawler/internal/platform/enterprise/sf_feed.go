package enterprise

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const sfFeedLimit = 25 << 20

type sfItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Location    string `xml:"http://base.google.com/ns/1.0 location"`
	Description string `xml:"description"`
}

// Country is last unless a postal code follows it. Never search state fields for IN.
func sfFeedIndia(place string) bool {
	parts := strings.Split(place, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	if len(parts) > 1 && strings.ContainsAny(last, "0123456789") {
		last = strings.TrimSpace(parts[len(parts)-2])
	}
	switch strings.ToUpper(last) {
	case "IN", "IND", "INDIA":
		return true
	}
	return false
}

func (item sfItem) posting(host string) (platform.Posting, error) {
	u, err := url.Parse(strings.TrimSpace(item.Link))
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, host) || u.User != nil {
		return platform.Posting{}, errInvalid
	}
	id, _, ok := sfJobPathParts(u.Path)
	place := strings.TrimSpace(item.Location)
	title := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(item.Title), "("+place+")"))
	if !ok || !jobNumber.MatchString(id) || place == "" || title == "" || strings.TrimSpace(item.Description) == "" {
		return platform.Posting{}, errInvalid
	}
	p := platform.Posting{SourceJobID: id}
	if sfFeedIndia(place) {
		p.Title = title
		p.ApplyURL = "https://" + host + u.EscapedPath()
		p.Locations = []platform.Location{{Text: place, Country: "IN"}}
		p.DescriptionHTML = html.UnescapeString(item.Description)
		h := sha256.New()
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s", p.ApplyURL, title, place, p.DescriptionHTML)
		p.ListSignature = fmt.Sprintf("%x", h.Sum(nil))
	}
	return p, nil
}

// Only IDs and signatures survive foreign items. Require one channel and consume
// the closing RSS tag and trailing input before treating missing IDs as absent.
func readSFFeed(dec *xml.Decoder, b platform.Board) (platform.Result, error) {
	var res platform.Result
	seen := map[string]string{}
	channel, inside := false, false
	for {
		tok, err := dec.Token()
		if err != nil {
			return platform.Result{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "channel":
				if channel {
					return platform.Result{}, errInvalid
				}
				channel, inside = true, true
			case "item":
				if !inside {
					return platform.Result{}, errInvalid
				}
				var item sfItem
				if err := dec.DecodeElement(&item, &t); err != nil {
					return platform.Result{}, err
				}
				p, err := item.posting(b.Token)
				if err != nil {
					return platform.Result{}, err
				}
				if sig, ok := seen[p.SourceJobID]; ok {
					if sig != p.ListSignature {
						return platform.Result{}, errInvalid
					}
					continue
				}
				seen[p.SourceJobID] = p.ListSignature
				if p.Title != "" {
					res.Postings = append(res.Postings, p)
				}
			default:
				if !inside {
					return platform.Result{}, errInvalid
				}
				if err := dec.Skip(); err != nil {
					return platform.Result{}, err
				}
			}
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return platform.Result{}, errInvalid
			}
		case xml.EndElement:
			if inside {
				inside = false
				continue
			}
			if !xmlTrailingOK(dec) || len(seen) == 0 {
				return platform.Result{}, errInvalid
			}
			res.SitemapCount = len(seen)
			res.Truncated = len(seen)*2 < b.PrevSitemapCount
			total := len(res.Postings)
			res.ListedTotal = &total
			return res, nil
		}
	}
}
