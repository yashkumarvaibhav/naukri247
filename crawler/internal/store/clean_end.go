package store

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
)

// Keep offsets into the original. Only the detector sees normalized labels.
type edgeLine struct {
	start int
	text  string
}

var (
	documentChoice = regexp.MustCompile(`(?i)\b(?:give|provide|submit|attach|send)\b.*\b(?:cv|resume|portfolio|profile)\b.*\bor (?:both|(?:your |a )?(?:cv|resume|portfolio|profile))\b`)
	nameField      = regexp.MustCompile(`(?i)^(?:your |applicant |candidate |enter (?:your )?)?(?:(?:first|last|full|middle) )?name(?: of applicant)?$`)
	contactField   = regexp.MustCompile(`(?i)^(?:(?:your|work|business|personal|official|candidate|enter|enter your) )?(?:e-?mail(?: address| id)?|(?:phone|` +
		`mobile|contact|mobile / whatsapp)(?: number| no\.?)?)$`)
	uploadField  = regexp.MustCompile(`(?i)^(?:(?:attach|upload|choose|drop)(?: your| a| the)? (?:cv|résumé|resume|file)(?:\b|$)|(?:resume|cv) *[*(])`)
	inlineFields = regexp.MustCompile(`(?i)\b(?:(?:your|first|full|applicant) )?name(?:[ *:]+| \(optional\) )(?:(?:last name|` +
		`email address)[ *:]+)?(?:e-?mail(?: address| id)?|phone(?: number)?|mobile|upload (?:cv|resume))(?: *\(|\s*[*:]| +(?:phone|mobile|upload|message|cover letter)\b)`)
	introduction = regexp.MustCompile(`(?i)^(?:apply(?: now| online| for (?:this |the |a )?(?:position|job|role))?|(?:job |` +
		`candidate )?application(?: form)?|(?:please )?(?:fill(?: out| up)?|complete|submit) (?:the |this )?form(?: below| to apply)?|send us your details|` +
		`submit your (?:application|resume)|quick inquiry form|contact us|submit your resume here|submit application|×)$`)
	checklistHeading = regexp.MustCompile(`(?i)\b(?:documents? (?:required|to (?:bring|submit|carry))|required documents?|checklist|please (?:include|provide)|details required)\b`)
	footerStart      = regexp.MustCompile(`(?i)^(?:©|copyright *(?:©|@|[12])|all rights reserved|(?:our |this )?(?:web)?site uses cookies|we use cookies|` +
		`cookie (?:settings|preferences|policy)|manage consent|privacy overview|by clicking .?accept all|` +
		`to provide the best experiences, we use technologies like cookies|the technical storage or access |this site is protected by recaptcha|(?:i (?:agree|` +
		`consent)|by (?:using|submitting) this form).*(?:personal data|privacy policy|storage and handling)|newsletter$|(?:subscribe|sign up|` +
		`thank you for subscribing|never miss|want to know).{0,145}newsletter|(?:get in touch[,!.]? )?let['’]s discuss your requirements|` +
		`get in touch with us .*quick quote|download for mac download for windows)`)
	fileCue = regexp.MustCompile(`(?i)^(?:(?:max(?:imum)?\.? )?file size|choose (?:a )?file|upload(?:ing| &| error)|accepted file types|submit|` +
		`enquire now|during your visit|we collect personal information)`)
	menuCue = regexp.MustCompile(`(?i)^(?:request (?:a )?demo|set up demo|quick links|get updates|contact us|careers|media|get in touch|newsletter|` +
		`follow us|sign up|login)$`)
	endLink  = regexp.MustCompile(`(?i)^(?:contact us|get in touch|go to top|back to top|terms of use|privacy policy|follow us)$`)
	navLabel = regexp.MustCompile(`(?i)^(?:skip to (?:main )?content|back|home|about us|services|careers|contact us|get in touch|quick links|follow us|` +
		`privacy policy|terms of use|back to top|go to top|accept(?: all)?|reject all|decline|close|subscribe|your email|×|products|solutions|menu|blog|contact|` +
		`company|resources|testimonials|csr policy|terms and conditions)$`)
	endControl    = regexp.MustCompile(`(?i)^(?:submit(?: application)?|send|continue|accept(?: all)?|reject all|decline|close|×)$`)
	contactDetail = regexp.MustCompile(`(?i)(?:\S+@\S+\.|\[email protected\]|^(?:email )?subject(?: line)?(?:\s*[:–-]| +\w)|\bwalk[ -]?in\b|(?:^|` +
		`[^\d])(?:\+?\d[ ().-]*){9,14}|\b(?:email|send|mail|share|submit|upload) (?:your |a )?(?:cv|resume|application|portfolio) (?:to|at|by)\b)`)
	jobEvidence = regexp.MustCompile(`(?i)(?:₹|^(?:job (?:title|type):?|view (?:and apply|current openings)|working at |about the company|our culture)|\b(?:by [0-9]+|(?:resume|cv|portfolio) (?:by|before|via)|subject [a-z]+|deadline|apply (?:by|before|until)|` +
		`last date|posted (?:on|date)|closing date|interviews?|stipend|per month|lpa|paid leave|insurance|shifts?|benefits|equal opportunity|full[- ]time|part[- ]time|continually supports|discrimination|` +
		`accommodations?|responsibilities|qualifications|job description|employment type|job location|required skills|(?:hybrid|remote|on-site|onsite) (?:role|` +
		`work|position|job)|responsible for|we offer|our company|you will (?:build|work|develop|design|manage|be)|we are looking|must have|proficient in|` +
		`experience (?:with|in (?:using|building|designing|developing))|\d+\+? *(?:years?|yrs?)|(?:salary|pay|location|experience|skills) *[:–-] *\w+)\b)`)
	factHeading = regexp.MustCompile(`(?i)^(?:(?:key|preferred|technical) skills|(?:role )?requirements|leadership team|about (?:our company|us)|our team|` +
		`analytics|skills|experience required|work location|salary range)[: ]*$`)
	dutyLine = regexp.MustCompile(`(?i)^(?:build|manage|maintain|design|develop|implement|monitor|work with|collaborate|ensure) .{25,}`)
	jobStart = regexp.MustCompile(`(?i)^(?:job (?:title|description)|responsibilities|requirements|qualifications|about (?:the role|us)|build |manage |` +
		`maintain |design |develop |you will |we (?:are|seek) )`)
)

func (l edgeLine) label() string {
	s := strings.TrimFunc(l.text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ')' })
	if i := strings.LastIndex(s, "("); i >= 0 && (strings.EqualFold(s[i:], "(optional)") || strings.EqualFold(s[i:], "(required)") || s[i:] == "(*)") {
		s = strings.TrimRight(s[:i], " :*")
	}
	return s
}

// Require a cluster, even when an upload hint or validation error intervenes.
func formAt(lines []edgeLine) bool {
	first := lines[0].label()
	name, upload, contact := nameField.MatchString(first), uploadField.MatchString(first), contactField.MatchString(first)
	if !name && !upload && !contact {
		return false
	}
	for _, l := range lines[1:min(len(lines), 7)] {
		s := l.label()
		if (name || upload) && contactField.MatchString(s) ||
			(name || contact) && uploadField.MatchString(s) ||
			upload && (nameField.MatchString(s) || endControl.MatchString(s) || strings.EqualFold(s, "choose file")) {
			return true
		}
		if jobEvidence.MatchString(l.text) {
			break
		}
	}
	return false
}

func furniture(lines []edgeLine) bool {
	s := lines[0].text
	if uploadField.MatchString(s) && (strings.EqualFold(s, "attach resume") || strings.Contains(s, "*") || strings.Contains(strings.ToLower(s), "pdf") || len(lines) > 1 && fileCue.MatchString(lines[1].text)) {
		return true
	}
	if footerStart.MatchString(s) || formAt(lines) {
		return true
	}

	if menuCue.MatchString(s) && len(lines) > 1 && menuCue.MatchString(lines[1].text) {
		return true
	}
	if len(lines) > 1 && strings.EqualFold(s, "get in touch") && (footerStart.MatchString(lines[1].text) || formAt(lines[1:]) || strings.Contains(strings.ToLower(lines[1].text), "your goals")) {
		return true
	}
	if len(lines) == 1 && endLink.MatchString(s) {
		return true
	}

	if len(lines) > 1 && strings.EqualFold(s, "privacy policy") && strings.HasPrefix(strings.ToLower(lines[1].text), "terms") {
		return true
	}
	if len(lines) >= 4 && navLabel.MatchString(s) && navLabel.MatchString(lines[1].text) && navLabel.MatchString(lines[2].text) && navLabel.MatchString(lines[3].text) {
		return true
	}
	if len(lines) >= 3 && len(s) < 60 && len(lines[1].text) < 400 && len(lines[2].text) < 160 {
		block := s + "\n" + lines[1].text + "\n" + lines[2].text
		return generalFAQ.MatchString(block) || testimonial.MatchString(block) && !jobEvidence.MatchString(block)
	}
	return false
}

var (
	noticeHeading  = regexp.MustCompile(`(?i)^(?:cookies on [a-z0-9.-]+|cookie (?:settings|preferences|notice)|manage consent|your privacy choices)$`)
	noticeSentence = regexp.MustCompile(`(?i)^(?:we (?:and .*partners |may )?use |(?:this|our) (?:web)?site uses |(?:by )?clicking |(?:further|more) information |more details |(?:please )?(?:read|see|visit) (?:our|the) |we need your |your consent |we ask for your |(?:by )?(?:selecting|choosing) |to (?:provide|improve|enhance) ).*\b(?:cookies?|consent|your device|tracking)\b`)
	noticeButton   = regexp.MustCompile(`(?i)(?:^|[.!?] )(?:(?:accept|reject|decline)(?: all)?(?: cookies)?|save(?:(?: my)? (?:choices|preferences|settings))?)(?: (?:accept|reject|decline) all)*$`)
	sentenceEnd    = regexp.MustCompile(`[^.][.!?](?: |$)`)
	directions     = regexp.MustCompile(`(?i)\b(?:attach|send|include|provide|share|enclose|submit|upload|email) (?:[^.!?]+ )?(?:cv|résumé|resume|portfolio|links? to your work|samples?|examples?|cover letter|work|project|application|references?|description|something|a link|a short note)\b|\b(?:to apply|how to apply|apply (?:via|through|using|online|at|on)|(?:once|after) (?:you |we )?(?:apply|applying|submission|receive)|(?:we|you)['’]?(?:ll| will| may) (?:review|contact|respond|hear|receive (?:a|an|your)|reach|invite|call)|shortlisted candidates|we review (?:each|all|your)|our team will (?:review|shortlist|assess))\b`)
)

func applicationSentence(s string) bool {
	return sentenceEnd.MatchString(s) && directions.MatchString(s)
}

// Check the proposed prefix, including partial-read suffix reuse. A new
// application instruction above an unchanged body is a real edit.
func applicantPrefix(text string) bool {
	for line := range strings.SplitSeq(text, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		l := edgeLine{text: s}
		if jobtext.ApplicationLimit(s) || contactDetail.MatchString(s) || directions.MatchString(s) ||
			protectedCue.MatchString(strings.ToLower(s)) || nameField.MatchString(l.label()) || inlineFields.MatchString(s) {
			return true
		}
	}
	return false
}

// Once a candidate reaches a form, require positive evidence that each
// remaining line is UI. A short, unfamiliar sentence may be the only
// instruction. Later, independent footer candidates can still be tried.
var formControl = regexp.MustCompile(`(?i)^(?:(?:attach|upload)(?: your)? (?:file|résumé|cv|resume)(?:/(?:cv|resume))?|` +
	`choose (?:a )?file|resume|cv|portfolio|cover letter|message|location|experience(?: in yrs)?|choose job location|select job location|` +
	`custom choice|\w+ widget|other sites|our other products|product finder|we collect personal information in accordance with our privacy policy)$`)

func formLine(l edgeLine, active *bool) bool {
	s := l.label()
	field := nameField.MatchString(s) || contactField.MatchString(s)
	if field || uploadField.MatchString(s) || inlineFields.MatchString(l.text) {
		*active = true
	}
	if jobtext.ApplicationLimit(l.text) {
		return false
	}
	return !*active || field || formControl.MatchString(s) || endControl.MatchString(s) ||
		introduction.MatchString(s) || navLabel.MatchString(s) || menuCue.MatchString(s) || footerStart.MatchString(l.text)
}

// Only consume a continuous notice ending in controls. Never search through
// an unknown line (which could be the title) for a later button.
func noticeEnd(lines []edgeLine) int {
	sentence := false
	for i, l := range lines[:min(8, len(lines))] {
		s := l.text
		if i == 0 && noticeHeading.MatchString(s) {
			continue
		}
		button := noticeButton.FindStringIndex(s)
		if button == nil || button[0] != 0 {
			if !noticeSentence.MatchString(s) || documentChoice.MatchString(s) || jobEvidence.MatchString(s) || contactDetail.MatchString(s) || applicationSentence(s) {
				return 0
			}
			sentence = true
		}
		if sentence && button != nil {
			j := i + 1
			for j < len(lines) && noticeButton.MatchString(lines[j].text) && !strings.ContainsAny(lines[j].text, ".!?") {
				j++
			}
			return j
		}
	}
	return 0
}

// A leading popup must end at a recognizable control or a separated job.
func leadingEnd(lines []edgeLine) int {
	if len(lines) < 2 {
		return 0
	}
	// Never scan through a title or a location to reach the first duty.
	first := lines[0].text
	// A compact navigation strip may include a site name and dropdown markers.
	links := 0
	for i, l := range lines[:min(40, len(lines)-1)] {
		if len(l.text) > 65 || contactDetail.MatchString(l.text) || jobEvidence.MatchString(l.text) {
			break
		}
		if strings.EqualFold(l.text, "quick links") && i <= 4 {
			j := i + 1
			for j < len(lines) && navLabel.MatchString(lines[j].text) {
				j++
			}
			title, _, _ := strings.Cut(first, " - ")
			repeated := i == 0 || i >= 2 && first == lines[1].text && j+1 < len(lines) && (lines[j].text == title || lines[j+1].text == title)
			if repeated && j >= i+4 && j < len(lines) {
				return j
			}
		}
		if navLabel.MatchString(strings.TrimRight(l.text, " +")) {
			links++
		}
		if links < 3 || !strings.EqualFold(l.text, "contact us") {
			continue
		}
		menu := navLabel.MatchString(first) || strings.HasSuffix(lines[1].text, " +")
		title := i+2 < len(lines) && lines[i+1].text == lines[i+2].text
		if menu && (title || jobEvidence.MatchString(lines[i+1].text)) {
			return i + 1
		}
	}
	if navLabel.MatchString(first) {
		i := 1
		for i < len(lines) && navLabel.MatchString(lines[i].text) {
			i++
		}
		if i >= 2 || strings.HasPrefix(strings.ToLower(first), "skip to") || endLink.MatchString(first) && !footerStart.MatchString(lines[1].text) {
			return i
		}
	}

	if !(furniture(lines) || inlineFields.MatchString(first) || introduction.MatchString(first) && formAt(lines[1:])) {
		return 0
	}
	if strings.HasPrefix(first, "©") && !contactDetail.MatchString(first) && !jobEvidence.MatchString(first) {
		return 1
	}
	inForm := false
	for i, l := range lines[:min(32, len(lines))] {
		if i > 0 && jobStart.MatchString(l.text) {
			return i
		}
		if !formLine(l, &inForm) || applicationSentence(l.text) || contactDetail.MatchString(l.text) || jobEvidence.MatchString(l.text) || i > 0 && len(l.text) > 100 && !footerStart.MatchString(l.text) {
			break
		}
		if endControl.MatchString(l.text) && i+1 < len(lines) && !endControl.MatchString(lines[i+1].text) {
			return i + 1
		}
	}
	return 0
}

func cleanCareerText(text string) string {
	var lines []edgeLine
	for offset := 0; offset < len(text); {
		raw, _, _ := strings.Cut(text[offset:], "\n")
		if s := strings.TrimSpace(raw); s != "" {
			lines = append(lines, edgeLine{offset + strings.Index(raw, s), s})
		}
		offset += len(raw) + 1
	}
	lo := noticeEnd(lines)
	if lo == 0 {
		lo = leadingEnd(lines)
		if lo < len(lines) && lines[lo].start > len(text)/2 {
			lo = 0
		}
	}
	// Fast paths for notices and menus do not traverse the form scanner.
	for _, line := range lines[:lo] {
		if jobtext.ApplicationLimit(line.text) || applicationSentence(line.text) || contactDetail.MatchString(line.text) {
			lo = 0
			break
		}
	}
	if lo >= len(lines) {
		return text
	}

	start := lines[lo].start
	var prefix string
	// Each rejected candidate skips forward through its last protected line.
	for i := lo; i < len(lines); i++ {
		l := lines[i]
		pos := l.start
		if match := inlineFields.FindStringIndex(l.text); match != nil {
			pos += match[0]
		} else if !furniture(lines[i:]) && (len(lines)-i > 10 || noticeEnd(lines[i:]) == 0) {
			continue
		}
		if pos == l.start {
			j := i
			for j > lo && introduction.MatchString(lines[j-1].text) {
				j--
				pos = lines[j].start
			}
			if j > lo && checklistHeading.MatchString(lines[j-1].text) {
				continue
			}
		}
		body := prefix + strings.TrimSpace(text[start:pos])
		if !substantial(body) {
			continue
		}
		kept, blocked := applicationLines(lines[i:], l.text[max(0, pos-l.start):])
		if blocked >= 0 {
			if end := closedForm(lines[i:]); end > 0 && end <= blocked && pos <= l.start {
				prefix = body + "\n"
				start = lines[i+end].start
				lo = i + end
			}
			i += blocked
			continue
		}
		return body + kept
	}
	if lo > 0 && substantial(prefix+text[start:]) {
		return prefix + strings.TrimSpace(text[start:])
	}
	return text
}

func substantial(s string) bool {
	return utf8.RuneCountInString(s) >= 100 && len(strings.Fields(s)) >= 12
}

// A middle form needs both a definite end and an unambiguous interior.
// Never discard a free-text question, instructions or a field value here.
func closedForm(lines []edgeLine) int {
	if !nameField.MatchString(lines[0].label()) {
		return 0
	}
	contact, upload := false, false
	for i, l := range lines[:min(14, len(lines)-1)] {
		switch s := l.label(); {
		case nameField.MatchString(s), strings.EqualFold(s, "cover letter"), strings.EqualFold(s, "a valid phone number is required"):
		case contactField.MatchString(s):
			contact = true
		case strings.EqualFold(s, "attach resume"), strings.EqualFold(s, "attach cv"):
			upload = true
		case strings.EqualFold(s, "submit") && strings.EqualFold(lines[i+1].text, "close") && contact && upload:
			return i + 2
		default:
			return 0
		}
	}
	return 0
}

// Preserve contact lines verbatim. One concrete fact is enough to veto a
// cut. Also veto sustained prose or bullets without requiring English cues.
func applicationLines(lines []edgeLine, first string) (string, int) {
	var kept strings.Builder
	long, bullets := 0, 0
	cookies := false
	inForm := false
	for i, l := range lines {
		s := l.text
		if i == 0 {
			s = first
		}
		if strings.EqualFold(s, "job title") && i+1 < len(lines) && strings.HasPrefix(strings.ToLower(lines[i+1].text), "company") {
			continue
		}
		if strings.EqualFold(s, "choose job location") || strings.EqualFold(s, "select job location") {
			continue
		}
		if (contactDetail.MatchString(s) && !strings.HasPrefix(s, "ISO ")) || documentChoice.MatchString(s) {
			// An apparent upload heading with its own directions isn't a form.
			if i == 0 {
				return "", i
			}
			kept.WriteString("\n" + s)
			continue
		}
		// Keep the paragraph in place, including any continuation lines.
		if applicationSentence(s) || !formLine(edgeLine{text: s}, &inForm) {
			return "", i
		}
		if (footerStart.MatchString(s) || len(lines)-i <= 10 && noticeEnd(lines[i:]) > 0) && !jobEvidence.MatchString(s) {
			cookies = cookies || strings.Contains(strings.ToLower(s), "cookie")
			long = 0
			continue
		}
		if strings.HasPrefix(s, "• ") && navLabel.MatchString(strings.TrimSpace(strings.TrimLeft(s, "•"))) {
			continue
		}
		if strings.HasSuffix(s, "*") && !strings.ContainsAny(s, "0123456789") && (strings.HasPrefix(strings.ToLower(s), "present salary") || strings.HasPrefix(strings.ToLower(s), "present ctc")) {
			continue
		}
		heading := factHeading.MatchString(s) && !(cookies && strings.EqualFold(s, "analytics"))
		if jobEvidence.MatchString(s) || dutyLine.MatchString(s) || foreignText(s) || heading {
			if strings.EqualFold(s, "about us") && i > 0 && navLabel.MatchString(lines[i-1].text) && i+1 < len(lines) && navLabel.MatchString(lines[i+1].text) {
				continue
			}
			return "", i
		}
		words := len(strings.Fields(s))
		if words >= 12 && !strings.Contains(strings.ToLower(s), "download") {
			long++
		} else {
			long = 0
		}
		if (s[0] == '-' || s[0] == '*' || strings.HasPrefix(s, "•")) && len(s) > 6 {
			bullets++
		} else {
			bullets = 0
		}
		if long >= 3 || bullets >= 2 || words > 55 && !strings.Contains(strings.ToLower(s), "privacy policy") {
			return "", i
		}
	}
	return kept.String(), -1
}

func foreignText(s string) bool {
	return len(s) > 6 && strings.IndexFunc(s, func(r rune) bool { return unicode.IsLetter(r) && !unicode.In(r, unicode.Latin) }) >= 0
}

var (
	testimonial = regexp.MustCompile(`(?i)^(?:employee testimonials|what our employees say|hear from our team)\n[“"](?:working here|i (?:love|` +
		`enjoy) working here|my journey here)[^\n]{5,220}[”"]\n[—–-] [\pL. ]{2,45}$`)
	generalFAQ = regexp.MustCompile(`(?i)^(?:frequently asked questions|faqs?)\ncan i apply (?:for|to) (?:multiple|more than one) (?:roles?|positions?|` +
		`jobs?)\?\nyes[,!. —-]+(?:you can apply (?:for|to) (?:multiple|more than one) (?:roles?|positions?|jobs?)\.?)?$`)
)
