package filter

// Look for work on the application's structure. Updating an individual case,
// entering data or naming the platform does not establish implementation.
var (
	caseDesign      = rx(`(?i)\b(?:design|model|defin|build|implement|configur)\w*\b[^.!?;•\n]{0,45}\bcase life[- ]?cycles?\b`)
	caseSetup       = rx(`(?i)\b(?:(?:configur|implement)\w* (?:[\w-]+ ){0,3}|(?:creat|build|develop)\w* (?:new |custom )?)case types?\b`)
	objectSetup     = rx(`(?i)\b(?:configur|creat|build|implement|develop)\w*\b[^.!?;•\n]{0,65}\bdata objects?\b`)
	enterpriseSetup = rx(`(?i)\b(?:implement|configur|deploy|integrat)\w* (?:the |an? )?(?:enterprise (?:applications?|systems?)|(?:erp|crm|hris) (?:systems?|modules?|workflows?|integrations?))\b`)

	testAutomation    = rx(`(?i)\b(?:design|build|develop|implement|maintain|write|creat)\w*\b[^.!?;•\n]{0,45}\b(?:test automation|automated (?:regression |integration |api )?tests?)\b`)
	softwareUnderTest = rx(`(?i)\b(?:software|apis?|(?:web|mobile|cloud|saas) applications?|selenium|playwright|cypress)\b`)

	partnerContext   = rx(`(?i)\b(?:partners?|partnerships?|alliances?|resellers?|distributors?)\b`)
	prospecting      = rx(`(?i)\b(?:outreach|prospecting|cold (?:call|email)\w*|reach(?:ing)? out|outbound (?:calls?|emails?))\b`)
	prospectTracking = rx(`(?i)\b(?:(?:partners?|prospects?|leads?|resellers?|distributors?) (?:lists?|databases?)|lists? of (?:potential |prospective )?(?:partners?|prospects?|resellers?)|funnels?|(?:partner|sales|lead) pipelines?)\b`)

	rootCauseAnalysis = rx(`(?i)\broot[- ]cause (?:analysis|analytics)\b`)
	qualityProcedure  = rx(`(?i)\b(?:quality (?:assurance |management |control )?(?:procedures?|processes|standards?|audits?|protocols?|guidelines?)|standard operating procedures?|sops?|qms)\b`)
	processCompliance = rx(`(?i)\b(?:process (?:compliance|adherence|audits?)|(?:compliance with|adherence to) (?:the |internal |quality ){0,3}(?:processes|procedures|standards|sops))\b`)
	correctiveWork    = rx(`(?i)\b(?:corrective (?:(?:and|&) preventive )?(?:actions?|measures?)|capa)\b`)

	recordKeeping    = rx(`(?i)\b(?:maintain|updat|enter|record|log|track|process|review|clos|creat)\w*\b[^.!?;•\n]{0,35}\b(?:records?|case (?:details|status|fields)|cases|tickets?|leads?|contacts?|sales opportunities|reports?|call logs?|customer (?:data|details)|follow[- ]?ups?)\b`)
	businessPlatform = rx(`(?i)\b(?:crm|erp|case management|salesforce|pega|servicenow|workday)\b`)
)

// An unrelated platform mention (for example, an application portal) does
// not turn reporting or process improvement into routine platform use.
func routinePlatformUse(actions string) bool {
	if !businessPlatform.MatchString(actions) {
		return false
	}
	for _, clause := range commercialClauses.Split(actions, -1) {
		if businessPlatform.MatchString(clause) && recordKeeping.MatchString(clause) {
			return true
		}
	}
	return false
}

// Use duties, not a list of qualifications, for both the override and its
// exceptions. A bare engineer title can describe process quality work.
func implementationDecision(title, department, actions string, quality bool) (Decision, bool) {
	if enterpriseSetup.MatchString(actions) ||
		caseSetup.MatchString(actions) && (caseDesign.MatchString(actions) || objectSetup.MatchString(actions)) {
		return kept(StageJD, []string{"it_systems"}, false), true
	}

	partnerSales := prospecting.MatchString(actions) && prospectTracking.MatchString(actions) &&
		partnerContext.MatchString(title+" "+department+" "+actions)
	if !partnerSales && !quality && !routinePlatformUse(actions) {
		return Decision{}, false
	}
	if quality && testAutomation.MatchString(actions) && softwareUnderTest.MatchString(actions) {
		return kept(StageJD, []string{"qa_test"}, false), true
	}
	// Maintaining records "in CRM" also matches the broad client delivery
	// heuristic. Require evidence of actual engineering or systems work here.
	if engineeringDuty.MatchString(actions) || systemDuty.MatchString(actions) ||
		clientDeliveryWork.MatchString(businessPlatform.ReplaceAllString(actions, "")) ||
		boardDesignWork.MatchString(actions) && primaryBoardWork.MatchString(actions) {
		return Decision{}, false
	}
	if partnerSales || quality {
		return Decision{Stage: StageJD, DropReason: "contrary_duties"}, true
	}
	if d, ok := fromDepartment(department); ok && !d.Keep {
		return d, true
	}
	return unsureFrom(title, department, actions), true
}
