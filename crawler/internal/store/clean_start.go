package store

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxStartScan      = 5000
	minKeptStartRunes = 200
)

var (
	startNotice = regexp.MustCompile(`(?i)(?:\brecruitment system\b|\bapplication portal\b|\bunder maintenance\b|\boutage\b|\brecruitment scam\b|\bscam alert\b|\bfraud alert\b|\bnever charges? (?:a )?fee\b|\bimportant (?:notice|update) for applicants\b|\bapplicant notice\b|\bhiring notice\b|\btechnical issues?\b|\b(?:important |applicant |hiring |recruitment )?notice\s*[:–—-]\s*(?:our|the|all|applicants|candidates|interviews|applications|this)\b)`)
	startMeta   = regexp.MustCompile(`(?i)(?:₹|\b(?:posted(?: on| date)?|date posted|published(?: on)?|closing date|last date)\s*[:–—-]|\b(?:apply (?:by|before|until)|deadline)\b|\b(?:job|req(?:uisition)?|ref(?:erence)?|position|role|vacancy|opening)\s*(?:id|no\.?|number|code|#)\s*[:–—-]?\s*[A-Za-z0-9]|\bREQ[-_]\d+|\b(?:lpa|ctc|stipend|salary|compensation|per month|per annum)\b|\b(?:night|day|evening|morning|rotational|us|uk|graveyard)\s+shifts?\b|\bshifts?\s*[:–—-]|\bwalk[ -]?in\b|\b(?:job|work|office)\s+locations?\s*[:–—-]|\blocations?\s*[:–—-]\s*\S|\bexperience\s*[:–—-]\s*\d|\b\d+\+?\s*(?:years?|yrs?)\s+(?:of\s+)?exp(?:erience)?\b|\b(?:full[- ]?time|part[- ]?time|hybrid|remote|on[- ]?site|onsite)\s+(?:role|position|job|work)\b|\bequal opportunity\b|\bpaid leave\b|\bmedical insurance\b|\bresponsibilities\b|\bqualifications\b|\brequirements\b|\bjob description\b|\babout the role\b|\byou will\b|\bwe are looking for\b|\brequired skills\b)`)
	startIntro  = regexp.MustCompile(`(?i)\b(?:founded in (?:19|20)\d\d|about (?:our company|the company)|our company\b|our engineering team\b|we (?:build|develop)\b|we are (?:a |an |the )?(?:(?:fast[- ]growing|leading|global|innovative|product|software|technology|tech|it|saas|cloud|fintech|engineering|consulting|ai|data|digital|enterprise)[ -]+){1,4}(?:company|firm|startup|organization|organisation|platform|provider|team)\b|is (?:a |an )?(?:(?:fast[- ]growing|leading|global|innovative|product|software|technology|tech|it|saas|cloud|fintech|engineering|consulting|ai|data|digital|enterprise)[ -]+){1,4}(?:company|firm|startup|organization|organisation|platform|provider)\b)`)
	startApply  = regexp.MustCompile(`(?i)\b(?:(?:send|email|mail|share|submit|upload|attach)\s+(?:your\s+|a\s+|the\s+)?(?:cv|r[eé]sum[eé]|application|portfolio)\s+(?:to|at|by|before|with)\b|\bapply\s+(?:at|to)\s+\S+@|\b(?:hr|jobs|careers|recruitment|recruiting|talent|hiring|resume)@[a-z0-9.-]+\.[a-z]{2,}|\b(?:to apply|how to apply|shortlisted candidates)\b)`)

	startHeading     = regexp.MustCompile(`(?i)^(?:job (?:description|title|overview|summary|details|id|code|type)|about (?:the role|this role|the job|this position|us|our company|the company)|role (?:overview|summary|description)|position (?:overview|summary|description)|(?:key |roles? (?:and|&) )?responsibilities|duties|requirements|qualifications|(?:key |required |technical )?skills|must[- ]have|what you(?:'ll|’ll| will) do|what we(?:'re|’re| are) looking for|who (?:you|we) are|experience|exp\.?|location|job location|work location|office location|posted(?: on| date)?|date posted|published(?: on)?|req(?:uisition)?(?: id| no\.?| number)?|ref(?:erence)?(?: id| no\.?| number)?|salary|pay|ctc|stipend|compensation|shift|shifts|work shift|night shift|day shift|rotational shift|walk[ -]?in|full[- ]?time(?: position)?|part[- ]?time(?: position)?|contract(?: position)?|internship|permanent|hybrid|remote|on[- ]?site|onsite|employment type|work mode|department|team|fresher|urgent hiring|now hiring|we(?:'re|’re| are) hiring|notice|important (?:notice|update)|applicant notice|hiring notice|recruitment|overview|summary)\b`)
	startRoleLine    = regexp.MustCompile(`(?i)^(?:[A-Z0-9][A-Za-z0-9.+#&/-]*(?:\s+[A-Za-z0-9.+#&/()-]+){0,8}\s+)?(?:engineer|developer|programmer|architect|sdet|tester|analyst|scientist|administrator|devops|designer|consultant|intern|internship|trainee|lead|manager|executive|specialist|associate|officer|coordinator|technician|writer|director|head|representative|operator|full[- ]?stack|sre|sde|qa)s?\b`)
	startSentence    = regexp.MustCompile(`^[A-Z][^\n?!]{15,}[.!]`)
	startSentenceCue = regexp.MustCompile(`(?i)\b(?:we(?:'re|’re| are| build| help| provide| design| develop)|our (?:team|company|client|recruitment|portal|system)|is (?:a |an |looking|hiring|seeking)|you(?:'ll|’ll| will)|this (?:role|position|job)|the (?:role|position|ideal candidate)|responsib|experience|engineer|developer|consultant|analyst|architect|manager|designer|tester|intern|apply|resume|cv|interview|candidate|applicant|founded in|outage|maintenance)\b`)
	startQuestionCue = regexp.MustCompile(`(?i)^(?:can|could|what|how|why|do|does|is|are|will|would|should)\b`)

	skipStartRe   = regexp.MustCompile(`(?i)^skip to (?:main |the )?(?:content|main|navigation|jobs?|footer)\b|^toggle navigation\b`)
	closeSearchRe = regexp.MustCompile(`(?i)\b(?:close (?:this )?search(?: box)?|hide search(?: box)?|exit search)\b`)
	bareSearchRe  = regexp.MustCompile(`(?i)(?:^|[\s|])search(?:\s+search)*[\s|]+`)

	chatStartRe  = regexp.MustCompile(`(?i)^(?:ask (?:an |our |the )?(?:expert|ai|assistant|bot|copilot|advisor|specialist)|chat with (?:us|our (?:ai|expert|team|assistant))|ai (?:assistant|chatbot|concierge)|virtual assistant|need help\?\s*(?:ask|chat)|live chat|ask me anything)\b`)
	chatMarkerRe = regexp.MustCompile(`(?i)(?:\|\s*or press enter\b|\bor press enter\b|\bpress enter to send\b|\bwhat are you curious about\??|\btype (?:your|a) (?:question|message)\b|\bask (?:a |another |your )?question\b|\bfailed to send\.?(?:\s+please try again\.?)?|\bplease try again(?: later)?\.?|\bsomething went wrong\.?|\bresponses (?:are|may be) (?:generated by )?ai\b|\bai[- ]generated\b|\bai can make mistakes\b|\bpowered by ai\b|\bstart a new chat\b|\bnew conversation\b|\bclear chat\b|\bend chat\b|\bclose chat\b)`)
	chatTrailRe  = regexp.MustCompile(`(?i)^(?:(?:retry|try again|resend|send|close|clear|reset|cancel|minimize|copy|disclaimer|feedback|privacy policy|terms of (?:use|service)|ask another question|new chat)\b|(?:sending|thinking|loading)(?:\.{3}|\b))`)
	chatLangRe   = regexp.MustCompile(`^(?:EN|DE|FR|ES|IT|PT|NL|JA|ZH|HI|KO|AR|RU|SV|PL)\b`)
	chatPunctRe  = regexp.MustCompile(`^(?:[|×✕✖…→–—-]+|\.{3})`)

	cookieStartRe         = regexp.MustCompile(`(?i)^(?:[×✕✖]\s*)?(?:cookies? on [a-z0-9.-]+|cookie (?:settings|preferences|notice|banner|consent|policy)|manage (?:cookie )?(?:consent|preferences|settings)|your privacy choices|we (?:and (?:our )?(?:\d+ )?partners )?(?:use|value) (?:essential |necessary )?(?:cookies?|your privacy)|(?:this|our) (?:web)?site uses (?:essential |necessary )?cookies|to provide the best experiences?, we use (?:technologies like )?cookies|by (?:using|continuing to (?:use|browse)) (?:this|our) (?:web)?site, you (?:agree|consent)|by clicking [“"'‘]?(?:accept|allow|agree))`)
	cookieHeadingPrefixRe = regexp.MustCompile(`(?i)^(?:cookies? on [a-z0-9.-]+|cookie (?:settings|preferences|notice|banner|consent|policy)|manage (?:cookie )?(?:consent|preferences|settings)|your privacy choices|privacy overview)(?:[\s:|–—-]+|$)`)
	cookieSentenceRe      = regexp.MustCompile(`(?i)^(?:we (?:and (?:our )?(?:\d+ )?partners )?(?:use|may use|value) |with your permission,? we (?:also )?use |we(?:['’]d| would) (?:also )?like to (?:use|set) |(?:this|our) (?:web)?site uses |to provide (?:the )?best experiences?,? we use |by (?:using|continuing to (?:use|browse)) (?:this|our) (?:web)?site|by clicking |you can (?:change|manage|withdraw|update|accept|reject) |for (?:more|further) (?:information|details)|more (?:information|details)|(?:please )?(?:read|see|view|visit) (?:our|the) |your consent |we need your |these cookies |essential cookies |necessary cookies |analytics cookies |optional cookies |additional cookies |functional cookies |marketing cookies |advertising cookies |performance cookies )`)
	cookieTopicRe         = regexp.MustCompile(`(?i)\b(?:cookies?|consent|privacy|tracking|preferences|your device|browsers?|partners?|analytics|personaliz|personalis|site work|run this site|improve (?:our|this|the) (?:web)?site|browse|browsing)\b`)
	cookieButtonRe        = regexp.MustCompile(`(?i)^(?:(?:accept|reject|decline|allow)(?: (?:all|additional|optional|essential|necessary|selected|selection))?(?: cookies)?|(?:only )?(?:essential|necessary)(?: cookies)?(?: only)?|use essential cookies only|continue without accepting|save(?:(?: my)? (?:choices|preferences|settings))?|confirm(?:(?: my)? (?:choices|preferences|settings))?|manage(?: (?:cookies?|preferences|settings))?|cookie (?:settings|preferences|policy)|view cookies|customize|customise|got it|i understand|hide this(?: cookie)? message)(?:\b|$)`)
	cookieActionRe        = regexp.MustCompile(`(?i)^(?:accept|reject|decline|allow all|allow necessary|save|confirm|essential only|necessary only|use essential cookies only|continue without accepting|got it|i understand|hide this)\b`)
	cookieLineTailRe      = regexp.MustCompile(`(?i)^(?:close|ok|okay|settings|preferences|necessary|essential|analytics|statistics|functional|marketing|advertising|performance|always (?:active|enabled)|strictly necessary)$`)

	closeSymbolRe = regexp.MustCompile(`^[×✕✖]\s*`)
	closePrefixRe = regexp.MustCompile(`^[×✕✖xX]\s+`)

	appStartRe = regexp.MustCompile(`(?i)^(?:[×✕✖xX]\s+)?(?:scan (?:the |this )?qr code|download (?:our|the) (?:mobile )?app|get (?:our|the) (?:mobile )?app|available on (?:the )?app store|get it on google play)\b`)
	appCueRe   = regexp.MustCompile(`(?i)\b(?:qr code|google play|app store|play store|ios|android|download (?:the|our) (?:mobile )?app|mobile app)\b`)
	appTokenRe = regexp.MustCompile(`(?i)^(?:scan (?:the |this )?qr code\b|to download (?:our|the) (?:mobile )?app\b|download (?:our|the) (?:mobile )?app\b|get (?:our|the) (?:mobile )?app\b|for (?:a )?better experience\b|get it on\b|download on (?:the )?|available on (?:the )?|google play\b|play store\b|app store\b|ios\b|android\b|open in (?:the )?app\b|continue on (?:the )?(?:web|browser)\b|not now\b|maybe later\b|skip\b|close\b|[|×✕✖…/•·–—-]+|\.{3})`)

	loginStartRe  = regexp.MustCompile(`(?i)^(?:[×✕✖xX]\s+)?(?:login\s*[/|]\s*(?:register|sign ?up)|login or register|log ?in|sign ?in|candidate log ?in|applicant log ?in|member log ?in|welcome back)\b`)
	loginStrongRe = regexp.MustCompile(`(?i)(?:\botp\b|\bpassword\b|\bforgot(?: your)? password\b|\bdon['’]t have an account\b|\bcontinue with (?:google|linkedin|microsoft|apple|github)\b|\bsign in with (?:google|linkedin|microsoft|apple|github)\b|\bmobile(?: number| no\.?)?\s*\*|\bemail id\s*\*|\bsend otp\b|\bresend otp\b|\bverify otp\b|\benter(?: the| your)? otp\b|\blogin\s*[/|]\s*(?:register|sign ?up)\b|\bsign in to (?:continue|apply)\b)`)
	loginTokenRe  = regexp.MustCompile(`(?i)^(?:login\s*[/|]\s*(?:register|sign ?up)|login or register|candidate log ?in|applicant log ?in|member log ?in|log ?in|sign ?in(?: to (?:continue|apply))?|sign ?up|register|welcome back|mobile(?: number| no\.?)?|phone(?: number| no\.?)?|email(?: id| address)?|user ?name|user ?id|password|forgot(?: your)? password\??|remember me|send otp|resend otp|verify otp|enter(?: the| your)? otp|get otp|otp|one[- ]time password|didn['’]t receive (?:the )?otp\??|resend in \d+s?|create(?: an)? account|new user\??|don['’]t have an account\??|already have an account\??|or continue with|continue with (?:google|linkedin|microsoft|apple|github|email|phone)|sign in with (?:google|linkedin|microsoft|apple|github)|verify|submit|continue|next|cancel|close|or|\(optional\)|\(required\)|\*|:|–|—|-|\||/|•|·|×|✕|✖|\.{3}|…)`)

	navStartRe    = regexp.MustCompile(`(?i)^(?:(?:open |main )?menu|navigation|home|about us)(?:[\s|/•·›»>–—]|$)`)
	navOfferingRe = regexp.MustCompile(`(?i)\b(?:about us|about|company|who we are|services|it services|solutions|products|what we do|industries)\b`)
	navCareerRe   = regexp.MustCompile(`(?i)\b(?:careers|contact us)\b`)
	navEndRe      = regexp.MustCompile(`(?i)\b(?:contact us|careers|get in touch|request a demo|book a demo)\b`)
	navProseRe    = regexp.MustCompile(`(?i)\b(?:we offer|we build|we help|we provide|we are a|we are an|we develop|is a|are looking|you will|our team (?:is|are|has|have|builds|works|helps|loves|cares)|our company|has an|have a|please|must|should|will be|founded in|based in|years of|experience in|with us|for our)\b`)

	contactStartRe     = regexp.MustCompile(`(?i)^(?:\+?\d[\d ()-]{6,20}\d\b|[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b|(?:©|\(c\)|copyright)\s*(?:©|\(c\)\s*)?[12]\d{3}\b|hello[,!]|hi there[,!]|welcome[,!]|get in touch\b|quick enquir(?:y|ies)\b|quick inquir(?:y|ies)\b|enquire now\b|contact us\b|send us a message\b|reach out to us\b|drop us a line\b|request a call ?back\b|we(?:'d| would) love to hear from you\b)`)
	contactPhoneRe     = regexp.MustCompile(`^\+?\d[\d ()-]{6,20}\d(?:\s|$)`)
	contactEmailRe     = regexp.MustCompile(`(?i)^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}(?:\s|$)`)
	contactCopyrightRe = regexp.MustCompile(`(?i)^(?:©|\(c\)|copyright)\s*(?:©|\(c\)\s*)?[12]\d{3}(?:\s*[-–—]\s*[12]\d{3})?(?:[^.\n]{0,60}\.?)?(?:\s*all rights reserved\.?)?`)
	contactGreetingRe  = regexp.MustCompile(`(?i)^(?:hello,?\s*we(?:'re| are) happy to see you!?|we(?:'re| are) happy to see you!?|hello[,!]|hi there[,!]|welcome[,!]|we(?:'d| would) love to hear from you!?|have a question\??|let['’]s talk!?|get in touch[!.]?|send us a message\.?|reach out to us\.?|drop us a line\.?|fill(?: out| in)? the form(?: below)?\.?|request a call ?back\.?)`)
	contactFieldRe     = regexp.MustCompile(`(?i)^(?:your |full |first |last |work |business |contact )?(?:name|e-?mail(?: id| address)?|phone(?: number| no\.?)?|mobile(?: number| no\.?)?|message|comments?|subject|company(?: name)?|organization|organisation|country|city|your quer(?:y|ies)|quer(?:y|ies))\b`)
	contactButtonRe    = regexp.MustCompile(`(?i)^(?:quick enquir(?:y|ies)|quick inquir(?:y|ies)|enquire now|inquire now|send message|send enquir(?:y|ies)|send inquir(?:y|ies)|get a quote|request a call ?back|contact form|contact us|submit|send)\b`)
	contactCrumbRe     = regexp.MustCompile(`(?i)^(?:(?:home|careers?|jobs?|current openings|open positions|job openings|back|close)\b|[|×✕✖›»/])`)

	openingsStartRe  = regexp.MustCompile(`(?i)^(?:current openings|open positions|job openings|available positions|all openings|open roles)(?:\s*[:|\-–—]|\s|\n)`)
	openingsRoleWord = regexp.MustCompile(`(?i)\b(?:developer|engineer|analyst|manager|consultant|architect|designer|tester|lead|intern|internship|specialist|administrator|scientist|devops|sdet|sre|qa|executive|associate|officer|coordinator|technician|director|head|programmer|writer)\b`)
	openingsTypeRe   = regexp.MustCompile(`(?i)^(?:full[- ]?time|part[- ]?time|contract|permanent|hybrid|remote)(?: position| role)?$|^internship$`)
	sentenceEndRe    = regexp.MustCompile(`[.!?](?:\s|$)`)

	navConnectorWords = map[string]bool{
		"of": true, "and": true, "for": true, "in": true, "to": true,
		"at": true, "as": true, "on": true, "by": true, "the": true, "a": true, "an": true,
	}
)

// cleanCareerStart removes clearly identified leading site chrome (navigation,
// cookie notices, login/app popups, chat widgets, contact forms, or repeated
// openings sidebars) from fresh career-page descriptions without mutating the
// original posting text used for identity, extraction, dates, or duplicates.
func cleanCareerStart(text, title string) string {
	if !hasAtLeastRunes(text, minKeptStartRunes) {
		return text
	}
	initial := skipWS(text, 0)
	offset := initial
	for range 4 {
		if offset >= len(text) {
			break
		}
		next, ok := matchStartChrome(slicePrefix(text[offset:], maxStartScan), title)
		if !ok || next <= 0 {
			break
		}
		offset = skipWS(text, offset+next)
	}
	if offset <= initial || offset >= len(text) {
		return text
	}
	out := strings.TrimSpace(text[offset:])
	if !hasAtLeastRunes(out, minKeptStartRunes) || !isStartAnchor(out, title) {
		return text
	}
	return out
}

func matchStartChrome(s, title string) (int, bool) {
	if n, ok := cutSkipHeader(s, title); ok {
		return n, true
	}
	if n, ok := cutCookieNotice(s); ok {
		return n, true
	}
	if n, ok := cutChatWidget(s, title); ok {
		return n, true
	}
	if n, ok := cutAppDownload(s); ok {
		return n, true
	}
	if n, ok := cutLoginModal(s); ok {
		return n, true
	}
	if n, ok := cutCurrentOpenings(s, title); ok {
		return n, true
	}
	if n, ok := cutContactHeader(s, title); ok {
		return n, true
	}
	if n, ok := cutNavStrip(s, title); ok {
		return n, true
	}
	return 0, false
}

func skipWS(s string, i int) int {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += size
	}
	return i
}

func hasAtLeastRunes(s string, n int) bool {
	if len(s) >= n*utf8.UTFMax {
		return true
	}
	return utf8.RuneCountInString(s) >= n
}

func slicePrefix(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	return s[:limit]
}

func firstProtectedOffset(s string) int {
	best := -1
	update := func(loc []int) {
		if loc != nil && (best < 0 || loc[0] < best) {
			best = loc[0]
		}
	}
	update(startNotice.FindStringIndex(s))
	update(startMeta.FindStringIndex(s))
	update(startIntro.FindStringIndex(s))
	update(startApply.FindStringIndex(s))
	if foreignText(s) {
		idx := strings.IndexFunc(s, func(r rune) bool {
			return unicode.IsLetter(r) && !unicode.In(r, unicode.Latin)
		})
		if idx >= 0 && (best < 0 || idx < best) {
			best = idx
		}
	}
	return best
}

func startProtected(s string) bool {
	return firstProtectedOffset(s) >= 0
}

func startWordTokens(s string) []string {
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
			cur.WriteRune(unicode.ToLower(r))
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

func startsWithTitle(s, title string) bool {
	tw := startWordTokens(title)
	if len(tw) == 0 {
		return false
	}
	s = strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '|' || r == '›' || r == '»' })
	got := startWordTokens(slicePrefix(s, max(160, len(title)*2)))
	if len(got) < len(tw) {
		return false
	}
	return slices.Equal(got[:len(tw)], tw)
}

func findTitleByteOffset(s, title string) int {
	tw := startWordTokens(title)
	if len(tw) == 0 {
		return -1
	}
	type tokSpan struct {
		start int
		word  string
	}
	var spans []tokSpan
	start := -1
	var cur strings.Builder
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
			if start < 0 {
				start = i
			}
			cur.WriteRune(unicode.ToLower(r))
		} else if start >= 0 {
			spans = append(spans, tokSpan{start: start, word: cur.String()})
			cur.Reset()
			start = -1
		}
	}
	if start >= 0 {
		spans = append(spans, tokSpan{start: start, word: cur.String()})
	}
	for i := 0; i+len(tw) <= len(spans); i++ {
		matched := true
		for j := range tw {
			if spans[i+j].word != tw[j] {
				matched = false
				break
			}
		}
		if matched {
			return spans[i].start
		}
	}
	return -1
}

func isStartAnchor(rest, title string) bool {
	if startsWithTitle(rest, title) || startHeading.MatchString(rest) {
		return true
	}
	head := slicePrefix(rest, 120)
	if !strings.ContainsRune(head, '?') && !startQuestionCue.MatchString(head) && startRoleLine.MatchString(head) {
		return true
	}
	if m := startSentence.FindString(slicePrefix(rest, 400)); m != "" && startSentenceCue.MatchString(m) {
		return true
	}
	return firstProtectedOffset(slicePrefix(rest, 200)) >= 0
}

func cutSkipHeader(s, title string) (int, bool) {
	loc := skipStartRe.FindStringIndex(s)
	if loc == nil || loc[0] != 0 {
		return 0, false
	}
	startEnd := skipWS(s, loc[1])
	limit := len(slicePrefix(s, 2000))
	if startEnd >= limit {
		return startEnd, true
	}
	if veto := firstProtectedOffset(s[startEnd:limit]); veto >= 0 {
		limit = startEnd + veto
	}
	window := s[startEnd:limit]
	if m := closeSearchRe.FindStringIndex(window); m != nil {
		return startEnd + m[1], true
	}
	for _, m := range bareSearchRe.FindAllStringIndex(window, -1) {
		after := skipWS(s, startEnd+m[1])
		if startsWithTitle(s[after:], title) || startHeading.MatchString(s[after:]) {
			return after, true
		}
	}
	return startEnd, true
}

func cutChatWidget(s, title string) (int, bool) {
	loc := chatStartRe.FindStringIndex(s)
	if loc == nil || loc[0] != 0 {
		return 0, false
	}
	startEnd := skipWS(s, loc[1])
	limit := len(slicePrefix(s, 3500))
	if startEnd >= limit {
		return 0, false
	}
	if veto := firstProtectedOffset(s[startEnd:limit]); veto >= 0 {
		limit = startEnd + veto
	}
	if idx := findTitleByteOffset(s[startEnd:limit], title); idx >= 0 {
		limit = startEnd + idx
	}
	markers := chatMarkerRe.FindAllStringIndex(s[startEnd:limit], -1)
	if len(markers) == 0 {
		return 0, false
	}
	pos := skipWS(s, startEnd+markers[len(markers)-1][1])
	for pos < limit {
		rem := s[pos:limit]
		if m := chatPunctRe.FindStringIndex(rem); m != nil {
			pos = skipWS(s, pos+m[1])
			continue
		}
		if m := chatLangRe.FindStringIndex(rem); m != nil {
			pos = skipWS(s, pos+m[1])
			continue
		}
		if m := chatTrailRe.FindStringIndex(rem); m != nil {
			pos = skipWS(s, pos+m[1])
			continue
		}
		if q := strings.IndexAny(rem, ".!?\n"); q >= 0 && q < 160 && rem[q] == '?' {
			cand := rem[:q+1]
			if !startProtected(cand) {
				pos = skipWS(s, pos+q+1)
				continue
			}
		}
		break
	}
	return pos, true
}

func nextCookieUnit(s string) (unit string, end int) {
	for i, r := range s {
		if r == '\n' {
			return strings.TrimSpace(s[:i]), i + 1
		}
		if (r == '.' || r == '!' || r == '?') && i+1 < len(s) {
			next, _ := utf8.DecodeRuneInString(s[i+1:])
			if unicode.IsSpace(next) {
				return strings.TrimSpace(s[:i+1]), i + 1
			}
		}
	}
	return strings.TrimSpace(s), len(s)
}

func cutCookieNotice(s string) (int, bool) {
	if !cookieStartRe.MatchString(slicePrefix(s, 300)) {
		return 0, false
	}
	limit := len(slicePrefix(s, 2500))
	pos := 0
	if m := closeSymbolRe.FindStringIndex(s[:limit]); m != nil {
		pos = m[1]
	}
	sawSentence := false
	sawAction := false
	for pos < limit {
		pos = skipWS(s, pos)
		if pos >= limit {
			break
		}
		rem := s[pos:limit]
		if m := cookieHeadingPrefixRe.FindStringIndex(rem); m != nil {
			pos += m[1]
			continue
		}
		if m := cookieButtonRe.FindStringIndex(rem); m != nil {
			if cookieActionRe.MatchString(rem[m[0]:m[1]]) {
				sawAction = true
			}
			pos += m[1]
			continue
		}
		unit, consumed := nextCookieUnit(rem)
		if unit == "" {
			pos += consumed
			continue
		}
		if startProtected(unit) {
			return 0, false
		}
		if cookieSentenceRe.MatchString(unit) && cookieTopicRe.MatchString(unit) {
			sawSentence = true
			pos += consumed
			continue
		}
		if cookieLineTailRe.MatchString(unit) && (sawAction || sawSentence) {
			if strings.ContainsRune(rem[:consumed], '\n') || consumed == len(rem) {
				pos += consumed
				continue
			}
		}
		break
	}
	if !sawSentence || !sawAction {
		return 0, false
	}
	return pos, true
}

func cutAppDownload(s string) (int, bool) {
	loc := appStartRe.FindStringIndex(slicePrefix(s, 300))
	if loc == nil || loc[0] != 0 {
		return 0, false
	}
	limit := len(slicePrefix(s, 1200))
	pos := 0
	if m := closePrefixRe.FindStringIndex(s[:limit]); m != nil {
		pos = m[1]
	}
	start := pos
	for pos < limit {
		pos = skipWS(s, pos)
		if pos >= limit {
			break
		}
		rem := s[pos:limit]
		if strings.HasPrefix(rem, "x Login") || strings.HasPrefix(rem, "x Sign") || strings.HasPrefix(rem, "X Login") {
			break
		}
		m := appTokenRe.FindStringIndex(rem)
		if m == nil {
			break
		}
		if startProtected(rem[:m[1]]) {
			return 0, false
		}
		pos += m[1]
	}
	if pos <= start || !appCueRe.MatchString(s[start:pos]) {
		return 0, false
	}
	return pos, true
}

func cutLoginModal(s string) (int, bool) {
	loc := loginStartRe.FindStringIndex(slicePrefix(s, 300))
	if loc == nil || loc[0] != 0 {
		return 0, false
	}
	limit := len(slicePrefix(s, 1500))
	pos := 0
	if m := closePrefixRe.FindStringIndex(s[:limit]); m != nil {
		pos = m[1]
	}
	start := pos
	controls := 0
	for pos < limit {
		pos = skipWS(s, pos)
		if pos >= limit {
			break
		}
		rem := s[pos:limit]
		m := loginTokenRe.FindStringIndex(rem)
		if m == nil {
			break
		}
		tok := rem[:m[1]]
		if startProtected(tok) {
			return 0, false
		}
		if pos > start && strings.IndexFunc(tok, unicode.IsLetter) >= 0 {
			controls++
		}
		pos += m[1]
	}
	if pos <= start || controls < 2 || !loginStrongRe.MatchString(s[start:pos]) {
		return 0, false
	}
	return pos, true
}

func hasNavProse(cand string) bool {
	if strings.ContainsAny(cand, "?!") || sentenceEndRe.MatchString(cand) || navProseRe.MatchString(cand) {
		return true
	}
	if strings.ContainsRune(cand, '\n') {
		for line := range strings.SplitSeq(cand, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if utf8.RuneCountInString(trimmed) > 65 || len(strings.Fields(trimmed)) > 7 {
				return true
			}
		}
		return false
	}
	run := 0
	for _, w := range strings.Fields(cand) {
		cleanW := strings.Trim(w, ",|/•·›»>–—-")
		if cleanW == "" {
			continue
		}
		low := strings.ToLower(cleanW)
		if navConnectorWords[low] {
			continue
		}
		allLower := true
		hasLetter := false
		for _, r := range cleanW {
			if unicode.IsLetter(r) {
				hasLetter = true
				if !unicode.IsLower(r) {
					allLower = false
					break
				}
			}
		}
		if hasLetter && allLower {
			run++
			if run >= 5 {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}

func cutNavStrip(s, title string) (int, bool) {
	if !navStartRe.MatchString(slicePrefix(s, 80)) {
		return 0, false
	}
	limit := len(slicePrefix(s, 2000))
	if veto := firstProtectedOffset(s[:limit]); veto >= 0 {
		limit = veto
	}
	if idx := findTitleByteOffset(s[:limit], title); idx >= 0 {
		limit = idx
	}
	window := s[:limit]
	bestEnd := 0
	for _, m := range navEndRe.FindAllStringIndex(window, -1) {
		if startsWithTitle(s[m[0]:], title) {
			break
		}
		cand := window[:m[1]]
		if hasNavProse(cand) {
			break
		}
		if navOfferingRe.MatchString(cand) && navCareerRe.MatchString(cand) {
			bestEnd = m[1]
		}
	}
	if bestEnd == 0 {
		return 0, false
	}
	return bestEnd, true
}

func cutContactHeader(s, title string) (int, bool) {
	if !contactStartRe.MatchString(slicePrefix(s, 120)) {
		return 0, false
	}
	limit := len(slicePrefix(s, 2000))
	if veto := firstProtectedOffset(s[:limit]); veto >= 0 {
		limit = veto
	}
	pos := 0
	hasCopyright := false
	hasForm := false
	for pos < limit {
		pos = skipWS(s, pos)
		if pos >= limit {
			break
		}
		rem := s[pos:limit]
		if m := contactPhoneRe.FindStringIndex(rem); m != nil {
			pos += m[1]
			continue
		}
		if m := contactEmailRe.FindStringIndex(rem); m != nil {
			if startApply.MatchString(rem[:m[1]]) {
				return 0, false
			}
			pos += m[1]
			continue
		}
		if m := contactCopyrightRe.FindStringIndex(rem); m != nil {
			seg := rem[:m[1]]
			low := strings.ToLower(seg)
			if strings.Contains(low, "all rights reserved") || strings.Contains(seg, "©") || strings.Contains(low, "(c)") {
				hasCopyright = true
				pos += m[1]
				continue
			}
		}
		if m := contactGreetingRe.FindStringIndex(rem); m != nil {
			pos += m[1]
			continue
		}
		if end, ok := matchContactForm(rem); ok {
			hasForm = true
			pos += end
			continue
		}
		break
	}
	if !hasCopyright && !hasForm {
		return 0, false
	}
	// Consume trailing breadcrumbs such as "careers job" without clipping title or job headings.
	for pos < limit {
		pos = skipWS(s, pos)
		if pos >= limit || startsWithTitle(s[pos:], title) || startHeading.MatchString(s[pos:limit]) {
			break
		}
		m := contactCrumbRe.FindStringIndex(s[pos:limit])
		if m == nil {
			break
		}
		pos += m[1]
	}
	return pos, true
}

func matchContactForm(s string) (int, bool) {
	pos := 0
	fields := map[string]bool{}
	sawMarker := false
	sawButton := false
	for pos < len(s) {
		pos = skipWS(s, pos)
		if pos >= len(s) {
			break
		}
		rem := s[pos:]
		if rem[0] == '*' || rem[0] == ':' {
			sawMarker = true
			pos++
			continue
		}
		if strings.HasPrefix(rem, "(optional)") {
			pos += len("(optional)")
			continue
		}
		if strings.HasPrefix(rem, "(required)") {
			sawMarker = true
			pos += len("(required)")
			continue
		}
		if m := contactFieldRe.FindStringIndex(rem); m != nil {
			low := strings.ToLower(rem[:m[1]])
			switch {
			case strings.Contains(low, "name"):
				fields["name"] = true
			case strings.Contains(low, "mail"):
				fields["email"] = true
			case strings.Contains(low, "phone") || strings.Contains(low, "mobile"):
				fields["phone"] = true
			case strings.Contains(low, "message") || strings.Contains(low, "comment"):
				fields["message"] = true
			case strings.Contains(low, "subject"):
				fields["subject"] = true
			case strings.Contains(low, "company") || strings.Contains(low, "organization") || strings.Contains(low, "organisation"):
				fields["company"] = true
			case strings.Contains(low, "quer"):
				fields["query"] = true
			default:
				fields[low] = true
			}
			pos += m[1]
			continue
		}
		if m := contactButtonRe.FindStringIndex(rem); m != nil {
			sawButton = true
			pos += m[1]
			// Allow a second button/label immediately following (e.g. "Quick Enquiry").
			continue
		}
		break
	}
	if len(fields) >= 2 && (sawMarker || sawButton) {
		return pos, true
	}
	return 0, false
}

func cutCurrentOpenings(s, title string) (int, bool) {
	loc := openingsStartRe.FindStringIndex(slicePrefix(s, 100))
	if loc == nil || loc[0] != 0 {
		return 0, false
	}
	heading := strings.TrimRight(s[:loc[1]], " \t\r\n:|–—-")
	headingLen := loc[1]
	limit := len(slicePrefix(s, 3000))

	// Case A: exact repeated openings heading and list.
	if h2Start, h2End, ok := findRepeatHeading(s[headingLen:limit], heading); ok {
		h2Start += headingLen
		h2End += headingLen
		list1Raw := s[headingLen:h2Start]
		if !sentenceEndRe.MatchString(list1Raw) && !startProtected(list1Raw) {
			w1 := startWordTokens(list1Raw)
			if len(w1) >= 2 && len(w1) <= 120 {
				if list2End, ok := matchExactWords(s[h2End:limit], w1); ok {
					list2Raw := s[h2End : h2End+list2End]
					if !sentenceEndRe.MatchString(list2Raw) && !startProtected(list2Raw) {
						return h2End + list2End, true
					}
				}
			}
		}
	}

	// Case B: single multi-line list containing title plus at least one other role,
	// followed directly by title or "<job-type>\n<title>".
	tw := startWordTokens(title)
	if len(tw) < 2 {
		return 0, false
	}
	type lnSpan struct {
		start int
		text  string
	}
	var lines []lnSpan
	for off := headingLen; off < min(len(s), 1200); {
		raw, _, _ := strings.Cut(s[off:], "\n")
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			lines = append(lines, lnSpan{start: off + strings.Index(raw, trimmed), text: trimmed})
		}
		off += len(raw) + 1
	}
	sawTitle := false
	otherRoles := 0
	for i, ln := range lines {
		if sentenceEndRe.MatchString(ln.text) || startProtected(ln.text) {
			return 0, false
		}
		if sawTitle && otherRoles >= 1 {
			if startsWithTitle(ln.text, title) {
				return ln.start, true
			}
			if openingsTypeRe.MatchString(ln.text) && i+1 < len(lines) && startsWithTitle(lines[i+1].text, title) {
				return ln.start, true
			}
		}
		if utf8.RuneCountInString(ln.text) > 80 || len(strings.Fields(ln.text)) > 10 {
			return 0, false
		}
		if startsWithTitle(ln.text, title) {
			sawTitle = true
		} else if openingsRoleWord.MatchString(ln.text) {
			otherRoles++
		} else {
			return 0, false
		}
	}
	return 0, false
}

func findRepeatHeading(s, heading string) (int, int, bool) {
	hw := startWordTokens(heading)
	if len(hw) == 0 {
		return 0, 0, false
	}
	type tokSpan struct {
		start, end int
		word       string
	}
	var spans []tokSpan
	start := -1
	var cur strings.Builder
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			cur.WriteRune(unicode.ToLower(r))
		} else if start >= 0 {
			spans = append(spans, tokSpan{start: start, end: i, word: cur.String()})
			cur.Reset()
			start = -1
		}
	}
	if start >= 0 {
		spans = append(spans, tokSpan{start: start, end: len(s), word: cur.String()})
	}
	for i := 0; i+len(hw) <= len(spans); i++ {
		matched := true
		for j := range hw {
			if spans[i+j].word != hw[j] {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		end := spans[i+len(hw)-1].end
		for end < len(s) {
			r, size := utf8.DecodeRuneInString(s[end:])
			if unicode.IsSpace(r) || strings.ContainsRune(":|–—-", r) {
				end += size
				continue
			}
			break
		}
		return spans[i].start, end, true
	}
	return 0, 0, false
}

func matchExactWords(s string, want []string) (int, bool) {
	pos := 0
	matched := 0
	var cur strings.Builder
	flush := func(end int) bool {
		if cur.Len() == 0 {
			return true
		}
		if matched >= len(want) || cur.String() != want[matched] {
			return false
		}
		cur.Reset()
		matched++
		pos = end
		return true
	}
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
			cur.WriteRune(unicode.ToLower(r))
		} else {
			if !flush(i) {
				return 0, false
			}
			if matched == len(want) {
				return pos, true
			}
		}
	}
	if !flush(len(s)) {
		return 0, false
	}
	if matched == len(want) {
		return pos, true
	}
	return 0, false
}
