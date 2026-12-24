package extract

import "regexp"

// These tests describe the subject and predicate, independent of employer
// identity or how often the sentence occurs. Apply them at clause scope so
// employer copy appended to qualifications cannot hide the next requirement.
var (
	// Hiring notices, fraud, accommodations and application data. A job
	// building a recruiting product is still work.
	applicantNotice = regexp.MustCompile(`(?i)\b(?:(?:recruiters?|recruiting team|hiring team) (?:may|will|never|only)|right to (?:have a copy|access your)|(?:request|requires?|need) (?:an? )?accommodations?|you (?:can|may) (?:request|opt out))\b`)
	hiringNotice    = regexp.MustCompile(`(?i)\b(?:` +
		`automated employment decision|notice (?:for|to) (?:[\w-]+ ){0,5}applicants|recruit(?:ing|ment) (?:communications?|purposes)|` +
		`legitimate (?:interview|recruit|job)|(?:fake|fraudulent|unauthorized) (?:recruiters?|job|offers?|hiring)|` +
		`scammers?|impersonat(?:ing|ion)|(?:our|the) (?:interview|recruitment|hiring) process|interviewing inclusive|` +
		`(?:we|[\w.-]+) (?:may |also )?(?:use|uses|utili[sz]e) (?:ai|artificial intelligence|machine learning|automated)\b.{0,100}\b(?:screen|assess|evaluat|review|recruit|hir|applic|candidate)\w*|` +
		`(?:ai|artificial intelligence|machine learning|automated) (?:tools?|systems?) (?:may be |are |will be )?used (?:in|for|to) (?:our )?(?:hir|recruit|screen|evaluat|assess)\w*)\b`)
	perk            = regexp.MustCompile(`(?i)\b(?:reimbursements?|(?:wellness|wifi|wi-fi|internet|equipment) allowance|paid (?:vacation|leave|volunteer|time off)|parental leave|perks and benefits|health (?:insurance|coverage)|home office (?:budget|stipend|allowance)|company[- ]provided (?:equipment|laptops?)|(?:free|provided with|provide you with|receive|supply) (?:an? )?(?:[\w-]+ ){0,2}(?:laptop|macbook|equipment))\b`)
	recruitingPitch = regexp.MustCompile(`(?i)^(?:you(?: will|['’]ll) (?:enjoy|receive|get access to)|(?:free|subsidized|sponsored) (?:access|training|courses?|certifications?)|(?:when|once) you join\b|join (?:us|our|the)\b|(?:get to know|life at|why join) .+|why [\w.-]+\??$|the [\w.-]+ experience$|(?:are you )?ready to\b|if you (?:thrive|are passionate)\b)|\b(?:accelerate your (?:future|career)|your moment|launching pad|make an impact with us)\b`)
	recognition     = regexp.MustCompile(`(?i)\b(?:awards? (?:and|&) recognition|(?:won|received) .{0,70}award|(?:secured|raised) .{0,55}(?:funding|million|billion)|backed by|our (?:investors|awards)|ranked (?:as|among)|(?:named|recognized as) (?:one of|a leader)|trusted by|market leader|at the forefront|the pioneer|our (?:people|employees) create)\b`)

	// Third-person company or product introductions, including ticker
	// symbols and introductory phrases before the subject.
	namedPitch = regexp.MustCompile(`(?:^|[,—] +)(?:[\p{Lu}\d][\pL\d&.'’-]* ){1,5}(?:\([^)]+\) )?(?i:` +
		`(?:is|are) (?:an? |the )?[^,.;]{0,85}\b(?:compan(?:y|ies)|provider|leader|platform|pioneer|startup|organization|business|vendor|firm)\b|` +
		`(?:is|are) (?:once again |now )?(?:shaping|redefining|revolutionizing|transforming|built for)|` +
		`(?:has |have )?(?:empowers?|empowered|enables?|secures|powers|delivers|offers|leverages|provides|serves|helps|connects|builds|develops|creates|speciali[sz]es in)\b)`)
	companyVoice = regexp.MustCompile(`(?i)(?:^|[,—] +)(?:` +
		`we(?: are|['’]re) (?:an?|the) (?:[\w-]+ ){0,6}(?:company|platform|provider|startup|leader|organization|firm)\b|we (?:also )?(?:build|develop|offer|address|help|deliver|provide|enable|empower|serve|create|connect|speciali[sz]e|use|leverage|have experience|are (?:uniting|embedding|transforming|redefining|building|creating))\b|` +
		`our (?:[\w-]+ ){0,4}(?:products?|platforms?|solutions?|customers?|clients?|services?|portfolio|company|technolog(?:y|ies)|tools?|mission|vision|business|investors|innovations?)\b(?:,| (?:is|are|can|has|have|uses?|offers?|builds?|helps?|provides?|supports?|includes?|integrates?|runs?|delivers?|enables?|connects?|combines?|leverages?|relies|rely|spans?|covers?|features?|works?|empowers?|tackles?|trusts?)\b)|` +
		`(?:the|this) (?:product|platform|solution) (?:supports|uses|integrates|offers|includes)\b|` +
		`(?:powered by|delivered as|through (?:its|our) ecosystem|(?:innovation|excellence|integrity) is|(?:our|this) (?:research|work) (?:continues|builds on)|a global company)\b)`)
	// Candidate instructions and direct team/stack descriptions take
	// precedence over marketing cues in the remainder of the clause.
	workSubject = regexp.MustCompile(`(?i)^(?:at [^,]{1,50}, )?(?:you(?: will|['’]ll| must| should| need| are| have| can| bring)\b|we(?: are|['’]re)? (?:need|seek(?:ing)?|look(?:ing)? for|want|require|hire|hiring)|our (?:[\w-]+ ){0,2}(?:team|stack)\b|(?:experience|expertise|proficiency|familiarity|knowledge) (?:with|in|of)|(?:build|design|develop|manage|implement|maintain|use|support|work on)\b)`)
)

func employerCopy(s string) bool {
	if recruitingPitch.MatchString(s) || applicantNotice.MatchString(s) {
		return true
	}
	if workSubject.MatchString(s) {
		return false
	}
	return hiringNotice.MatchString(s) || perk.MatchString(s) ||
		companyVoice.MatchString(s) || namedPitch.MatchString(s) || recognition.MatchString(s) ||
		skillEmployerIntro.MatchString(s) || skillCompanyPitch.MatchString(s)
}
