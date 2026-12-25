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
	noise             = regexp.MustCompile(`(?i)^(hire|meet|how|why|what|about|our|become|learn|read|watch|download|contact|book|get|request|experience|working|develop|manage|ensure|build|create|ability|knowledge|minimum|you|we|as|the|for|to|and|is|are|in|looking|collaborate|join|apply|requirements?|responsibilities|qualifications|must|strong|should|your|developers upgrading|let'?s|let\s+us|select|choose|filter(?:\s+by)?|sort(?:\s+by)?|search(?:\s+by)?)\b|^(?:category|categories|department|departments|location|locations|filter|filters)\s+(?:select|all)\b|^(?:roles?|positions?)\s+(?:of|for|in|at|with|as|like|including|such as)\b|\b(courses?|certifications?|training|case stud\w*|stor(y|ies)|testimonials?|webinars?|blogs?|services|outsourcing|staffing|interview questions?|academy|documentation|portal|community|pricing|login|resources|biography|profile|instructor|you will|must|should|years? of|for (developers|engineers)|(head|branch|registered|corporate|regional|main) office|(?:job |current |career |internship )?(?:openings|opportunities|vacancies)|select\s+(?:category|categories|location|locations|department|departments|role|roles|job\s*type|team|teams|office|offices|country|city|experience|all)|(?:roles|openings|opportunities|vacancies)\s+(?:of|for|in|like|including|such as)|(?:explore|view|see|all|open|current|available|various|multiple|following)\s+roles|shape\s+the\s+future)\b|^internships?$|[.!?]$`)
	pluralServiceLine = regexp.MustCompile(`(?i)\b(developers|designers|programmers|engineers|architects|consultants|testers|specialists|writers|analysts|technicians|administrators|experts|professionals|marketers)\s+in\s+([a-z][a-z .,-]{1,40})$`)
	nonCityQualifier  = regexp.MustCompile(`(?i)^(test|qa|training|action|residence|charge|house|general|production|operations|finance|healthcare|tech|it|ai|ml|cloud|data|security|java|python|react|angular|node|devops|sales|marketing)$`)
	prefix            = regexp.MustCompile(`(?i)^(\(?\d{1,6}(?:[).:\-–—/|]\s*|\s+[-–—/|]\s*)|(job )?(position|role|title|post)\s*:\s*)`)
	leadingCount      = regexp.MustCompile(`^(\d{1,3})\s+(\pL)`)
	trailingCTA       = regexp.MustCompile(`(?i)^(?:apply(?: now)?|view (?:role|details|job)|read more|learn more|know more|more details|full[- ]?time|part[- ]?time|work from (?:office|home)|wfh|on[- ]?site|onsite|hybrid|contract|permanent|\d+\s+openings?)$`)
	trailingParenWork = regexp.MustCompile(`(?i)\(\s*(?:work from (?:office|home)|wfh|on[- ]?site|onsite|hybrid|full[- ]?time|part[- ]?time|contract|permanent)\s*\)(?:\s+\d{1,2})?$`)
	trailingExpLabel  = regexp.MustCompile(`(?i)(?:^|\s|[-–—,|])(?:experience|exp\.?)\s*[:–—-]\s*(.+)$`)
	trailingExpParen  = regexp.MustCompile(`(?i)^(?:(?:experience|exp\.?)\s*[:–—-]?\s*)?((?:\d+(?:\.\d+)?\s*(?:[-–—~]|to)\s*\d+(?:\.\d+)?|\d+(?:\.\d+)?\s*\+?)\s*(?:years?|yrs?\.?|months?|mos\.?)(?:\s+(?:of\s+)?(?:experience|exp\.?))?|freshers?)$`)
	trailingExpValue  = regexp.MustCompile(`(?i)^(?:(?:\d+(?:\.\d+)?\s*(?:[-–—~]|to)\s*\d+(?:\.\d+)?|\d+(?:\.\d+)?\s*\+?)\s*(?:years?|yrs?\.?|months?|mos\.?)(?:\s+(?:of\s+)?(?:experience|exp\.?))?|freshers?)$`)
	trailingExpBare   = regexp.MustCompile(`(?i)(?:[-–—,|]\s*|\s+)((?:\d+(?:\.\d+)?\s*(?:[-–—~]|to)\s*\d+(?:\.\d+)?|\d+(?:\.\d+)?\s*\+?)\s*(?:years?|yrs?\.?)(?:\s+(?:of\s+)?(?:experience|exp\.?))?)$`)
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
	city              = regexp.MustCompile(`(?i)\b(india|bengaluru|bangalore|bengalore|hyderabad|secunderabad|chennai|madras|pune|mumbai|bombay|navi mumbai|thane|gurgaon|gurugram|noida|greater noida|faridabad|ghaziabad|new delhi|delhi ncr|delhi|kolkata|calcutta|ahmedabad|gandhinagar|coimbatore|kochi|cochin|kakkanad|trivandrum|thiruvananthapuram|jaipur|indore|vadodara|baroda|mysore|mysuru|nagpur|bhubaneswar|visakhapatnam|vizag|chandigarh|mohali|surat|lucknow|calicut|kozhikode|thrissur|madurai|nashik|goa|panaji|vijayawada|mangaluru|mangalore|guwahati|bhopal|patna|ranchi|dehradun|hubballi|hubli|belagavi|belgaum|vellore|tiruchirappalli|trichy|tirupati|gujarat|karnataka|maharashtra|tamil nadu|telangana|kerala|west bengal|uttar pradesh|rajasthan|haryana|punjab|odisha|madhya pradesh|andhra pradesh|remote|london|uk|usa|united states|canada|singapore|kuala lumpur|malaysia|colombo|sri lanka|manila|philippines|new york|toronto|berlin|australia|brazil|germany|dubai|abu dhabi)\b`)
	nonPlaceExact     = regexp.MustCompile(`(?i)^(across\b.*|all\b.*|any\b.*|select\b.*|choose\b.*|various\b.*|multiple\b.*|id:|locations?|city|cities|state|country|place|places|region|work mode|on[- ]?site|onsite|hybrid|full[- ]?time|part[- ]?time|contract|permanent|temporary|n/?a|none|null|tbd|tbu|not stated|unknown|others?|anywhere)$`)
	nonPlaceProse     = regexp.MustCompile(`(?i)\b(we|you|our|your|they|their|roles?|openings?|positions?|apply|click|view|more|hiring|talent|experience|years?|yrs?)\b`)
	uuidOrDigits      = regexp.MustCompile(`^(?:\d+|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[0-9a-fA-F]{16,})$`)
	symbolRepl        = strings.NewReplacer("×", " ", "✕", " ", "✖", " ", "📍", " ", "📌", " ", "🏢", " ", "🌐", " ", "→", " ", "↗", " ")
	bengaloreWord     = regexp.MustCompile(`(?i)\bbengalore\b`)
	locParenCode      = regexp.MustCompile(`\s*[(\[]([^()\[\]]{1,30})[)\]]`)
	locCodePrefix     = regexp.MustCompile(`(?i)^(?:code|id|ref)\s*[:#-]`)
)

type titleInfo struct {
	title string
	exp   string
	place string
}

var cityCanon = map[string]string{
	"bengaluru": "bengaluru", "bangalore": "bengaluru", "bengalore": "bengaluru",
	"hyderabad": "hyderabad", "secunderabad": "hyderabad",
	"chennai": "chennai", "madras": "chennai",
	"pune": "pune", "poona": "pune",
	"mumbai": "mumbai", "bombay": "mumbai", "navi mumbai": "navi mumbai", "thane": "thane",
	"gurugram": "gurugram", "gurgaon": "gurugram",
	"noida": "noida", "greater noida": "noida", "faridabad": "faridabad", "ghaziabad": "ghaziabad",
	"new delhi": "delhi", "delhi": "delhi", "delhi ncr": "delhi", "ncr": "delhi",
	"kolkata": "kolkata", "calcutta": "kolkata",
	"ahmedabad": "ahmedabad", "gandhinagar": "gandhinagar",
	"coimbatore": "coimbatore",
	"kochi": "kochi", "cochin": "kochi", "kakkanad": "kakkanad",
	"kozhikode": "kozhikode", "calicut": "kozhikode",
	"thiruvananthapuram": "thiruvananthapuram", "trivandrum": "thiruvananthapuram",
	"jaipur": "jaipur", "indore": "indore",
	"vadodara": "vadodara", "baroda": "vadodara",
	"mysuru": "mysuru", "mysore": "mysuru",
	"nagpur": "nagpur", "bhubaneswar": "bhubaneswar",
	"visakhapatnam": "visakhapatnam", "vizag": "visakhapatnam",
	"chandigarh": "chandigarh", "mohali": "mohali",
	"surat": "surat", "lucknow": "lucknow", "thrissur": "thrissur",
	"madurai": "madurai", "nashik": "nashik", "goa": "goa", "panaji": "panaji",
	"vijayawada": "vijayawada",
	"mangaluru": "mangaluru", "mangalore": "mangaluru",
	"guwahati": "guwahati", "bhopal": "bhopal", "patna": "patna", "ranchi": "ranchi",
	"dehradun": "dehradun", "hubballi": "hubballi", "hubli": "hubballi",
	"belagavi": "belagavi", "belgaum": "belagavi", "vellore": "vellore",
	"tiruchirappalli": "tiruchirappalli", "trichy": "tiruchirappalli", "tirupati": "tirupati",
	"rajkot": "rajkot", "agra": "agra", "varanasi": "varanasi",
	"london": "london", "new york": "new york", "toronto": "toronto", "berlin": "berlin",
	"dubai": "dubai", "abu dhabi": "abu dhabi", "singapore": "singapore",
	"kuala lumpur": "kuala lumpur", "colombo": "colombo", "manila": "manila",
}

var stateNames = map[string]bool{
	"andhra pradesh": true, "arunachal pradesh": true, "assam": true, "bihar": true,
	"chhattisgarh": true, "goa": true, "gujarat": true, "haryana": true,
	"himachal pradesh": true, "jharkhand": true, "karnataka": true, "kerala": true,
	"madhya pradesh": true, "maharashtra": true, "manipur": true, "meghalaya": true,
	"mizoram": true, "nagaland": true, "odisha": true, "orissa": true, "punjab": true,
	"rajasthan": true, "sikkim": true, "tamil nadu": true, "telangana": true,
	"tripura": true, "uttar pradesh": true, "uttarakhand": true, "west bengal": true,
	"delhi": true, "jammu and kashmir": true, "ladakh": true, "puducherry": true, "pondicherry": true,
}

var countryNames = map[string]bool{
	"india": true, "bharat": true, "uk": true, "united kingdom": true, "usa": true, "us": true,
	"united states": true, "canada": true, "singapore": true, "malaysia": true, "sri lanka": true,
	"philippines": true, "australia": true, "brazil": true, "germany": true, "uae": true,
	"united arab emirates": true, "france": true, "ireland": true, "netherlands": true,
	"japan": true, "china": true, "indonesia": true, "vietnam": true, "thailand": true,
	"new zealand": true, "poland": true, "sweden": true, "switzerland": true,
	"israel": true, "south africa": true,
}

var bareCityTail = regexp.MustCompile(`(?i)\b(?:bengaluru|bangalore|bengalore|hyderabad|secunderabad|chennai|madras|pune|mumbai|bombay|navi mumbai|thane|gurugram|gurgaon|noida|greater noida|faridabad|ghaziabad|new delhi|delhi ncr|delhi|kolkata|calcutta|ahmedabad|gandhinagar|coimbatore|kochi|cochin|kakkanad|thiruvananthapuram|trivandrum|jaipur|indore|vadodara|baroda|mysuru|mysore|nagpur|bhubaneswar|visakhapatnam|vizag|chandigarh|mohali|surat|lucknow|kozhikode|calicut|thrissur|madurai|nashik|goa|panaji|vijayawada|mangaluru|mangalore|guwahati|bhopal|patna|ranchi|dehradun|london|new york|toronto|berlin|dubai|abu dhabi|singapore|kuala lumpur|colombo|manila|remote)\b(?:\s*(?:[-–—,/]\s*|\s+and\s+|\s+&\s+)(?:india|uk|united kingdom|usa|united states|canada|singapore|malaysia|sri lanka|philippines|australia|brazil|germany|uae|karnataka|maharashtra|tamil nadu|telangana|kerala|gujarat|uttar pradesh|haryana|west bengal|rajasthan|goa|delhi|bengaluru|bangalore|bengalore|hyderabad|chennai|pune|mumbai|gurugram|gurgaon|noida|kolkata|kochi|kozhikode|remote))*$`)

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

func stripUnmatchedOpenParen(s string) string {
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
		s = s[:stack[len(stack)-1]]
	}
	return s
}

func isPlacePart(p string) bool {
	low := strings.ToLower(strings.TrimSpace(p))
	if low == "" {
		return false
	}
	if low == "remote" || low == "wfh" || low == "hybrid" || cityCanon[low] != "" || stateNames[low] || countryNames[low] {
		return true
	}
	for _, sep := range []string{" - ", " – ", " — "} {
		if strings.Contains(low, sep) {
			subs := strings.Split(low, sep)
			for _, sub := range subs {
				if !isPlacePart(sub) {
					return false
				}
			}
			return true
		}
	}
	rem := strings.TrimSpace(city.ReplaceAllString(low, ""))
	return rem == "" && city.MatchString(low)
}

func isPurePlace(raw string) bool {
	s := cleanLocation(raw)
	if s == "" || role.MatchString(s) || duties.MatchString(s) || experienceCue.MatchString(s) || nonPlaceProse.MatchString(s) {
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
	case "of", "for", "to", "from", "in", "at", "across", "and", "&":
		return true
	}
	return false
}

func trimTrailingTitleDangles(s string) string {
	for {
		before := s
		s = strings.TrimRight(s, " \t-–—|•·→>:,/;(")
		s = stripUnmatchedOpenParen(s)
		s = strings.TrimRight(s, " \t-–—|•·→>:,/;(")
		if idx := len(s) - 3; idx > 0 && strings.EqualFold(s[idx:], " to") {
			s = s[:idx]
		}
		if s == before {
			return clean(s)
		}
	}
}

func title(s string) string {
	return parseTitle(s).title
}

func parseTitle(raw string) titleInfo {
	s := clean(normalize.Title(raw))
	if len(s) > 220 {
		return titleInfo{}
	}
	s = trimLeadingSigns(s)
	s = trimLeadingSigns(prefix.ReplaceAllString(s, ""))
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

		// 1. Pipe / bullet separated metadata segment at the end.
		if idx := strings.LastIndexAny(s, "|•·"); idx >= 0 {
			head := strings.TrimSpace(s[:idx])
			_, size := utf8.DecodeRuneInString(s[idx:])
			tail := strings.TrimSpace(s[idx+size:])
			if tail == "" {
				s = head
				continue
			}
			if m := trailingExpLabel.FindStringSubmatch(tail); m != nil {
				val := strings.TrimSpace(m[1])
				if val != "" && info.exp == "" && !isPlaceholder(val) {
					info.exp = val
				}
				s = head
				continue
			}
			if trailingExpValue.MatchString(tail) {
				if info.exp == "" {
					info.exp = tail
				}
				s = head
				continue
			}
			if trailingCTA.MatchString(tail) {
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

		// 2. Trailing Experience: / Location: / CTA suffix.
		if loc := trailingExpLabel.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			val := strings.TrimSpace(s[loc[2]:loc[3]])
			if val != "" && info.exp == "" && !isPlaceholder(val) {
				info.exp = val
			}
			s = s[:loc[0]]
			continue
		}
		if loc := trailingLocLabel.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			val := strings.TrimSpace(s[loc[2]:loc[3]])
			if isPurePlace(val) {
				if info.place == "" {
					info.place = val
				}
				s = s[:loc[0]]
				continue
			}
		}
		if loc := trailingLocBare.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			val := strings.TrimSpace(s[loc[2]:loc[3]])
			if isPurePlace(val) {
				if info.place == "" {
					info.place = val
				}
				s = s[:loc[0]]
				continue
			}
		}
		if loc := trailingCTASuffix.FindStringIndex(s); loc != nil && loc[0] > 0 {
			s = s[:loc[0]]
			continue
		}

		// 3. Trailing parenthesized work-mode (+ optional trailing count), experience, or place.
		if loc := trailingParenWork.FindStringIndex(s); loc != nil && loc[0] > 0 {
			s = s[:loc[0]]
			continue
		}
		if strings.HasSuffix(s, ")") {
			if open := matchingOpenParen(s); open > 0 {
				inner := strings.TrimSpace(s[open+1 : len(s)-1])
				head := strings.TrimSpace(s[:open])
				if m := trailingExpParen.FindStringSubmatch(inner); m != nil && role.MatchString(head) {
					if info.exp == "" {
						info.exp = strings.TrimSpace(m[1])
					}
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

		// 4. Trailing unbracketed experience range/years.
		if loc := trailingExpBare.FindStringSubmatchIndex(s); loc != nil && loc[0] > 0 {
			head := strings.TrimSpace(s[:loc[0]])
			if role.MatchString(head) {
				if info.exp == "" {
					info.exp = strings.TrimSpace(s[loc[2]:loc[3]])
				}
				s = head
				continue
			}
		}

		// 5. Trailing place (bare city/city-country tail first so "Goa - India" stays together, then separated tail).
		if loc := bareCityTail.FindStringIndex(s); loc != nil && loc[0] > 0 {
			head := strings.TrimSpace(s[:loc[0]])
			tail := strings.TrimSpace(s[loc[0]:])
			if !hasPrepositionBefore(head) && role.MatchString(head) && isPurePlace(tail) {
				if info.place == "" {
					info.place = tail
				}
				s = head
				continue
			}
		}
		if sep := lastPlaceSeparator(s); sep > 0 {
			head := strings.TrimSpace(s[:sep])
			_, size := utf8.DecodeRuneInString(s[sep:])
			tail := strings.TrimSpace(s[sep+size:])
			if isPurePlace(tail) && role.MatchString(head) {
				if info.place == "" {
					info.place = tail
				}
				s = head
				continue
			}
		}

		if s == prev {
			break
		}
	}

	s = trimTrailingTitleDangles(s)
	if len(s) > 110 || len(strings.Fields(s)) > 13 || !role.MatchString(s) || noise.MatchString(s) || isPluralServiceLine(s) {
		return titleInfo{}
	}
	info.title = s
	return info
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

func lastPlaceSeparator(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case '-', ',':
			// Skip dashes inside "Goa - India" when an earlier separator exists?
			// Check the full tail from the earliest valid place separator on the right.
			if i > 0 && s[i-1] == ' ' && i+1 < len(s) && s[i+1] == ' ' || s[i] == ',' {
				return i
			}
		}
		if i >= 2 && (strings.HasPrefix(s[i:], "–") || strings.HasPrefix(s[i:], "—")) {
			if i > 0 && s[i-1] == ' ' {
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

// cleanLocation strips UI symbols, location codes, and rejects generic labels or prose that are not places.
func cleanLocation(s string) string {
	s = symbolRepl.Replace(s)
	s = stripLocationCode(s)
	s = bengaloreWord.ReplaceAllString(s, "Bengaluru")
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

var (
	multiAndSep   = regexp.MustCompile(`(?i)\s+(?:and|&)\s+`)
	multiSlashSep = regexp.MustCompile(`\s+/\s+`)
)

func splitMultiPlaceParts(s string) []string {
	const jkPlaceholder = "Jammu\x00Kashmir"
	protected := strings.ReplaceAll(s, "Jammu and Kashmir", jkPlaceholder)
	protected = strings.ReplaceAll(protected, "jammu and kashmir", jkPlaceholder)
	protected = multiAndSep.ReplaceAllString(protected, ",")
	protected = multiSlashSep.ReplaceAllString(protected, ",")
	rawParts := strings.Split(protected, ",")
	var parts []string
	for _, part := range rawParts {
		part = strings.TrimSpace(strings.ReplaceAll(part, jkPlaceholder, "Jammu and Kashmir"))
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func shouldSplitMultiPlace(seg string) []string {
	if !strings.Contains(seg, ",") && !multiAndSep.MatchString(seg) && !multiSlashSep.MatchString(seg) {
		return nil
	}
	parts := splitMultiPlaceParts(seg)
	if len(parts) < 2 {
		return nil
	}
	citiesSeen := map[string]bool{}
	statesSeen := map[string]bool{}
	countriesSeen := map[string]bool{}
	for _, part := range parts {
		c := cleanLocation(part)
		if c == "" {
			return nil
		}
		low := strings.ToLower(c)
		if canon := cityCanon[low]; canon != "" {
			citiesSeen[canon] = true
			continue
		}
		if stateNames[low] {
			statesSeen[low] = true
			continue
		}
		if countryNames[low] {
			countriesSeen[low] = true
			continue
		}
		if low == "remote" || low == "wfh" || low == "hybrid" {
			continue
		}
		return nil
	}
	hasConjunction := multiAndSep.MatchString(seg) || multiSlashSep.MatchString(seg)
	if len(citiesSeen) >= 2 || len(statesSeen) >= 2 || len(countriesSeen) >= 2 ||
		(hasConjunction && len(citiesSeen)+len(statesSeen)+len(countriesSeen) >= 2) {
		return parts
	}
	return nil
}

// splitLocations splits multi-place strings at pipes, semicolons, bullets, and
// multi-city/state lists while keeping hierarchical addresses intact.
func splitLocations(raw string) []string {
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
		c := cleanLocation(v)
		if c == "" || seen[c] {
			return
		}
		seen[c] = true
		out = append(out, c)
	}
	for _, seg := range coarse {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		if (experienceCue.MatchString(seg) || jobTypeCue.MatchString(seg)) && !city.MatchString(seg) {
			continue
		}
		if parts := shouldSplitMultiPlace(seg); len(parts) > 0 {
			for _, part := range parts {
				add(part)
			}
			continue
		}
		add(seg)
	}
	return out
}

func locationsFromText(text string) []string {
	for _, m := range locationLine.FindAllStringSubmatch(text, -1) {
		if locs := splitLocations(m[1]); len(locs) > 0 {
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
	p.SourceJobID = digest(strings.ToLower(p.Title), strings.ToLower(strings.Join(locParts, "|")))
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
