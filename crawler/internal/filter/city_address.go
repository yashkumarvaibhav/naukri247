package filter

import "strings"

var (
	cityPIN    = rx(`[ ,–-]*(?:pin(?: code)? *:? *)?\b[1-9][0-9]{2} ?[0-9]{3}$`)
	cityRemark = rx(` *[\[(]([^()\[\]]+)[\])]$`)
	officeNote = rx(`^(?:(?:work(?:ing)?[ -]*(?:from|at)[ -]*(?:the[ -]*)?(?:office|client (?:location|site|office))|w[. -]*f[. -]*o\.?|on[ -]?site|hybrid|office|days?|week|per|a|in|only|mandatory|shift(?:s| timings?)?|night|morning|evening|rotational|ist|am|pm|to|hours?|hrs?|[0-9]+(?::[0-9]+)?|one|two|three|four|five|six|apply only if you (?:can|are willing to) relocate|willing to relocate|wfo|[ ,/&+–-])+)$`)
	areaWords  = rx(`^[a-z0-9][a-z0-9 .'-]*(?: \((?:east|west|north|south)\))?$`)
	notArea    = rx(`\b(?:university|college|institute|school|campus|interview|preferred|preferably|preference|customer|client|travel|team|language|project|product|headquarters?|hq|zone|based|or|and|only|outside|except|near|other|anywhere|global|district)\b`)
	officeSite = rx(`\b(?:tech(?:nology)? park|business park|office park|infopark|it park|itpl|sez|tower|building|centre|center|plaza|road|street|lane|avenue|city|block|sector|phase|layout|nagar|hills)\b`)
)

// A remark is disposable only when the entire remark describes attendance
// or a schedule. Check for remote and foreign alternatives before removing it.
func workplaceCities(value string) ([]string, string) {
	value = cityPIN.ReplaceAllString(value, "")
	if strings.HasPrefix(value, "india (") && strings.HasSuffix(value, ")") {
		value = strings.TrimSuffix(strings.TrimPrefix(value, "india ("), ")")
		value = strings.TrimSuffix(value, " / hybrid")
	}
	for {
		m := cityRemark.FindStringSubmatch(value)
		if m == nil {
			break
		}
		note := strings.TrimSpace(m[1])
		if officeNote.MatchString(note) || note == "sez" {
			value = strings.TrimSpace(strings.TrimSuffix(value, m[0]))
			continue
		}
		if exactCity(note) != "" {
			value = strings.TrimSuffix(value, m[0]) + ", " + note
		}
		break
	}
	value = cityPIN.ReplaceAllString(value, "")
	if names, reason := cityList(value, false); reason == "" {
		return names, reason
	}
	// A comma-delimited locality may precede the city. A second city,
	// country, role or institution in the discarded text vetoes the address.
	area, tail, ok := strings.Cut(value, ",")
	if !ok {
		return nil, "unclear"
	}
	area, tail = strings.TrimSpace(area), strings.TrimSpace(tail)
	if safeArea(area) {
		if names, reason := cityList(tail, false); reason == "" && len(names) == 1 {
			return names, ""
		}
	}
	if name := exactCity(area); name != "" {
		site, days, more := strings.Cut(tail, ",")
		if safeArea(site) && officeSite.MatchString(site) && (!more || officeNote.MatchString(strings.TrimSpace(days))) {
			return []string{name}, ""
		}
	}
	return nil, "unclear"
}

func safeArea(area string) bool {
	if len(area) > 72 || !areaWords.MatchString(area) || notArea.MatchString(area) || IndiaStateName(area) || len(findCities(area)) > 0 {
		return false
	}
	for _, word := range strings.Fields(area) {
		if exactCity(word) != "" {
			return false
		}
	}
	return true
}
