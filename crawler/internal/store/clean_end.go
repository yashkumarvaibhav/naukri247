package store

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Only inspect contiguous runs of recognized UI lines at either edge.
// Offsets retain the exact interior, including indentation and paragraph breaks.
func cleanCareerText(text string) string {
	var lines []edgeLine
	for offset := 0; offset < len(text); {
		raw, _, _ := strings.Cut(text[offset:], "\n")
		if s := strings.TrimSpace(raw); s != "" {
			lines = append(lines, edgeLine{offset, offset + len(raw), s})
		}
		offset += len(raw) + 1
	}
	lo, hi := 0, len(lines)
	for lo < hi {
		n := edgeLength(lines[lo:hi], false)
		if n == 0 {
			break
		}
		// A checklist can have the same short labels and required marks.
		if hi > n && checklistHeading.MatchString(lines[hi-n-1].value) {
			break
		}
		hi -= n
	}
	for lo < hi {
		n := edgeLength(lines[lo:hi], true)
		if n == 0 {
			break
		}
		lo += n
	}
	if lo >= hi || lo == 0 && hi == len(lines) {
		return text
	}
	start, end := 0, len(text)
	if lo > 0 {
		start = lines[lo].start
	}
	if hi < len(lines) {
		end = lines[hi-1].end
	}
	body := strings.TrimSpace(text[start:end])
	if utf8.RuneCountInString(body) < 100 || len(strings.Fields(body)) < 12 {
		return text
	}
	return body
}

type edgeLine struct {
	start, end int
	value      string
}

type edgeKind int

const (
	unknownEdge edgeKind = iota
	field
	personal
	upload
	submit
	hint
	menu
	widget
	cookieOption
	social
)

var (
	checklistHeading = regexp.MustCompile(`(?i)\b(?:documents? (?:required|to (?:bring|submit|carry))|required documents?|checklist|please (?:include|provide)|details required)\b`)
	attachmentHint   = regexp.MustCompile(`^(?:you can upload only [0-9]+ files? \([0-9]+mb max\)\.|please upload maximum [0-9]+ files only [a-z, ]+ files\.|upload file in [a-z, ]+ format \(file size max\. [0-9]+mb\)|(?:cv/resume|cover letter) \(upload [a-z/]+ format only\))$`)
	validationHint   = regexp.MustCompile(`^(?:please (?:enter|choose) (?:your|a valid) (?:name|degree|graduation year|experience|phone number|email address|url)\.|` +
		`a valid (?:email address|phone number) is required\.|upload failed\. max size for files is [0-9]+ mb\.|` +
		`choose a file of [0-9]+ mb or less\.|` +
		`please attach your resume as a pdf, doc or docx file up to [0-9]+ mb\.)$`)
	uploadFormat = regexp.MustCompile(`^(?:(?:resume(?: / cv)?|cv) *\*? *\((?:pdf|doc)[a-z0-9, .-]*\)|` +
		`upload cv/resume *\* *allowed type\(s\): [.a-z, ]+)$`)
	contactLabel = regexp.MustCompile(`^(?:your |enter |enter your |official |work )?(?:(?:first|last|full|middle) name|name|e-?mail(?: address| id)?|(?:phone|contact|mobile)(?: number| no\.?)?)$`)
	formLabel    = regexp.MustCompile(`^(?:(?:current |preferred |expected |total |relevant |years of )?(?:location|experience(?: \(in years\))?|ctc|salary)|` +
		`(?:enter your |your )?(?:message|comments?|resume|cv|cover letter|website|subject|designation|company name|portfolio link|linkedin(?: profile| url| / portfolio(?: url)?)?)|` +
		`portfolio or profile link|resume file|position(?: applying for)?|applying for|job position|bio|` +
		`city & state|date of birth|notice period|consent|qualification|gender|age|department|how did you hear about us\?)$`)
	fileControl = regexp.MustCompile(`^(?:(?:attach|(?:click to )?upload)(?: your| the)? (?:file|cv|resume|résumé|resume */ *cv|cv\s*/\s*resume(?: / cover letter)?)(?: here)?(?:\s*\([.a-z0-9 ,/·≤<>:=+-]{1,65}\))?|` +
		`choose file|click to upload or drag & drop|upload & continue|drop your file here or click here to upload)$`)
	fileHint = regexp.MustCompile(`^(?:(?:accepted file types|allowed type\(s\)|max\.? file size):? |pdf[ ,]|drag & drop or browse |upload\()[.a-z0-9 ,/·:()]+(?:mb\.?|mb\)|choose file|docx\))$`)
	legalUI  = regexp.MustCompile(`^(?:by (?:submitting|using) this form,? you agree with the storage and handling of |get in touch with us .*quick quote$|` +
		`to provide the best experiences, we use technologies like cookies |the technical storage or access (?:is|that is) |` +
		`this site is protected by recaptcha\b|(?:i agree to |i consent to |by submitting,? you agree to ).*(?:privacy policy|personal data|recruitment and employment-related purposes)|` +
		`(?:© copyright |copyright |© ?)(?:© ?|@)?(?:19|20)[0-9]{2}\b|(?:this (?:web)?site uses|we use) cookies (?:to |for )|` +
		`by clicking .?accept all.?, you agree to .*cookies|` +
		`subscribe (?:to )?our newsletter\b|` +
		`(?:want to know [^?]+\? )?never miss an update with our (?:weekly |monthly )?newsletter\b|` +
		`(?:get in touch[,!.]? )?let['’]s discuss your requirements[.!]?$)`)
	protectedEdge = regexp.MustCompile(`@[^ ]+\.|https?://|\b(?:by [0-9]+|apply (?:at|to|before|by|via|on)|paid|leave|pay|perks|email us|send (?:your|a)|` +
		`deadline|subject|walk[ -]?in|salary|benefits?|shift|must|responsibilities|requirements:|interview|per month|years? of experience)\b|₹`)
	inlineForm = regexp.MustCompile(`^first name \* last name \* (?:email \* )?upload (?:cv|resume) \([a-z0-9 .,]{1,32}\) \* submit$`)
)

func classifyEdge(raw string) edgeKind {
	if len(raw) > 1200 {
		return unknownEdge
	}
	s := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(s, " *:"), "(optional)"))
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, "(*)"), "(required)"))
	switch s {
	case "submit", "send", "submit resume", "submit application", "send application", "submit your application", "submit details", "submit query", "send message", "download whitepaper":
		return submit
	case "uploading...", "fileuploaded.jpg", "thank you! your submission has been received!",
		"oops! something went wrong while submitting the form.", "your submission has been received!",
		"your inquiry has been successfully submitted!", "no file chosen", "delete uploaded file":
		return submit
	case "security verification", "i'm not a robot", "application form", "submit your resume here", "submit your resume", "full name is required and must contain letters only.",
		"phone is required and must contain numbers only.", "please verify that you are not a robot.",
		"×", "close", "go to top", "page load link", "scroll to top", "go to homepage", "button text",
		"this field is for validation purposes and should be left unchanged.", "leave this empty",
		"your information is strictly confidential.", "please tick the box so we can consider your application.",
		"select notice period", "are you serving notice period?", "if yes, what's your notice period?",
		"your message to the hiring managers", `" * " indicates required fields`, "accept", "decline",
		"accept all", "reject all", "deny", "save preferences", "view preferences", "manage consent",
		"{title}", "subscribe", "get in touch", "contact us", "get free trial", "start a project",
		"privacy overview", "read more about these purposes", "🇺🇸 +1":
		return hint
	case "company", "official", "purpose", "job title", "primary skill set", "looking for role",
		"preferred role", "website/portfolio", "applying for position", "brief introduction / cover note",
		"current company", "degree", "college / university", "year of graduation", "portfolio or github",
		"anything you would like us to know?", "role applying for", "tell us about yourself", "relevant skills",
		"why are you interested in this role?", "portfolio / linkedin url", "expected salary (monthly, inr)",
		"photo", "city", "applicant details", "referred by", "applying for?", "job category", "refer now",
		"preferred designation", "how did you know about us?", "work mode", "experience in yrs",
		"job function", "job role", "existing ctc (in lakhs)", "total years of experience":
		return field
	case "click to browse or drop your resume file here", "drag & drop or click to upload resume":
		return upload
	case "enquire now", "terms of use | | privacy policy":
		return hint
	case "functional", "always enabled", "functional always active", "statistics", "preferences", "marketing",
		"analytics", "performance", "advertisement", "others", "necessary":
		return cookieOption
	case "twitter", "linkedin", "facebook", "instagram", "youtube":
		return social
	case "home", "about us", "services", "careers", "quick links", "privacy policy", "terms of use",
		"terms & conditions", "follow us on social media", "request a demo", "back to home", "back to jobs", "csr policy", "visit trust center":
		return menu
	}
	switch {
	case s == "full name* email address", contactLabel.MatchString(s):
		return personal
	case formLabel.MatchString(s):
		return field
	case protectedEdge.MatchString(s):
		return unknownEdge
	case fileControl.MatchString(s), uploadFormat.MatchString(s):
		return upload
	case attachmentHint.MatchString(s), fileHint.MatchString(s), validationHint.MatchString(s):
		return hint
	case legalUI.MatchString(s), inlineForm.MatchString(s):
		return widget
	}
	return unknownEdge
}

// A location, a skill-like label or a document may occur *inside* a form,
// but cannot extend the cut beyond the last independent piece of evidence.
func edgeLength(lines []edgeLine, front bool) int {
	var people, controls, links, best int
	var marked, cookie, needsCookie bool
	var button, box bool
	for i := range lines {
		j := i
		if !front {
			j = len(lines) - 1 - i
		}
		kind := classifyEdge(lines[j].value)
		// A required message box can end a contact form without a submit label.
		messageBox := kind == field && strings.EqualFold(lines[j].value, "Message *")
		if i == 0 && kind == field && !messageBox {
			return 0
		}
		switch kind {
		case unknownEdge:
			if best == 0 {
				return specialEdge(lines, front)
			}
			return best
		case personal:
			people++
			marked = marked || strings.Contains(lines[j].value, "*")
		case upload:
			controls++
		case submit:
			button = true
		case menu:
			links++
		case widget:
			box = true
			cookie = cookie || strings.Contains(strings.ToLower(lines[j].value), "cookies")
		case cookieOption:
			needsCookie = true
			if !cookie && (front || best > 0) {
				return best
			}
		}
		if needsCookie && !cookie {
			continue
		}
		form := people >= 2 && (button || controls > 0 || people >= 3 && marked) || controls > 0 && (button || controls >= 2)
		// Don't let nearby legal text authorize a lone contact label,
		// or mistake social media tools for a navigation menu.
		switch kind {
		case field:
			if !form || !messageBox {
				continue
			}
		case personal, upload:
			if !form && !(box && strings.EqualFold(lines[j].value, "your email")) {
				continue
			}
		case social:
			if links == 0 {
				continue
			}
		}
		if form || links >= 3 || box {
			best = i + 1
		}
	}
	return best
}

var (
	testimonial = regexp.MustCompile(`(?i)^(?:employee testimonials|what our employees say|hear from our team)\n[“"](?:working here|i (?:love|enjoy) working here|my journey here)[^\n]{5,220}[”"]\n[—–-] [\pL. ]{2,45}$`)
	generalFAQ  = regexp.MustCompile(`(?i)^(?:frequently asked questions|faqs?)\ncan i apply (?:for|to) (?:multiple|more than one) (?:roles?|positions?|jobs?)\?\nyes[,!. —-]+(?:you can apply (?:for|to) (?:multiple|more than one) (?:roles?|positions?|jobs?)\.?)?$`)
)

func specialEdge(lines []edgeLine, front bool) int {
	if len(lines) >= 2 {
		pair := lines
		if !front {
			pair = lines[len(lines)-2:]
		}
		if strings.EqualFold(pair[0].value, "Download for Mac Download for Windows") && strings.EqualFold(pair[1].value, "Download for iOS Download for Android") {
			return 2
		}
	}
	if len(lines) < 3 {
		return 0
	}
	if !front {
		lines = lines[len(lines)-3:]
	}
	for _, line := range lines[:3] {
		if len(line.value) > 500 {
			return 0
		}
	}
	block := lines[0].value + "\n" + lines[1].value + "\n" + lines[2].value
	if generalFAQ.MatchString(block) || testimonial.MatchString(block) && !protectedEdge.MatchString(strings.ToLower(block)) {
		return 3
	}
	return 0
}
