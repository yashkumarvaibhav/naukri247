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
	// Bind setup to the system itself. "Configure reports in ERP" and
	// "implement policies using software" have different objects.
	softwareSetup = rx(`(?i)\b(?:implement(?:s|ing)?|configur(?:e|es|ing)|deploy(?:s|ing)?) (?:(?:the|an?|new|cloud) ){0,3}(?:(?:enterprise|business|accounting|financial) (?:software|platforms?|applications?|systems?)|erp (?:solutions?|(?:finance|financial|accounting|procurement|inventory) modules?))\b`)
	// A product may be named without a system family. Require both hands-on
	// setup and an integration deliverable in the person's duties.
	moduleSetup         = rx(`(?i)\b(?:implementation (?:and|&) configuration of|implement(?:s|ing)? (?:and|&) configur(?:e|es|ing)|configur(?:e|es|ing) (?:the )?(?:financial|finance|accounting|procurement|inventory|functional) modules?)\b`)
	integrationDelivery = rx(`(?i)\b(?:integrat(?:e|es|ing)\b[^.!?;•\n]{0,65}\b(?:with|into)|(?:(?:design|build|test|develop|implement)(?:s|ing)?|map(?:s|ping)?) (?:the |system |application )?(?:integrations?|interfaces?|connectors?))\b`)

	// Purchasing and inventory can be the objects of configuration without
	// the JD naming a product. Require a second, independent delivery duty.
	purchasingSetup = rx(`(?i)\b(?:(?:purchasing|procurement) (?:and|&) inventory (?:management )?configuration\b|(?:configur(?:e|es|ing)|configuration of|set(?:ting)? up) (?:the )?(?:(?:purchasing|procurement|inventory)(?: management)?(?: (?:and|&) (?:purchasing|procurement|inventory)(?: management)?)?(?: (?:modules?|workflows?|valuation rules?|posting rules?|parameters?|settings?))?|purchase order approvals?|stock movements?)(?:[.,;:\n]|$| (?:and|for|to|in|with)\b))`)
	ledgerFlow      = rx(`(?i)\b(?:(?:design|test|validat|map|implement|configur)\w* (?:the )?integrated (?:` +
		`(?:general )?ledger flows?|(?:[\w-]+ ){0,3}flows?\b[^.!?;•\n]{0,95}\b(?:ledger|accounts? payable|gl))` +
		`|(?:map|route|integrate)\w* (?:inventory|stock|goods receipt|purchasing) postings?\b[^.!?;•\n]{0,55}\b(?:ledger|gl))\b`)
	interfaceRepair = rx(`(?i)\b(?:troubleshoot(?:s|ing)?|diagnos(?:e|es|ing)|resolv(?:e|es|ing)|fix(?:es|ing)?|debug(?:s|ging)?) (?:the |failed |inbound |outbound |system |application |integration |data ){0,3}interfaces?\b`)

	interfaceBuild = rx(`(?i)\b(?:build|develop|design|implement|maintain)\w* (?:[\w/-]+ ){0,3}(?:workday|sap|erp|hris|crm) (?:[\w-]+ ){0,2}(?:interfaces?|integrations?|connectors?)\b`)
	platformConfig = rx(`(?i)\b(?:configur(?:e|es|ing)|implement(?:s|ing)?|deploy(?:s|ing)?) (?:the )?(?:(?:sap )?successfactors|(?:wms|mes)|(?:warehouse management|manufacturing execution) (?:systems?|software))\b`)
	systemRollout  = rx(`(?i)\b(?:lead|manag|deliver|own|driv)\w* (?:the |a |an |end[- ]to[- ]end |global ){0,3}(?:` + rolloutSystem + ` (?:implementation|roll[- ]?out|deployment)s?|(?:implementation|roll[- ]?out|deployment) of (?:the |an? )?` + rolloutSystem + `)\b`)
	// A product name can intervene before the system family. Require evidence
	// of delivery as well as leadership for this less constrained phrasing.
	qualifiedRollout = rx(`(?i)\b(?:lead|manag|deliver|own|driv)\w* (?:[\w-]+ ){1,4}` + rolloutSystem + ` (?:implementation|roll[- ]?out|deployment)s?\b`)
	rolloutDelivery  = rx(`(?i)\b(?:configur(?:ation|ing)|deploy(?:ment|ing)|integrat(?:ion|ing)|data migration)\b[^.!?;\n]{0,70}\b(?:testing|go[- ]live|integrations?|cutover)\b`)

	interfaceDesign = rx(`(?i)\b(?:defin|design|specif|develop)\w*\b[^.!?;\n]{0,45}\binterfaces?\b[^.!?;\n]{0,85}\b(?:firmware|software)\b`)
	validationTests = rx(`(?i)\b(?:execut|perform|run|conduct|develop)\w*\b[^.!?;\n]{0,40}\b(?:validation|integration|verification) test(?:s|ing)?\b`)

	validationPlans = rx(`(?i)\b(?:prepar|develop|writ|defin|author)\w*\b[^.!?;\n]{0,45}\b(?:verification|validation|v\s*&\s*v) (?:test )?plans?\b`)
	executeTests    = rx(`(?i)\b(?:execut|perform|run|conduct)\w*\b[^.!?;\n]{0,65}\btests?\b`)

	// Separate writing application code from configuring a tool, reviewing
	// someone else's code, or attending a sprint ceremony.
	programCoding  = rx(`(?i)\b(?:cod(?:es?|ing)|develop(?:s|ing)?) (?:and configur(?:es?|ing) )?(?:new |application |software |packaged ){0,2}(?:programs?|objects?|components?|software)\b`)
	codeChanges    = rx(`(?i)\b(?:chang|modif|updat|refactor|maintain)\w* (?:to )?(?:the )?(?:existing |application |source ){0,2}code\b`)
	sprintDelivery = rx(`(?i)\b(?:deliver|ship)\w* (?:working |new )?(?:functionality|features?|software)\b[^.!?;\n]{0,45}\b(?:sprints?|iterations?)\b`)

	componentBuild    = rx(`(?i)\b(?:build|develop|creat|implement|maintain)\w* (?:(?:new|the|reusable|shared|custom|accessible|web|ui) ){0,3}[\w.-]+ (?:ui )?components?\b`)
	integrationCoding = rx(`(?i)\b(?:cod(?:e|es|ing)|program(?:s|ming)?|implement(?:s|ing)?|develop(?:s|ing)?|build(?:s|ing)?|writ(?:e|es|ing)) (?:(?:the|new|custom|secure|enterprise|backend) ){0,2}(?:application|software|api) integrations?\b`)
	// Match what the person builds. A preceding verb for an unrelated duty
	// must not span "and follow test automation practices".
	testAutomation    = rx(`(?i)\b(?:design|build|develop|implement|maintain|writ|creat)\w* (?:the |reusable |end-to-end |software |api ){0,3}(?:test automation (?:for|frameworks?|suites?|scripts?|pipelines?|tools?)|automated (?:regression |integration |api |functional |end-to-end )?tests?)\b`)
	softwareUnderTest = rx(`(?i)\b(?:software|apis?|(?:web|mobile|cloud|saas) applications?|selenium|playwright|cypress)\b`)

	partnerContext   = rx(`(?i)\b(?:partners?|partnerships?|alliances?|resellers?|distributors?)\b`)
	prospecting      = rx(`(?i)\b(?:outreach|prospecting|cold (?:call|email)\w*|reach(?:ing)? out|outbound (?:calls?|emails?))\b`)
	prospectTracking = rx(`(?i)\b(?:(?:partners?|prospects?|leads?|resellers?|distributors?) (?:lists?|databases?)|lists? of (?:potential |prospective )?(?:partners?|prospects?|resellers?)|funnels?|(?:partner|sales|lead) pipelines?)\b`)

	// Require two software quality duties. Audit frameworks and the employer's
	// industry provide neither one. SDLC and another quality dimension can
	// share the same metrics noun, but the action must be in the same bullet.
	lifecycleMetrics = rx(`(?i)\b(?:defin|report|track|measur|develop|monitor|analy[sz])\w*\b[^.!?;•●\n]{0,45}\b(?:sdlc|software[- ]development life[- ]?cycle)(?: (?:and|&) (?:project|product|process|delivery|release|engineering))?(?:[- ]quality)? (?:metrics?|measures?|indicators?)\b`)
	releaseQuality   = rx(`(?i)\b(?:release[- ]quality (?:planning|reviews?|gates?|assurance)|(?:requirements?|test|defect)[- ]traceability)\b`)

	rootCauseAnalysis = rx(`(?i)\broot[- ]cause (?:analysis|analytics)\b`)
	qualityProcedure  = rx(`(?i)\b(?:quality (?:assurance |management |control )?(?:policies and )?(?:procedures?|processes|audits?|protocols?|guidelines?)|qa (?:procedures?|audits?))\b`)
	qualityProgram    = rx(`(?i)\b(?:quality (?:assurance program(?:me)?s?|management systems?)|qms)\b[^.!?;\n]{0,55}\b(?:procedures?|policies|audits?)\b`)
	procedureDuty     = rx(`(?i)\b(?:follow|review|audit|monitor|enforce|maintain|implement|document|ensure|adher)\w*\b[^.!?;\n]{0,55}\b(?:quality|qa)\b`)
	processCompliance = rx(`(?i)\b(?:process (?:compliance|adherence|audits?)|(?:compliance with|adherence to) (?:the |internal |quality ){0,3}(?:processes|procedures|standards|sops))\b`)
	correctiveWork    = rx(`(?i)\b(?:corrective (?:(?:and|&) preventive )?(?:actions?|measures?)|capa)\b`)

	ledgerWork       = rx(`(?i)\b(?:(?:post|process|match|verify)\w* (?:vendor |supplier )?invoices?|(?:maintain|reconcil|clos)\w* (?:the )?(?:general ledger|accounts? payable)|implement(?:s|ing)? (?:tax|accounting|finance) policies|configur(?:e|es|ing) (?:financial |accounting |purchasing |inventory )?reports? (?:filters? )?(?:in|using) (?:the )?(?:erp|accounting software))\b`)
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
	setup := purchasingSetup.MatchString(actions)
	if setup && (interfaceRepair.MatchString(actions) || integrationDelivery.MatchString(actions)) {
		return true
	}
	if ledgerFlow.MatchString(actions) && (setup || interfaceRepair.MatchString(actions)) {
		return true
	}
	return enterpriseSetup.MatchString(actions) || softwareSetup.MatchString(actions) ||
		moduleSetup.MatchString(actions) && integrationDelivery.MatchString(actions) ||
		interfaceBuild.MatchString(actions) ||
		platformConfig.MatchString(actions) || systemRollout.MatchString(actions) ||
		qualifiedRollout.MatchString(actions) && rolloutDelivery.MatchString(actions) ||
		interfaceDesign.MatchString(actions) && (validationTests.MatchString(actions) ||
			validationPlans.MatchString(actions) && executeTests.MatchString(actions))
}

// Find a frontend skill in the component-building phrase itself, so a
// framework mentioned elsewhere cannot promote an unrelated component.
func buildsFrontend(actions string) bool {
	for _, phrase := range componentBuild.FindAllString(actions, -1) {
		for _, name := range dictionary().Extract(phrase) {
			if skillFamily[name] == "frontend" {
				return true
			}
		}
	}
	return false
}

// Use duties, not a list of qualifications, for both the override and its
// exceptions. A bare engineer title can describe process quality work.
func implementationDecision(title, department, actions, roleText string, quality bool) (Decision, bool) {
	if systemsImplementation(actions) {
		return kept(StageJD, []string{"it_systems"}, false), true
	}

	// A developer can collaborate with a product owner and follow testing
	// practices. Preserve specific frontend and automation deliverables first.
	development := programCoding.MatchString(actions) &&
		(codeChanges.MatchString(actions) || sprintDelivery.MatchString(actions))
	if development || correctiveWork.MatchString(actions) {
		switch {
		case buildsFrontend(actions):
			return kept(StageJD, []string{"frontend"}, false), true
		case integrationCoding.MatchString(actions):
			return kept(StageJD, []string{"software_general"}, false), true
		case testAutomation.MatchString(actions) && softwareUnderTest.MatchString(actions):
			return kept(StageJD, []string{"qa_test"}, false), true
		case development:
			return kept(StageJD, []string{"software_general"}, false), true
		}
	}
	if lifecycleMetrics.MatchString(actions) && releaseQuality.MatchString(actions) {
		return kept(StageJD, []string{"qa_test"}, false), true
	}
	partnerSales := prospecting.MatchString(actions) && prospectTracking.MatchString(actions) &&
		partnerContext.MatchString(title+" "+department+" "+actions)
	// A ledger entry can look like system maintenance to the wider delivery
	// patterns. Qualifications alone cannot turn that entry into implementation.
	accounting := ledgerWork.MatchString(actions) && !namesTechnicalRole(title)
	if !accounting && !partnerSales && !quality && !routinePlatformUse(actions) && !toolInventory.MatchString(roleText) {
		return Decision{}, false
	}
	// Maintaining records "in CRM" also matches the broad client delivery
	// heuristic. Require evidence of actual engineering or systems work here.
	if engineeringDuty.MatchString(actions) || systemDuty.MatchString(actions) ||
		clientDeliveryWork.MatchString(businessPlatform.ReplaceAllString(actions, "")) ||
		boardDesignWork.MatchString(actions) && primaryBoardWork.MatchString(actions) {
		return Decision{}, false
	}
	if accounting || partnerSales || quality {
		return Decision{Stage: StageJD, DropReason: "contrary_duties"}, true
	}
	if d, ok := fromDepartment(department); ok && !d.Keep {
		return d, true
	}
	return unsureFrom(title, department, actions), true
}
