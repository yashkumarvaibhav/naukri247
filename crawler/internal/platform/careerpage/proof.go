package careerpage

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var (
	role              = regexp.MustCompile(`(?i)\b(engineers?|developers?|programmers?|architects?|sdets?|testers?|analysts?|scientists?|administrators?|devops|designers?|consultants?|interns?|internship|trainees?|leads?|managers?|executives?|specialists?|associates?|officers?|accountants?|recruiters?|coordinators?|technicians?|writers?|editors?|heads?|directors?|counsel(l?ors?)?|representatives?|assistants?|supervisors?|operators?|full[- ]?stack|sres?|sdes?|qas?|sales reps?|sdrs?)\b`)
	noise             = regexp.MustCompile(`(?i)^(hire|meet|how|why|what|about|our|become|learn|read|watch|download|contact|book|get|request|experience|working|develop|manage|ensure|build|create|ability|knowledge|minimum|you|we|as|the|for|to|and|is|are|in|looking|collaborate|join|apply|requirements?|responsibilities|qualifications?|must|strong|should|your|developers upgrading|let'?s|let\s+us|select|choose|filter(?:\s+by)?|sort(?:\s+by)?|search(?:\s+by)?|reports?\s+to|reporting\s+to|pick\s+up|built\s+for|intern\s+with\s+us$|lead\s+generation$)\b|^(?:category|categories|department|departments|location|locations|filter|filters)\s+(?:select|all)\b|^(?:roles?|positions?)\s+(?:of|for|in|at|with|as|like|including|such as)\b|\b(courses?|certifications?|training|case stud\w*|stor(y|ies)|testimonials?|webinars?|blogs?|services|outsourcing|staffing|interview questions?|academy|documentation|portal|community|pricing|login|resources|biography|profile|instructor|you will|must|should|years?\s+(?:of|in)|for (developers|engineers)|(head|branch|registered|corporate|regional|main) office|(?:job |current |career |internship )?(?:openings|opportunities|vacancies)|select\s+(?:category|categories|location|locations|department|departments|role|roles|job\s*type|team|teams|office|offices|country|city|experience|all)|(?:roles|openings|opportunities|vacancies)\s+(?:of|for|in|like|including|such as)|(?:explore|view|see|all|open|current|available|various|multiple|following)\s+roles|shape\s+the\s+future|\bof\s+leads\b)\b|\b(?:responsibilities(?:\s+include)?|qualifications?|requirements?)$|\b(?:experience|understanding|knowledge|proficiency|familiarity)\b(?:\s+(?:or|and)\s+\w+)*$|\bguidance$|^internships?$|[.!?]$`)
	pluralServiceLine = regexp.MustCompile(`(?i)\b(developers|designers|programmers|engineers|architects|consultants|testers|specialists|writers|analysts|technicians|administrators|experts|professionals|marketers)\s+in\s+([a-z][a-z .,-]{1,40})$`)
	nonCityQualifier  = regexp.MustCompile(`(?i)^(test|qa|training|action|residence|charge|house|general|production|operations|finance|healthcare|tech|it|ai|ml|cloud|data|security|java|python|react|angular|node|devops|sales|marketing)$`)
	prefix            = regexp.MustCompile(`(?i)^(\(?\d{1,6}(?:[).:\-–—/|]\s*|\s+[-–—/|]\s*)|(job )?(position|role|title|post)\s*:\s*|(?:urgent|now)\s+hiring\s*[|:\-–—•]+\s*)`)
	leadingCount      = regexp.MustCompile(`^(\d{1,3})\s+(\pL)`)
	trailingMetaChip  = regexp.MustCompile(`(?i)^(?:apply(?: now)?|view (?:role|details|job)|read more|learn more|know more|more details|full[- ]?time|part[- ]?time|work from (?:office|home)|wfh|on[- ]?site|onsite|hybrid|contract|permanent|\d+\s+openings?|urgent hiring|immediate joiners?|fresher hiring|\d+(?:\.\d+)?\s*[-–—]\s*\d+(?:\.\d+)?\s*lpa)$`)
	trailingParenWork = regexp.MustCompile(`(?i)\(\s*(?:work from (?:office|home)|wfh|on[- ]?site|onsite|hybrid|full[- ]?time|part[- ]?time|contract|permanent)\s*\)(?:\s+\d{1,2})?$`)
	trailingExpLabel  = regexp.MustCompile(`(?i)(?:^|\s|[-–—,|])(?:experience|exp\.?)\s*[:–—-]\s*(.+)$`)
	expRangePat       = `(?:\d+(?:\.\d+)?\s*(?:[-–—~]|to)\s*\d+(?:\.\d+)?\+?|\d+(?:\.\d+)?\s*\+?)`
	trailingExpParen  = regexp.MustCompile(`(?i)^(?:(?:experience|exp\.?)\s*[:–—-]?\s*)?(` + expRangePat + `\s*(?:years?|yrs?\.?|months?|mos\.?)(?:\s+(?:of\s+)?(?:experience|exp\.?))?|freshers?)$`)
	expNoteParen      = regexp.MustCompile(`(?i)^(?:experience|exp\.?)\s*[:–—-]?\s*(?:not mentioned|not specified|n/?a|none|tbd)$`)
	trailingExpBare   = regexp.MustCompile(`(?i)(?:[-–—,|]\s*|\s+)(` + expRangePat + `\s*(?:years?|yrs?\.?)(?:\s+(?:of\s+)?(?:experience|exp\.?))?)$`)
	trailingHavingExp = regexp.MustCompile(`(?i)\s+having\s+(?:hands[- ]?on\s+)?(?:experience|knowledge|skills?|expertise)\b.*$`)
	trailingLocLabel  = regexp.MustCompile(`(?i)(?:^|\s|[-–—,|])locations?\s*[:–—-]\s*(.+)$`)
	trailingLocBare   = regexp.MustCompile(`(?i)(?:^|\s)location\s+([^-–—|]+)$`)
	trailingCTASuffix = regexp.MustCompile(`(?i)(?:^|\s|[-–—,|])(?:apply(?: now)?|view (?:role|details|job)|read more|learn more|know more|more details|full[- ]?time|part[- ]?time)\b.*$`)
	duties            = regexp.MustCompile(`(?i)\b(responsibilit\w*|duties|requirements?|qualifications?|what you(.ll| will) (do|bring|need)|must[- ]have|skills? (required|needed)|required skills|key skills|job description|you will|we(.re| are) looking for|about the role|role description|your tasks)\b`)
	descEvidence      = regexp.MustCompile(`(?i)\b(skills?|skillset|experience|experienced|years?|yrs?|proficien\w*|expertise|knowledge of|familiarity with)\b`)
	experienceCue     = regexp.MustCompile(`(?i)\b(\d+\s*(?:\+|–|-|to)\s*\d*\s*(?:years?|yrs?)|(?:experience|exp)\s*[:–-]|\bfreshers?\b|\bentry[- ]level\b|\bmin(?:imum)?\s+\d+\s*(?:years?|yrs?))\b`)
	jobTypeCue        = regexp.MustCompile(`(?i)\b(full[- ]?time|part[- ]?time|internship|apprenticeship|freelance|permanent|work from (?:home|office)|wfh|on[- ]?site|onsite|hybrid)\b`)
	apply             = regexp.MustCompile(`(?i)\b(apply|send (us )?your (cv|resume)|submit (your )?(application|resume|cv)|send (your )?application|upload (your )?(resume|cv)|share your (cv|resume))\b|\[email\]|[\w.+-]+@[\w.-]+\.\w+`)
	empty             = regexp.MustCompile(`(?i)\b(no (current(ly)? |available |open |active |job )*(jobs?|openings?|positions?|vacancies|roles|opportunities)\b|currently (have )?no openings|not (currently )?hiring)\b`)
	locationLine      = regexp.MustCompile(`(?im)^\s*(?:(?:job|work|office) )?locations?\s*[:–-]\s*(?:\n\s*)?([^\n]{2,240})`)
	nonPlaceExact     = regexp.MustCompile(`(?i)^(across\b.*|all\b.*|any\b.*|select\b.*|choose\b.*|various\b.*|multiple\b.*|id:|locations?|city|cities|state|country|place|places|region|work mode|on[- ]?site|onsite|hybrid|full[- ]?time|part[- ]?time|contract|permanent|temporary|in[- ]?office|n/?a|none|null|tbd|tbu|not stated|unknown|others?|anywhere)$`)
	nonPlaceProse     = regexp.MustCompile(`(?i)\b(we|you|our|your|they|their|roles?|openings?|positions?|apply|click|view|more|hiring|talent|experience|years?|yrs?|flexibility|anywhere|resumes|work\s*timing|business\s*hours)\b`)
	unnamedProse      = regexp.MustCompile(`(?i)\b(willingness|travel\w*|frequently|across|options?|relocate|immediately|built|actions?|wipe|retire|sync|restart|candidates?|only|leader|operations?|monitor\w*|identify|spirit|collaborate|communication|proficiency|exposure|reviewed|focus|attach|send|department|private limited|pvt\.?\s*ltd|development|guidance)\b`)
	locLabelPrefix    = regexp.MustCompile(`(?i)^(?:work\s*type|mode\s*of\s*work|job\s*type)\s*[:–-]\s*`)
	locWorkWrapper    = regexp.MustCompile(`(?i)^(?:on[- ]?site|onsite|hybrid|in[- ]?office)\s*\(([^()]+)\)$`)
	hybridWorkModel   = regexp.MustCompile(`(?i)\s*\(\s*hybrid\s+working\s+model\s*\)`)
	remoteWorkPhrase  = regexp.MustCompile(`(?i)\bremote\s+work\b`)
	usCityState       = regexp.MustCompile(`^[A-Za-z][A-Za-z .'-]{1,40},\s*(?:AL|AK|AZ|AR|CA|CO|CT|DE|DC|FL|GA|HI|ID|IL|IN|IA|KS|KY|LA|ME|MD|MA|MI|MN|MS|MO|MT|NE|NV|NH|nj|NJ|NM|NY|NC|ND|OH|OK|OR|PA|RI|SC|SD|TN|TX|UT|VT|VA|WA|WV|WI|WY)$`)
	uuidOrDigits      = regexp.MustCompile(`^(?:\d+|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[0-9a-fA-F]{16,})$`)
	symbolRepl        = strings.NewReplacer("×", " ", "✕", " ", "✖", " ", "📍", " ", "📌", " ", "🏢", " ", "🌐", " ", "→", " ", "↗", " ", "🕓", " ", "🕒", " ", "⏰", " ", "\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "", "\u00ad", "")
	bengaloreWord     = regexp.MustCompile(`(?i)\bbengalore\b`)
	locParenCode      = regexp.MustCompile(`\s*[(\[]([^()\[\]]{1,30})[)\]]`)
	locCodePrefix     = regexp.MustCompile(`(?i)^(?:code|id|ref)\s*[:#-]`)
	trailingPIN       = regexp.MustCompile(`\s*[-–—,]?\s*\b\d{6}\b$`)
	multiConjSep      = regexp.MustCompile(`(?i)(?:,\s*(?:and|or)\s+|\s+(?:and|or|&)\s+)`)
	multiSlashSep     = regexp.MustCompile(`\s+/\s+`)
)

type titleInfo struct{ title, exp, place string }

var cityCanon = map[string]string{
	"bengaluru": "bengaluru", "bangalore": "bengaluru", "bengalore": "bengaluru", "hyderabad": "hyderabad", "secunderabad": "hyderabad", "hyderbad": "hyderabad",
	"chennai": "chennai", "madras": "chennai", "pune": "pune", "poona": "pune", "mumbai": "mumbai", "bombay": "mumbai", "navi mumbai": "navi mumbai", "thane": "thane",
	"gurugram": "gurugram", "gurgaon": "gurugram", "noida": "noida", "greater noida": "noida", "faridabad": "faridabad", "ghaziabad": "ghaziabad",
	"new delhi": "delhi", "delhi": "delhi", "delhi ncr": "delhi", "ncr": "delhi", "kolkata": "kolkata", "calcutta": "kolkata",
	"ahmedabad": "ahmedabad", "gandhinagar": "gandhinagar", "coimbatore": "coimbatore", "kochi": "kochi", "cochin": "kochi", "kakkanad": "kakkanad",
	"kozhikode": "kozhikode", "calicut": "kozhikode", "thiruvananthapuram": "thiruvananthapuram", "trivandrum": "thiruvananthapuram",
	"jaipur": "jaipur", "indore": "indore", "vadodara": "vadodara", "baroda": "vadodara", "mysuru": "mysuru", "mysore": "mysuru",
	"nagpur": "nagpur", "bhubaneswar": "bhubaneswar", "visakhapatnam": "visakhapatnam", "vizag": "visakhapatnam",
	"chandigarh": "chandigarh", "mohali": "mohali", "surat": "surat", "lucknow": "lucknow", "thrissur": "thrissur",
	"madurai": "madurai", "nashik": "nashik", "goa": "goa", "panaji": "panaji", "fatorda": "fatorda", "margao": "margao",
	"vijayawada": "vijayawada", "kolhapur": "kolhapur", "mangaluru": "mangaluru", "mangalore": "mangaluru",
	"guwahati": "guwahati", "bhopal": "bhopal", "patna": "patna", "ranchi": "ranchi", "dehradun": "dehradun",
	"hubballi": "hubballi", "hubli": "hubballi", "belagavi": "belagavi", "belgaum": "belagavi", "vellore": "vellore",
	"tiruchirappalli": "tiruchirappalli", "trichy": "tiruchirappalli", "tirupati": "tirupati", "rajkot": "rajkot", "agra": "agra",
	"varanasi": "varanasi", "shamshabad": "shamshabad", "alappuzha": "alappuzha", "raipur": "raipur",
	"london": "london", "new york": "new york", "toronto": "toronto", "berlin": "berlin", "dubai": "dubai", "abu dhabi": "abu dhabi",
	"singapore": "singapore", "kuala lumpur": "kuala lumpur", "colombo": "colombo", "manila": "manila",
	"hsinchu": "hsinchu", "tainan": "tainan", "riyadh": "riyadh", "warrenville": "warrenville", "naperville": "naperville",
}

var stateNames = map[string]bool{
	"andhra pradesh": true, "arunachal pradesh": true, "assam": true, "bihar": true, "chhattisgarh": true, "goa": true,
	"gujarat": true, "haryana": true, "himachal pradesh": true, "jharkhand": true, "karnataka": true, "kerala": true,
	"madhya pradesh": true, "maharashtra": true, "manipur": true, "meghalaya": true, "mizoram": true, "nagaland": true,
	"odisha": true, "orissa": true, "punjab": true, "rajasthan": true, "sikkim": true, "tamil nadu": true,
	"telangana": true, "tripura": true, "uttar pradesh": true, "uttarakhand": true, "west bengal": true, "delhi": true,
	"jammu and kashmir": true, "ladakh": true, "puducherry": true, "pondicherry": true,
}

var countryNames = map[string]bool{
	"india": true, "bharat": true, "uk": true, "united kingdom": true, "usa": true, "united states": true,
	"canada": true, "singapore": true, "malaysia": true, "sri lanka": true, "philippines": true, "australia": true,
	"brazil": true, "germany": true, "uae": true, "united arab emirates": true, "france": true, "ireland": true,
	"netherlands": true, "japan": true, "china": true, "taiwan": true, "saudi arabia": true, "zimbabwe": true,
	"italy": true, "indonesia": true, "vietnam": true, "thailand": true, "new zealand": true, "poland": true,
	"sweden": true, "switzerland": true, "israel": true, "south africa": true, "europe": true,
}

func clean(s string) string {
	return strings.Join(strings.Fields(symbolClean(s)), " ")
}

func symbolClean(s string) string {
	return strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "", "\u00ad", "").Replace(s)
}

func trimLeadingSigns(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsSymbol(r) || strings.ContainsRune("-–—|•·→↗»›★*:#", r)
	})
}

func isPluralServiceLine(s string) bool {
	m := pluralServiceLine.FindStringSubmatch(s)
	return len(m) >= 3 && !nonCityQualifier.MatchString(strings.TrimSpace(m[2]))
}

func isPlaceToken(raw string) bool {
	if raw == "US" || raw == "U.S." || raw == "U.S.A." {
		return true
	}
	low := strings.ToLower(strings.TrimSpace(raw))
	return low == "remote" || low == "wfh" || low == "hybrid" || low == "work from home" ||
		cityCanon[low] != "" || stateNames[low] || countryNames[low]
}

// hasKnownPlace reports whether s is or contains a known city, state, country, or remote marker.
func hasKnownPlace(s string) bool {
	if usCityState.MatchString(strings.TrimSpace(s)) {
		return true
	}
	for _, tok := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' }) {
		if tok == "US" || tok == "U.S." || tok == "U.S.A." {
			return true
		}
	}
	words := normWords(s)
	for i := 0; i < len(words); i++ {
		for span := 3; span >= 1; span-- {
			if i+span > len(words) {
				continue
			}
			phrase := strings.Join(words[i:i+span], " ")
			if phrase != "us" && isPlaceToken(phrase) {
				return true
			}
		}
	}
	return false
}

func isPlacePart(p string) bool {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return false
	}
	if isPlaceToken(trimmed) || usCityState.MatchString(trimmed) {
		return true
	}
	for _, sep := range []string{" - ", " – ", " — ", "/"} {
		if strings.Contains(trimmed, sep) {
			for _, sub := range strings.Split(trimmed, sep) {
				if !isPlacePart(sub) {
					return false
				}
			}
			return true
		}
	}
	words := strings.Fields(trimmed)
	if len(words) >= 2 && len(words) <= 5 {
		for i := 0; i < len(words); {
			matched := false
			for span := min(3, len(words)-i); span >= 1; span-- {
				if isPlaceToken(strings.Join(words[i:i+span], " ")) {
					i += span
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
		return true
	}
	return false
}

func isPurePlace(raw string) bool {
	s := cleanLocation(raw)
	if s == "" || role.MatchString(s) || duties.MatchString(s) || experienceCue.MatchString(s) || nonPlaceProse.MatchString(s) || unnamedProse.MatchString(s) {
		return false
	}
	parts := splitMultiPlaceParts(s)
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		if !isPlacePart(p) {
			return false
		}
	}
	return true
}

func hasPrepositionBefore(head string) bool {
	fields := strings.Fields(strings.ToLower(strings.TrimRight(head, " \t-–—|,")))
	if len(fields) == 0 {
		return false
	}
	switch fields[len(fields)-1] {
	case "of", "for", "to", "from", "in", "at", "with", "across", "and", "&":
		return true
	}
	return false
}

func unmatchedOpenParen(s string) int {
	var stack []int
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			stack = append(stack, i)
		case ')':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(stack) > 0 {
		return stack[len(stack)-1]
	}
	return -1
}

var cutParenTail = regexp.MustCompile(`(?i)^(?:\d|exp\.?\b|experience\b|work from\b|onsite\b|on[- ]?site\b|hybrid\b|full[- ]?time\b|part[- ]?time\b)`)

func trimTrailingTitleDangles(s string) string {
	for {
		before := s
		s = strings.TrimRight(s, " \t-–—|•·→>:,/;(")
		if idx := unmatchedOpenParen(s); idx >= 0 {
			tail := strings.TrimSpace(s[idx+1:])
			if tail == "" || cutParenTail.MatchString(tail) {
				s = s[:idx]
			}
		}
		s = strings.TrimRight(s, " \t-–—|•·→>:,/;(")
		for _, word := range []string{" to", " or", " and"} {
			if idx := len(s) - len(word); idx > 0 && strings.EqualFold(s[idx:], word) {
				s = strings.TrimRight(s[:idx], " \t,")
			}
		}
		if s == before {
			return clean(s)
		}
	}
}

func title(s string) string { return parseTitle(s).title }

func parseTitle(raw string) titleInfo {
	s := clean(normalize.Title(raw))
	if len(s) > 220 {
		return titleInfo{}
	}
	s = trimLeadingSigns(prefix.ReplaceAllString(trimLeadingSigns(s), ""))
	if m := leadingCount.FindStringSubmatchIndex(s); m != nil {
		if n, err := strconv.Atoi(s[m[2]:m[3]]); err == nil && n < 200 {
			s = s[m[4]:]
		}
	}
	s = trimLeadingSigns(s)

	var info titleInfo
	for range 12 {
		s = trimTrailingTitleDangles(s)
		if s == "" {
			break
		}
		prev := s

		if idx := strings.LastIndexAny(s, "|•·"); idx >= 0 {
			head := strings.TrimSpace(s[:idx])
			_, size := utf8.DecodeRuneInString(s[idx:])
			tail := strings.TrimSpace(s[idx+size:])
			if tail == "" {
				s = head
				continue
			}
			if m := trailingExpLabel.FindStringSubmatch(tail); m != nil {
				if val := strings.TrimSpace(m[1]); val != "" && info.exp == "" && !isPlaceholder(val) {
					info.exp = val
				}
				s = head
				continue
			}
			if trailingExpParen.MatchString(tail) {
				if info.exp == "" {
					info.exp = tail
				}
				s = head
				continue
			}
			if trailingMetaChip.MatchString(tail) {
				s = head
				continue
			}
			if isPurePlace(tail) {
				if info.place == "" {
					info.place = tail
				}
				s = head
				continue
			}
		}

		if loc := trailingExpLabel.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			if val := strings.TrimSpace(s[loc[2]:loc[3]]); val != "" && info.exp == "" && !isPlaceholder(val) {
				info.exp = val
			}
			s = s[:loc[0]]
			continue
		}
		for _, re := range []*regexp.Regexp{trailingLocLabel, trailingLocBare} {
			if loc := re.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
				if val := strings.TrimSpace(s[loc[2]:loc[3]]); isPurePlace(val) {
					if info.place == "" {
						info.place = val
					}
					s = s[:loc[0]]
					goto nextIter
				}
			}
		}
		if loc := trailingCTASuffix.FindStringIndex(s); loc != nil && loc[0] > 0 {
			s = s[:loc[0]]
			continue
		}
		if loc := trailingHavingExp.FindStringIndex(s); loc != nil && loc[0] > 0 && role.MatchString(s[:loc[0]]) {
			s = s[:loc[0]]
			continue
		}
		if loc := trailingParenWork.FindStringIndex(s); loc != nil && loc[0] > 0 {
			s = s[:loc[0]]
			continue
		}
		if strings.HasSuffix(s, ")") {
			if open := matchingOpenParen(s); open > 0 {
				inner, head := strings.TrimSpace(s[open+1:len(s)-1]), strings.TrimSpace(s[:open])
				if m := trailingExpParen.FindStringSubmatch(inner); m != nil && role.MatchString(head) {
					if info.exp == "" {
						info.exp = strings.TrimSpace(m[1])
					}
					s = head
					continue
				}
				if expNoteParen.MatchString(inner) && role.MatchString(head) {
					s = head
					continue
				}
				if isPurePlace(inner) && role.MatchString(head) {
					if info.place == "" {
						info.place = inner
					}
					s = head
					continue
				}
			}
		}
		if loc := trailingExpBare.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			if head := strings.TrimSpace(s[:loc[0]]); role.MatchString(head) {
				if info.exp == "" {
					info.exp = strings.TrimSpace(s[loc[2]:loc[3]])
				}
				s = head
				continue
			}
		}
		if head, place, ok := splitTrailingPlace(s); ok {
			if info.place == "" {
				info.place = place
			}
			s = head
			continue
		}
		if s == prev {
			break
		}
	nextIter:
	}

	s = trimTrailingTitleDangles(s)
	if idx := unmatchedOpenParen(s); idx > 0 {
		s += ")"
	}
	if len(s) > 110 || len(strings.Fields(s)) > 13 || !role.MatchString(s) || isNonJobTitle(s) {
		return titleInfo{}
	}
	info.title = s
	return info
}

func isNonJobTitle(s string) bool {
	// Graduate Engineer Trainee is a short role. Keep filtering "Get ..." calls to action.
	if s == "GET" {
		return false
	}
	if noise.MatchString(s) || isPluralServiceLine(s) {
		return true
	}
	if experienceCue.MatchString(s) {
		loc := experienceCue.FindStringIndex(s)
		before := strings.TrimSpace(s[:loc[0]])
		matched := s[loc[0]:loc[1]]
		if (before == "" || isPurePlace(before)) && !strings.HasPrefix(strings.ToLower(matched), "fresher") {
			return true
		}
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '|' || r == '/' || r == ',' })
	if len(parts) >= 2 {
		allMeta := true
		for _, part := range parts {
			p := strings.TrimSpace(part)
			if p != "" && !jobTypeCue.MatchString(p) && !trailingMetaChip.MatchString(p) {
				allMeta = false
				break
			}
		}
		if allMeta {
			return true
		}
	}
	return false
}

// splitTrailingPlace detaches a pure-place tail from s after a separator or space boundary.
func splitTrailingPlace(s string) (head, place string, ok bool) {
	for i := 0; i < len(s); i++ {
		sepLen := 0
		switch {
		case i > 0 && s[i] == ',' && i+1 < len(s):
			sepLen = 1
		case i > 0 && (s[i-1] == ' ' || s[i-1] == ')') && s[i] == '-' && i+1 < len(s) && s[i+1] == ' ':
			sepLen = 1
		case i > 0 && s[i-1] == ' ' && (strings.HasPrefix(s[i:], "– ") || strings.HasPrefix(s[i:], "— ")):
			_, sepLen = utf8.DecodeRuneInString(s[i:])
		case i > 0 && s[i] == ' ' && !hasPrepositionBefore(s[:i]):
			tail, h := strings.TrimSpace(s[i+1:]), strings.TrimSpace(s[:i])
			if h != "" && role.MatchString(h) && isPurePlace(tail) && hasKnownPlace(tail) {
				return h, cleanLocation(tail), true
			}
			continue
		}
		if sepLen > 0 {
			h, tail := strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+sepLen:])
			if h != "" && role.MatchString(h) && isPurePlace(tail) {
				return h, cleanLocation(tail), true
			}
		}
	}
	return "", "", false
}

func matchingOpenParen(s string) int {
	depth := 0
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func stripLocationCode(s string) string {
	return locParenCode.ReplaceAllStringFunc(s, func(match string) string {
		inner := strings.TrimSpace(match)
		if len(inner) >= 2 {
			inner = strings.TrimSpace(inner[1 : len(inner)-1])
		}
		if strings.Contains(inner, "_") ||
			(!strings.ContainsAny(inner, " \t") && strings.ContainsAny(inner, "0123456789")) ||
			locCodePrefix.MatchString(inner) {
			return ""
		}
		return match
	})
}

func capitalizeLeadingPlace(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r != utf8.RuneError && unicode.IsLower(r) {
		return string(unicode.ToUpper(r)) + s[size:]
	}
	return s
}

// cleanLocation strips UI symbols, location codes, PINs, and rejects generic labels or prose.
func cleanLocation(s string) string {
	s = symbolClean(symbolRepl.Replace(s))
	s = locLabelPrefix.ReplaceAllString(clean(s), "")
	if m := locWorkWrapper.FindStringSubmatch(s); m != nil {
		s = m[1]
	}
	s = hybridWorkModel.ReplaceAllString(s, "")
	s = remoteWorkPhrase.ReplaceAllString(s, "Remote")
	s = stripLocationCode(s)
	s = bengaloreWord.ReplaceAllString(s, "Bengaluru")
	if strings.ContainsAny(s, "•·") {
		var kept []string
		for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == '•' || r == '·' }) {
			if part = clean(part); part != "" && !experienceCue.MatchString(part) && !jobTypeCue.MatchString(part) {
				kept = append(kept, part)
			}
		}
		s = strings.Join(kept, ", ")
	}
	s = strings.Trim(clean(s), " -–—|/:,;•·")
	s = trailingPIN.ReplaceAllString(s, "")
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
	if letters < 2 || nonPlaceExact.MatchString(s) || nonPlaceProse.MatchString(s) {
		return ""
	}
	return capitalizeLeadingPlace(s)
}

func splitMultiPlaceParts(s string) []string {
	const jkPlaceholder = "Jammu\x00Kashmir"
	protected := strings.ReplaceAll(strings.ReplaceAll(s, "Jammu and Kashmir", jkPlaceholder), "jammu and kashmir", jkPlaceholder)
	protected = multiConjSep.ReplaceAllString(protected, ",")
	protected = multiSlashSep.ReplaceAllString(protected, ",")
	var parts []string
	for _, part := range strings.Split(protected, ",") {
		if part = strings.TrimSpace(strings.ReplaceAll(part, jkPlaceholder, "Jammu and Kashmir")); part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func shouldSplitMultiPlace(seg string) []string {
	if !strings.Contains(seg, ",") && !multiConjSep.MatchString(seg) && !multiSlashSep.MatchString(seg) {
		return nil
	}
	if usCityState.MatchString(strings.TrimSpace(seg)) {
		return nil
	}
	// Preserve "City, Country" before an alternative like ", or Remote".
	if m := multiConjSep.Split(seg, -1); len(m) >= 2 && strings.Contains(seg, ",") {
		allValid := true
		for _, rawChunk := range m {
			chunk := cleanLocation(rawChunk)
			if chunk == "" || (!isPlacePart(chunk) && !isPlacePart(strings.ReplaceAll(chunk, ",", ""))) {
				allValid = false
				break
			}
		}
		if allValid && !strings.Contains(m[len(m)-1], ",") {
			if c := cleanLocation(m[0]); c != "" && strings.Contains(c, ",") && !shouldSplitSameKind(m[0]) {
				var out []string
				for _, rawChunk := range m {
					if cl := cleanLocation(rawChunk); cl != "" {
						out = append(out, cl)
					}
				}
				if len(out) >= 2 {
					return out
				}
			}
		}
	}
	parts := splitMultiPlaceParts(seg)
	if len(parts) < 2 {
		return nil
	}
	// Rejoin "City, ST" pairs (e.g. "Silicon Valley, CA").
	var merged []string
	for i := 0; i < len(parts); i++ {
		if i+1 < len(parts) {
			pair := strings.TrimSpace(parts[i]) + ", " + strings.TrimSpace(parts[i+1])
			if usCityState.MatchString(pair) {
				merged = append(merged, pair)
				i++
				continue
			}
		}
		merged = append(merged, parts[i])
	}
	if len(merged) < 2 {
		return nil
	}
	citiesSeen, statesSeen, countriesSeen := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var out []string
	for _, part := range merged {
		c := cleanLocation(part)
		if c == "" {
			return nil
		}
		low := strings.ToLower(c)
		switch {
		case usCityState.MatchString(c):
			citiesSeen[low] = true
			out = append(out, c)
		case cityCanon[low] != "":
			citiesSeen[cityCanon[low]] = true
			out = append(out, c)
		case stateNames[low]:
			statesSeen[low] = true
			out = append(out, c)
		case countryNames[low] || c == "US":
			countriesSeen[low] = true
			out = append(out, c)
		case low == "remote" || low == "wfh" || low == "work from home":
			out = append(out, c)
		case low == "hybrid":
		default:
			return nil
		}
	}
	hasConj := multiConjSep.MatchString(seg) || multiSlashSep.MatchString(seg)
	if len(out) >= 2 && (len(citiesSeen) >= 2 || len(statesSeen) >= 2 || len(countriesSeen) >= 2 ||
		(hasConj && len(citiesSeen)+len(statesSeen)+len(countriesSeen) >= 1)) {
		return out
	}
	return nil
}

func shouldSplitSameKind(s string) bool {
	parts := strings.Split(s, ",")
	if len(parts) < 2 {
		return false
	}
	cities := 0
	for _, p := range parts {
		if cityCanon[strings.ToLower(strings.TrimSpace(p))] != "" {
			cities++
		}
	}
	return cities >= 2
}

var (
	largeNum          = regexp.MustCompile(`\b\d{3,5}\b`)
	unnamedLeadPhrase = regexp.MustCompile(`(?i)^(?:with|for|at|by|from|to|in|on|of|join|grow|work\s+with|build|partner|connect)\s+`)
)

func isUnnamedPlaceSegment(c string) bool {
	if c == "" || role.MatchString(c) || duties.MatchString(c) || apply.MatchString(c) || unnamedProse.MatchString(c) || unnamedLeadPhrase.MatchString(c) || largeNum.MatchString(c) || !hasKnownPlace(c) {
		return false
	}
	if (strings.HasSuffix(c, ".") && len(strings.Fields(c)) >= 4) || (len(strings.Fields(c)) > 5 && !strings.Contains(c, ",")) {
		return false
	}
	nonPlaceWords := 0
	for _, w := range normWords(c) {
		if isPlaceToken(w) || w == "us" || w == "in" || w == "at" || w == "on" || w == "or" || w == "and" || w == "work" || w == "from" || w == "office" || w == "home" || w == "onsite" || w == "city" || w == "hills" || w == "park" || w == "govt" || w == "cyberpark" || w == "hitec" || w == "ts" || w == "ka" || w == "uk" {
			continue
		}
		nonPlaceWords++
	}
	return nonPlaceWords <= 3
}

func splitLocations(raw string) []string { return splitPlaceText(raw, true) }

// splitPlaceText splits multi-place strings while enforcing that unnamed lines only
// accept known cities, states, countries, or remote markers.
func splitPlaceText(raw string, named bool) []string {
	raw = clean(normalize.Title(symbolRepl.Replace(raw)))
	if raw == "" {
		return nil
	}
	coarse := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '|' || r == ';' || r == '•' || r == '·' || r == '\n'
	})
	var out []string
	seen := map[string]bool{}
	add := func(v string) {
		if c := cleanLocation(v); c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	for _, seg := range coarse {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		if (experienceCue.MatchString(seg) || (jobTypeCue.MatchString(seg) && !strings.EqualFold(seg, "work from home") && !strings.EqualFold(seg, "remote"))) &&
			!(named && !nonPlaceExact.MatchString(seg) && !experienceCue.MatchString(seg)) &&
			!hasKnownPlace(seg) {
			continue
		}
		if parts := shouldSplitMultiPlace(seg); len(parts) > 0 {
			for _, part := range parts {
				add(part)
			}
			continue
		}
		c := cleanLocation(seg)
		if c == "" || (!named && !isUnnamedPlaceSegment(c)) {
			continue
		}
		add(c)
	}
	return out
}

func locationsFromText(text string) []string {
	for _, m := range locationLine.FindAllStringSubmatch(text, -1) {
		if locs := splitPlaceText(m[1], true); len(locs) > 0 {
			return locs
		}
	}
	return nil
}

func locateAll(p *platform.Posting, locs []string) {
	p.Locations = nil
	for _, loc := range locs {
		if c := cleanLocation(loc); c != "" {
			p.Locations = append(p.Locations, platform.Location{Text: c})
		}
	}
}

func identify(p *platform.Posting) {
	if p.SourceJobID != "" {
		return
	}
	locParts := make([]string, 0, len(p.Locations))
	for _, l := range p.Locations {
		locParts = append(locParts, platform.JoinFields(l.Text, l.Country))
	}
	p.SourceJobID = digest(strings.ToLower(p.Title), strings.ToLower(strings.Join(locParts, "|")), strings.ToLower(p.Experience))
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
	sa, sb, common := map[string]bool{}, map[string]bool{}, 0
	for _, w := range wa {
		sa[w] = true
	}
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

func isOpaqueID(seg string) bool { return uuidOrDigits.MatchString(seg) }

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
