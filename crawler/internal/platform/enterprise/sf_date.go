package enterprise

import (
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	dom "golang.org/x/net/html"
)

func sfAddressLocale(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	_, locale := sfNumberLocale(path.Base(u.Path))
	if locale == "" {
		locale = u.Query().Get("locale")
	}
	return locale
}

var numericHyphen = regexp.MustCompile(`^\d{1,2}-\d{1,2}-\d{4}$`)

// Numeric day/month pairs use the same regional convention for either separator.
// A single valid interpretation is sufficient even when the locale is absent.
func sfDate(value string, field *dom.Node, locale string) *time.Time {
	value = strings.TrimSpace(value)
	if numericHyphen.MatchString(value) {
		value = strings.ReplaceAll(value, "-", "/")
	} else if t := platform.PublicationDay(value); t != nil {
		return t
	}
	if strings.Count(value, "/") != 2 {
		return date(value)
	}
	us := date(value)
	var dayFirst *time.Time
	for _, layout := range []string{"2/1/2006", "2/1/06"} {
		if t, err := time.Parse(layout, value); err == nil {
			dayFirst = platform.Publication(t)
			break
		}
	}
	if us == nil {
		return dayFirst
	}
	if dayFirst == nil || us.Equal(*dayFirst) {
		return us
	}
	for n := field; n != nil; n = n.Parent {
		if lang := attr(n, "lang"); strings.ContainsAny(lang, "-_") {
			locale = lang
			break
		}
	}
	_, region, _ := strings.Cut(strings.ReplaceAll(strings.ToUpper(locale), "_", "-"), "-")
	switch region {
	case "US":
		return us
	case "GB", "IN", "AU", "NZ", "IE", "DE", "FR", "BR", "ES", "IT", "PT", "MY", "SG":
		return dayFirst
	}
	return nil
}
