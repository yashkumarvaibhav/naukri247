package careerpage

import (
	"bytes"
	"encoding/xml"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

// Accept only the reviewed, explicitly advertised feed on a cardless widget.
// Never derive a request target from widget configuration or script text.
func advertisedFeed(body []byte, feed string) bool {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return false
	}
	widget, alternate := false, false
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if avClass(n, "article--result") || avClass(n, "list__item__text__title") || avClass(n, "pagination__legend") || avClass(n, "list-controls__legend") || avClass(n, "list-controls__text__legend") {
			return false
		}
		if n.Data == "list" && attr(n, "data-widgetid") == "searchJobsList" {
			widget = true
		}
		if n.Data == "link" && attr(n, "rel") == "alternate" && attr(n, "type") == "application/rss+xml" && attr(n, "href") == feed {
			alternate = true
		}
	}
	return widget && alternate
}

func avFeed(body []byte, portal platform.AvaturePortal) ([]platform.Posting, error) {
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Items   []struct {
			Title string `xml:"title"`
			Link  string `xml:"link"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(body, &rss); err != nil || len(rss.Items) == 0 {
		return nil, platform.ErrInvalidPortal
	}
	var rows []platform.Posting
	for _, item := range rss.Items {
		raw, title := strings.TrimSpace(item.Link), clean(item.Title)
		id := avDetailID(raw, portal)
		if id == "" || title == "" {
			return nil, platform.ErrInvalidPortal
		}
		rows = append(rows, platform.Posting{Title: title, SourceJobID: id, ApplyURL: raw, ListSignature: decisionSignature("avature", raw, title, "")})
	}
	return rows, nil
}

func avDetailID(raw string, portal platform.AvaturePortal) string {
	tail, ok := strings.CutPrefix(raw, portal.Root+"/"+portal.Detail+"/")
	if m := avPath.FindStringSubmatch(tail); ok && m != nil {
		return m[1]
	}
	return ""
}
