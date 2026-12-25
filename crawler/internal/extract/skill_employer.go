package extract

import "regexp"

// Use reviewed digests for company-specific wording. These rules cover
// conventional introductions and explicit applicant or benefit notices.
var (
	companyDescription = regexp.MustCompile(`(?i)^(?:we(?: are|['’]re) (?:a |an )?team of (?:experts|professionals)|[^.!?:]{2,55} (?:is|are) (?:a|an|the) (?:[\w-]+ ){0,5}(?:partner|provider|vendor|company|startup|manufacturer|firm) (?:speciali[sz]ing|offering|selling|providing|serving)|if .{5,400}excites you,? we['’]d love)\b`)

	skillProductPitch = regexp.MustCompile(`(?i)^(?:we (?:offer|provide|have experience|speciali[sz]e|deliver)|our (?:[\w-]+ ){0,2}(?:products?|platforms?|solutions?|customers?|clients?|services?|portfolio|company|technology|tools?) (?:is|are|can|uses?|offers?|builds?|helps?|provides?|supports?|includes?|integrates?|runs?|delivers?|enables?|connects?|combines?|leverages?|relies|rely|spans?|covers?|features?|works?)|(?:the|this) (?:product|platform|solution) (?:supports|uses|integrates|offers|includes)|you(?: will|['’]ll) (?:enjoy|receive|get access to)|(?:free|subsidized|sponsored) (?:access|training|courses?|certifications?))\b`)
	applicantNotice   = regexp.MustCompile(`(?i)\b(?:(?:recruiters?|recruiting team|hiring team) (?:may|will|never|only) (?:(?:never|not|only) )?(?:contact|ask|request|send|reach)|right to (?:have a copy|access your)|(?:request|requires?|need) (?:an? )?accommodations? (?:to|for|during)|opt out of (?:automated|ai))\b`)
	hiringNotice      = regexp.MustCompile(`(?i)\b(?:` +
		`automated employment decision tools?|notice (?:for|to) (?:[\w-]+ ){0,5}applicants|recruit(?:ing|ment) (?:communications?|purposes)|` +
		`legitimate (?:interview|recruiter|job offer)|(?:fake|fraudulent|unauthorized) (?:recruiters?|job offers?|hiring)|scammers? (?:are |may be )?impersonating|` +
		`(?:we|[\w.-]+) (?:may |also )?(?:use|uses|utili[sz]e) (?:ai|artificial intelligence|machine learning|automated)\b.{0,100}\b(?:screen|assess|evaluate|review|rank) (?:job )?(?:applications?|candidates?|resumes?|applicants?)|` +
		`(?:ai|artificial intelligence|machine learning|automated) (?:tools?|systems?) (?:may be |are |will be )?used (?:in|for|to) (?:our )?(?:hir|recruit|screen|evaluat|assess)\w*)\b`)
	perk = regexp.MustCompile(`(?i)\b(?:` +
		`(?:wellness|wi-?fi|internet|equipment|commuting|phone|travel) (?:allowance|reimbursement)|paid (?:vacation|leave|volunteer hours|time off)|parental leave|perks and benefits|` +
		`(?:covers? (?:\d+% of )?|free |employer-paid )health (?:insurance|coverage)|home office (?:budget|stipend|allowance)|company[- ]provided (?:equipment|laptops?)|` +
		`(?:free|provided with|provide you with|receive|supply) (?:an? )?(?:[\w-]+ ){0,2}(?:laptop|macbook|equipment))\b`)
	// The introduction at the beginning of a candidate request is not
	// sufficient reason to drop the qualifications that follow it.
	candidateRequest = regexp.MustCompile(`(?i)^at [^,]{1,50}, we(?: are|['’]re)? (?:need|seek(?:ing)?|look(?:ing)? for|want|require|hire|hiring)\b`)
)

func employerCopy(s string) bool {
	return companyDescription.MatchString(s) || applicantNotice.MatchString(s) || hiringNotice.MatchString(s) || perk.MatchString(s) ||
		skillProductPitch.MatchString(s) || skillCompanyPitch.MatchString(s) ||
		skillEmployerIntro.MatchString(s) && !candidateRequest.MatchString(s)
}
