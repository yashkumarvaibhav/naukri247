package filter

import "github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"

var (
	paidCourse       = rx(`(?i)\b(training\s*[-–:]\s*paid|simulated projects?|fee[- ]based (?:training|placement)|(?:training|placement) fees? (?:required|applicable)|paid (?:training courses?|placement program(?:me)?s?))\b`)
	courseFee        = rx(`(?i)\b(?:candidates?|applicants?|participants?|you) (?:must|are required to|will have to) pay (?:an? |the )?(?:training|placement|course) fee\b`)
	voiceDesk        = rx(`(?i)\b(?:voice|telephonic)\b`)
	deskLevel        = rx(`(?i)\btrainees?\b`)
	salesEngineering = rx(`(?i)\b(?:pre[- ]?)?sales (?:solutions? )?engineer\b`)
	occupation       = rx(`(?i)\b(?:` +
		`(?:pre[- ]?)?sales[- ]executives?|tele[- ]?(?:call(?:ers?|ing)|sales)|admissions? (?:advis[oe]rs?|counsell?ors?)` +
		`|recruitment|recruiters?|talent acquisition|(?:pr|public relations|social media|marketing) executives?` +
		`|data[- ]entry|operations? associates?|management trainees?\s*[-–,:/]?\s*operations|service planners?` +
		`|(?:insurance|loans?) sales|(?:sales|associate|executive)\s*[-–,:/]?\s*(?:(?:motor|life|health|home|personal) )?(?:insurance|loans?)` +
		`|ngo|programme (?:officer|associate|intern|coordinator|organiser)|intern\s*[-–:]?\s*programme|development organi[sz]ers?` +
		`|delegate acquisition|growth intern(?:s|ship)?|business\s+research analysts?|database generation` +
		`|economics? consulting|merchant onboarding|industrial design|factory quality|optical engineering|optical engineers?)\b`)
	technicalHybrid   = rx(`(?i)\b(?:data analyst|it support|sap consultant|implementation engineer|(?:network|security|cloud|it|devops|systems?) operations|optical networking)\b`)
	researchAssociate = rx(`(?i)\bresearch associates?\b`)
	expertSourcing    = rx(`(?i)\b(?:expert (?:networks?|acquisition|recruitment|sourcing)|(?:recruit|sourc|onboard|identif)\w* (?:[\w-]+ ){0,3}experts?)\b`)
	systemDuty        = rx(`(?i)\b(?:(?:build|develop|deploy|maintain|support|troubleshoot|administer)(?:s|ing)?|(?:operat|configur)(?:es?|ing)) (?:and (?:support|maintain|operate|deploy) )?(?:(?:the|our|production|enterprise|cloud|linux|software|it|web|backend|customer) ){0,3}(?:software|applications?|servers?|databases?|apis?|systems?|infrastructure|services? on aws)\b`)
	businessDuty      = rx(`(?i)\b(?:cold call\w*|outbound calls?|generate leads|lead generation|data entry|recruit candidates|enrol students|sales targets?|process claims|update records)\b`)
)

func businessOccupation(title string) bool {
	return occupation.MatchString(title) && !technicalHybrid.MatchString(title) && !namesSoftwareOrChipRole(title)
}

// ClassifyListing defers hybrid sales roles until responsibilities are available,
// even when a title-only taxonomy lookup would exclude the commercial label.
func ClassifyListing(title, department string) Decision {
	if salesEngineering.MatchString(title) && !tradeWork.MatchString(title) && !guardWork.MatchString(title) {
		return finish(Decision{NeedsJD: true})
	}
	return Classify(title, department, "")
}

func occupationDecision(title string, s jd.Sections) Decision {
	duties := s.Duties()
	technical, business := 0, 0
	for _, clause := range uniqueSignals(commercialClauses.Split(duties, -1)) {
		if systemDuty.MatchString(clause) || engineeringDuty.MatchString(clause) {
			technical++
		}
		if businessDuty.MatchString(clause) || sellingDuty.MatchString(clause) || commercialDemoDuty.MatchString(clause) {
			business++
		}
	}
	if technical > business {
		return kept(StageJD, []string{"software_general"}, false)
	}
	if salesEngineering.MatchString(title) {
		if business == technical {
			return unsureFrom(title, "", s.SkillText())
		}
		return Decision{Stage: StageTitle, DropReason: "excluded"}
	}
	return Decision{Stage: StageJD, DropReason: "jd_not_tech"}
}
