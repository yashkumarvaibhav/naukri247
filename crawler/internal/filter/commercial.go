package filter

import "github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"

var (
	commercialTitle      = rx(`(?i)\b(?:pre[- ]?sales|post[- ]?sales|sales|marketing|customer (?:success|support|service|operations))\b`)
	coreEngineeringTitle = rx(`(?i)\b(?:sde|sdet|swe|programmer|developer|devops|sre|site reliability engineer|(?:software(?: development)?|data|analytics|machine learning|ml|ai|gen(?:erative)?[ -]?ai|qa|quality assurance) engineer(?:ing)?|test automation|automation testing|automation tester|software tester)\b`)
	businessDeveloper    = rx(`(?i)\bbusiness(?: development)? developer\b`)
	commercialDemoDuty   = rx(`(?i)\b(?:sales demos?|(?:demos?|demonstrations?)\s+(?:to|for) (?:prospects|prospective customers|sales leads))\b`)
	commercialClauses    = rx(`[•;\n]|[.!?]\s+`)
	engineeringDuty      = rx(`(?i)\b(?:(?:build|develop|design|implement|maintain|review|test|deploy)(?:s|ing)?|writ(?:e|es|ing)|integrat(?:e|es|ing)|debug(?:s|ging)?|ship(?:s|ping)?)\b[^.!?\n]{0,65}\b(?:source code|code|software (?:applications?|components?|services?|systems?|integrations?)|(?:web|backend|frontend|production) (?:applications?|systems?|services?)|apis?|(?:test|automation|selenium|testing) frameworks?|(?:automated|automation|integration|regression|selenium|unit|end[- ]to[- ]end) tests?|test suites?|(?:test|automation|python) scripts?|(?:data|deployment|ci/cd) pipelines?|machine learning models?)\b|\b(?:build(?:s|ing)?|develop(?:s|ing)?|test(?:s|ing)?|integrat(?:e|es|ing)) (?:and (?:maintain|test|integrate) )?software\b|\bautomat(?:e|es|ing)\b[^.!?\n]{0,45}\b(?:tests?|testing|regression|deployments?)\b`)
	sellingDuty          = rx(`(?i)\b(?:sell(?:ing)?|close deals|qualify leads|(?:sales|revenue) (?:quotas?|targets?)|prospect(?:ing)? for clients|(?:technical sales|pre[- ]?sales) experience|quota achievement|experience (?:in|leading|with) (?:technical )?pre[- ]?sales)\b|\b(?:lead|run|give|deliver|conduct|present|prepare|own|manage|maintain|grow)\w*\b[^.!?\n]{0,55}\b(?:sales pitches?|(?:sales|revenue) pipelines?|upsells?)\b`)
)

// Commercial titles are ambiguous only when they name a specific engineering
// role. Check what the employee does, using responsibilities when available.
func commercialEngineeringDecision(title string, sections jd.Sections) Decision {
	duties := sections.Responsibilities
	if duties == "" {
		duties = sections.RoleText()
	}
	duties = StripQuestions(duties)
	engineering, selling := 0, 0
	for _, clause := range uniqueSignals(commercialClauses.Split(duties, -1)) {
		if credibleTechWork(clause) {
			engineering++
		}
		if sellingDuty.MatchString(clause) || commercialDemoDuty.MatchString(clause) {
			selling++
		}
	}
	if selling > engineering {
		return Decision{Stage: StageJD, DropReason: "no_core_engineering_duties"}
	}
	if engineering == 0 || engineering == selling {
		return unsureFrom(title, "", StripQuestions(sections.SkillText()))
	}
	subs := titleSubdomains(title)
	if len(subs) == 0 {
		subs = []string{"software_general"}
	}
	return kept(StageJD, subs, false)
}
