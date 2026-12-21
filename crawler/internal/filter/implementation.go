package filter

const rolloutSystem = `(?:wms|mes|erp|hris|warehouse management systems?|manufacturing execution systems?)`

var (
	caseDesign  = rx(`(?i)\b(?:design|model|defin|build|implement|configur)\w*\b[^.!?;•\n]{0,45}\bcase life[- ]?cycles?\b`)
	caseSetup   = rx(`(?i)\b(?:(?:configur|implement)\w* (?:[\w-]+ ){0,3}|(?:creat|build|develop)\w* (?:new |custom )?)case types?\b`)
	objectSetup = rx(`(?i)\b(?:configur|creat|build|implement|develop)\w*\b[^.!?;•\n]{0,65}\bdata objects?\b`)
	// A lifecycle can be the design deliverable, followed by a separate
	// configuration instruction whose objects appear in an enumerated list.
	lifecycleDesign  = rx(`(?i)\bcase life[- ]?cycle designs?\b|\bcase life[- ]?cycles?\b[^.!?;\n]{0,65}\bstages?\b[^.!?;\n]{0,30}\bsteps?\b`)
	applicationSetup = rx(`(?i)\bconfigur(?:e|es|ing)\b[^.!?;\n]{0,45}\bapplication (?:requirements?|settings?|components?)\b[^.!?;]{0,65}\bcase types?\b[^.!?;]{0,65}\bdata objects?\b`)

	enterpriseSetup = rx(`(?i)\b(?:implement|configur|deploy|integrat)\w* (?:the |an? )?(?:enterprise (?:applications?|systems?)|(?:erp|crm|hris) (?:systems?|modules?|workflows?|integrations?))\b`)
	interfaceBuild  = rx(`(?i)\b(?:build|develop|design|implement|maintain)\w* (?:[\w/-]+ ){0,3}(?:workday|sap|erp|hris|crm) (?:[\w-]+ ){0,2}(?:interfaces?|integrations?|connectors?)\b`)
	platformConfig  = rx(`(?i)\b(?:configur(?:e|es|ing)|implement(?:s|ing)?|deploy(?:s|ing)?) (?:the )?(?:(?:sap )?successfactors|(?:wms|mes)|(?:warehouse management|manufacturing execution) (?:systems?|software))\b`)
	systemRollout   = rx(`(?i)\b(?:lead|manag|deliver|own|driv)\w* (?:the |a |an |end[- ]to[- ]end |global ){0,3}(?:` + rolloutSystem + ` (?:implementation|roll[- ]?out|deployment)s?|(?:implementation|roll[- ]?out|deployment) of (?:the |an? )?` + rolloutSystem + `)\b`)
	interfaceDesign = rx(`(?i)\b(?:defin|design|specif|develop)\w*\b[^.!?;\n]{0,45}\binterfaces?\b[^.!?;\n]{0,85}\b(?:firmware|software)\b`)
	validationTests = rx(`(?i)\b(?:execut|perform|run|conduct|develop)\w*\b[^.!?;\n]{0,40}\b(?:validation|integration|verification) test(?:s|ing)?\b`)

	testAutomation    = rx(`(?i)\b(?:design|build|develop|implement|maintain|write|creat)\w*\b[^.!?;•\n]{0,45}\b(?:test automation|automated (?:regression |integration |api )?tests?)\b`)
	softwareUnderTest = rx(`(?i)\b(?:software|apis?|(?:web|mobile|cloud|saas) applications?|selenium|playwright|cypress)\b`)

	partnerContext   = rx(`(?i)\b(?:partners?|partnerships?|alliances?|resellers?|distributors?)\b`)
	prospecting      = rx(`(?i)\b(?:outreach|prospecting|cold (?:call|email)\w*|reach(?:ing)? out|outbound (?:calls?|emails?))\b`)
	prospectTracking = rx(`(?i)\b(?:(?:partners?|prospects?|leads?|resellers?|distributors?) (?:lists?|databases?)|lists? of (?:potential |prospective )?(?:partners?|prospects?|resellers?)|funnels?|(?:partner|sales|lead) pipelines?)\b`)

	rootCauseAnalysis = rx(`(?i)\broot[- ]cause (?:analysis|analytics)\b`)
	qualityProcedure  = rx(`(?i)\b(?:quality (?:assurance |management |control )?(?:policies and )?(?:procedures?|processes|audits?|protocols?|guidelines?)|qa (?:procedures?|audits?))\b`)
	procedureDuty     = rx(`(?i)\b(?:follow|review|audit|monitor|enforce|maintain|implement|document|ensure|adher)\w*\b[^.!?;\n]{0,55}\b(?:quality|qa)\b`)
	processCompliance = rx(`(?i)\b(?:process (?:compliance|adherence|audits?)|(?:compliance with|adherence to) (?:the |internal |quality ){0,3}(?:processes|procedures|standards|sops))\b`)
	correctiveWork    = rx(`(?i)\b(?:corrective (?:(?:and|&) preventive )?(?:actions?|measures?)|capa)\b`)

	recordKeeping    = rx(`(?i)\b(?:maintain|updat|enter|record|log|track|clos|creat)\w*\b[^.!?;•\n]{0,35}\b(?:records?|case (?:details|status|fields|entries)|cases|leads?|contacts?|sales opportunities|call logs?|customer (?:data|details))\b`)
	businessPlatform = rx(`(?i)\b(?:crm|erp|case management|salesforce|pega|servicenow|workday)\b`)
	// Only an inventory consisting entirely of generic tools and familiarity
	// language is insufficient here. Leave real duty text to the normal rules.
	toolInventory = rx(`(?i)^[\s•-]*(?:(?:experience with|knowledge of|familiarity with|proficiency in|skills|and|or|qa|quality assurance|excel|sql|python|pandas|numpy|power\s*bi|tableau|looker|crm|erp|pega|app studio|salesforce|servicenow|workday|sap|successfactors|wms|mes)\b[\s,;:/&.()•+-]*)+$`)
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

// A platform is the object of implementation, configuration or deployment.
// Case entry and familiarity with an existing application are insufficient.
func systemsImplementation(actions string) bool {
	if caseSetup.MatchString(actions) && (caseDesign.MatchString(actions) || objectSetup.MatchString(actions)) {
		return true
	}
	if applicationSetup.MatchString(actions) && (caseDesign.MatchString(actions) || lifecycleDesign.MatchString(actions)) {
		return true
	}
	return enterpriseSetup.MatchString(actions) || interfaceBuild.MatchString(actions) ||
		platformConfig.MatchString(actions) || systemRollout.MatchString(actions) ||
		interfaceDesign.MatchString(actions) && validationTests.MatchString(actions)
}

// Use duties, not a list of qualifications, for both the override and its
// exceptions. A bare engineer title can describe process quality work.
func implementationDecision(title, department, actions, roleText string, quality bool) (Decision, bool) {
	if systemsImplementation(actions) {
		return kept(StageJD, []string{"it_systems"}, false), true
	}

	if correctiveWork.MatchString(actions) && testAutomation.MatchString(actions) && softwareUnderTest.MatchString(actions) {
		return kept(StageJD, []string{"qa_test"}, false), true
	}
	partnerSales := prospecting.MatchString(actions) && prospectTracking.MatchString(actions) &&
		partnerContext.MatchString(title+" "+department+" "+actions)
	if !partnerSales && !quality && !routinePlatformUse(actions) && !toolInventory.MatchString(roleText) {
		return Decision{}, false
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
