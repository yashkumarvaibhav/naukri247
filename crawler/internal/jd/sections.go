// Package jd splits a plain-text job description into the sections extractors use (EX-0).
package jd

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
)

// Sections is one posting's description after heading detection.
// A field is empty when the posting has no matching heading.
type Sections struct {
	About            string
	Responsibilities string
	Requirements     string
	Preferred        string
	Benefits         string
	Process          string
	Eligibility      string
	Other            string
	roleOther        string
}

// SkillText is the text the classifier reads.
// Requirements and responsibilities win. Preferred qualifications are used only
// when the posting never labels a requirements or responsibilities section.
func (s Sections) SkillText() string {
	if t := join(s.Requirements, s.Responsibilities); strings.TrimSpace(t) != "" {
		return t
	}
	return join(s.roleOther, s.Eligibility)
}

// Duties prefers labeled responsibilities. Unheaded text excludes employer
// introductions and never borrows skill lists from requirements or benefits.
func (s Sections) Duties() string {
	if s.Responsibilities != "" {
		return s.Responsibilities
	}
	return s.roleOther
}

// RoleText includes unheaded duty snippets alongside explicit job sections.
func (s Sections) RoleText() string {
	return join(s.Requirements, s.Responsibilities, s.roleOther, s.Eligibility)
}

const (
	secOther = iota
	secAbout
	secResp
	secReq
	secPref
	secBenefits
	secProcess
	secElig
)

type heading struct {
	kind int
	re   *regexp.Regexp
}

// Preferred patterns come before requirements so "preferred qualifications"
// is not swallowed by "qualifications".
var headings = []heading{
	{secPref, regexp.MustCompile(`(?i)^(preferred( qualifications| skills| requirements)?|nice to have|nice-to-have|good[- ]to[- ]have|desirable (qualifications|skills)|preferred experience|additional qualifications|bonus( points| skills)?|plus points|desired qualifications|what we would love)$`)},
	{secReq, regexp.MustCompile(`(?i)^(requirements|key requirements|technical requirements|must[- ]haves?|qualifications|(required|minimum|basic|key) qualifications|basic qualifications|what you.?ll (need|bring)|what you (need|will need)|what we.?re looking for|who you are|required (skills|experience)|technical skills|skills|essential (skills|qualifications)|minimum (requirements|skills|experience)|skills and experience|skills and qualifications|essential skills and experience|minimum qualifications and experience|experience and qualifications|your qualifications|about you|what you bring|what you will bring|what you need to succeed)$`)},
	{secResp, regexp.MustCompile(`(?i)^(responsibilities|key responsibilities|main responsibilities|roles and responsibilities|your responsibilities|what you.?ll do|what you will do|what you.?ll work on|what you will be doing|the role|your role|job responsibilities|duties|your impact|your mission|about the role|role overview|job overview|role summary|job summary|position summary|the role and impact|role and responsibilities|essential responsibilities|what you will be doing|you will)$`)},
	{secAbout, regexp.MustCompile(`(?i)^(about( us| the company| our company| the team| team)?|who we are|company overview|our story|meet the team|our mission|our purpose|who are we\??)$`)},
	{secBenefits, regexp.MustCompile(`(?i)^(benefits|perks|what we offer|why join( us)?|why you.?ll love( it| working here)?|compensation and benefits|what.?s in it for you)$`)},
	{secProcess, regexp.MustCompile(`(?i)^(hiring process|interview process|recruitment process|selection process|the process|how we hire)$`)},
	{secElig, regexp.MustCompile(`(?i)^(who can apply|who should apply|eligibility|eligibility criteria)$`)},
}

var employerIntro = regexp.MustCompile(`(?i)^(?:about [^:]{2,55}:|at [^,.:]{2,50},? (?:we|our)\b|our (?:vision|mission|purpose) is\b|we (?:are (?:a|an|the) (?:global|leading|world|technology|multinational)|were founded|believe\b|unite\b|work with the world)|[^.!?:]{2,55} (?:is|are) (?:a|an|the) (?:global|leading|premier|world|trusted|frontier|full-service|enterprise software|development platform|pioneering|largest|industry-leading|agentic and advanced technology)\b)`)
var employerTransition = regexp.MustCompile(`(?i)^(?:if you thrive in a fast-moving|for more information,? visit|ready to turn bold ideas|join [^.!?]{2,55}[’']s mission|equal (?:employment )?opportunity|as an equal opportunity)`)

var leadingMark = regexp.MustCompile(`^((?:\d+|[a-z])[\.\)])\s+`)

// Split reads headings such as "What you'll do", "Must have", "Good to have",
// "Qualifications", "Who can apply", and "Perks". Text before the first heading,
// and any heading we do not recognise, stays in Other.
func Split(text string) Sections {
	text = htmltext.Normalize(text)
	var cur = secOther
	var buf [8][]string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if kind, rest, ok := headingKind(line); ok {
			cur = kind
			if strings.TrimSpace(rest) != "" {
				buf[cur] = append(buf[cur], rest)
			}
			continue
		}
		buf[cur] = append(buf[cur], line)
	}
	return Sections{
		About:            clean(buf[secAbout]),
		Responsibilities: clean(buf[secResp]),
		Requirements:     clean(buf[secReq]),
		Preferred:        clean(buf[secPref]),
		Benefits:         clean(buf[secBenefits]),
		Process:          clean(buf[secProcess]),
		Eligibility:      clean(buf[secElig]),
		Other:            clean(buf[secOther]),
		roleOther:        roleParagraphs(buf[secOther]),
	}
}

func headingKind(line string) (int, string, bool) {
	s := strings.TrimSpace(line)
	s = strings.Trim(s, " \t•*-–—>·")
	s = strings.TrimSpace(leadingMark.ReplaceAllString(s, ""))
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", false
	}
	if kind, ok := matchHeading(strings.TrimRight(s, ":")); ok {
		return kind, "", true
	}
	if i := strings.IndexAny(s, ":"); i > 0 {
		head := strings.TrimSpace(strings.TrimRight(s[:i], " "))
		rest := strings.TrimSpace(s[i+1:])
		if kind, ok := matchHeading(head); ok {
			return kind, rest, true
		}
	}
	return 0, "", false
}

func matchHeading(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len([]rune(s)) > 80 || len(strings.Fields(s)) > 8 {
		return 0, false
	}
	for _, h := range headings {
		if h.re.MatchString(s) {
			return h.kind, true
		}
	}
	return 0, false
}

func roleParagraphs(lines []string) string {
	return clean(filterLines(lines, func(line string) bool {
		line = strings.TrimSpace(line)
		return !employerIntro.MatchString(line) && !employerTransition.MatchString(line)
	}))
}

func filterLines(lines []string, keep func(string) bool) []string {
	var out []string
	for _, line := range lines {
		if keep(line) {
			out = append(out, line)
		}
	}
	return out
}

func clean(lines []string) string {
	var kept []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func join(parts ...string) string {
	var kept []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "\n")
}

var (
	fileLink       = regexp.MustCompile(`(?i)https?://[^\s"'<>]+?\.(?:pdf|docx?|rtf)(?:\?[^\s"'<>]*)?`)
	attachedPhrase = regexp.MustCompile(`(?i)\b(attached (?:job )?description|job description attached|see attached|download the (?:job )?description|jd attached)\b`)
	tagRE          = regexp.MustCompile(`<[^>]+>`)
)

// EmptyWithAttachment reports a posting whose own text is nearly empty and that
// points at a JD file (PDF, DOC, DOCX, RTF) or says the description is attached.
// url is the file link when one is present.
func EmptyWithAttachment(plain, html string) (bool, string) {
	blob := plain + "\n" + html
	url := ""
	if m := fileLink.FindString(blob); m != "" {
		url = strings.TrimRight(m, ".,);")
	} else if !attachedPhrase.MatchString(blob) {
		return false, ""
	}
	text := plain
	if strings.TrimSpace(text) == "" {
		text = tagRE.ReplaceAllString(html, " ")
	}
	text = fileLink.ReplaceAllString(text, " ")
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters >= 80 {
		return false, ""
	}
	return true, url
}
