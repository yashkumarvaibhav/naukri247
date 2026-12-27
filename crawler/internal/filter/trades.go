package filter

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

// Match the work, including discipline suffixes on generic engineering titles.
// CAD alone also describes chip design. Electrical and architect need building
// context. Avoid treating software test environments as environmental work.
var tradeWork = rx(`(?i)\b(?:` +
	`civil|structural|structures|roads?|highways?|pavements?|bridges?|tunnels?|airfields?|rail(?:way)?s?[- ]tracks?` +
	`|tracks? (?:design(?:er)?|engineer(?:ing)?|alignment)|railway alignment|permanent way|rail trackwork` +
	`|water|wastewater|drainage|sewerage|hydrology|hydraulics|flood(?:ing)?|irrigation` +
	`|buildings? services|mepf?|hvac|plumbing|fire[- ](?:protection|fighting|safety)|firefighting|fa[cç]ades?` +
	`|buildings? (?:electrical|architects?|architecture)|(?:electrical|architects?|architecture)\b.{0,30}\bbuildings?|buildings?\b.{0,30}\belectrical` +
	`|architectural|landscape architect|urban (?:design|planning)|interior (?:design(?:ers?)?|architects?)|wayfinding` +
	`|bim|building information model(?:l?ing)?|revit|autocad|cad (?:automation|technicians?|designers?|operators?|drawings?|modellers?|modelers?)|dra(?:ft|ught)(?:ing|ers?|sman|smen|sperson)` +
	`|environmental|environment (?:health|safety|impact|compliance|protection)|air quality|ecology|ecologists?|public health|sustainability` +
	`|field[- ]sales|sales\s*[-–,:/]\s*field|leasing|leases?|tenancy|property management` +
	`|security personnel|security (?:officers?|supervisors?)|watchman` +
	`|(?:front|back)[- ]?office|office (?:administrative|admin(?:istration|istrators?)?|assistants?|managers?)` +
	`|admin(?:istrative)? (?:support|assistants?|officers?|executives?|coordinators?|secretar(?:y|ies))` +
	`|construction|building sites?|(?:project|site) supervision|site (?:engineers?|supervisors?|inspectors?|managers?|forem[ae]n)|resident engineer|quantity survey(?:ing|ors?)` +
	`|land survey(?:ing|ors?)|geotech(?:nical)?|town planning|town planners?|urban planners?|transport(?:ation)? planners?` +
	`|railways?|trackwork|metro rail|viaducts?|traffic engineer(?:ing)?|transportation engineer(?:ing)?` +
	`|concrete|steel (?:detail(?:ing|ers?)|design|erection)|masonry|scaffolding|piping|pipe(?:line)? (?:design|layout|stress)` +
	`|mechanical|project controls?|ohl|cfd|instrumentation (?:and|&) control|building (?:design|works|construction)` +
	`|fit[- ]?out|estimation engineer|cost estimator` +
	`|utilities|utility (?:design|engineer(?:ing)?|relocation|maintenance|supervisor)|substations?|switchyards?` +
	`|switchgear|hvdc|electrical (?:utilities|maintenance|works|installations?)|power (?:transmission|distribution|generation|plants?|grids?|systems)` +
	`|(?:power|transmission|distribution|overhead) (?:lines?|towers?)|tower design|electrical distribution|earthing|street lighting|solar pv` +
	`|wind turbines?|boilers?|chillers?|fire (?:alarm|suppression)|public health engineer(?:ing)?|waste management` +
	`|storm[- ]?water|sewage|sanitation` +
	`|front[- ]?desk|reception(?:ists?)?|office (?:operations?|ops|coordinators?|executives?|boys?|staff|support|secretar(?:y|ies)|attendants?)` +
	`|(?:managers?|executives?|officers?|assistants?|heads?)[\s,/:–-]+(?:accounts|admin|administration|office operations)` +
	`|(?:executive|personal) assistants?|secretar(?:y|ial)|administrative (?:associates?|managers?)|admin (?:managers?|associates?|staff|trainees?)` +
	`|facilit(?:y|ies) (?:executives?|managers?|supervisors?|coordinators?)` +
	`|sales(?: (?:executives?|officers?|managers?|representatives?))?[\s,(/:–-]+(?:on[- ]?)?(?:field|outdoor|territory|direct)|(?:area|territory|regional|outdoor|outside|direct|retail|door[- ]to[- ]door|branch|channel) sales|sales (?:officers?|representatives?|promoters?|associates?)|field (?:relationship (?:officers?|managers?)|executives?|officers?|marketing|business development|representatives?|agents?)|business development executives?` +
	`|(?:billing|invoicing) (?:assistants?|executives?|officers?|managers?|clerks?|coordinators?|operators?|specialists?|analysts?|associates?|engineers?|supervisors?|staff|in[- ]?charge|operations?|administrators?)` +
	`|(?:assistants?|executives?|officers?|managers?|clerks?|coordinators?|operators?|specialists?|analysts?|associates?|engineers?|supervisors?|heads?)[\s,/:–-]+(?:billing|invoicing)` +
	`|(?:medical|hospital|retail|counter) billing|bill (?:processing|collectors?)|invoice (?:processing|clerks?|executives?)|cashiers?|clerks?|clerical|typists?|stenographers?` +
	`|computer operators?|data[- ]entry|document control(?:lers?)?|accounts? (?:assistants?|executives?|officers?|payable|receivable)` +
	`|book[- ]?keepers?` +
	`|workshops?|shop[- ]?floor|machine shop|fabrication shop|assembly line|factory|supplier quality|quality (?:inspectors?|inspection|control)` +
	`|qa\s*[/&-]\s*qc|qc (?:engineers?|inspectors?|officers?)|(?:welding|production|plant|machining|fabrication|maintenance) (?:quality|supervisors?|technicians?|operators?|forem[ae]n)` +
	`|cnc (?:operators?|machinists?)` +
	`|purchas(?:e|es|ing)|procurement|buyers?|stores|store (?:officers?|assistants?|executives?|managers?|in[- ]?charge|supervisors?)` +
	`|store[- ]?keepers?|stock (?:management|control(?:lers?)?|keepers?|assistants?|auditors?)|inventory (?:control(?:lers?)?|managers?|assistants?|executives?|officers?|supervisors?|planners?)` +
	`|warehouse (?:operations?|supervisors?|managers?|executives?|associates?|assistants?|in[- ]?charge)|materials? (?:planners?|controllers?)` +
	`|dispatch (?:officers?|executives?|supervisors?)` +
	`)\b`)

var (
	guardWork         = rx(`(?i)\b(?:vigilance|guarding|physical security|security guards?)\b`)
	moduleWork        = rx(`(?i)\b(?:gis|geospatial|oracle (?:fusion|ebs|erp|scm|hcm|financials|functional|cloud|wms|modules?))\b`)
	physicalTestTitle = rx(`(?i)\b(?:mechanical|concrete|materials?|soil|weld|structural|hydraulic) test(?:s|ing)?\b`)
	factoryQuality    = rx(`(?i)\b(?:manufacturing|industrial|production|plant|vendor|incoming|outgoing|in[- ]process|automotive|fabrication|welding|machining|assembly|factory)\b`)
	qualityTitle      = rx(`(?i)\b(?:qa|qc|quality)\b`)
	bareTest          = rx(`(?i)^(?:(?:sr\.?|jr\.?|senior|junior|lead|staff|principal|associate|graduate) +)*test engineers?(?:[ -]+(?:i{1,3}|iv|[1-9]|senior|lead))?$`)

	// A named role is stronger than a platform or tool in the title.
	tradeTech = rx(`(?i)\b(?:developers?|programmers?|software (?:development|engineering|quality assurance|engineers?|architects?|test(?:ers?|ing)?|products?|qa)` +
		`|saas|apis?|data (?:science|scientist|analytics|architect|platform|analyst|engineer(?:ing)?|management|visuali[sz]ation)|wms|robotics|electronics|eda|vlsi|semiconductors?|silicon|chips?|cyber|infosec|front[- ]?end|machine learning|sde|swe|sdet|automation testing|test automation|network (?:engineer|administrator)|information (?:security|systems)|it (?:infrastructure|systems|security|operations)|business intelligence|cybersecurity|database|digital products?|applications? support|it support|product (?:owners?|managers?|management)|ux|ui|devops|sre|appsec|cloud architect|solutions? architect|technical program|(?:sap|salesforce|servicenow|workday|erp) (?:functional |technical )?(?:consultants?|analysts?|administrators?|engineers?))\b`)
	mixedTitle = rx(`(?i)\b(?:automation|automated|software|technology|it|systems? integration|security operations|cloud|trading` +
		`|(?:front|back)[- ]?office (?:analysts?|technology|engineer(?:ing)?|quants?|qa|support)|environments?|applications?|implementation|tech leads?|technical services|product engineering|digital engineering|systems? (?:engineers?|analysts?|consultants?|administrators?|specialists?|support)|support (?:analysts?|engineers?|specialists?)|product design(?:ers?)?|digital|platforms?|(?:test|validation|integration) (?:engineers?|leads?|analysts?)|technical (?:consultants?|leads?|support|specialists?|analysts?)|analytics|oracle|sap|erp|configuration|coding|scripting|python|dynamo|computational design(?:ers?)?|informat(?:ics|ion technology))\b`)
)

var (
	businessSystem   = rx(`(?i)\b(?:sap|erp|workday|salesforce|servicenow|oracle|dynamics(?: 365)?|s/4hana|netsuite|peoplesoft|wms|hris|crm)\b`)
	systemRole       = rx(`(?i)\b(?:consultants?|consulting|configur(?:ation|ators?)|admin(?:istration|istrators?)?|architects?|architecture)\b`)
	trainingRole     = rx(`(?i)\b(?:trainers?|instructors?|training (?:consultants?|specialists?|leads?|managers?|delivery))\b`)
	systemUser       = rx(`(?i)\b(?:end[- ]?|key |power )?users?\b`)
	residentRole     = rx(`(?i)\bresident engineers?\b`)
	documentDomain   = rx(`(?i)\b(?:bim|building information|documents?|drawing management|common data environment|edms)\b`)
	adminRole        = rx(`(?i)\b(?:admin|administrators?|administration)\b`)
	leadershipRole   = rx(`(?i)\b(?:engineering managers?|(?:director|head|manager|vp) of engineering|manager[, -]+engineering)\b`)
	architectureRole = rx(`(?i)\b(?:infrastructure|platform|systems?|enterprise|integration|technology|network) architects?\b`)
	deliveryRole     = rx(`(?i)\b(?:delivery|migration|cutover|release|transition|implementation|program(?:me)?|project) (?:managers?|leads?|directors?|heads?)|(?:manager|lead|director|head)\b.{0,25}\b(?:delivery|migration|cutover|transition)\b`)
	// The object names a product or team. A generic engineering role working
	// on it needs evidence, even if the object includes a physical discipline.
	roleSeparator = rx(`(?i)\s+(?:for|of|on|[-/])\s+|[,|:–—]`)
	productObject = rx(`(?i)\b(?:platforms?|products?|portals?|tool(?:s|kits?)?|kits?|apps?|applications?|software|data|ai|ml|features?|digital|technology|teams?|systems?)\b`)
	productRole   = rx(`(?i)\b(?:engineers?|engineering|architects?|developers?|technical leads?|designers?|administrators?)\b`)
)

// Keep a role on either side of a team or product label. Split only
// for interpretation, leaving the original title for taxonomy assignment.
func roleHead(title string) string {
	for _, part := range roleSeparator.Split(title, -1) {
		if productRole.MatchString(part) && !tradeWork.MatchString(part) && !hardDropTitle.MatchString(part) {
			return part
		}
	}
	return title
}

func sharedRole(title string) bool {
	return residentRole.MatchString(title) || documentDomain.MatchString(title) && adminRole.MatchString(title)
}

var (
	productionDomain   = rx(`(?i)\bproduction\b`)
	diagnosticEvidence = rx(`(?i)\b(?:packet captures?|(?:stack|software|protocol) traces?|crash dumps?|debuggers?|protocol layers?|software stacks?)\b`)
	diagnosticAction   = rx(`(?i)\b(?:analy[sz]\w*|investigat\w*|debug\w*|diagnos\w*|isolat\w*|correlat\w*|troubleshoot\w*|root causes?|inspect\w*|logs?)\b`)
	analystRole        = rx(`(?i)\banalysts?\b`)
	financeSubject     = rx(`(?i)\b(?:billing|invoicing|finance|accounting|accounts (?:payable|receivable))\b`)
	mappingDesign      = rx(`(?i)\b(?:design|defin|creat|specif|build|develop|maintain|implement|document)\w*\b[^.!?\n]{0,70}\b(?:(?:data|field|source[- ]to[- ]target) mappings?|(?:data|field) transformations?|transformation (?:logic|rules?)|file (?:formats?|layouts?))\b`)
)

// System and platform can refer to the installation itself. Keep these
// disciplines separate from generic engineering and from software roles.
var (
	installation = rx(`(?i)\b(?:hydraulics?|plumbing|fire(?:fighting)?|(?:extra[- ]?)?low[- ]voltage|elv|lv distribution` +
		`|buildings? (?:services|controls?|management systems?|automation|systems?|technology|physics|performance|energy|electrical)|bms` +
		`|plant (?:power|electrical|controls?|automation|engineering|systems?)|power (?:plants?|systems?)|hvac|mepf?|instrumentation (?:and|&) controls?` +
		`|electrical (?:design|systems?|services|technology|platforms?|power|distribution|installation)|controls? (?:systems?|engineer(?:ing)?|designers?)` +
		`|(?:design|engineers?|engineering|designers?|leads?|associates?|consultants?)[ ,:/–-]+(?:electrical|controls?))\b`)
	managementArea = rx(`(?i)\b(?:(?:region(?:al)?|territory|zonal|area|(?:business |operational |process |sales |commercial )?excellence|(?:continuous |process |business )?improvement)[ ,:/–-]+(?:heads?|managers?|directors?|leads?)` +
		`|(?:head|manager|director|lead)[ ,:/–-]+(?:of )?(?:region|territory|(?:business |operational |process |sales |commercial )?excellence|(?:continuous |process |business )?improvement))\b`)
	buyingRole           = rx(`(?i)\b(?:buyers?|(?:sourcing|purchasing|purchase|procurement) (?:managers?|officers?|executives?|assistants?|heads?|specialists?))\b`)
	equipmentCategory    = rx(`(?i)\b(?:electronics|robotics|semiconductors?|chips?)\b`)
	platformRole         = rx(`(?i)\bplatform engineers?\b`)
	controlSecurity      = rx(`(?i)\b(?:ot|industrial|operational technology|network|application|ics) (?:cyber ?security|security)\b`)
	industrialRole       = rx(`(?i)\b(?:electrical|industrial|plant|automation|controls?|plc|scada)\b`)
	controlRole          = rx(`(?i)\b(?:controls?|plc|scada|bms)\b`)
	electricalDiscipline = rx(`(?i)\belectrical\b`)
	physicalDiscipline   = rx(`(?i)\b(?:civil|construction|water|drainage|mechanical|utilities|plant|instrumentation)\b`)
	physicalObject       = rx(`(?i)\b(?:buildings?|lighting|switchgear|power distribution|cables?|wiring|conduits?|ducts?|pipes?|sprinklers?|drawings?|load schedules?|valves?|ventilation|drainage|water (?:networks?|mains?)|plant equipment|control panels?|transformers?)\b`)
	controlCode          = rx(`(?i)\b(?:program(?:ming|med|s)? (?:[\w-]+ ){0,3}(?:plcs?|scada|robots?|robotic arms?|industrial controllers?)` +
		`|(?:plcs?|scada|robot) (?:programming|development|programmers?)|(?:develop|writ|implement|debug|cod|build|maintain|design|creat)\w* (?:[\w-]+ ){0,3}(?:ladder logic|(?:plc|scada|robot) (?:logic|applications?|programs?|code|scripts?|software)))\b`)
	circuitWork    = rx(`(?i)\b(?:design|develop|test|debug|build)\w* (?:[\w-]+ ){0,3}(?:electronic circuits?|pcbs?|circuit boards?)\b`)
	deviceWork     = rx(`(?i)\b(?:firmware|embedded (?:software|systems?|controllers?)|robotics|electronic circuits?|microcontrollers?|device drivers?|pcb (?:layouts?|design))\b`)
	softwareObject = rx(`(?i)\b(?:web|mobile|cloud|saas|erp|crm|sap|databases?|servers?|apis?|software applications?)\b`)
	networkObject  = rx(`(?i)\b(?:routers?|firewalls?|lan|wan|tcp/ip|ethernet|network (?:switches|devices|infrastructure)|ip networks?)\b`)
)

func isTrade(title string) bool {
	return installation.MatchString(title) || managementArea.MatchString(title) ||
		tradeWork.MatchString(title) || guardWork.MatchString(title) || sharedRole(title) ||
		qualityTitle.MatchString(title) && factoryQuality.MatchString(title)
}

// Identify the occupational head separately from its domain. For example,
// a lead on a product team can have a business function after the separator.
func tradeDecision(title string) (Decision, bool) {
	if analystRole.MatchString(title) && financeSubject.MatchString(title) && !tradeTech.MatchString(title) &&
		(isTrade(title) || !contains(titleSubdomains(title), "it_systems")) {
		return Decision{NeedsJD: true}, true
	}
	// Production can describe the running service. A separate engineering
	// head or explicit software role can disambiguate it from factory work.
	if productionDomain.MatchString(title) && (namesTechnicalRole(title) || coreEngineeringTitle.MatchString(title)) {
		roles := titleSubdomains(title)
		if len(roles) > 0 && (namesSoftwareOrChipRole(title) || contains(roles, "backend") || hasHardwareRole(roles)) {
			return kept(StageTitle, roles, false), true
		}
		if (len(roles) == 0 || weakTitle.MatchString(title)) && !hardDropTitle.MatchString(roleHead(title)) && !isTrade(title) {
			return Decision{NeedsJD: true}, true
		}
	}
	if bareTest.MatchString(title) {
		return Decision{NeedsJD: true}, true
	}
	if businessSystem.MatchString(title) && systemRole.MatchString(title) &&
		!systemUser.MatchString(title) && !trainingRole.MatchString(title) {
		return kept(StageTitle, []string{"it_systems"}, false), true
	}
	if sharedRole(title) {
		return Decision{NeedsJD: true}, true
	}
	if !isTrade(title) {
		return Decision{}, false
	}
	// Guarding can overlap a security role. Only independent work counts.
	title = guardWork.ReplaceAllString(title, " ")
	head := roleHead(title)
	if architectureRole.MatchString(title) && !installation.MatchString(head) {
		return kept(StageTitle, []string{"solutions_architecture"}, false), true
	}
	if leadershipRole.MatchString(title) {
		if productObject.MatchString(tradeWork.ReplaceAllString(title, " ")) && !tradeWork.MatchString(head) && !installation.MatchString(head) {
			return kept(StageTitle, []string{"engineering_management"}, false), true
		}
		return Decision{NeedsJD: true}, true
	}
	roles := titleSubdomains(title)
	// A commodity after a purchasing role does not name the occupation.
	technicalHead := businessDeveloper.ReplaceAllString(title, "")
	if buyingRole.MatchString(title) {
		technicalHead = equipmentCategory.ReplaceAllString(technicalHead, "")
	}
	// A platform qualified by a physical discipline needs evidence of
	// cloud or software work. Preserve an independent platform role.
	platformInstallation := platformRole.MatchString(head) && installation.MatchString(head)
	if tradeTech.MatchString(technicalHead) || moduleWork.MatchString(title) ||
		hasHardwareRole(without(roles, "cad_eda")) || contains(roles, "security") ||
		contains(roles, "backend") || contains(roles, "full_stack") || contains(roles, "mobile") ||
		contains(roles, "ai_ml") || contains(roles, "devops_cloud") && !platformInstallation {
		if len(roles) == 0 {
			roles = []string{"software_general"}
		}
		return kept(StageTitle, roles, false), true
	}
	if controlCode.MatchString(title) {
		return kept(StageTitle, []string{"software_general"}, false), true
	}
	if installation.MatchString(title) && (productObject.MatchString(title) || controlRole.MatchString(title) ||
		electricalDiscipline.MatchString(title) && !tradeWork.MatchString(title)) {
		return Decision{NeedsJD: true}, true
	}
	// Do not reinterpret the name of the trade (building services, power
	// systems, mechanical testing, etc.) as independent technology evidence.
	independent := physicalTestTitle.ReplaceAllString(title, " ")
	context := tradeWork.ReplaceAllString(independent, " ")
	if deliveryRole.MatchString(title) ||
		productRole.MatchString(head) && productObject.MatchString(context) ||
		mixedTitle.MatchString(independent) && !systemUser.MatchString(title) {
		return Decision{NeedsJD: true}, true
	}
	return Decision{Stage: StageTitle, DropReason: "excluded"}, true
}

var (
	boardValidation = rx(`(?i)\b(?:(?:boards?|pcbs?|hardware|silicon) (?:bring[- ]?up|validation|debugging|testing)|bring(?:ing)? up (?:[\w-]+ ){0,6}(?:boards?|pcbs?)` +
		`|(?:validat|debug|test|verif)\w* (?:[\w-]+ ){0,4}(?:hardware|electronics|electronic circuits?|circuit boards?|pcbs?|firmware|embedded systems?))\b`)
	testAction = rx(`(?i)\b(?:test(?:s|ing|ed)?|validation|validat(?:e|es|ing)|verif(?:y|ies|ying)|regression|test cases?)\b`)
	testTarget = rx(`(?i)\b(?:android|ios|mobile (?:apps?|platforms?|devices?)|web (?:apps?|applications?)|mobile applications?` +
		`|websites?|apis?|software|selenium|playwright|cypress|apps?|firmware|embedded software|browser extensions?)\b`)
	appSupport    = rx(`(?i)\b(?:(?:provid|deliver|handl|manag)\w* (?:[\w-]+ ){0,3}applications? support|(?:support|troubleshoot|debug|configur|deploy|maintain|administer|implement|resolv|diagnos)\w* (?:[\w-]+ ){0,6}(?:applications?|platforms?|software|erp|crm|sap|wms|salesforce|production incidents?|application (?:issues?|errors?)|trading systems?|modules?|workflows?|integrations?))\b`)
	interfaceWork = rx(`(?i)\b(?:design|creat|prototyp|build)\w* (?:[\w-]+ ){0,4}(?:user (?:flows?|interfaces?|experiences?|journeys?)` +
		`|wireframes?|interfaces? for (?:web|mobile)|ux|ui|(?:mobile|web|software|digital|saas) (?:apps?|applications?|products?|platforms?))\b`)
	designCoding = rx(`(?i)\b(?:(?:writ|develop|implement|build|maintain|creat|debug)\w* (?:[\w+#.-]+ ){0,4}(?:plug[- ]?ins?|add[- ]?ins?|scripts?|macros?|extensions?|automation tools?|code)` +
		`|(?:cod(?:e|ing)|program(?:ming)?|script(?:ing)?) in (?:python|c#|c\+\+|java|javascript)|(?:python|dynamo|scripts?|apis?) to automate|automat\w* [^.!?\n]{0,60}(?:python|c#|dynamo|scripts?|apis?))`)
)

var incidentalUse = rx(`(?i)\s+(?:using|via|with the help of|in (?:sap|excel|autocad|revit))\b`)

// Match actions to their objects within a clause. Separate tools used to
// perform the task from the application or hardware being worked on.
func technicalDuty(actions string) string {
	for _, clause := range commercialClauses.Split(actions, -1) {
		object := incidentalUse.Split(clause, 2)[0]
		switch {
		case controlCode.MatchString(object):
			return "software_general"
		case boardValidation.MatchString(object):
			return "board_hardware"
		case testAction.MatchString(object) && testTarget.MatchString(object):
			return "qa_test"
		case interfaceWork.MatchString(object):
			return "ui_ux"
		case appSupport.MatchString(object) || systemsImplementation(object) || clientDeliveryWork.MatchString(object):
			return "it_systems"
		case designCoding.MatchString(clause) || engineeringDuty.MatchString(object):
			return "software_general"
		}
	}
	return ""
}

var (
	networkDuty       = rx(`(?i)\b(?:configur|operat|administer|maintain|support|deploy|install|manag|troubleshoot|monitor|debug|upgrad|provision|run)\w*\b[^.!?\n]{0,65}\b(?:routers?|routing protocols?|switches|network devices?|network equipment|lan|wan|bgp|ospf|mpls|sd[- ]wan|users?|user accounts?|access permissions?|permissions?|permission groups?|user roles?|access rights|user permissions?)\b`)
	paperOrSiteWork   = rx(`(?i)\b(?:construction|site (?:supervision|inspections?|execution)|supervis\w* (?:site|contractors?|subcontractors?|crews?)|concrete|masonry|civil works?|paperwork|filing|transmittals?|drawing revisions?|document (?:registers?|filing|tracking)|(?:file|archive|register|distribute|track|record|collate|scan)\w* (?:[\w-]+ ){0,4}(?:drawings?|documents?|records?|correspondence))\b`)
	testEquipment     = rx(`(?i)\b(?:automat(?:ic|ed) test equipment|hardware[- ]in[- ](?:the[- ])?loop|(?-i:ATE|HIL)|test fixtures? for (?:pcbs?|electronics))\b`)
	testLanguage      = rx(`(?i)\bpython\b`)
	testContainer     = rx(`(?i)\b(?:docker|containers?|containeri[sz]ed|kubernetes|podman)\b`)
	webTesting        = rx(`(?i)\b(?:web|mobile|browser|application|app|api|software|ios|android)[- ](?:based )?(?:functional |regression |automation )?test(?:ing|s)?\b`)
	migrationWork     = rx(`(?i)\b(?:production (?:data |system |application )?migrations?|migrat\w* (?:[\w-]+ ){0,4}(?:to|into) production|production (?:deployments?|releases?)|cut[- ]?overs?)\b`)
	releaseControl    = rx(`(?i)\b(?:roll[- ]?backs?|on[- ]?call|go[- ]?live|fail[- ]?overs?|release readiness|deployment plans?|post[- ]migration validation)\b`)
	hardwareHead      = rx(`(?i)\b(?:engineers?|engineering|architects?|hardware|electrical|boards?)\b`)
	boardDiagnosis    = rx(`(?i)\b(?:(?:board|component)[- ]level (?:debug\w*|troubleshoot\w*|validation)|(?:debug|troubleshoot|trace|isolat)\w*\b[^.!?\n]{0,55}\b(?:board|component)[- ]level|(?:system|computer|network|server)[- ]hardware architecture)\b`)
	computerHardware  = rx(`(?i)\bhardware (?:design|architecture|life[- ]?cycle|validation|debugging)\b`)
	computerEquipment = rx(`(?i)\b(?:computers?|servers?|routers?|network(?:ing)? (?:equipment|devices?|products?|switches|appliances?|hardware)|storage equipment|motherboards?|processors?|pcbs?)\b`)
	testProgramming   = rx(`(?i)\b(?:programming|scripting|coding|test (?:scripts?|harnesses|frameworks?)|networking|networks?|tcp/ip|kubernetes|docker|podman)\b`)
	weakRequirement   = rx(`(?i)\b(?:familiarity|exposure|preferred|optional|nice to have|a plus)\b`)
)

// Test qualifications can describe the system under test without an action
// verb. For conflicting physical duties require a concrete software skill
// combination or a specific software testing qualification.
func requiredSoftwareTest(req string) bool {
	var mandatory []string
	for _, clause := range commercialClauses.Split(req, -1) {
		if !weakRequirement.MatchString(clause) {
			mandatory = append(mandatory, clause)
		}
	}
	req = strings.Join(mandatory, " ")
	return webTesting.MatchString(req) || testAction.MatchString(req) && testTarget.MatchString(req) ||
		testLanguage.MatchString(req) && testContainer.MatchString(req) && testProgramming.MatchString(req)
}

func testEvidence(text string) string {
	switch {
	case testEquipment.MatchString(text) || boardValidation.MatchString(text):
		return "board_hardware"
	case testLanguage.MatchString(text) && testContainer.MatchString(text):
		return "qa_test"
	}
	for _, clause := range commercialClauses.Split(text, -1) {
		object := incidentalUse.Split(clause, 2)[0]
		if webTesting.MatchString(object) || testAction.MatchString(object) && testTarget.MatchString(object) {
			return "qa_test"
		}
	}
	return ""
}

func engineeringEvidence(title, duties string) string {
	switch {
	case deliveryRole.MatchString(title) && migrationWork.MatchString(duties) && releaseControl.MatchString(duties):
		return "technical_program"
	case productionDomain.MatchString(title) && namesTechnicalRole(title) &&
		diagnosticEvidence.MatchString(duties) && diagnosticAction.MatchString(duties):
		return "software_general"
	case hardwareHead.MatchString(title) && (boardDiagnosis.MatchString(duties) ||
		computerHardware.MatchString(duties) && (computerEquipment.MatchString(duties) || boardDesignWork.MatchString(duties))):
		return "board_hardware"
	}
	return ""
}

func systemMapping(title, actions string) bool {
	return analystRole.MatchString(title) && mappingDesign.MatchString(actions) &&
		(businessSystem.MatchString(title) || businessSystem.MatchString(actions))
}

// Generic delivery patterns also match drainage networks, access controls
// and calculation platforms. Demand an independent technical object here.
func installationDecision(actions string) Decision {
	for _, clause := range commercialClauses.Split(actions, -1) {
		object := incidentalUse.Split(clause, 2)[0]
		switch {
		case controlSecurity.MatchString(object):
			return kept(StageJD, []string{"security"}, false)
		case boardValidation.MatchString(object), circuitWork.MatchString(object),
			boardDesignWork.MatchString(object) && primaryBoardWork.MatchString(object):
			return kept(StageJD, []string{"board_hardware"}, false)
		case deviceWork.MatchString(object):
			return kept(StageJD, []string{"embedded_firmware"}, false)
		case controlCode.MatchString(object), designCoding.MatchString(clause), engineeringDuty.MatchString(object):
			return kept(StageJD, []string{"software_general"}, false)
		case webTesting.MatchString(object), testAction.MatchString(object) && testTarget.MatchString(object):
			return kept(StageJD, []string{"qa_test"}, false)
		case networkObject.MatchString(object) && (networkDuty.MatchString(object) || clientDeliveryWork.MatchString(object)),
			softwareObject.MatchString(object) && (appSupport.MatchString(object) || clientDeliveryWork.MatchString(object)):
			return kept(StageJD, []string{"it_systems"}, false)
		}
	}
	return Decision{Stage: StageJD, DropReason: "physical_production_duties"}
}

func mixedDecision(title, department string, s jd.Sections) Decision {
	actions := s.Duties()
	if bareTest.MatchString(title) {
		if requiredSoftwareTest(s.Requirements) {
			return kept(StageJD, []string{"qa_test"}, false)
		}
		if physicalTestTitle.MatchString(actions) || physicalTestWork.MatchString(actions) || manufacturingWork.MatchString(actions) || powerEquipmentWork.MatchString(actions) {
			return Decision{Stage: StageJD, DropReason: "physical_production_duties"}
		}
		if sub := testEvidence(s.RoleText()); sub != "" {
			return kept(StageJD, []string{sub}, false)
		}
	}
	if systemMapping(title, actions) {
		return kept(StageJD, []string{"it_systems"}, false)
	}
	if sub := engineeringEvidence(title, s.RoleText()); sub != "" {
		return kept(StageJD, []string{sub}, false)
	}
	if installation.MatchString(title) || electricalDiscipline.MatchString(title) || physicalObject.MatchString(actions) && physicalDiscipline.MatchString(title) {
		return installationDecision(actions)
	}
	if sharedRole(title) && networkDuty.MatchString(actions) {
		return kept(StageJD, []string{"it_systems"}, false)
	}
	if leadershipRole.MatchString(title) && (technicalDeliveryWork.MatchString(actions) || credibleTechWork(actions)) {
		return kept(StageJD, []string{"engineering_management"}, false)
	}
	if sub := technicalDuty(actions); sub != "" {
		return kept(StageJD, []string{sub}, false)
	}
	if d, ok := dutyDecision(title, department, actions, actions); ok && d.Keep && !d.Unsure {
		return d
	}
	if bareTest.MatchString(title) || sharedRole(title) && !paperOrSiteWork.MatchString(actions) {
		return unsureFrom(title, department, s.SkillText())
	}
	return Decision{Stage: StageJD, DropReason: "jd_not_tech"}
}
