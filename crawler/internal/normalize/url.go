// Package normalize cleans apply URLs so the same job links match.
package normalize

import (
	"net/url"
	"strings"
)

// tracking params stripped from apply URLs (CR-8).
var dropParam = map[string]bool{
	"gh_src": true, "lever-source": true, "lever-origin": true,
	"source": true, "ref": true, "src": true,
}

// Only a complete path component makes a job identifier redundant.
func redundantID(key, value, path string) bool {
	switch key {
	case "gh_jid", "jid", "job_id", "jobid", "id", "req", "reqid", "requisitionid", "posting":
		return value != "" && !strings.Contains(value, "/") && strings.Contains(path+"/", "/"+value+"/")
	}
	return false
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
			continue
		}
		values := q[k][:0]
		for _, v := range q[k] {
			if !redundantID(lk, v, u.Path) {
				values = append(values, v)
			}
		}
		q[k] = values
	}
	u.RawQuery = q.Encode()
	u.Path = strings.TrimRight(u.Path, "/")
	if u.Path == "" {
		u.Path = ""
	}
	return u.String()
}
