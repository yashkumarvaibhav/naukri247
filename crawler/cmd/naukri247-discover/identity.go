package main

import (
	"strings"
	"unicode"

	"golang.org/x/net/publicsuffix"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func companyKey(raw string) string {
	words := strings.FieldsFunc(strings.ToLower(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for len(words) > 0 {
		switch words[0] {
		case "careers", "career", "jobs", "job", "at", "join":
			words = words[1:]
		default:
			goto suffix
		}
	}
suffix:
	for len(words) > 0 {
		switch words[len(words)-1] {
		case "private", "pvt", "limited", "ltd", "llp", "inc", "incorporated", "llc", "corp", "corporation", "careers", "jobs", "india":
			words = words[:len(words)-1]
		default:
			return strings.Join(words, "")
		}
	}
	return ""
}

func companyAliases(b seed.Board) []string {
	keys := []string{companyKey(b.Company), companyKey(b.Tenant)}
	token := strings.SplitN(b.Token, ".", 2)[0]
	if b.Platform != "jsonld" {
		key := companyKey(token)
		keys = append(keys, key)
		for _, suffix := range []string{"privatelimited", "pvtltd", "india", "careers"} {
			if stem, found := strings.CutSuffix(key, suffix); found && len(stem) >= 4 {
				keys = append(keys, stem)
			}
		}
	}
	host, _, atsPath := strings.Cut(strings.TrimSuffix(strings.ToLower(b.Domain), "."), "/")
	if domain, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil && !thirdParty(domain) {
		keys = append(keys, domain, companyKey(strings.SplitN(domain, ".", 2)[0]))
	} else if atsPath {
		keys = append(keys, strings.ToLower(b.Domain))
	} else {
		keys = append(keys, host)
	}
	return keys
}

type companyIndex map[string]string

func (idx companyIndex) add(b seed.Board) {
	for _, k := range companyAliases(b) {
		if k != "" && idx[k] == "" {
			idx[k] = b.Company
		}
	}
}

func (idx companyIndex) match(b seed.Board) string {
	for _, k := range companyAliases(b) {
		if k != "" && idx[k] != "" {
			return idx[k]
		}
	}
	return ""
}
