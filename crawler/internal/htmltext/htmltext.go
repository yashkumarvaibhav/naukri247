// Package htmltext turns job-description HTML into plain text.
package htmltext

import (
	stdhtml "html"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

// knownTag is real markup, not a generic type parameter such as vector<int>.
var knownTag = regexp.MustCompile(`(?i)</?(?:p|div|br|ul|ol|li|h[1-6]|strong|em|b|i|span|a|table|thead|tbody|tr|td|th|section|article|header|footer|html|body|blockquote|pre|code|u|small|sup|sub|hr|img|figure|figcaption|style|script)\b`)

// HasMarkup reports whether s contains an HTML tag we know how to read.
func HasMarkup(s string) bool {
	return knownTag.MatchString(s)
}

// Normalize unescapes entities, then turns HTML into plain text.
// A description that is already plain text is returned unchanged apart from
// entity decoding. Callers that split sections must use this first: Greenhouse
// bodies are HTML, sometimes with the tags still escaped.
func Normalize(s string) string {
	return normalize(s, false)
}

func normalize(s string, display bool) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for i := 0; i < 2; i++ {
		u := stdhtml.UnescapeString(s)
		if u == s {
			break
		}
		s = u
	}
	if HasMarkup(s) {
		s = render(s, display)
	}
	return strings.TrimSpace(s)
}

// ToText keeps line breaks and list bullets and drops markup.
func ToText(src string) string {
	return render(src, false)
}

func render(src string, display bool) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	z := html.NewTokenizer(strings.NewReader(src))
	var b strings.Builder
	skip := 0
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return cleanup(b.String())
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if tag == "script" || tag == "style" {
				if tt == html.StartTagToken {
					skip++
				}
				continue
			}
			if skip > 0 {
				continue
			}
			switch tag {
			case "article", "header", "footer", "hr", "td", "th", "dt", "dd", "dl":
				if display {
					b.WriteByte(' ')
				}
			case "br", "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "tr", "section", "ul", "ol", "table", "blockquote":
				b.WriteByte('\n')
			case "li":
				b.WriteString("\n• ")
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if (tag == "script" || tag == "style") && skip > 0 {
				skip--
				continue
			}
			if skip > 0 {
				continue
			}
			switch tag {
			case "article", "header", "footer", "hr", "td", "th", "dt", "dd", "dl", "ul", "ol", "table":
				if display {
					b.WriteByte(' ')
				}
			case "p", "div", "li", "h1", "h2", "h3", "h4", "h5", "h6", "tr", "section":
				b.WriteByte('\n')
			}
		case html.TextToken:
			if skip > 0 {
				continue
			}
			b.Write(z.Text())
		}
	}
}

func cleanup(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	var out []string
	blank := 0
	for _, line := range lines {
		line = collapseSpaces(line)
		if line == "" {
			blank++
			if blank <= 1 && len(out) > 0 {
				out = append(out, "")
			}
			continue
		}
		blank = 0
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func collapseSpaces(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) && r != '\n' {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

var structural = regexp.MustCompile(`(?i)(?:<|&(?:amp;)?lt;)/?(?:article|header|footer|hr|td|th|dt|dd|dl|ul|ol|table)\b`)

// Storage requires a complete, unique line-aligned rendering. Composed
// readers may prepend a heading or append facts outside the HTML fragment.
func Storage(src, plain string) string {
	if src == "" || !structural.MatchString(src) {
		return plain
	}
	if part := ToText(src); part != "" {
		if start, ok := fragment(plain, part); ok {
			return plain[:start] + render(src, true) + plain[start+len(part):]
		}
	}
	part := Normalize(src)
	if start, ok := fragment(plain, part); ok {
		return plain[:start] + normalize(src, true) + plain[start+len(part):]
	}
	return plain
}

func fragment(plain, part string) (int, bool) {
	if part == "" {
		return 0, false
	}
	if plain == part {
		return 0, true
	}
	i := strings.Index(plain, part)
	if i < 0 || i != strings.LastIndex(plain, part) {
		return 0, false
	}
	end := i + len(part)
	return i, (i == 0 || plain[i-1] == '\n') && (end == len(plain) || plain[end] == '\n')
}
