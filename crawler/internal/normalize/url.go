// Package normalize cleans apply URLs so the same job links match.
package normalize

import (
	"net/url"
	"strings"
)

// tracking params stripped from apply URLs (CR-8).
var dropParam = map[string]bool{
	"gh_src": true, "gh_jid": true, "lever-source": true, "lever-origin": true,
	"source": true, "ref": true, "src": true,
}

// ApplyURL lower-cases the host, drops the fragment and a trailing slash,
// and removes tracking parameters.
func ApplyURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || dropParam[lk] {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Path = strings.TrimRight(u.Path, "/")
	if u.Path == "" {
		u.Path = ""
	}
	return u.String()
}
