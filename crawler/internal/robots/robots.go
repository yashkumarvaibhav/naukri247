// Package robots parses robots.txt access rules and the Crawl-delay extension.
package robots

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Rule is one Allow or Disallow path.
type Rule struct {
	Allow bool
	Path  string
}

// Group is one User-agent block.
type Group struct {
	Agents     []string
	Rules      []Rule
	CrawlDelay time.Duration
}

// Set is a parsed robots.txt. A nil or empty set allows everything.
type Set struct {
	Groups   []Group
	Sitemaps []string
}

// Parse reads robots.txt body. Malformed lines are ignored.
func Parse(body string) *Set {
	var set Set
	var cur *Group
	flush := func() {
		if cur == nil {
			return
		}
		set.Groups = append(set.Groups, *cur)
		cur = nil
	}
	body = strings.TrimPrefix(body, "\ufeff")
	for _, line := range strings.FieldsFunc(body, func(r rune) bool { return r == '\r' || r == '\n' }) {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch key {
		case "sitemap":
			set.Sitemaps = append(set.Sitemaps, val)
		case "user-agent":
			if !validAgent(val) {
				continue
			}
			if cur == nil || len(cur.Rules) > 0 || cur.CrawlDelay > 0 {
				flush()
				cur = &Group{}
			}
			cur.Agents = append(cur.Agents, strings.ToLower(val))
		case "allow", "disallow":
			if cur == nil || (val != "" && (!strings.HasPrefix(val, "/") || !utf8.ValidString(val) ||
				strings.ContainsAny(val, " \t\x00"))) {
				continue
			}
			cur.Rules = append(cur.Rules, Rule{Allow: key == "allow", Path: normalizePath(val)})
		case "crawl-delay":
			if cur == nil {
				continue
			}
			if sec, err := strconv.ParseFloat(val, 64); err == nil && sec > 0 {
				cur.CrawlDelay = time.Duration(sec * float64(time.Second))
			}
		}
	}
	flush()
	return &set
}

func validAgent(value string) bool {
	if value == "*" {
		return true
	}
	// Accept digits for deployed product tokens such as naukri247-bot.
	return value != "" && strings.IndexFunc(value, func(r rune) bool {
		return !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) < 0
}

// ProductToken is the token before the first slash in a user agent.
func ProductToken(ua string) string {
	ua = strings.TrimSpace(ua)
	if i := strings.IndexAny(ua, "/ "); i >= 0 {
		ua = ua[:i]
	}
	return strings.ToLower(ua)
}

// Allowed reports whether path may be fetched for ua.
// An empty Disallow allows. The longest matching path wins; Allow wins a tie.
func (s *Set) Allowed(ua, path string) bool {
	if s == nil || len(s.Groups) == 0 {
		return true
	}
	if path == "" {
		path = "/"
	}
	path = normalizePath(path)
	bestLen := -1
	bestAllow := true
	for _, g := range s.matchGroups(ua) {
		for _, r := range g.Rules {
			if r.Path != "" && matchPath(r.Path, path) {
				n := specLen(r.Path)
				if n > bestLen || (n == bestLen && r.Allow && !bestAllow) {
					bestLen, bestAllow = n, r.Allow
				}
			}
		}
	}
	if bestLen < 0 {
		return true
	}
	return bestAllow
}

// CrawlDelay returns the matching group's delay, or 0.
func (s *Set) CrawlDelay(ua string) time.Duration {
	if s == nil {
		return 0
	}
	var delay time.Duration
	for _, g := range s.matchGroups(ua) {
		delay = max(delay, g.CrawlDelay)
	}
	return delay
}

func (s *Set) matchGroups(ua string) []*Group {
	token := ProductToken(ua)
	var specific, fallback []*Group
	for i := range s.Groups {
		g := &s.Groups[i]
		for _, a := range g.Agents {
			if a == token {
				specific = append(specific, g)
				break
			}
		}
		for _, a := range g.Agents {
			if a == "*" {
				fallback = append(fallback, g)
				break
			}
		}
	}
	if len(specific) > 0 {
		return specific
	}
	return fallback
}

// Decode percent-encoded unreserved ASCII and normalize the remaining octets.
// In particular, an encoded slash must stay distinct from a path separator.
func normalizePath(path string) string {
	const digits = "0123456789ABCDEF"
	var result strings.Builder
	for i := 0; i < len(path); i++ {
		b := path[i]
		if b == '%' && i+2 < len(path) {
			if value, err := strconv.ParseUint(path[i+1:i+3], 16, 8); err == nil {
				b = byte(value)
				i += 2
				if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
					strings.IndexByte("-._~", b) >= 0 {
					result.WriteByte(b)
					continue
				}
				result.WriteByte('%')
				result.WriteByte(digits[b>>4])
				result.WriteByte(digits[b&15])
				continue
			}
		}
		if b >= utf8.RuneSelf {
			result.WriteByte('%')
			result.WriteByte(digits[b>>4])
			result.WriteByte(digits[b&15])
		} else {
			result.WriteByte(b)
		}
	}
	return result.String()
}

func specLen(pattern string) int {
	n := 0
	for _, r := range pattern {
		if r != '*' && r != '$' {
			n++
		}
	}
	return n
}

func matchPath(pattern, path string) bool {
	end := strings.HasSuffix(pattern, "$")
	if end {
		pattern = strings.TrimSuffix(pattern, "$")
	}
	parts := strings.Split(pattern, "*")
	if end {
		if len(parts) == 1 {
			return pattern == path
		}
		suffix := parts[len(parts)-1]
		if !strings.HasSuffix(path, suffix) {
			return false
		}
		path = strings.TrimSuffix(path, suffix)
		parts = parts[:len(parts)-1]
	}
	rest := path
	for i, part := range parts {
		if part == "" {
			continue
		}
		idx := strings.Index(rest, part)
		if idx < 0 {
			return false
		}
		if i == 0 && !strings.HasPrefix(pattern, "*") && idx != 0 {
			return false
		}
		rest = rest[idx+len(part):]
	}
	return true
}
