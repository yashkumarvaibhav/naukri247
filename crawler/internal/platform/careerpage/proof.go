package careerpage

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var (
	role              = regexp.MustCompile(`(?i)\b(engineers?|developers?|programmers?|architects?|sdets?|testers?|analysts?|scientists?|administrators?|devops|designers?|consultants?|interns?|internship|trainees?|leads?|managers?|executives?|specialists?|associates?|officers?|accountants?|recruiters?|coordinators?|technicians?|writers?|editors?|heads?|directors?|counsel(l?ors?)?|representatives?|assistants?|supervisors?|operators?|full[- ]?stack|sres?|sdes?|qas?|sales reps?|sdrs?)\b`)
	noise             = regexp.MustCompile(`(?i)^(hire|meet|how|why|what|about|our|become|learn|read|watch|download|contact|book|get|request|experience|working|develop|manage|ensure|build|create|ability|knowledge|minimum|you|we|as|the|for|to|and|is|are|in|looking|collaborate|join|apply|requirements?|responsibilities|qualifications|must|strong|should|your|developers upgrading)\b|\b(courses?|certifications?|training|case stud\w*|stor(y|ies)|testimonials?|webinars?|blogs?|services|outsourcing|staffing|interview questions?|academy|documentation|portal|community|pricing|login|resources|biography|profile|instructor|you will|must|should|years? of|for (developers|engineers)|(head|branch|registered|corporate|regional|main) office|(?:job |current |career |internship )?(?:openings|opportunities|vacancies))\b|^internships?$|[.!?]$`)
	pluralServiceLine = regexp.MustCompile(`(?i)\b(developers|designers|programmers|engineers|architects|consultants|testers|specialists|writers|analysts|technicians|administrators|experts|professionals|marketers)\s+in\s+([a-z][a-z .,-]{1,40})$`)
	nonCityQualifier  = regexp.MustCompile(`(?i)^(test|qa|training|action|residence|charge|house|general|production|operations|finance|healthcare|tech|it|ai|ml|cloud|data|security|java|python|react|angular|node|devops|sales|marketing)$`)
	prefix            = regexp.MustCompile(`(?i)^(\(?\d{1,6}(?:[).:\-–—/|]\s*|\s+[-–—/|]\s*)|(job )?(position|role|title|post)\s*:\s*)`)
	suffix            = regexp.MustCompile(`(?i)\b(apply|view (role|details|job)|read more|learn more|know more|more details|full[- ]time|location:|experience:|\d+\+? years?)\b.*$`)
	duties            = regexp.MustCompile(`(?i)\b(responsibilit\w*|duties|requirements?|qualifications?|what you(.ll| will) (do|bring|need)|must[- ]have|skills? (required|needed)|required skills|key skills|job description|you will|we(.re| are) looking for|about the role|role description|your tasks)\b`)
	descEvidence      = regexp.MustCompile(`(?i)\b(skills?|skillset|experience|experienced|years?|yrs?|proficien\w*|expertise|knowledge of|familiarity with)\b`)
	experienceCue     = regexp.MustCompile(`(?i)\b(\d+\s*(?:\+|–|-|to)\s*\d*\s*(?:years?|yrs?)|(?:experience|exp)\s*[:–-]|\bfreshers?\b|\bentry[- ]level\b|\bmin(?:imum)?\s+\d+\s*(?:years?|yrs?))\b`)
	jobTypeCue        = regexp.MustCompile(`(?i)\b(full[- ]?time|part[- ]?time|internship|apprenticeship|freelance|permanent|work from (?:home|office)|wfh|on[- ]?site|onsite|hybrid)\b`)
	apply             = regexp.MustCompile(`(?i)\b(apply|send (us )?your (cv|resume)|submit (your )?(application|resume|cv)|send (your )?application|upload (your )?(resume|cv)|share your (cv|resume))\b|\[email\]|[\w.+-]+@[\w.-]+\.\w+`)
	empty             = regexp.MustCompile(`(?i)\b(no (current(ly)? |available |open |active |job )*(jobs?|openings?|positions?|vacancies|roles|opportunities)\b|currently (have )?no openings|not (currently )?hiring)\b`)
	locationLine      = regexp.MustCompile(`(?im)^\s*(?:(?:job|work|office) )?locations?\s*[:–-]\s*(?:\n\s*)?([^\n|;•]{2,95})`)
	city              = regexp.MustCompile(`(?i)\b(india|bengaluru|bangalore|hyderabad|chennai|pune|mumbai|gurgaon|gurugram|noida|new delhi|delhi|kolkata|ahmedabad|coimbatore|kochi|cochin|trivandrum|thiruvananthapuram|jaipur|indore|vadodara|mysore|mysuru|nagpur|bhubaneswar|visakhapatnam|vizag|chandigarh|mohali|surat|lucknow|calicut|kozhikode|thrissur|madurai|nashik|goa|vijayawada|remote|london|uk|usa|united states|canada|singapore|new york|toronto|berlin|australia|brazil|germany|dubai)\b`)
	nonPlaceExact     = regexp.MustCompile(`(?i)^(across\b.*|all\b.*|any\b.*|select\b.*|choose\b.*|various\b.*|multiple\b.*|id:|locations?|city|cities|state|country|place|places|region|work mode|on[- ]?site|onsite|hybrid|full[- ]?time|part[- ]?time|contract|permanent|temporary|n/?a|none|null|tbd|tbu|not stated|unknown|others?|anywhere)$`)
	nonPlaceProse     = regexp.MustCompile(`(?i)\b(we|you|our|your|they|their|roles?|openings?|positions?|apply|click|view|more|hiring|talent|experience|years?|yrs?)\b`)
	uuidOrDigits      = regexp.MustCompile(`^(?:\d+|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[0-9a-fA-F]{16,})$`)
	symbolRepl        = strings.NewReplacer("×", " ", "✕", " ", "✖", " ", "📍", " ", "📌", " ", "🏢", " ", "🌐", " ", "→", " ", "↗", " ")
)

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func trimLeadingSigns(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsSymbol(r) || strings.ContainsRune("-–—|•·→↗»›★*:#", r)
	})
}

func isPluralServiceLine(s string) bool {
	m := pluralServiceLine.FindStringSubmatch(s)
	if len(m) < 3 {
		return false
	}
	place := strings.TrimSpace(m[2])
	return !nonCityQualifier.MatchString(place)
}

func title(s string) string {
	s = clean(normalize.Title(s))
	if len(s) > 220 {
		return ""
	}
	s = trimLeadingSigns(s)
	s = trimLeadingSigns(prefix.ReplaceAllString(s, ""))
	s = strings.Trim(s, " -–|•→>:*")
	s = strings.Trim(suffix.ReplaceAllString(s, ""), " -–|•→>:,(")
	if len(s) > 110 || len(strings.Fields(s)) > 13 || !role.MatchString(s) || noise.MatchString(s) || isPluralServiceLine(s) {
		return ""
	}
	return s
}

// cleanLocation strips UI symbols and rejects generic labels or prose that are not places.
func cleanLocation(s string) string {
	s = symbolRepl.Replace(s)
	if strings.ContainsAny(s, "•·") {
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == '•' || r == '·' })
		var kept []string
		for _, part := range parts {
			part = clean(part)
			if part == "" || experienceCue.MatchString(part) || jobTypeCue.MatchString(part) {
				continue
			}
			kept = append(kept, part)
		}
		s = strings.Join(kept, ", ")
	}
	s = clean(s)
	s = strings.Trim(s, " -–—|/:,;•·")
	if len(s) < 2 || len(s) > 90 || len(strings.Fields(s)) > 10 {
		return ""
	}
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 2 {
		return ""
	}
	if nonPlaceExact.MatchString(s) || nonPlaceProse.MatchString(s) {
		return ""
	}
	return s
}

func location(text string) string {
	for _, m := range locationLine.FindAllStringSubmatch(text, -1) {
		if loc := cleanLocation(m[1]); loc != "" {
			return loc
		}
	}
	return ""
}

func locate(p *platform.Posting, loc string) {
	if loc = cleanLocation(loc); loc != "" {
		p.Locations = []platform.Location{{Text: loc}}
	}
}

func identify(p *platform.Posting) {
	if p.SourceJobID != "" {
		return
	}
	loc := ""
	if len(p.Locations) > 0 {
		loc = platform.JoinFields(p.Locations[0].Text, p.Locations[0].Country)
	}
	p.SourceJobID = digest(strings.ToLower(p.Title), strings.ToLower(loc))
}

func normWords(s string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}

// titlesMatch reports whether two job titles refer to the same role by containment or shared words.
func titlesMatch(a, b string) bool {
	wa, wb := normWords(a), normWords(b)
	if len(wa) == 0 || len(wb) == 0 {
		return false
	}
	na, nb := strings.Join(wa, " "), strings.Join(wb, " ")
	if na == nb || strings.ReplaceAll(na, " ", "") == strings.ReplaceAll(nb, " ", "") {
		return true
	}
	if (len(na) >= 4 && strings.Contains(nb, na)) || (len(nb) >= 4 && strings.Contains(na, nb)) {
		return true
	}
	if strings.Contains(" "+nb+" ", " "+na+" ") || strings.Contains(" "+na+" ", " "+nb+" ") {
		return true
	}
	sa := map[string]bool{}
	for _, w := range wa {
		sa[w] = true
	}
	sb := map[string]bool{}
	common := 0
	for _, w := range wb {
		if !sb[w] {
			sb[w] = true
			if sa[w] {
				common++
			}
		}
	}
	return common >= 2 && (common*2 >= max(len(sa), len(sb)) || common*3 >= min(len(sa), len(sb))*2)
}

func isOpaqueID(seg string) bool {
	return uuidOrDigits.MatchString(seg)
}

// slugTitle extracts a candidate role title from a job URL path for link discovery only.
func slugTitle(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := len(segs) - 1; i >= 0; i-- {
		seg := segs[i]
		if seg == "" || isOpaqueID(seg) {
			continue
		}
		words := strings.Fields(strings.NewReplacer("-", " ", "_", " ", "+", " ").Replace(seg))
		for len(words) > 0 && isOpaqueID(words[len(words)-1]) {
			words = words[:len(words)-1]
		}
		if t := title(strings.Join(words, " ")); t != "" {
			return t
		}
		break
	}
	return ""
}
