package enterprise

import (
	"html"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

// Numeric state and territory codes supplied in SuccessFactors IND-XX fields.
var indiaRegions = [...]string{
	1: "Jammu and Kashmir", 2: "Himachal Pradesh", 3: "Punjab", 4: "Chandigarh",
	5: "Uttarakhand", 6: "Haryana", 7: "Delhi", 8: "Rajasthan", 9: "Uttar Pradesh",
	10: "Bihar", 11: "Sikkim", 12: "Arunachal Pradesh", 13: "Nagaland", 14: "Manipur",
	15: "Mizoram", 16: "Tripura", 17: "Meghalaya", 18: "Assam", 19: "West Bengal",
	20: "Jharkhand", 21: "Odisha", 22: "Chhattisgarh", 23: "Madhya Pradesh", 24: "Gujarat",
	25: "Daman and Diu", 26: "Dadra and Nagar Haveli", 27: "Maharashtra", 28: "Andhra Pradesh",
	29: "Karnataka", 30: "Goa", 31: "Lakshadweep", 32: "Kerala", 33: "Tamil Nadu",
	34: "Puducherry", 35: "Andaman and Nicobar Islands", 36: "Telangana", 37: "Andhra Pradesh", 38: "Ladakh",
}

// A single array entry may include multiple places separated by HTML breaks.
func modernPlaces(p *platform.Posting, raw string) {
	z := dom.NewTokenizer(strings.NewReader(html.UnescapeString(raw)))
	var line strings.Builder
	flush := func() {
		s := strings.Join(strings.Fields(line.String()), " ")
		line.Reset()
		if s == "" {
			return
		}
		parts := strings.Split(s, ",")
		var names []string
		india := false
		for _, part := range parts {
			part = strings.TrimSpace(part)
			upper := strings.ToUpper(part)
			switch {
			case upper == "":
			case upper == "IN" && len(names) > 0 && !indianAddress(names):
				names = append(names, part)
			case upper == "IND" || upper == "INDIA" || upper == "IN":
				india = true
			case strings.HasPrefix(upper, "IND-"):
				india = true
				n, err := strconv.Atoi(upper[4:])
				if err == nil && n > 0 && n < len(indiaRegions) {
					region := indiaRegions[n]
					if len(names) == 0 || !strings.EqualFold(names[len(names)-1], region) {
						names = append(names, region)
					}
				}
			default:
				if _, err := strconv.Atoi(part); err != nil {
					names = append(names, part)
				}
			}
		}
		if india {
			s = strings.Join(append(names, "India"), ", ")
		}
		addLocation(p, s)
	}
	for {
		switch z.Next() {
		case dom.ErrorToken:
			flush()
			return
		case dom.TextToken:
			line.Write(z.Text())
		case dom.StartTagToken, dom.SelfClosingTagToken:
			tag, _ := z.TagName()
			if string(tag) == "br" {
				flush()
			}
		}
	}
}
