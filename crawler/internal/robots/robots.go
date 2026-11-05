// Package robots parses a subset of RFC 9309 robots.txt.
package robots

import (
	"strconv"
	"strings"
	"time"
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
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if line == "" {
			flush()
			continue
		}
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
			if cur == nil || len(cur.Rules) > 0 || cur.CrawlDelay > 0 {
				flush()
				cur = &Group{}
			}
			cur.Agents = append(cur.Agents, strings.ToLower(val))
		case "allow", "disallow":
			if cur == nil {
				cur = &Group{Agents: []string{"*"}}
			}
			cur.Rules = append(cur.Rules, Rule{Allow: key == "allow", Path: val})
		case "crawl-delay":
			if cur == nil {
				cur = &Group{Agents: []string{"*"}}
			}
			if sec, err := strconv.ParseFloat(val, 64); err == nil && sec > 0 {
				cur.CrawlDelay = time.Duration(sec * float64(time.Second))
			}
		}
	}
	flush()
	return &set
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
	g := s.matchGroup(ua)
	if g == nil || len(g.Rules) == 0 {
		return true
	}
	bestLen := -1
	bestAllow := true
	for _, r := range g.Rules {
		if r.Path == "" {
			continue
		}
		if matchPath(r.Path, path) {
			n := specLen(r.Path)
			if n > bestLen || (n == bestLen && r.Allow && !bestAllow) {
				bestLen = n
				bestAllow = r.Allow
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
	g := s.matchGroup(ua)
	if g == nil {
		return 0
	}
	return g.CrawlDelay
}

func (s *Set) matchGroup(ua string) *Group {
	token := ProductToken(ua)
	var star *Group
	bestLen := -1
	var best *Group
	for i := range s.Groups {
		g := &s.Groups[i]
		for _, a := range g.Agents {
			if a == "*" {
				if star == nil {
					star = g
				}
				continue
			}
			if strings.HasPrefix(token, a) && len(a) > bestLen {
				bestLen = len(a)
				best = g
			}
		}
	}
	if best != nil {
		return best
	}
	return star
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
	if end && rest != "" {
		return false
	}
	return true
}
