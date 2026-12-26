package filter

// Match the work, including discipline suffixes on generic engineering titles.
// CAD alone also describes chip design. Electrical and architect need building
// context. Avoid treating software test environments as environmental work.
var tradeWork = rx(`(?i)\b(?:` +
	`civil|structural|structures|roads?|highways?|pavements?|bridges?|tunnels?|airfields?|rail(?:way)?s?[- ]tracks?|tracks? (?:design(?:er)?|engineer(?:ing)?|alignment)|railway alignment|permanent way|rail trackwork` +
	`|water|wastewater|drainage|sewerage|hydrology|hydraulics|flood(?:ing)?|irrigation` +
	`|buildings? services|mepf?|hvac|plumbing|fire[- ](?:protection|fighting|safety)|firefighting|fa[cç]ades?` +
	`|buildings? (?:electrical|architects?|architecture)|(?:electrical|architects?|architecture)\b.{0,30}\bbuildings?|buildings?\b.{0,30}\belectrical` +
	`|architectural|landscape architect|urban (?:design|planning)|interior (?:design(?:ers?)?|architects?)|wayfinding` +
	`|bim|building information model(?:l?ing)?|revit|autocad|cad (?:technicians?|designers?|operators?|drawings?|modellers?|modelers?)|dra(?:ft|ught)(?:ing|ers?|sman|smen|sperson)` +
	`|environmental|environment (?:consultant|specialist|engineer)|environment$|air quality|ecology|ecologists?|public health|sustainability` +
	`|field[- ]sales|sales\s*[-–,:/]\s*field|leasing|leases?|tenancy|property management` +
	`|security personnel|security (?:officers?|supervisors?)|watchman` +
	`|(?:front|back) office|office (?:administrative|admin(?:istration|istrators?)?|assistants?|managers?)|admin(?:istrative)? (?:support|assistants?|officers?|executives?|coordinators?)` +
	`)\b`)

var (
	guardWork  = rx(`(?i)\b(?:vigilance|guarding|physical security|security guards?)\b`)
	moduleWork = rx(`(?i)\b(?:gis|geospatial|oracle (?:fusion|ebs|erp|scm|hcm|financials|functional|cloud|wms|modules?))\b`)
	tradeTech  = rx(`(?i)\b(?:software|developers?|programmers?|saas|apis?|data (?:science|analytics|architect|platform|analyst|engineering|management|visuali[sz]ation)|analytics|wms|oracle|robotics|electronics|eda|vlsi|semiconductors?|silicon|chips?|cyber|infosec|front[- ]?end|machine learning|sde|swe|sdet|automation testing|test automation|network engineer|information systems|database|digital products?|applications? support|it support)\b`)
	bareTest   = rx(`(?i)^test engineer$`)
)

// A trade takes precedence over incidental taxonomy hits (QA, principal
// engineer) and over department or JD evidence. Preserve explicit technical
// work even when the product serves a trade or a sales team.
func tradeDecision(title string) (Decision, bool) {
	if !tradeWork.MatchString(title) && !guardWork.MatchString(title) {
		return Decision{}, false
	}
	// A guarding phrase may overlap a tech role ("physical security
	// analyst"). Only independent technical work can override it.
	title = guardWork.ReplaceAllString(title, " ")
	roles := titleSubdomains(title)
	if !tradeTech.MatchString(businessDeveloper.ReplaceAllString(title, "")) &&
		!explicitTechTitle.MatchString(title) && !moduleWork.MatchString(title) && !hasHardwareRole(without(roles, "cad_eda")) {
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	if len(roles) == 0 {
		roles = []string{"software_general"}
	}
	return kept(StageTitle, roles, false), true
}
