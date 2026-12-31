package store

import (
	"bytes"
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
	startHeading     = regexp.MustCompile(`(?i)^(?:job (?:description|title|overview|summary|details|id|code|type)|about (?:the role|this role|the job|this position|us|our company|the company)|role (?:overview|summary|description)|position (?:overview|summary|description)|(?:key |roles? (?:and|&) )?responsibilities|duties|requirements|qualifications|(?:key |required |technical )?skills|must[- ]have|what you(?:'ll|’ll| will) do|what we(?:'re|’re| are) looking for|who (?:you|we) are|experience|exp\.?|location|job location|work location|office location|posted(?: on| date)?|date posted|published(?: on)?|req(?:uisition)?(?: id| no\.?| number)?|ref(?:erence)?(?: id| no\.?| number)?|salary|pay|ctc|stipend|compensation|shift|shifts|work shift|night shift|day shift|rotational shift|walk[ -]?in|full[- ]?time(?: position)?|part[- ]?time(?: position)?|contract(?: position)?|internship|permanent|hybrid|remote|on[- ]?site|onsite|employment type|work mode|department|team|fresher|urgent hiring|now hiring|we(?:'re|’re| are) hiring|notice|important (?:notice|update)|applicant notice|hiring notice|recruitment|overview|summary)\b`)
	startRoleLine    = regexp.MustCompile(`(?i)^(?:[A-Z0-9][A-Za-z0-9.+#&/-]*(?:\s+[A-Za-z0-9.+#&/()-]+){0,8}\s+)?(?:engineer|developer|programmer|architect|sdet|tester|analyst|scientist|administrator|devops|designer|consultant|intern|internship|trainee|lead|manager|executive|specialist|associate|officer|coordinator|technician|writer|director|head|representative|operator|full[- ]?stack|sre|sde|qa)s?\b`)
	startSentence    = regexp.MustCompile(`^[A-Z][^\n?!]{15,}[.!]`)
	startSentenceCue = regexp.MustCompile(`(?i)\b(?:we(?:'re|’re| are| build| help| provide| design| develop)|our (?:team|company|client|recruitment|portal|system)|is (?:a |an |looking|hiring|seeking)|you(?:'ll|’ll| will)|this (?:role|position|job)|the (?:role|position|ideal candidate)|responsib|experience|engineer|developer|consultant|analyst|architect|manager|designer|tester|intern|apply|resume|cv|interview|candidate|applicant|founded in|outage|maintenance)\b`)
	startQuestionCue = regexp.MustCompile(`(?i)^(?:can|could|what|how|why|do|does|is|are|will|would|should)\b`)

	skipStartRe   = regexp.MustCompile(`(?i)^skip to (?:main |the )?(?:content|main|navigation|jobs?|footer)\b|^toggle navigation\b`)
	closeSearchRe = regexp.MustCompile(`\b(?:close (?:this )?search(?: box)?|hide search(?: box)?|exit search)\b`)
	bareSearchRe  = regexp.MustCompile(`(?:^|[\s|])search(?:\s+search)*[\s|]+`)

	chatStartRe = regexp.MustCompile(`(?i)^(?:ask (?:an |our |the )?(?:expert|ai|assistant|bot|copilot|advisor|specialist)|chat with (?:us|our (?:ai|expert|team|assistant))|ai (?:assistant|chatbot|concierge)|virtual assistant|need help\?\s*(?:ask|chat)|live chat|ask me anything)\b`)
	chatTrailRe = regexp.MustCompile(`(?i)^(?:(?:retry|try again|resend|send|close|clear|reset|cancel|minimize|copy|disclaimer|feedback|privacy policy|terms of (?:use|service)|ask another question|new chat)\b|(?:sending|thinking|loading)(?:\.{3}|\b))`)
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
	navOfferingRe = regexp.MustCompile(`\b(?:about us|about|company|who we are|services|it services|solutions|products|what we do|industries)\b`)
	navCareerRe   = regexp.MustCompile(`\b(?:careers|contact us)\b`)
	navEndRe      = regexp.MustCompile(`\b(?:contact us|careers|get in touch|request a demo|book a demo)\b`)
	navProseRe    = regexp.MustCompile(`\b(?:we offer|we build|we help|we provide|we are a|we are an|we develop|is a|are looking|you will|our team (?:is|are|has|have|builds|works|helps|loves|cares)|our company|has an|have a|please|must|should|will be|founded in|based in|years of|experience in|with us|for our)\b`)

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

	chatMarkerPhrases = [][]byte{
		[]byte("failed to send. please try again."),
		[]byte("failed to send. please try again"),
		[]byte("failed to send please try again."),
		[]byte("failed to send please try again"),
		[]byte("failed to send."),
		[]byte("failed to send"),
		[]byte("please try again later."),
		[]byte("please try again later"),
		[]byte("please try again."),
		[]byte("please try again"),
		[]byte("something went wrong."),
		[]byte("something went wrong"),
		[]byte("or press enter"),
		[]byte("press enter to send"),
		[]byte("what are you curious about?"),
		[]byte("what are you curious about"),
		[]byte("type your question"),
		[]byte("type your message"),
		[]byte("type a question"),
		[]byte("type a message"),
		[]byte("ask a question"),
		[]byte("ask another question"),
		[]byte("ask your question"),
		[]byte("responses are generated by ai"),
		[]byte("responses may be generated by ai"),
		[]byte("ai-generated"),
		[]byte("ai can make mistakes"),
		[]byte("powered by ai"),
		[]byte("start a new chat"),
		[]byte("new conversation"),
		[]byte("clear chat"),
		[]byte("end chat"),
		[]byte("close chat"),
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
	if len(s) == 0 {
		return 0, false
	}
	b := s[0]
	if b >= 'A' && b <= 'Z' {
		b += 'a' - 'A'
	}
	switch b {
	case 's', 't':
		if n, ok := cutSkipHeader(s, title); ok {
			return n, true
		}
		if b == 't' {
			if n, ok := cutCookieNotice(s); ok {
				return n, true
			}
		} else {
			if n, ok := cutAppDownload(s); ok {
				return n, true
			}
			if n, ok := cutLoginModal(s); ok {
				return n, true
			}
			if n, ok := cutContactHeader(s, title); ok {
				return n, true
			}
		}
	case 'c':
		if n, ok := cutCookieNotice(s); ok {
			return n, true
		}
		if n, ok := cutChatWidget(s, title); ok {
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
	case 'a':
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
		if n, ok := cutNavStrip(s, title); ok {
			return n, true
		}
	case 'm', 'n', 'o':
		if b == 'n' {
			if n, ok := cutChatWidget(s, title); ok {
				return n, true
			}
		}
		if b == 'm' {
			if n, ok := cutCookieNotice(s); ok {
				return n, true
			}
			if n, ok := cutLoginModal(s); ok {
				return n, true
			}
		}
		if b == 'o' {
			if n, ok := cutCurrentOpenings(s, title); ok {
				return n, true
			}
		}
		if n, ok := cutNavStrip(s, title); ok {
			return n, true
		}
	case 'h':
		if n, ok := cutContactHeader(s, title); ok {
			return n, true
		}
		if n, ok := cutNavStrip(s, title); ok {
			return n, true
		}
	case 'w', 'y', 'b':
		if n, ok := cutCookieNotice(s); ok {
			return n, true
		}
		if b == 'w' {
			if n, ok := cutLoginModal(s); ok {
				return n, true
			}
			if n, ok := cutContactHeader(s, title); ok {
				return n, true
			}
		}
	case 'l':
		if n, ok := cutChatWidget(s, title); ok {
			return n, true
		}
		if n, ok := cutLoginModal(s); ok {
			return n, true
		}
	case 'x':
		if n, ok := cutAppDownload(s); ok {
			return n, true
		}
		if n, ok := cutLoginModal(s); ok {
			return n, true
		}
	case 'v':
		if n, ok := cutChatWidget(s, title); ok {
			return n, true
		}
	case 'g', 'd':
		if n, ok := cutAppDownload(s); ok {
			return n, true
		}
		if n, ok := cutContactHeader(s, title); ok {
			return n, true
		}
	case 'j':
		if n, ok := cutCurrentOpenings(s, title); ok {
			return n, true
		}
	case 'q', 'e', 'r', '+', '(', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if n, ok := cutContactHeader(s, title); ok {
			return n, true
		}
	default:
		if b >= utf8.RuneSelf {
			if n, ok := cutCookieNotice(s); ok {
				return n, true
			}
			if n, ok := cutAppDownload(s); ok {
				return n, true
			}
			if n, ok := cutLoginModal(s); ok {
				return n, true
			}
			if n, ok := cutContactHeader(s, title); ok {
				return n, true
			}
		} else if n, ok := cutContactHeader(s, title); ok {
			return n, true
		}
	}
	return 0, false
}

func asciiLowerBytes(s string) []byte {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return out
}

type wordTok struct {
	start, end int
}

func toLowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func eqWord(s string, t wordTok, lit string) bool {
	if t.end-t.start != len(lit) {
		return false
	}
	for i := 0; i < len(lit); i++ {
		if toLowerASCII(s[t.start+i]) != lit[i] {
			return false
		}
	}
	return true
}

func hasWordPrefix(s string, t wordTok, prefix string) bool {
	if t.end-t.start < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if toLowerASCII(s[t.start+i]) != prefix[i] {
			return false
		}
	}
	return true
}

func allDigits(s string, t wordTok) bool {
	if t.end <= t.start {
		return false
	}
	for i := t.start; i < t.end; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func onlySpaceOrDash(s string, a, b int) bool {
	if a > b {
		return false
	}
	for i := a; i < b; i++ {
		switch s[i] {
		case ' ', '\t', '\r', '\n', '-':
		default:
			return false
		}
	}
	return true
}

func hasSepDashColon(s string, pos int) (end int, ok bool) {
	i := pos
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) {
		return 0, false
	}
	if s[i] == ':' || s[i] == '-' {
		return i + 1, true
	}
	if strings.HasPrefix(s[i:], "–") || strings.HasPrefix(s[i:], "—") {
		_, size := utf8.DecodeRuneInString(s[i:])
		return i + size, true
	}
	return 0, false
}

func hasColonOrDashNonSpace(s string, pos int) bool {
	end, ok := hasSepDashColon(s, pos)
	if !ok {
		return false
	}
	for end < len(s) && (s[end] == ' ' || s[end] == '\t' || s[end] == '\r' || s[end] == '\n') {
		end++
	}
	return end < len(s)
}

func hasColonOrDashDigit(s string, pos int) bool {
	end, ok := hasSepDashColon(s, pos)
	if !ok {
		return false
	}
	for end < len(s) && (s[end] == ' ' || s[end] == '\t' || s[end] == '\r' || s[end] == '\n') {
		end++
	}
	return end < len(s) && s[end] >= '0' && s[end] <= '9'
}

func hasDomainAfterAt(s string) bool {
	i := 0
	for i < len(s) && (isWordByte(s[i]) || s[i] == '-' || s[i] == '.') {
		i++
	}
	dom := s[:i]
	dot := strings.LastIndexByte(dom, '.')
	return dot > 0 && len(dom)-dot-1 >= 2
}

func isJobEmailLocal(s string, t wordTok) bool {
	switch t.end - t.start {
	case 2:
		return eqWord(s, t, "hr")
	case 4:
		return eqWord(s, t, "jobs")
	case 6:
		return eqWord(s, t, "talent") || eqWord(s, t, "hiring") || eqWord(s, t, "resume")
	case 7:
		return eqWord(s, t, "careers")
	case 10:
		return eqWord(s, t, "recruiting")
	case 11:
		return eqWord(s, t, "recruitment")
	}
	return false
}

func isWorkRoleWord(s string, t wordTok) bool {
	return eqWord(s, t, "role") || eqWord(s, t, "position") || eqWord(s, t, "job") || eqWord(s, t, "work")
}

func isShiftLeadWord(s string, t wordTok) bool {
	return eqWord(s, t, "night") || eqWord(s, t, "day") || eqWord(s, t, "evening") ||
		eqWord(s, t, "morning") || eqWord(s, t, "rotational") || eqWord(s, t, "us") ||
		eqWord(s, t, "uk") || eqWord(s, t, "graveyard")
}

func isNoticeTarget(s string, t wordTok) bool {
	return eqWord(s, t, "our") || eqWord(s, t, "the") || eqWord(s, t, "all") ||
		eqWord(s, t, "applicants") || eqWord(s, t, "candidates") ||
		eqWord(s, t, "interviews") || eqWord(s, t, "applications") || eqWord(s, t, "this")
}

func isIntroDescriptor(s string, toks []wordTok, i int) (int, bool) {
	if i >= len(toks) {
		return 0, false
	}
	t := toks[i]
	if eqWord(s, t, "fast") && i+1 < len(toks) && toks[i+1].start == t.end+1 && s[t.end] == '-' && eqWord(s, toks[i+1], "growing") {
		return i + 1, true
	}
	switch t.end - t.start {
	case 2:
		return i, eqWord(s, t, "it") || eqWord(s, t, "ai")
	case 4:
		return i, eqWord(s, t, "tech") || eqWord(s, t, "saas") || eqWord(s, t, "data")
	case 5:
		return i, eqWord(s, t, "cloud")
	case 6:
		return i, eqWord(s, t, "global")
	case 7:
		return i, eqWord(s, t, "leading") || eqWord(s, t, "product") || eqWord(s, t, "fintech") || eqWord(s, t, "digital")
	case 8:
		return i, eqWord(s, t, "software")
	case 10:
		return i, eqWord(s, t, "innovative") || eqWord(s, t, "technology") || eqWord(s, t, "consulting") || eqWord(s, t, "enterprise")
	case 11:
		return i, eqWord(s, t, "engineering")
	}
	return 0, false
}

func isIntroNoun(s string, t wordTok, allowTeam bool) bool {
	if allowTeam && eqWord(s, t, "team") {
		return true
	}
	switch t.end - t.start {
	case 4:
		return eqWord(s, t, "firm")
	case 7:
		return eqWord(s, t, "company") || eqWord(s, t, "startup")
	case 8:
		return eqWord(s, t, "platform") || eqWord(s, t, "provider")
	case 12:
		return eqWord(s, t, "organization") || eqWord(s, t, "organisation")
	}
	return false
}

func isIntroPhrase(s string, toks []wordTok, i int, allowTeam bool) bool {
	cur := i
	if cur < len(toks) && (eqWord(s, toks[cur], "a") || eqWord(s, toks[cur], "an") || (allowTeam && eqWord(s, toks[cur], "the"))) {
		cur++
	}
	endIdx, ok := isIntroDescriptor(s, toks, cur)
	if !ok {
		return false
	}
	limit := min(len(s), toks[endIdx].end+40)
	for j := endIdx + 1; j < len(toks) && toks[j].start < limit; j++ {
		if strings.ContainsAny(s[toks[j-1].end:toks[j].start], ".!?\n") {
			break
		}
		if isIntroNoun(s, toks[j], allowTeam) {
			return true
		}
	}
	return false
}

func isRefID(s string, toks []wordTok, i int) bool {
	if i+1 >= len(toks) {
		return false
	}
	next := toks[i+1]
	if eqWord(s, next, "id") || eqWord(s, next, "no") || eqWord(s, next, "number") || eqWord(s, next, "code") {
		return i+2 < len(toks) && toks[i+2].start-next.end <= 4
	}
	for p := toks[i].end; p < next.start; p++ {
		if s[p] == '#' {
			return true
		}
	}
	return false
}

func isResumeDoc(s string, t wordTok) bool {
	if eqWord(s, t, "cv") || eqWord(s, t, "resume") || eqWord(s, t, "application") || eqWord(s, t, "portfolio") {
		return true
	}
	// Handle accented "résumé" / "RÉSUMÉ" without allocating.
	if eqWord(s, t, "r") && t.end < len(s) {
		rest := s[t.start:]
		if strings.HasPrefix(rest, "résumé") || strings.HasPrefix(rest, "Résumé") || strings.HasPrefix(rest, "RÉSUMÉ") {
			return true
		}
	}
	return false
}

func isApplyDoc(s string, toks []wordTok, i int) bool {
	cur := i + 1
	if cur < len(toks) && (eqWord(s, toks[cur], "your") || eqWord(s, toks[cur], "a") || eqWord(s, toks[cur], "the")) {
		cur++
	}
	if cur >= len(toks) || !isResumeDoc(s, toks[cur]) {
		return false
	}
	// Skip accented tail token of "résumé" if split on UTF-8 bytes.
	if eqWord(s, toks[cur], "r") && cur+1 < len(toks) && eqWord(s, toks[cur+1], "sum") {
		cur++
	}
	prepIdx := cur + 1
	if prepIdx >= len(toks) {
		return false
	}
	p := toks[prepIdx]
	return eqWord(s, p, "to") || eqWord(s, p, "at") || eqWord(s, p, "by") || eqWord(s, p, "before") || eqWord(s, p, "with")
}

func isLocationPair(s string, toks []wordTok, i int) bool {
	return i+1 < len(toks) && (eqWord(s, toks[i+1], "location") || eqWord(s, toks[i+1], "locations")) && func() bool {
		_, ok := hasSepDashColon(s, toks[i+1].end)
		return ok
	}()
}

// Single-pass ASCII keyword/token scanner replacing a ~60-branch RE2 NFA.
func firstProtectedOffset(s string) int {
	if len(s) == 0 {
		return -1
	}
	var stackToks [32]wordTok
	toks := stackToks[:0]
	byteBest := -1
	start := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isWordByte(c) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			toks = append(toks, wordTok{start: start, end: i})
			start = -1
		}
		if c == '@' && byteBest < 0 && len(toks) > 0 && toks[len(toks)-1].end == i &&
			isJobEmailLocal(s, toks[len(toks)-1]) && hasDomainAfterAt(s[i+1:]) {
			byteBest = toks[len(toks)-1].start
		} else if c >= utf8.RuneSelf && byteBest < 0 {
			if c == 0xe2 && i+2 < len(s) && s[i+1] == 0x82 && s[i+2] == 0xb9 {
				byteBest = i
			} else if len(s) > 6 {
				r, size := utf8.DecodeRuneInString(s[i:])
				if unicode.IsLetter(r) && !unicode.In(r, unicode.Latin) {
					byteBest = i
				}
				i += size - 1
			}
		}
	}
	if start >= 0 {
		toks = append(toks, wordTok{start: start, end: len(s)})
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if byteBest >= 0 && t.start >= byteBest {
			return byteBest
		}
		switch toLowerASCII(s[t.start]) {
		case 'a':
			if eqWord(s, t, "about") && i+2 < len(toks) {
				if (eqWord(s, toks[i+1], "the") && (eqWord(s, toks[i+2], "role") || eqWord(s, toks[i+2], "company"))) ||
					(eqWord(s, toks[i+1], "our") && eqWord(s, toks[i+2], "company")) {
					return t.start
				}
			} else if eqWord(s, t, "applicant") && i+1 < len(toks) && eqWord(s, toks[i+1], "notice") {
				return t.start
			} else if eqWord(s, t, "application") && i+1 < len(toks) && eqWord(s, toks[i+1], "portal") {
				return t.start
			} else if eqWord(s, t, "apply") && i+1 < len(toks) {
				n := toks[i+1]
				if eqWord(s, n, "by") || eqWord(s, n, "before") || eqWord(s, n, "until") {
					return t.start
				}
				if (eqWord(s, n, "at") || eqWord(s, n, "to")) && i+2 < len(toks) && strings.IndexByte(s[n.end:min(len(s), toks[i+2].end+2)], '@') >= 0 {
					return t.start
				}
			} else if eqWord(s, t, "attach") && isApplyDoc(s, toks, i) {
				return t.start
			}
		case 'c':
			if eqWord(s, t, "ctc") || eqWord(s, t, "compensation") {
				return t.start
			}
			if eqWord(s, t, "closing") && i+1 < len(toks) && eqWord(s, toks[i+1], "date") {
				if _, ok := hasSepDashColon(s, toks[i+1].end); ok {
					return t.start
				}
			}
		case 'd':
			if eqWord(s, t, "deadline") {
				return t.start
			}
			if eqWord(s, t, "date") && i+1 < len(toks) && eqWord(s, toks[i+1], "posted") {
				if _, ok := hasSepDashColon(s, toks[i+1].end); ok {
					return t.start
				}
			}
			if eqWord(s, t, "day") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
		case 'e':
			if eqWord(s, t, "email") && isApplyDoc(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "equal") && i+1 < len(toks) && eqWord(s, toks[i+1], "opportunity") {
				return t.start
			}
			if eqWord(s, t, "evening") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
			if eqWord(s, t, "experience") && hasColonOrDashDigit(s, t.end) {
				return t.start
			}
		case 'f':
			if eqWord(s, t, "founded") && i+2 < len(toks) && eqWord(s, toks[i+1], "in") &&
				toks[i+2].end-toks[i+2].start == 4 && allDigits(s, toks[i+2]) &&
				((s[toks[i+2].start] == '1' && s[toks[i+2].start+1] == '9') || (s[toks[i+2].start] == '2' && s[toks[i+2].start+1] == '0')) {
				return t.start
			}
			if eqWord(s, t, "fraud") && i+1 < len(toks) && eqWord(s, toks[i+1], "alert") {
				return t.start
			}
			if eqWord(s, t, "full") && i+2 < len(toks) && eqWord(s, toks[i+1], "time") && onlySpaceOrDash(s, t.end, toks[i+1].start) && isWorkRoleWord(s, toks[i+2]) {
				return t.start
			}
		case 'g':
			if eqWord(s, t, "graveyard") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
		case 'h':
			if eqWord(s, t, "hiring") && i+1 < len(toks) && eqWord(s, toks[i+1], "notice") {
				return t.start
			}
			if eqWord(s, t, "how") && i+2 < len(toks) && eqWord(s, toks[i+1], "to") && eqWord(s, toks[i+2], "apply") {
				return t.start
			}
			if eqWord(s, t, "hybrid") && i+1 < len(toks) && isWorkRoleWord(s, toks[i+1]) {
				return t.start
			}
		case 'i':
			if eqWord(s, t, "important") && i+1 < len(toks) {
				if (eqWord(s, toks[i+1], "notice") || eqWord(s, toks[i+1], "update")) &&
					i+3 < len(toks) && eqWord(s, toks[i+2], "for") && eqWord(s, toks[i+3], "applicants") {
					return t.start
				}
				if eqWord(s, toks[i+1], "notice") && i+2 < len(toks) && isNoticeTarget(s, toks[i+2]) {
					if _, ok := hasSepDashColon(s, toks[i+1].end); ok {
						return t.start
					}
				}
			}
			if eqWord(s, t, "is") && isIntroPhrase(s, toks, i+1, false) {
				return t.start
			}
		case 'j':
			if eqWord(s, t, "job") {
				if i+1 < len(toks) && eqWord(s, toks[i+1], "description") {
					return t.start
				}
				if isLocationPair(s, toks, i) || isRefID(s, toks, i) {
					return t.start
				}
			}
		case 'l':
			if eqWord(s, t, "lpa") {
				return t.start
			}
			if eqWord(s, t, "last") && i+1 < len(toks) && eqWord(s, toks[i+1], "date") {
				if _, ok := hasSepDashColon(s, toks[i+1].end); ok {
					return t.start
				}
			}
			if (eqWord(s, t, "location") || eqWord(s, t, "locations")) && hasColonOrDashNonSpace(s, t.end) {
				return t.start
			}
		case 'm':
			if eqWord(s, t, "mail") && isApplyDoc(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "medical") && i+1 < len(toks) && eqWord(s, toks[i+1], "insurance") {
				return t.start
			}
			if eqWord(s, t, "morning") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
		case 'n':
			if eqWord(s, t, "never") && i+3 < len(toks) && (eqWord(s, toks[i+1], "charge") || eqWord(s, toks[i+1], "charges")) &&
				eqWord(s, toks[i+2], "a") && eqWord(s, toks[i+3], "fee") {
				return t.start
			}
			if eqWord(s, t, "night") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
			if eqWord(s, t, "notice") && i+1 < len(toks) && isNoticeTarget(s, toks[i+1]) {
				if _, ok := hasSepDashColon(s, t.end); ok && !(i > 0 && eqWord(s, toks[i-1], "cookie")) {
					return t.start
				}
			}
		case 'o':
			if eqWord(s, t, "outage") {
				return t.start
			}
			if eqWord(s, t, "office") && isLocationPair(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "onsite") && i+1 < len(toks) && isWorkRoleWord(s, toks[i+1]) {
				return t.start
			}
			if eqWord(s, t, "on") && i+2 < len(toks) && eqWord(s, toks[i+1], "site") && onlySpaceOrDash(s, t.end, toks[i+1].start) && isWorkRoleWord(s, toks[i+2]) {
				return t.start
			}
			if eqWord(s, t, "opening") && isRefID(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "our") && i+1 < len(toks) {
				if eqWord(s, toks[i+1], "company") || (eqWord(s, toks[i+1], "engineering") && i+2 < len(toks) && eqWord(s, toks[i+2], "team")) {
					return t.start
				}
			}
		case 'p':
			if eqWord(s, t, "paid") && i+1 < len(toks) && eqWord(s, toks[i+1], "leave") {
				return t.start
			}
			if eqWord(s, t, "part") && i+2 < len(toks) && eqWord(s, toks[i+1], "time") && onlySpaceOrDash(s, t.end, toks[i+1].start) && isWorkRoleWord(s, toks[i+2]) {
				return t.start
			}
			if eqWord(s, t, "per") && i+1 < len(toks) && (eqWord(s, toks[i+1], "month") || eqWord(s, toks[i+1], "annum")) {
				return t.start
			}
			if eqWord(s, t, "position") && isRefID(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "posted") {
				end := t.end
				if i+1 < len(toks) && (eqWord(s, toks[i+1], "on") || eqWord(s, toks[i+1], "date")) {
					end = toks[i+1].end
				}
				if _, ok := hasSepDashColon(s, end); ok {
					return t.start
				}
			}
			if eqWord(s, t, "published") {
				end := t.end
				if i+1 < len(toks) && eqWord(s, toks[i+1], "on") {
					end = toks[i+1].end
				}
				if _, ok := hasSepDashColon(s, end); ok {
					return t.start
				}
			}
		case 'q':
			if eqWord(s, t, "qualifications") {
				return t.start
			}
		case 'r':
			if eqWord(s, t, "responsibilities") || eqWord(s, t, "requirements") {
				return t.start
			}
			if eqWord(s, t, "required") && i+1 < len(toks) && eqWord(s, toks[i+1], "skills") {
				return t.start
			}
			if eqWord(s, t, "recruitment") && i+1 < len(toks) && (eqWord(s, toks[i+1], "system") || eqWord(s, toks[i+1], "scam")) {
				return t.start
			}
			if eqWord(s, t, "remote") && i+1 < len(toks) && isWorkRoleWord(s, toks[i+1]) {
				return t.start
			}
			if eqWord(s, t, "role") && isRefID(s, toks, i) {
				return t.start
			}
			if (eqWord(s, t, "ref") || eqWord(s, t, "reference")) && isRefID(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "req") && i+1 < len(toks) && toks[i+1].start == t.end+1 && (s[t.end] == '-' || s[t.end] == '_') &&
				s[toks[i+1].start] >= '0' && s[toks[i+1].start] <= '9' {
				return t.start
			}
			if (eqWord(s, t, "req") || eqWord(s, t, "requisition")) && isRefID(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "rotational") && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
		case 's':
			if eqWord(s, t, "salary") || eqWord(s, t, "stipend") {
				return t.start
			}
			if eqWord(s, t, "scam") && i+1 < len(toks) && eqWord(s, toks[i+1], "alert") {
				return t.start
			}
			if (eqWord(s, t, "send") || eqWord(s, t, "share") || eqWord(s, t, "submit")) && isApplyDoc(s, toks, i) {
				return t.start
			}
			if (eqWord(s, t, "shift") || eqWord(s, t, "shifts")) {
				if _, ok := hasSepDashColon(s, t.end); ok {
					return t.start
				}
			}
			if eqWord(s, t, "shortlisted") && i+1 < len(toks) && eqWord(s, toks[i+1], "candidates") {
				return t.start
			}
		case 't':
			if eqWord(s, t, "technical") && i+1 < len(toks) && (eqWord(s, toks[i+1], "issue") || eqWord(s, toks[i+1], "issues")) {
				return t.start
			}
			if eqWord(s, t, "to") && i+1 < len(toks) && eqWord(s, toks[i+1], "apply") {
				return t.start
			}
		case 'u':
			if eqWord(s, t, "under") && i+1 < len(toks) && eqWord(s, toks[i+1], "maintenance") {
				return t.start
			}
			if eqWord(s, t, "upload") && isApplyDoc(s, toks, i) {
				return t.start
			}
			if (eqWord(s, t, "us") || eqWord(s, t, "uk")) && i+1 < len(toks) && (eqWord(s, toks[i+1], "shift") || eqWord(s, toks[i+1], "shifts")) {
				return t.start
			}
		case 'v':
			if eqWord(s, t, "vacancy") && isRefID(s, toks, i) {
				return t.start
			}
		case 'w':
			if eqWord(s, t, "walkin") {
				return t.start
			}
			if eqWord(s, t, "walk") && i+1 < len(toks) && eqWord(s, toks[i+1], "in") && onlySpaceOrDash(s, t.end, toks[i+1].start) {
				return t.start
			}
			if eqWord(s, t, "work") && isLocationPair(s, toks, i) {
				return t.start
			}
			if eqWord(s, t, "we") && i+1 < len(toks) {
				if eqWord(s, toks[i+1], "build") || eqWord(s, toks[i+1], "develop") {
					return t.start
				}
				if eqWord(s, toks[i+1], "are") {
					if i+3 < len(toks) && eqWord(s, toks[i+2], "looking") && eqWord(s, toks[i+3], "for") {
						return t.start
					}
					if isIntroPhrase(s, toks, i+2, true) {
						return t.start
					}
				}
			}
		case 'y':
			if eqWord(s, t, "you") && i+1 < len(toks) && eqWord(s, toks[i+1], "will") {
				return t.start
			}
		default:
			if allDigits(s, t) && i+2 < len(toks) &&
				(eqWord(s, toks[i+1], "year") || eqWord(s, toks[i+1], "years") || eqWord(s, toks[i+1], "yr") || eqWord(s, toks[i+1], "yrs")) {
				e := i + 2
				if eqWord(s, toks[e], "of") && e+1 < len(toks) {
					e++
				}
				if hasWordPrefix(s, toks[e], "exp") {
					return t.start
				}
			}
		}
		if i > 0 && isShiftLeadWord(s, toks[i-1]) && (eqWord(s, t, "shift") || eqWord(s, t, "shifts")) {
			return toks[i-1].start
		}
	}
	return byteBest
}

func findLastChatMarkerEnd(low []byte) int {
	bestEnd := -1
	for _, phrase := range chatMarkerPhrases {
		minStart := 0
		if bestEnd >= 0 {
			minStart = max(0, bestEnd+1-len(phrase))
		}
		off := len(low)
		for off-minStart >= len(phrase) {
			rel := bytes.LastIndex(low[minStart:off], phrase)
			if rel < 0 {
				break
			}
			i := minStart + rel
			end := i + len(phrase)
			leftOK := i == 0 || !isWordByte(phrase[0]) || !isWordByte(low[i-1])
			rightOK := end == len(low) || !isWordByte(phrase[len(phrase)-1]) || !isWordByte(low[end])
			if leftOK && rightOK {
				if end > bestEnd {
					bestEnd = end
				}
				break
			}
			off = i + len(phrase) - 1
		}
	}
	return bestEnd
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
	if title == "" {
		return false
	}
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

func isPureASCIITitle(title string) bool {
	for i := 0; i < len(title); i++ {
		c := title[i]
		if c >= utf8.RuneSelf || c == '+' || c == '#' {
			return false
		}
	}
	return true
}

func findTitleByteOffset(s, title string) int {
	if title == "" {
		return -1
	}
	if isPureASCIITitle(title) {
		var tbuf [12]wordTok
		tw := tbuf[:0]
		start := -1
		for i := 0; i < len(title); i++ {
			if isWordByte(title[i]) {
				if start < 0 {
					start = i
				}
			} else if start >= 0 {
				tw = append(tw, wordTok{start: start, end: i})
				start = -1
			}
		}
		if start >= 0 {
			tw = append(tw, wordTok{start: start, end: len(title)})
		}
		if len(tw) == 0 {
			return -1
		}
		first := tw[0]
		firstLen := first.end - first.start
		for i := 0; i < len(s); {
			if !isWordByte(s[i]) {
				i++
				continue
			}
			tStart := i
			for i < len(s) && isWordByte(s[i]) {
				i++
			}
			if i-tStart != firstLen || !eqWordTok(s, tStart, i, title, first.start, first.end) {
				continue
			}
			matched := true
			pos := i
			for j := 1; j < len(tw); j++ {
				for pos < len(s) && !isWordByte(s[pos]) {
					pos++
				}
				nStart := pos
				for pos < len(s) && isWordByte(s[pos]) {
					pos++
				}
				if pos-nStart != tw[j].end-tw[j].start || !eqWordTok(s, nStart, pos, title, tw[j].start, tw[j].end) {
					matched = false
					break
				}
			}
			if matched {
				return tStart
			}
		}
		return -1
	}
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

func eqWordTok(a string, aStart, aEnd int, b string, bStart, bEnd int) bool {
	n := aEnd - aStart
	if n != bEnd-bStart {
		return false
	}
	for k := 0; k < n; k++ {
		if toLowerASCII(a[aStart+k]) != toLowerASCII(b[bStart+k]) {
			return false
		}
	}
	return true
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
	low := asciiLowerBytes(s[startEnd:limit])
	if m := closeSearchRe.FindIndex(low); m != nil {
		if firstProtectedOffset(s[startEnd:startEnd+m[1]]) >= 0 {
			return startEnd, true
		}
		return startEnd + m[1], true
	}
	if veto := firstProtectedOffset(s[startEnd:limit]); veto >= 0 {
		low = low[:veto]
	}
	for _, m := range bareSearchRe.FindAllIndex(low, -1) {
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
	if idx := findTitleByteOffset(s[startEnd:limit], title); idx >= 0 {
		limit = startEnd + idx
	}
	if veto := firstProtectedOffset(s[startEnd:limit]); veto >= 0 {
		limit = startEnd + veto
	}
	lastEnd := findLastChatMarkerEnd(asciiLowerBytes(s[startEnd:limit]))
	if lastEnd < 0 {
		return 0, false
	}
	pos := skipWS(s, startEnd+lastEnd)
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
			if sawSentence && sawAction {
				break
			}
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
		pos += m[1]
	}
	if pos <= start || firstProtectedOffset(s[start:pos]) >= 0 || !appCueRe.MatchString(s[start:pos]) {
		return 0, false
	}
	return pos, true
}

func hasASCIILetter(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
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
		if pos > start && hasASCIILetter(tok) {
			controls++
		}
		pos += m[1]
	}
	if pos <= start || controls < 2 || firstProtectedOffset(s[start:pos]) >= 0 || !loginStrongRe.MatchString(s[start:pos]) {
		return 0, false
	}
	return pos, true
}

func isNavConnector(low []byte, a, b int) bool {
	switch b - a {
	case 1:
		return low[a] == 'a'
	case 2:
		w0, w1 := low[a], low[a+1]
		return (w0 == 'o' && (w1 == 'f' || w1 == 'n')) ||
			(w0 == 'i' && w1 == 'n') ||
			(w0 == 't' && w1 == 'o') ||
			(w0 == 'a' && (w1 == 't' || w1 == 's' || w1 == 'n')) ||
			(w0 == 'b' && w1 == 'y')
	case 3:
		return (low[a] == 'a' && low[a+1] == 'n' && low[a+2] == 'd') ||
			(low[a] == 'f' && low[a+1] == 'o' && low[a+2] == 'r') ||
			(low[a] == 't' && low[a+1] == 'h' && low[a+2] == 'e')
	}
	return false
}

func hasNavProse(cand string, low []byte) bool {
	if strings.ContainsAny(cand, "?!") || sentenceEndRe.MatchString(cand) || navProseRe.Match(low) {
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
	for i := 0; i < len(cand); {
		for i < len(cand) && (cand[i] == ' ' || cand[i] == '\t' || cand[i] == ',' || cand[i] == '|' || cand[i] == '/' || cand[i] == '-') {
			i++
		}
		if i >= len(cand) {
			break
		}
		wStart := i
		hasLetter := false
		allLower := true
		for i < len(cand) && cand[i] != ' ' && cand[i] != '\t' && cand[i] != ',' && cand[i] != '|' && cand[i] != '/' && cand[i] != '-' {
			c := cand[i]
			if c >= 'a' && c <= 'z' {
				hasLetter = true
			} else if c >= 'A' && c <= 'Z' {
				hasLetter = true
				allLower = false
			} else if c >= utf8.RuneSelf {
				r, size := utf8.DecodeRuneInString(cand[i:])
				if unicode.IsLetter(r) {
					hasLetter = true
					if !unicode.IsLower(r) {
						allLower = false
					}
				}
				i += size
				continue
			}
			i++
		}
		if isNavConnector(low, wStart, i) {
			continue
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
	titleOffset := findTitleByteOffset(s[:limit], title)
	if titleOffset >= 0 {
		limit = titleOffset
	}
	if veto := firstProtectedOffset(s[:limit]); veto >= 0 {
		limit = veto
	}
	low := asciiLowerBytes(s[:limit])
	window := s[:limit]
	bestEnd := 0
	for _, m := range navEndRe.FindAllIndex(low, -1) {
		if titleOffset < 0 && startsWithTitle(s[m[0]:], title) {
			break
		}
		cand := window[:m[1]]
		candLow := low[:m[1]]
		if hasNavProse(cand, candLow) {
			break
		}
		if navOfferingRe.Match(candLow) && navCareerRe.Match(candLow) {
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
			if firstProtectedOffset(rem[:m[1]]) >= 0 {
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
		if sawTitle && otherRoles >= 1 {
			if startsWithTitle(ln.text, title) {
				return ln.start, true
			}
			if openingsTypeRe.MatchString(ln.text) && i+1 < len(lines) && startsWithTitle(lines[i+1].text, title) {
				return ln.start, true
			}
		}
		if sentenceEndRe.MatchString(ln.text) || startProtected(ln.text) {
			return 0, false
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
