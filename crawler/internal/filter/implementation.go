package filter

import (
	"regexp"
	"strings"
)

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

	ledgerWork       = rx(`(?i)\b(?:(?:post|process|match|verify)\w* (?:vendor |supplier )?invoices?|(?:maintain|reconcil|clos)\w* (?:the )?(?:general ledger|accounts? payable)|implement(?:s|ing)? (?:tax|accounting|finance) policies|configur(?:e|es|ing) (?:(?:financial|accounting|purchasing|procurement|inventory|order management|warehouse|erp)[\s,&/]*(?:and\s+)?)+reports? (?:filters? )?(?:(?:in|using) (?:the )?(?:erp|accounting software)|$|[.,;:\n]))`)
	recordKeeping    = rx(`(?i)\b(?:maintain|updat|enter|record|log|track|clos|creat)\w*\b[^.!?;•\n]{0,35}\b(?:records?|case (?:details|status|fields|entries)|cases|leads?|contacts?|sales opportunities|call logs?|customer (?:data|details))\b`)
	businessPlatform = rx(`(?i)\b(?:crm|erp|case management|salesforce|pega|servicenow|workday)\b`)
	// Only an inventory consisting entirely of generic tools and familiarity
	// language is insufficient here. Leave real duty text to the normal rules.
	toolInventory = rx(`(?i)^[\s•-]*(?:(?:experience with|knowledge of|familiarity with|proficiency in|skills|and|or|qa|quality assurance|excel|sql|python|pandas|numpy|power\s*bi|tableau|looker|crm|erp|pega|app studio|salesforce|servicenow|workday|sap|successfactors|wms|mes)\b[\s,;:/&.()•+-]*)+$`)

	deliveryClauses = rx(`[.!?;•●\n]+`)
	parenContent    = rx(`\([^()]*\)`)
	businessModule  = rx(`(?i)\b(?:purchasing|procurement|sourcing|inventory(?: management)?|warehous(?:e|ing)(?: management)?|order management|supply chain(?: management)?|distribution|manufacturing|production(?: control| planning)?|mrp|accounts? payable|accounts? receivable|general ledger|fixed assets?|cash management|treasury|finance|financials?|accounting|costing|billing|project accounting|service management|asset management|quality management|human capital|hcm|payroll|master data|sub[- ]?ledgers?|tax(?:ation)?)\b`)
	configVerb      = rx(`(?i)\b(?:(?:implement(?:s|ing)? (?:and|&) )?configur(?:e|es|ing)|configuration of|set(?:ting)? up)\b`)
	nonModuleSetup  = rx(`(?i)\b(?:reports?|report filters?|dashboards?|spreadsheets?|records?|exports?|saved searches?|templates?|views?|policies|procedures|guidelines|sops|standards|controls?)\b`)
	moduleNoun      = rx(`(?i)\b(?:modules?|workflows?|approvals?|valuation rules?|posting (?:rules?|groups?)|parameters?|settings?|stock movements?|chart of accounts|number series)\b`)
	processListLead = rx(`(?i)\b(?:covering|including|encompassing|spanning|such as|specifically|like)\b`)

	flowVerb     = rx(`(?i)\b(?:design(?:s|ing)?|architect(?:s|ing)?|defin(?:e|es|ing)|model(?:s|ing|ling)?|map(?:s|ping)?|rout(?:e|es|ing)|build(?:s|ing)?|configur(?:e|es|ing)|implement(?:s|ing)?|test(?:s|ing)?|validat(?:e|es|ing)|verif(?:y|ies|ying)|integrat(?:e|es|ing)|establish(?:es|ing)?)\b`)
	flowLead     = rx(`(?i)\b(?:integrated|end[- ]to[- ]end|cross[- ]module|cross[- ]functional)\b[^.!?;•●\n]*\bflows?\b|\b(?:procure[- ]to[- ]pay|order[- ]to[- ]cash|record[- ]to[- ]report|inventory[- ]to[- ]ledger|plan[- ]to[- ]produce)\b|\b(?:inventory|stock|goods receipt|purchasing|procurement|order|sales|warehouse|manufacturing|production) postings?\b`)
	ledgerTarget = rx(`(?i)\b(?:general ledger|sub[- ]?ledgers?|ledger|accounts? payable|accounts? receivable|gl|financial postings?|accounting entries|posting groups?)\b`)

	passiveVerb  = rx(`(?i)\b(?:review|reconcil|check|monitor|audit|use|using|attend|observe|follow|understand|learn|report|log|escalat|notif|forward|route|refer|raise|submit|assign|track|inform|alert|contact|hand[- ]?off|pass)\w*\b`)
	fixVerb      = rx(`(?i)\b(?:troubleshoot(?:s|ing)?|diagnos(?:e|es|ing)|resolv(?:e|es|ing)|fix(?:es|ing)?|debug(?:s|ging)?|remediat(?:e|es|ing))\b`)
	fixTeamNoun  = rx(`(?i)^troubleshooting (?:team|group|queue|desk|owners?|specialists?|engineers?)\b`)
	fixSplit     = rx(`(?i)(?:,\s*(?:then\s+)?|\s+and\s+(?:then\s+)?)(?:report|log|escalat|notif|forward|route|refer|raise|submit|assign|track|inform|alert|hand[- ]?off|pass|review|reconcil|check|use|attend|train|prepare|deliver|present)\w*\b`)
	interfaceObj = rx(`(?i)\b(?:interfaces?|connectors?|middleware|data feeds?|edi (?:feeds?|messages?|transactions?)|api (?:integrations?|feeds?|errors?|failures?|issues?)|system integrations?)\b`)

	designVerb  = rx(`(?i)\b(?:own(?:s|ing)?|lead(?:s|ing)?|driv(?:e|es|ing)|author(?:s|ing)?|writ(?:e|es|ing)|draft(?:s|ing)?|prepar(?:e|es|ing)|produc(?:e|es|ing)|creat(?:e|es|ing)|develop(?:s|ing)?|deliver(?:s|ing)?|defin(?:e|es|ing)|complet(?:e|es|ing)|finaliz(?:e|es|ing)|finalis(?:e|es|ing))\b`)
	designObj   = rx(`(?i)\b(?:functional designs?(?: documents?| specs?| specifications?)?|functional specifications?|solution designs?(?: documents?)?|business blueprints?|fit[- ]gap (?:analysis|assessments?)|gap[- ]fit analysis|to[- ]be (?:process(?:es)?|designs?|workflows?)|system design documents?|process design documents?)\b|(?-i:\bFDDs?\b)`)
	testVerb    = rx(`(?i)\b(?:own(?:s|ing)?|lead(?:s|ing)?|driv(?:e|es|ing)|manag(?:e|es|ing)|plan(?:s|ning)?|design(?:s|ing)?|author(?:s|ing)?|writ(?:e|es|ing)|prepar(?:e|es|ing)|execut(?:e|es|ing)|run(?:s|ning)?|perform(?:s|ing)?|conduct(?:s|ing)?|coordinat(?:e|es|ing)|deliver(?:s|ing)?|validat(?:e|es|ing)|oversee(?:s|ing)?)\b`)
	testObj     = rx(`(?i)\b(?:(?:system |end[- ]to[- ]end )?integration test(?:s|ing| scripts?| scenarios?| plans?| cycles?| execution)?|end[- ]to[- ]end test(?:s|ing| scripts?| scenarios?)|user acceptance test(?:s|ing| scripts?| scenarios?| execution)?)\b|(?-i:\b(?:SIT|UAT)\b)`)
	cutoverObj  = rx(`(?i)\b(?:cutover(?: (?:plan|planning|activities|execution|readiness|strategy|checklist|tasks?|runbooks?|window|weekend|migration))?|go[- ]live (?:readiness|preparation|execution|planning|activities|cutover|checklists?))\b`)
	migrateVerb = rx(`(?i)\b(?:own(?:s|ing)?|lead(?:s|ing)?|driv(?:e|es|ing)|manag(?:e|es|ing)|plan(?:s|ning)?|execut(?:e|es|ing)|run(?:s|ning)?|perform(?:s|ing)?|conduct(?:s|ing)?|design(?:s|ing)?|map(?:s|ping)?|build(?:s|ing)?|prepar(?:e|es|ing)|validat(?:e|es|ing)|deliver(?:s|ing)?|oversee(?:s|ing)?)\b`)
	migrateObj  = rx(`(?i)\b(?:data migration|data conversion|opening balances? (?:migration|load|conversion|upload)|master data (?:migration|conversion|mapping|load|cleansing))\b`)
	trainerWork = rx(`(?i)\b(?:deliver|conduct|run|lead|prepare|write|develop|create|author)\w*\b[^.!?;•●\n]{0,55}\b(?:training (?:materials?|manuals?|sessions?|workshops?|curricul\w*)|classroom (?:training|sessions?)|end[- ]user training|user manuals?)\b`)
)

func stripParens(s string) string {
	for {
		next := parenContent.ReplaceAllString(s, " ")
		if next == s {
			return next
		}
		s = next
	}
}

func hasReportTarget(obj string) bool {
	head := obj
	if idx := processListLead.FindStringIndex(obj); idx != nil {
		head = obj[:idx[0]]
	}
	return nonModuleSetup.MatchString(head) && !moduleNoun.MatchString(head)
}

func moduleConfigClause(clause string) bool {
	cleaned := stripParens(clause)
	loc := configVerb.FindStringIndex(cleaned)
	if loc == nil || passiveVerb.MatchString(cleaned[:loc[0]]) {
		return false
	}
	obj := cleaned[loc[1]:]
	if cut := fixSplit.FindStringIndex(obj); cut != nil {
		obj = obj[:cut[0]]
	}
	if hasReportTarget(obj) {
		return false
	}
	seen := map[string]bool{}
	for _, m := range businessModule.FindAllString(obj, -1) {
		seen[strings.ToLower(m)] = true
	}
	return len(seen) >= 2 || len(seen) >= 1 && moduleNoun.MatchString(obj)
}

func integratedFlowClause(clause string) bool {
	if !ledgerTarget.MatchString(clause) {
		return false
	}
	for _, sub := range fixSplit.Split(clause, -1) {
		loc := flowVerb.FindStringIndex(sub)
		if loc == nil || passiveVerb.MatchString(sub[:loc[0]]) {
			continue
		}
		tail := sub[loc[1]:]
		if flowLead.MatchString(tail) && ledgerTarget.MatchString(tail) {
			return true
		}
	}
	return false
}

func interfaceFixClause(clause string) bool {
	// Split before reporting/escalation/review verbs so "troubleshoot invoices
	// and report interface failures" never binds troubleshooting to interfaces.
	for _, sub := range fixSplit.Split(clause, -1) {
		if !interfaceObj.MatchString(sub) {
			continue
		}
		loc := fixVerb.FindStringIndex(sub)
		if loc == nil || passiveVerb.MatchString(sub[:loc[0]]) {
			continue
		}
		if fixTeamNoun.MatchString(strings.TrimSpace(sub[loc[0]:])) {
			continue
		}
		if interfaceObj.MatchString(sub[loc[1]:]) {
			return true
		}
	}
	return false
}

func activeVerbObject(clause string, verbRE, objRE *regexp.Regexp) bool {
	for _, sub := range fixSplit.Split(clause, -1) {
		loc := verbRE.FindStringIndex(sub)
		if loc == nil || passiveVerb.MatchString(sub[:loc[0]]) {
			continue
		}
		if objRE.MatchString(sub[loc[1]:]) {
			return true
		}
	}
	return false
}

func boolCount(flags ...bool) int {
	n := 0
	for _, f := range flags {
		if f {
			n++
		}
	}
	return n
}

// Evaluate orthogonal hands-on enterprise delivery dimensions instead of
// matching a single fixed sentence shape.
func enterpriseDeliveryCombination(actions string) bool {
	var moduleConfig, flow, interfaceFix, design, testing, cutover, migration bool
	for _, clause := range deliveryClauses.Split(actions, -1) {
		clause = strings.TrimSpace(clause)
		if clause == "" {
			continue
		}
		moduleConfig = moduleConfig || moduleConfigClause(clause)
		flow = flow || integratedFlowClause(clause)
		interfaceFix = interfaceFix || interfaceFixClause(clause)
		design = design || activeVerbObject(clause, designVerb, designObj)
		testing = testing || activeVerbObject(clause, testVerb, testObj)
		cutover = cutover || activeVerbObject(clause, testVerb, cutoverObj)
		migration = migration || activeVerbObject(clause, migrateVerb, migrateObj)
	}
	core := boolCount(moduleConfig, flow, interfaceFix)
	lifecycle := boolCount(design, testing, cutover, migration)
	if core >= 2 || core >= 1 && lifecycle >= 1 {
		return true
	}
	if lifecycle >= 3 {
		nonDelivery := ledgerWork.MatchString(actions) || sellingDuty.MatchString(actions) ||
			commercialDemoDuty.MatchString(actions) || trainerWork.MatchString(actions)
		return !nonDelivery
	}
	return false
}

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
	if enterpriseDeliveryCombination(actions) {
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
