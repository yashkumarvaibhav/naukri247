package enterprise

import (
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

// Only plain fields qualify. A layout token can itself wrap a heading,
// description, button, or a labelled field with an unrelated value.
func sfPlainField(n *dom.Node) string {
	if attr(n, "itemprop") != "" || attr(n, "data-careersite-propertyid") != "" {
		return ""
	}
	for c := range n.Descendants() {
		if c.Type != dom.ElementNode {
			continue
		}
		if c.Data == "h1" || c.Data == "button" || c.Data == "a" ||
			attr(c, "itemprop") != "" || attr(c, "data-careersite-propertyid") != "" ||
			slices.Contains(strings.Fields(attr(c, "class")), "joblayouttoken-label") {
			return ""
		}
	}
	return text(n)
}

// Keep the sitemap triage vocabulary unchanged.
var sfLayoutCities = slices.Concat(foreignCities, []string{"santa clara"})

// The country and the more specific place can be separated by other fields.
func sfLayoutPlace(tokens []*dom.Node) platform.Location {
	var country, code string
	var pairs []string
	for _, token := range tokens {
		v := sfPlainField(token)
		if c := filter.CountryNameCode(v); c != "" {
			if code != "" && code != c {
				return platform.Location{}
			}
			country, code = v, c
		} else if strings.Count(v, ",") == 1 {
			pairs = append(pairs, v)
		}
	}
	for _, pair := range pairs {
		city, tail, _ := strings.Cut(pair, ",")
		city, region := strings.TrimSpace(city), strings.TrimSpace(tail)
		c := filter.CountryNameCode(region)
		switch {
		case filter.IndiaStateName(region):
			c = "IN"
		case c != "":
			region = ""
		case slices.Contains(usStateNames, strings.ToLower(region)):
			c = "US"
		default:
			continue
		}
		if code != "" && code != c {
			continue
		}
		if strings.EqualFold(city, "Others") {
			city = ""
		} else if c == "IN" {
			if filter.IndiaCity(city) == "" {
				continue
			}
		} else if !slices.Contains(sfLayoutCities, strings.ToLower(city)) {
			continue
		}
		place := pair
		if city == "" {
			place = strings.TrimSpace(tail)
		}
		if region != "" && country != "" {
			place += ", " + country
		}
		return platform.Location{Text: place, Country: c, City: city, Region: region}
	}
	return platform.Location{Text: country, Country: code}
}
