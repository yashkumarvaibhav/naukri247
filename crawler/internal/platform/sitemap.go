package platform

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

type SitemapEntry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

// ParseSitemapXML requires one complete document, including the end of input.
func ParseSitemapXML(data []byte) (string, []SitemapEntry, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var root xml.StartElement
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", nil, ErrInvalidPortal
		}
		switch t := tok.(type) {
		case xml.StartElement:
			root = t
			goto foundRoot
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return "", nil, ErrInvalidPortal
			}
		case xml.ProcInst, xml.Comment, xml.Directive:
		default:
			return "", nil, ErrInvalidPortal
		}
	}
foundRoot:
	switch root.Name.Local {
	case "urlset":
		var doc struct {
			URLs []SitemapEntry `xml:"url"`
		}
		if dec.DecodeElement(&doc, &root) != nil {
			return "", nil, ErrInvalidPortal
		}
		if !xmlTrailingOK(dec) {
			return "", nil, ErrInvalidPortal
		}
		if len(doc.URLs) > 50000 {
			return "", nil, ErrInvalidPortal
		}
		return "urlset", doc.URLs, nil
	case "sitemapindex":
		var doc struct {
			Sitemaps []SitemapEntry `xml:"sitemap"`
		}
		if dec.DecodeElement(&doc, &root) != nil {
			return "", nil, ErrInvalidPortal
		}
		if !xmlTrailingOK(dec) {
			return "", nil, ErrInvalidPortal
		}
		return "sitemapindex", doc.Sitemaps, nil
	default:
		return "", nil, ErrInvalidPortal
	}
}

func xmlTrailingOK(dec *xml.Decoder) bool {
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return true
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return false
			}
		case xml.Comment:
		default:
			return false
		}
	}
}
