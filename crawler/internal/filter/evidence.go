package filter

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// aboutCue is company history, a mission statement, or an equal-opportunity block.
// dutyCue is a requirement or a responsibility. Neither pattern names a company or a benchmark title.
var aboutCue = regexp.MustCompile(`(?i)\b(equal opportunity|without regard to|our mission|we are passionate|about (?:the|our) company|our purpose|affirmative action|reasonable accommodation|who we are)\b`)
var dutyCue = regexp.MustCompile(`(?i)\b(responsib\w*|years?.{0,16}experience|experience (?:in|with)|design(?:ing|ed)?|develop(?:ing|ed|ment)?|build(?:ing)?|implement(?:ing|ed|ation)?|test(?:ing|ed)?|debug(?:ging)?|troubleshoot\w*|configur\w*|maintain(?:ing|ed)?|architect\w*|hands-on|on-?call|verif\w*|validat\w*|support\w*|lead(?:ing|s)?|writ(?:e|ing|es)|analy[sz]\w*|deploy\w*|monitor\w*|integrat\w*|consult\w*|cod(?:e|ing))\b`)

// EvidenceClass separates a captured excerpt that cannot support a tag
// from one that states the work. It does not judge whether a label is right.
const (
	EvidenceMissing     = "missing"
	EvidenceBoilerplate = "boilerplate"
	EvidenceRole        = "role"
)

// EvidenceKind classifies the text the prompt can actually read.
// Missing is empty or under 200 runes. Boilerplate is a longer excerpt that
// has an about-the-company or equal-opportunity cue and no duty cue.
// A duty cue is role text, including when the excerpt is cut at 800 characters.
func EvidenceKind(plain string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" || utf8.RuneCountInString(plain) < 200 {
		return EvidenceMissing
	}
	if aboutCue.MatchString(plain) && !dutyCue.MatchString(plain) {
		return EvidenceBoilerplate
	}
	if !dutyCue.MatchString(plain) {
		return EvidenceBoilerplate
	}
	return EvidenceRole
}

// ThinEvidence is missing text or text with no duty cue.
// A long excerpt that states the work is not thin, even when it is cut off.
func ThinEvidence(plain string) bool {
	kind := EvidenceKind(plain)
	return kind == EvidenceMissing || kind == EvidenceBoilerplate
}

// RestoreThinTitle keeps a model keep/drop and, only when the excerpt has no
// role evidence, uses the title-stage tags. It does not apply JD refinement
// and it does not add a title tag on top of a model answer that had text to read.
// No new title pattern is introduced here.
func RestoreThinTitle(title, plain string, model Decision) Decision {
	if !model.Keep || !ThinEvidence(plain) {
		return model
	}
	titled, ok := fromTitle(title)
	if !ok || !titled.Keep || len(titled.Subdomains) == 0 {
		return model
	}
	if sameSet(model.Subdomains, titled.Subdomains) && sameSet(model.Domains, titled.Domains) {
		return model
	}
	out := model
	out.Subdomains = append([]string(nil), titled.Subdomains...)
	out.Domains = append([]string(nil), titled.Domains...)
	out.Unsure = false
	out.DropReason = ""
	return out
}
