package skills

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

//go:embed registry.json
var registry []byte

// LoadExtraction shares an immutable dictionary across crawler and archive
// readers. It never seeds aliases from the classifier.
func LoadExtraction() *Dictionary { return extractionDictionary() }

var extractionDictionary = sync.OnceValue(func() *Dictionary {
	var doc struct {
		Skills []struct {
			Skill
			JobKind     string
			KeepLiteral []string
		}
		Context []struct {
			Aliases            []string
			Near, Pattern, Not string
			Strict             bool
		}
	}
	if err := json.Unmarshal(registry, &doc); err != nil {
		panic(err)
	}
	d := &Dictionary{
		extraction: true, jobKind: map[string]string{}, keepLiteral: map[string][]string{},
		cat: map[string]string{}, alias: map[string]string{}, amb: map[string]bool{},
		context: map[string]*regexp.Regexp{}, negative: map[string]*regexp.Regexp{},
		strict: map[string]bool{"go": true, "c": true, "r": true},
		width:  map[string]int{},
	}
	for _, s := range doc.Skills {
		d.list = append(d.list, s.Skill)
		if len(s.KeepLiteral) != 0 {
			d.keepLiteral[s.Name] = s.KeepLiteral
		}
		switch s.JobKind {
		case "field", "craft":
			d.jobKind[s.Name] = s.JobKind
		case "", "specific":
		default:
			panic("unknown job skill kind: " + s.JobKind)
		}
		d.cat[s.Name] = s.Category
		for _, a := range append([]string{s.Name}, s.Aliases...) {
			key := registryKey(a)
			if key == "" || d.alias[key] != "" {
				panic("duplicate or empty registry spelling: " + a)
			}
			d.alias[key] = s.Name
			first, _, _ := strings.Cut(key, " ")
			d.width[first] = max(d.width[first], 1+strings.Count(key, " "))
			d.amb[key] = key == "go" || key == "c" || key == "r"
		}
	}
	for owner, names := range d.keepLiteral {
		for _, name := range names {
			if d.cat[name] == "" || name == owner {
				panic("invalid overlapping skill for " + owner + ": " + name)
			}
		}
	}
	for _, rule := range doc.Context {
		if len(rule.Aliases) == 0 || (rule.Near != "" && rule.Pattern != "") ||
			(rule.Near == "" && rule.Pattern == "" && rule.Not == "") {
			panic("context must declare aliases and one cue or negative pattern")
		}
		var re, neg *regexp.Regexp
		if pattern := rule.Pattern; rule.Near != "" || pattern != "" {
			if rule.Near != "" {
				cue := "(?:" + rule.Near + ")"
				pattern = cue + ` (?:\S+ ){0,4}@|@ (?:\S+ ){0,4}` + cue
			}
			re = regexp.MustCompile(`(?:^| )(?:` + pattern + `)(?: |$)`)
		}
		if rule.Not != "" {
			neg = regexp.MustCompile(`(?:^| )(?:` + rule.Not + `)(?: |$)`)
		}
		for _, key := range rule.Aliases {
			if d.alias[key] == "" || d.context[key] != nil || d.negative[key] != nil {
				panic("invalid context spelling: " + key)
			}
			if re != nil {
				d.context[key] = re
			}
			if neg != nil {
				d.negative[key] = neg
			}
			if rule.Strict {
				d.strict[key] = true
			}
			d.amb[key] = true
		}
	}
	return d
})

// PreferredOnly applies to job evidence. Profile selections and the classifier
// have no weighting policy. Only a primary role can make a craft core work.
func (d *Dictionary) PreferredOnly(name, primary string) bool {
	kind := d.jobKind[name]
	return kind == "field" || kind == "craft" && primary != "product_management" && primary != "technical_program"
}

// Preserve the punctuation used by ProfileCatalog.norm and profile.ts,
// including the leading dot in .NET and the slash in PL/SQL.
func registryKey(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune("+#./", r)
	}), " ")
}

var (
	schemeURLRE     = regexp.MustCompile(`(?i)\b(?:https?|ftp)://[^\s<>"'()\[\]{},;]+`)
	mailtoRE        = regexp.MustCompile(`(?i)\bmailto:[^\s<>"'()\[\]{},;]+`)
	wwwURLRE        = regexp.MustCompile(`(?i)(^|[\s(<"'])www\.[a-z0-9-]+(?:\.[a-z0-9-]+)+(?:/[^\s<>"'()\[\]{},;]*)?`)
	emailRE         = regexp.MustCompile(`(?i)[a-z0-9._%+-]*@[a-z0-9-]+(?:\.[a-z0-9-]+)+`)
	hostLinkRE      = regexp.MustCompile(`(?i)\b[a-z0-9-]+(?:\.[a-z0-9-]+)+\.(?:com|org|net|edu|gov|io|ai|co|in|tech|dev|sh)(?:/[^\s<>"'()\[\]{},;]*)?`)
	pathLinkRE      = regexp.MustCompile(`(?i)\b[a-z0-9-]+\.(?:com|org|edu|gov|io|ai|co|in|tech|dev|sh)/[^\s<>"'()\[\]{},;]+`)
	degreeStartRE   = regexp.MustCompile(`(?i)\b(?:(?:bachelor|master)(?:['’]?s|s)?\s*(?:[-–—:]|\bin\b)|(?:doctorate|ph\.?d\.?|b\.?\s?tech|m\.?\s?tech|b\.?\s?sc|m\.?\s?sc|b\.?\s?e\.|m\.?\s?e\.|b\.?\s?a\.|m\.?\s?a\.|bca|mca|mba|bs/ms|b\.?s\.?/m\.?s\.?|degree|diploma|major)\s*(?:[-–—:]|\bin\b)|(?:bs|ms)\s+\bin\b)`)
	degreeStopRE    = regexp.MustCompile(`(?i)^(?:with|plus|having|equivalent|experience|exp|skills?|knowledge|proficien\w*|expertise|familiar\w*|understanding|background|strong|solid|good|hands-on|using|years?|yrs?|must|required|preferred|ability|who|that|where|working|building|developing|seeking)$`)
	degreeRelatedRE = regexp.MustCompile(`(?i)^(?:related|similar|allied)$`)
	degreeFieldTail = regexp.MustCompile(`(?i)^(?:fields?|disciplines?|areas?|subjects?|majors?|programs?|streams?|domains?)$`)
)

func stripLinksAndEmails(line string) string {
	line = schemeURLRE.ReplaceAllString(line, " ")
	line = mailtoRE.ReplaceAllString(line, " ")
	line = wwwURLRE.ReplaceAllString(line, "${1} ")
	line = emailRE.ReplaceAllString(line, " ")
	line = hostLinkRE.ReplaceAllString(line, " ")
	return pathLinkRE.ReplaceAllString(line, " ")
}

func readWord(s string, pos int) (string, int) {
	end := pos
	for end < len(s) {
		r, size := utf8.DecodeRuneInString(s[end:])
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '\'' && r != '’' && r != '+' && r != '#' && r != '-' {
			break
		}
		end += size
	}
	return s[pos:end], end
}

func skipDegreeSep(s string, pos int) int {
	for pos < len(s) {
		r, size := utf8.DecodeRuneInString(s[pos:])
		if !strings.ContainsRune(" \t,/-–—&", r) {
			break
		}
		pos += size
	}
	return pos
}

func advanceDegreeSpan(s string, pos int) int {
	for pos < len(s) {
		pos = skipDegreeSep(s, pos)
		if pos >= len(s) {
			break
		}
		r, _ := utf8.DecodeRuneInString(s[pos:])
		if strings.ContainsRune(".;:()[]\n!?", r) || unicode.IsDigit(r) {
			break
		}
		if loc := degreeStartRE.FindStringIndex(s[pos:]); loc != nil && loc[0] == 0 {
			break
		}
		w, next := readWord(s, pos)
		if w == "" || degreeStopRE.MatchString(w) {
			break
		}
		if strings.EqualFold(w, "and") || strings.EqualFold(w, "or") {
			peekPos := skipDegreeSep(s, next)
			if peekPos >= len(s) {
				break
			}
			pr, _ := utf8.DecodeRuneInString(s[peekPos:])
			if strings.ContainsRune(".;:()[]\n!?", pr) || unicode.IsDigit(pr) {
				break
			}
			if loc := degreeStartRE.FindStringIndex(s[peekPos:]); loc != nil && loc[0] == 0 {
				break
			}
			nw, _ := readWord(s, peekPos)
			if nw == "" || degreeStopRE.MatchString(nw) {
				break
			}
			pos = next
			continue
		}
		if degreeRelatedRE.MatchString(w) {
			pos = next
			peekPos := skipDegreeSep(s, pos)
			if nw, tailEnd := readWord(s, peekPos); degreeFieldTail.MatchString(nw) {
				pos = tailEnd
			}
			break
		}
		pos = next
	}
	return pos
}

func stripDegreeFields(line string) string {
	var b strings.Builder
	cur := 0
	for cur < len(line) {
		loc := degreeStartRE.FindStringIndex(line[cur:])
		if loc == nil {
			b.WriteString(line[cur:])
			break
		}
		start, pos := cur+loc[0], cur+loc[1]
		b.WriteString(line[cur:start])
		pos = advanceDegreeSpan(line, pos)
		b.WriteString(" , ")
		cur = pos
	}
	return b.String()
}

// URLs and file paths are not lists. Recognize slash-bearing terms such as
// CI/CD even when they appear within a longer compact list.
func (d *Dictionary) slashItems(lowerChunk, origChunk string) ([]string, []string) {
	if !strings.Contains(lowerChunk, "/") || d.width[lowerChunk] != 0 {
		return []string{lowerChunk}, []string{origChunk}
	}
	if strings.Contains(lowerChunk, "//") || strings.HasPrefix(lowerChunk, "/") && strings.Count(lowerChunk, "/") > 1 {
		return nil, nil
	}
	parts := strings.Split(lowerChunk, "/")
	origParts := strings.Split(origChunk, "/")
	if len(origParts) != len(parts) {
		origParts = parts
	}
	var items, origItems []string
	for i := 0; i < len(parts); i++ {
		item := parts[i]
		orig := origParts[i]
		if i+1 < len(parts) {
			if pair := item + "/" + parts[i+1]; d.width[pair] != 0 {
				item = pair
				orig = orig + "/" + origParts[i+1]
				i++
			}
		}
		items = append(items, item)
		origItems = append(origItems, orig)
	}
	return items, origItems
}

var (
	certColonRE = regexp.MustCompile(`(?i)\b((?:microsoft|aws|hashicorp|oracle|google\s+cloud|red\s+hat|mongodb|databricks|snowflake|tableau|unity|sas|confluent|elastic|f5|cisco|linux\s+foundation)\s+certified(?:\s+(?:professional|associate|expert|specialist))?)\s*:\s*`)
	listMarkers = strings.NewReplacer(",", " , ", "(", " , ", ")", " , ", ";", " , ", "[", " , ", "]", " , ", ":", " , ", "|", " , ")
)

// Keep list boundaries separately so proximity cues can see adjacent items
// but a phrase cannot consume them ("AWS, Lambda" vs "AWS Lambda").
func (d *Dictionary) registryTokens(line string) ([]string, []bool, []string) {
	cleaned := certColonRE.ReplaceAllString(stripDegreeFields(stripLinksAndEmails(line)), "$1 ")
	var words, cased []string
	var boundary []bool
	split := true
	for _, origChunk := range strings.FieldsFunc(listMarkers.Replace(cleaned), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune("+#./,", r)
	}) {
		if origChunk == "," {
			split = true
			continue
		}
		origChunk = strings.TrimRight(origChunk, ".")
		lowerChunk := strings.ToLower(origChunk)
		items, origItems := d.slashItems(lowerChunk, origChunk)
		for j, item := range items {
			if j > 0 {
				split = true
			}
			if item == "" {
				continue
			}
			words = append(words, item)
			cased = append(cased, origItems[j])
			boundary = append(boundary, split)
			split = false
		}
	}
	return words, boundary, cased
}

func (d *Dictionary) versionBase(tok string) string {
	end := len(tok)
	for end > 0 && tok[end-1] >= '0' && tok[end-1] <= '9' {
		end--
	}
	if end == len(tok) || end < 2 {
		return ""
	}
	base := tok[:end]
	if d.alias[base] == "" || d.amb[base] {
		return ""
	}
	return base
}

func isListConnector(tok string) bool {
	return tok == "and" || tok == "or" || tok == "&"
}

func isListIntro(tok string) bool {
	switch tok {
	case "with", "using", "like", "including", "as", "in", "of", "from", "via", "e.g":
		return true
	}
	return false
}

var nonProductWords = map[string]bool{
	"india": true, "singapore": true, "hong": true, "kong": true, "malaysia": true,
	"australia": true, "london": true, "tokyo": true, "europe": true, "apac": true,
	"emea": true, "us": true, "uk": true, "uae": true, "ksa": true, "gcc": true,
	"bachelors": true, "masters": true, "requirements": true, "skills": true,
	"preferred": true, "required": true, "strong": true, "good": true, "basic": true,
	"solid": true, "smart": true, "dynamic": true, "senior": true, "junior": true,
	"lead": true, "manager": true, "engineer": true, "developer": true, "analyst": true,
	"architect": true, "team": true, "teams": true, "partner": true, "partners": true,
	"sales": true, "legal": true, "product": true, "engineering": true, "operations": true,
	"marketing": true, "finance": true, "hr": true, "it": true, "ai": true, "ml": true,
	"ui": true, "ux": true, "data": true, "cloud": true, "software": true,
}

func isCapitalizedProductSegment(toks, cased []string, lo, hi int) bool {
	if hi <= lo || hi-lo > 3 {
		return false
	}
	for k := lo; k < hi; k++ {
		if nonProductWords[toks[k]] {
			return false
		}
		r, _ := utf8.DecodeRuneInString(cased[k])
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

func adjacentSegment(toks []string, boundary []bool, start int, dir int) (int, int) {
	if dir < 0 {
		end := start
		if end > 0 && isListConnector(toks[end-1]) {
			end--
		}
		if end <= 0 {
			return 0, 0
		}
		lo := end - 1
		for lo > 0 && !boundary[lo] && !isListConnector(toks[lo-1]) {
			lo--
		}
		return lo, end
	}
	lo := start
	if lo < len(toks) && isListConnector(toks[lo]) {
		lo++
	}
	if lo >= len(toks) {
		return 0, 0
	}
	hi := lo + 1
	for hi < len(toks) && !boundary[hi] && !isListConnector(toks[hi]) {
		hi++
	}
	return lo, hi
}

func (d *Dictionary) segmentHasSkillOrProduct(toks, cased []string, hits []hit, lo, hi int) bool {
	if hi <= lo {
		return false
	}
	for _, other := range hits {
		if !other.amb && other.i >= lo && other.i+other.n <= hi {
			return true
		}
	}
	return isCapitalizedProductSegment(toks, cased, lo, hi)
}

func (d *Dictionary) skillListOK(toks []string, boundary []bool, cased []string, hits []hit, h hit) bool {
	leftOK := h.i == 0 || boundary[h.i] || isListConnector(toks[h.i-1]) || isListIntro(toks[h.i-1])
	rightOK := h.i+h.n == len(toks) || boundary[h.i+h.n] || isListConnector(toks[h.i+h.n])
	if !leftOK || !rightOK {
		return false
	}
	lLo, lHi := adjacentSegment(toks, boundary, h.i, -1)
	if d.segmentHasSkillOrProduct(toks, cased, hits, lLo, lHi) {
		return true
	}
	rLo, rHi := adjacentSegment(toks, boundary, h.i+h.n, 1)
	return d.segmentHasSkillOrProduct(toks, cased, hits, rLo, rHi)
}

func bareLineOK(toks []string, h hit) bool {
	if h.i == 0 && h.n == len(toks) {
		return true
	}
	return h.i == 1 && h.n == len(toks)-1 && isNumber(toks[0])
}

var (
	mobileCues     = []string{"android", "swift", "swiftui", "xcode", "uikit", "iphone", "ipad", "macos", "mobile"}
	swiftAppleCues = []string{"ios", "swiftui", "xcode", "uikit", "iphone", "ipad", "macos", "objc", "android", "kotlin", "flutter"}
	// Extraction-only cue. Keep the classifier's programmingContext frozen.
	goWorkCue        = regexp.MustCompile(`(?:^| )(?:services?|apis?|applications?|software|backends?|microservices?) (?:written )?(?:in|using|with) @(?: |$)`)
	swiftBankNetRE   = regexp.MustCompile(`(?:^| )(?:sepa|iso ?8583|iso ?20022|ibm mq)(?: |$)`)
	swiftPaymentRE   = regexp.MustCompile(`(?:^| )payments?(?: |$)`)
	modalWords       = []string{"will", "can", "must", "should", "would", "could", "may", "might"}
	excelCues        = []string{"ms", "microsoft", "using", "with", "advanced", "proficient", "proficiency", "experience", "knowledge", "expertise", "skills"}
	excelVerbPrev    = []string{"to", "help", "helps", "who", "that"}
	excelSubjectPrev = []string{"agents", "candidates", "engineers", "employees", "leaders", "people", "members"}
	excelPairedVerb  = []string{"thrive", "grow", "learn", "succeed", "shine", "adapt"}
)

func hasSwiftAppleCue(toks []string) bool {
	for _, cue := range swiftAppleCues {
		if slices.Contains(toks, cue) {
			return true
		}
	}
	for i := 0; i+1 < len(toks); i++ {
		if toks[i] == "objective" && toks[i+1] == "c" {
			return true
		}
	}
	return false
}

// Explicit environment nouns and patching are excluded by the registry first.
// In a mixed list, use the activity around this occurrence to distinguish
// acceptance tests from a path through successive deployment environments.
var (
	uatPath     = regexp.MustCompile(`(?:^| )(?:qa|test|sit) @ (?:and |to )?(?:prod|production)(?: |$)`)
	uatActivity = regexp.MustCompile(`(?:^| )(?:(?:testing|sit|participat(?:e|ing) in|perform(?:ing)?|support(?:ing)?|conduct(?:ing)?) (?:\S+ ){0,2}@|@ (?:\S+ ){0,2}(?:support|testing|go live|readiness|rollout|validation|activities|sign off))(?: |$)`)
)

func (d *Dictionary) rejectSkill(toks []string, boundary []bool, cased []string, key string, h hit, window string) bool {
	if neg := d.negative[key]; neg != nil && neg.MatchString(window) {
		return true
	}
	switch key {
	case "uat":
		// "UAT deployments" names the target. "UAT, deployments"
		// lists separate tasks even though the window has no punctuation.
		next := h.i + h.n
		if next < len(toks) && !boundary[next] && (toks[next] == "deployment" || toks[next] == "deployments") {
			return true
		}
		return uatPath.MatchString(window) && !uatActivity.MatchString(window)
	case "kong":
		return h.i > 0 && toks[h.i-1] == "hong"
	case "ios":
		if slices.Contains(toks, "cisco") || slices.Contains(toks, "nx") {
			for _, cue := range mobileCues {
				if slices.Contains(toks, cue) {
					return false
				}
			}
			return true
		}
	case "swift":
		if swiftBankNetRE.MatchString(strings.Join(toks, " ")) {
			return true
		}
		if swiftPaymentRE.MatchString(window) && !hasSwiftAppleCue(toks) {
			return true
		}
	case "rest assured":
		return cased[h.i] == "rest" && !d.context[key].MatchString(window)
	case "react":
		if cased[h.i] == "react" {
			if h.i+1 < len(toks) && toks[h.i+1] == "to" {
				return true
			}
			if h.i > 0 && slices.Contains(modalWords, toks[h.i-1]) {
				return true
			}
			if h.i >= 2 && toks[h.i-1] == "to" && (toks[h.i-2] == "ability" || toks[h.i-2] == "able" || toks[h.i-2] == "how") {
				return true
			}
		}
	case "excel":
		prev1, prev2 := "", ""
		if h.i > 0 {
			prev1 = toks[h.i-1]
		}
		if h.i > 1 {
			prev2 = toks[h.i-2]
		}
		if h.i+1 < len(toks) && (toks[h.i+1] == "in" || toks[h.i+1] == "at") {
			if !slices.Contains(excelCues, prev1) && !(prev1 == "in" && slices.Contains(excelCues, prev2)) {
				return true
			}
		}
		if h.i+1 < len(toks) && !boundary[h.i+1] {
			next1 := toks[h.i+1]
			if next1 == "when" || next1 == "where" || next1 == "under" || next1 == "beyond" {
				return true
			}
			if next1 == "as" && h.i+2 < len(toks) && (toks[h.i+2] == "a" || toks[h.i+2] == "an" || toks[h.i+2] == "the") &&
				prev1 != "use" && prev1 != "using" && prev1 != "with" {
				return true
			}
			if next1 == "and" && h.i+2 < len(toks) && (toks[h.i+2] == "where" || toks[h.i+2] == "fail" || toks[h.i+2] == "thrive" || toks[h.i+2] == "grow") {
				return true
			}
		}
		if h.i > 0 && !boundary[h.i] {
			if slices.Contains(modalWords, prev1) || slices.Contains(excelVerbPrev, prev1) || slices.Contains(excelSubjectPrev, prev1) {
				return true
			}
			if prev1 == "and" && h.i >= 2 && !boundary[h.i-1] && slices.Contains(excelPairedVerb, prev2) {
				return true
			}
			if cased[h.i] == "excel" && (prev1 == "you" || prev1 == "we" || prev1 == "they") {
				return true
			}
		}
	}
	return false
}

func (d *Dictionary) acceptContextHit(toks []string, boundary []bool, cased []string, hits []hit, h hit) bool {
	key := strings.Join(toks[h.i:h.i+h.n], " ")
	window := strings.Join(toks[max(0, h.i-7):h.i], " ") + " @ " + strings.Join(toks[h.i+h.n:min(len(toks), h.i+h.n+7)], " ")
	if d.rejectSkill(toks, boundary, cased, key, h, window) {
		return false
	}
	re := d.context[key]
	if re == nil {
		if key == "go" && cased[h.i] == "Go" {
			// The shared reader recognizes "use Go and <framework>".
			// Also accept the reverse order in an explicit tool list.
			i := h.i
			if goWorkCue.MatchString(window) || i >= 3 && toks[i-1] == "and" &&
				(i+1 == len(toks) || boundary[i+1]) &&
				slices.Contains([]string{"use", "uses", "using"}, toks[i-3]) &&
				slices.Contains([]string{"framework", "database"}, d.cat[d.alias[toks[i-2]]]) {
				return true
			}
		}
		if key == "go" || key == "c" || key == "r" {
			return d.programmingContext(toks, h.i)
		}
		return true
	}
	if re.MatchString(window) {
		return true
	}
	if !d.strict[key] && bareLineOK(toks, h) {
		return true
	}
	if (!d.strict[key] || (key == "rest" && cased[h.i] == "REST")) && d.skillListOK(toks, boundary, cased, hits, h) {
		return true
	}
	return false
}

func (d *Dictionary) registrySkills(line string) map[string]struct{} {
	toks, boundary, cased := d.registryTokens(line)
	var hits []hit
	for i, first := range toks {
		n := min(d.width[first], len(toks)-i)
		for j := 1; j < n; j++ {
			if boundary[i+j] {
				n = j
				break
			}
		}
		for ; n > 0; n-- {
			key := strings.Join(toks[i:i+n], " ")
			if name := d.alias[key]; name != "" {
				hits = append(hits, hit{name: name, i: i, n: n, amb: d.amb[key]})
			}
		}
		if base := d.versionBase(first); base != "" {
			hits = append(hits, hit{name: d.alias[base], i: i, n: 1, amb: false})
		}
	}
	// Resolve overlaps globally, including a longer phrase starting later.
	slices.SortStableFunc(hits, func(a, b hit) int { return b.n - a.n })
	covered := make([]string, len(toks))
	found := map[string]struct{}{}
nextHit:
	for _, h := range hits {
		// An overlapping phrase must be explicitly allowed by its owner.
		// For example, system integration testing includes integration testing.
		// "Kernel drivers" has no Linux hit and cannot add Linux.
		span := covered[h.i : h.i+h.n]
		for _, owner := range span {
			if owner != "" && !slices.Contains(d.keepLiteral[owner], h.name) {
				continue nextHit
			}
		}
		if h.amb && !d.acceptContextHit(toks, boundary, cased, hits, h) {
			continue
		}
		found[h.name] = struct{}{}
		for j := range span {
			span[j] = h.name
		}
	}
	return found
}
