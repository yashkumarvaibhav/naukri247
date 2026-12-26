package enterprise

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// A live read supplies the final URL. Saved captures have only the original.
func sfDetail(b platform.Board, p *platform.Posting, read request, final *string) error {
	origin := "https://" + b.Token
	if !b.Valid(platform.SuccessFactors) || !validID.MatchString(p.SourceJobID) || !isSFJobURL(p.ApplyURL, origin) {
		return errInvalid
	}
	data, err := read(p.ApplyURL, nil)
	if err != nil {
		return err
	}
	dest, err := url.Parse(*final)
	if err != nil || dest.Scheme != "https" || !strings.EqualFold(dest.Host, b.Token) || dest.User != nil {
		return errInvalid
	}
	id, _, ok := sfJobPathParts(dest.Path)
	if !ok {
		return ErrJobGone
	}

	original, _ := url.Parse(p.ApplyURL)
	publicID, slug, _ := sfJobPathParts(original.Path)
	row := *p
	if id != publicID {
		row.Title = "" // Require a heading from the destination itself.
	}
	if err := htmlDetailAt(data, &row, *final); err != nil {
		return err
	}
	words := strings.Fields(strings.ReplaceAll(slug, "-", " "))
	city, n := sfCity(words)
	if id != publicID {
		if !jobNumber.MatchString(id) || !sfTitleMatches(words, n, row.Title) {
			return fmt.Errorf("forward title mismatch: %w", errInvalid)
		}
		if row.RequisitionID == "" {
			row.RequisitionID = id
		}
	}
	if p.Title == "" && len(row.Locations) == 0 && city != "" {
		addLocation(&row, city+", IN")
	}
	// Keep both source identity and signature from the list. Drop tracking parameters.
	row.SFListURL = p.ApplyURL
	row.ApplyURL = origin + dest.EscapedPath()
	*p = row
	return nil
}

// SuccessFactors prefixes titles with the city. Prefer New Delhi over Delhi.
func sfCity(words []string) (string, int) {
	for n := min(len(words), 3); n > 0; n-- {
		if city := filter.IndiaCity(strings.Join(words[:n], " ")); city != "" {
			return city, n
		}
	}
	return "", 0
}

func sfTitleMatches(words []string, cityLen int, title string) bool {
	// Slugs omit punctuation such as the slashes in (m/f/d). Preserve C++ and C#.
	key := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	want := key(title)
	if want == "" || cityLen >= len(words) {
		return false
	}
	role := words[cityLen:]
	return key(strings.Join(role, " ")) == want || key(stripTrailingPlaceTokens(role)) == want
}
