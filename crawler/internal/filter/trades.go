package filter

import "github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"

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
	`|construction|site (?:engineers?|supervisors?|inspectors?|managers?|forem[ae]n)|resident engineer|quantity survey(?:ing|ors?)` +
	`|land survey(?:ing|ors?)|geotech(?:nical)?|town planning|town planners?|urban planners?|transport(?:ation)? planners?` +
	`|railways?|trackwork|metro rail|viaducts?|traffic engineer(?:ing)?|transportation engineer(?:ing)?` +
	`|concrete|steel (?:detail(?:ing|ers?)|design|erection)|masonry|scaffolding|piping|pipe(?:line)? (?:design|layout|stress)` +
	`|mechanical|project controls?|ohl|cfd|instrumentation (?:and|&) control|building (?:design|works|construction)` +
	`|fit[- ]?out|estimation engineer|cost estimator` +
	`|utilities|utility (?:design|engineer(?:ing)?|relocation|maintenance|supervisor)|substations?|switchyards?` +
	`|switchgear|hvdc|electrical (?:utilities|maintenance|works|installations?)|power (?:transmission|distribution|generation|plants?|grids?|systems)` +
	`|(?:transmission|distribution|overhead) lines?|electrical distribution|earthing|street lighting|solar pv` +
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
	physicalTestTitle = rx(`(?i)\b(?:mechanical|concrete|materials?|soil|weld|structural|hydraulic) test(?:ing)?\b`)
	factoryQuality    = rx(`(?i)\b(?:manufacturing|industrial|production|plant|vendor|incoming|outgoing|in[- ]process|automotive|fabrication|welding|machining|assembly|factory)\b`)
	qualityTitle      = rx(`(?i)\b(?:qa|qc|quality)\b`)
	bareTest          = rx(`(?i)^(?:(?:sr\.?|jr\.?|senior|junior|lead|staff|principal|associate) +)*test engineer(?: +(?:i{1,3}|iv|[1-9]))?$`)

	// A named role is stronger than a platform or tool in the title.
	tradeTech = rx(`(?i)\b(?:developers?|programmers?|software (?:development|engineering|quality assurance|engineers?|architects?|test(?:ers?|ing)?|products?|qa)` +
		`|saas|apis?|data (?:science|scientist|analytics|architect|platform|analyst|engineer(?:ing)?|management|visuali[sz]ation)|wms|robotics|electronics|eda|vlsi|semiconductors?|silicon|chips?|cyber|infosec|front[- ]?end|machine learning|sde|swe|sdet|automation testing|test automation|network (?:engineer|administrator)|information (?:security|systems)|it (?:infrastructure|systems|security|operations)|business intelligence|cybersecurity|database|digital products?|applications? support|it support|product (?:owners?|managers?|management)|ux|ui|devops|sre|appsec|cloud architect|solutions? architect|technical program|(?:sap|salesforce|servicenow|workday|erp) (?:functional |technical )?(?:consultants?|analysts?|administrators?|engineers?))\b`)
	mixedTitle = rx(`(?i)\b(?:automation|automated|software|technology|it|systems? integration|security operations|cloud|trading` +
		`|(?:front|back)[- ]?office (?:analysts?|technology|engineer(?:ing)?|quants?|qa|support)|environments?|applications?|implementation|tech leads?|technical services|product engineering|digital engineering|systems? (?:engineers?|analysts?|consultants?|administrators?|specialists?|support)|support (?:analysts?|engineers?|specialists?)|product design(?:ers?)?|digital|platforms?|(?:test|validation|integration) (?:engineers?|leads?|analysts?)|technical (?:consultants?|leads?|support|specialists?|analysts?)|analytics|oracle|sap|erp|configuration|coding|scripting|python|dynamo|computational design(?:ers?)?|informat(?:ics|ion technology))\b`)
)

func isTrade(title string) bool {
	return tradeWork.MatchString(title) || guardWork.MatchString(title) ||
		qualityTitle.MatchString(title) && factoryQuality.MatchString(title)
}

// A guarding phrase can overlap a security role. Require independent evidence.
func tradeDecision(title string) (Decision, bool) {
	if bareTest.MatchString(title) {
		return Decision{NeedsJD: true}, true
	}
	if !isTrade(title) {
		return Decision{}, false
	}
	title = guardWork.ReplaceAllString(title, " ")
	roles := titleSubdomains(title)
	if tradeTech.MatchString(businessDeveloper.ReplaceAllString(title, "")) || moduleWork.MatchString(title) ||
		hasHardwareRole(without(roles, "cad_eda")) || contains(roles, "security") ||
		contains(roles, "backend") || contains(roles, "full_stack") || contains(roles, "mobile") ||
		contains(roles, "ai_ml") || contains(roles, "devops_cloud") {
		if len(roles) == 0 {
			roles = []string{"software_general"}
		}
		return kept(StageTitle, roles, false), true
	}
	// A physical test names the task itself. Only a separate hint should
	// send it to duties, where analysing measurements can resemble data work.
	if mixedTitle.MatchString(physicalTestTitle.ReplaceAllString(title, " ")) {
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

func mixedDecision(title, department string, s jd.Sections) Decision {
	actions := s.Duties()
	if sub := technicalDuty(actions); sub != "" {
		return kept(StageJD, []string{sub}, false)
	}
	if d, ok := dutyDecision(title, department, actions, actions); ok && d.Keep && !d.Unsure {
		return d
	}
	if bareTest.MatchString(title) {
		if physicalTestWork.MatchString(actions) || manufacturingWork.MatchString(actions) || powerEquipmentWork.MatchString(actions) {
			return Decision{Stage: StageJD, DropReason: "physical_production_duties"}
		}
		return unsureFrom(title, department, s.SkillText())
	}
	return Decision{Stage: StageJD, DropReason: "jd_not_tech"}
}
