package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/text/language"
)

var localeControl = regexp.MustCompile(`(?i)(?:^|[ _-])(?:country|countries|language|lang|locale|region)[ _-]*(?:menu|list|options|switch(?:er)?|select(?:or)?|picker|dropdown)(?:$|[ _-])|^(?:select |choose )?(?:country|language|locale)$`)

// Two-letter roles can also be regions. A labeled selector is ignored
// separately, so these titles are safe in an actual vacancy.
func localeCode(title string) bool {
	switch title {
	case "IT", "QA", "HR", "AI", "ML", "UI", "UX", "PR", "CA", "CS", "BA", "PM", "VP", "SE", "DS", "DB", "AR", "VR":
		return false
	}
	if len(title) == 5 && (title[2] == '-' || title[2] == '_') {
		_, err := language.Parse(strings.ReplaceAll(title, "_", "-"))
		return err == nil
	}
	if len(title) != 2 {
		return false
	}
	_, regionErr := language.ParseRegion(title)
	_, langErr := language.ParseBase(title)
	return regionErr == nil || langErr == nil
}
