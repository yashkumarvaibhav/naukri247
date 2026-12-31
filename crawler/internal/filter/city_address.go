package filter

import (
	"slices"
	"strings"
)

var (
	wordStart  = rx(`[a-z]`)
	placeWords = rx(`^[a-z]+(?:-[a-z]+)*(?: [a-z]+){0,2}\b`)
	placeJoin  = rx(`^ *(?:[,(/&;\[]|[-–—] |\b(?:and|or)\b) *`)
	pinCode    = rx(`^(?:pin(?: code)? *:? *)?[1-9][0-9]{2} ?[0-9]{3}\b *`)
	areaEnd    = rx(`\((?:east|west|north|south)\) *,|[,(\[]`)
	areaWords  = rx(`^[a-z0-9][a-z0-9 .'-]{0,71}$`)
	notArea    = rx(`\b(?:university|college|institute|school|campus|interview|preferred|preference|customer|client|travel|team|language|project|product|headquarters?|hq|zone|based|or|and|only|outside|except|near|other|anywhere|global|district)\b`)
	nonPlace   = rx(`^(?:university|college|institute|school|campus|team|time zone|preferred|preference|road|street|district|highway|lane|avenue)\b`)
)

// Match the longest complete place at the cursor. A state or postal
// component advances the cursor without supplying a city.
func placePrefix(s string) (city, rest string) {
	for part := placeWords.FindString(s); part != ""; {
		if name := exactCity(part); name != "" {
			return name, s[len(part):]
		}
		if indianStates[part] || part == "india" || part == "in" || part == "ind" || part == "pan india" || part == "pan-india" {
			return "", s[len(part):]
		}
		i := strings.LastIndexByte(part, ' ')
		if i < 0 {
			break
		}
		part = part[:i]
	}
	return "", s
}

// Inspect discarded words for another place, including abbreviated names.
// Repeated mentions of the same city in a relocation note are harmless.
func otherCity(s string, names []string) bool {
	for loc := wordStart.FindStringIndex(s); loc != nil; loc = wordStart.FindStringIndex(s) {
		s = s[loc[0]:]
		name, rest := placePrefix(s)
		if name != "" && !slices.Contains(names, name) {
			return true
		}
		if rest == s {
			rest = strings.TrimLeft(s, "abcdefghijklmnopqrstuvwxyz")
		}
		s = rest
	}
	return false
}

func workplaceCities(value string) ([]string, string) {
	var names []string
	for depth := 0; depth < 24; depth++ {
		city, tail := placePrefix(value)
		if tail == value {
			// Only skip short leading address components, never an alternative.
			loc := areaEnd.FindStringIndex(value)
			if depth >= 3 || len(names) > 0 || loc == nil || loc[0] == 0 {
				return nil, "unclear"
			}
			area := strings.TrimSpace(value[:loc[0]])
			if !areaWords.MatchString(area) || notArea.MatchString(area) || otherCity(area, nil) {
				return nil, "unclear"
			}
			value = strings.TrimSpace(value[loc[1]:])
			continue
		}
		if city == "Thane" || city == "Goa" {
			return nil, "unclear"
		}
		if city != "" {
			names = appendUniq(names, city)
		}
		tail = strings.TrimLeft(tail, " )]")
		if nonPlace.MatchString(tail) || len(names) > 20 {
			return nil, "unclear"
		}
		tail = tail[len(pinCode.FindString(tail)):]
		join := placeJoin.FindString(tail)
		next := tail[len(join):]
		if _, rest := placePrefix(next); rest != next && (join != "" || strings.HasPrefix(next, "india")) {
			value = next
			continue
		}
		switch strings.TrimSpace(join) {
		case "/", "or", "and", "&":
			if next != "hybrid" && next != "hybrid)" {
				return nil, "unclear"
			}
		}
		if otherCity(next, names) {
			return nil, "unclear"
		}
		sortStrings(names)
		return names, ""
	}
	return nil, "unclear"
}
