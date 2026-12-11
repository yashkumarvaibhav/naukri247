package filter

var (
	clientTechnicalTitle    = rx(`(?i)\b(?:technical (?:account|delivery) manager|applications? support|technical support engineer|deployment engineer|implementation engineer|solutions? analyst)\b`)
	softwareOrChipRole      = rx(`(?i)\b(?:firmware|embedded|rtl|asic|fpga|silicon) (?:engineer|developer|architect|designer)\b|\b(?:engineer|developer|architect|designer)\b.{0,24}\b(?:firmware|embedded systems|rtl|asic|fpga)\b`)
	technicalRoleTitle      = rx(`(?i)\b(?:engineer(?:ing)?|developer|programmer|architect|sde|sdet|swe|dev(?:elopment)? team|tech(?:nical)? lead|technical (?:account|delivery|program|project) (?:operations )?manager|solutions? analyst|professional services consultant|(?:technical|software|application|systems?|deployment|implementation) consultant|applications? support|(?:it|security|networks?|systems?) admin(?:istrator)?|it security administrator|red team (?:specialist|analyst|operator)|information systems|is business analyst|data (?:governance|management)|metadata management|product lead)\b`)
	clientDeliveryWork      = rx(`(?i)\b(?:deploy|configur|implement|operat|maintain|monitor|troubleshoot|migrat|administer|design)\w*\b[^.!?\n]{0,85}\b(?:network infrastructure|networks?|it infrastructure|firewalls?|vpn|security policies|servers?|endpoints?|databases?|cloud infrastructure|cloud services|service deployments?|enterprise solutions?|saas applications?|application integrations?|data platforms?|metadata catalogs?|access controls?|identity systems?|erp|crm|cpq|workday)\b|\b(?:applications? support|technical deployment|technical implementation|technical support)\b[^.!?\n]{0,55}\b(?:for|of)\b[^.!?\n]{0,30}\b(?:applications?|systems?|networks?|platforms?)\b`)
	metrologyTitle          = rx(`(?i)\bmetrology\b`)
	semiconductorMetrology  = rx(`(?i)\b(?:semiconductors?|wafer (?:fabrication|process(?:ing)?)|silicon (?:technology|process(?:ing)?))\b`)
	metrologyDevelopment    = rx(`(?i)\b(?:process development|metrology recipes?|measurement methodolog\w*|process characterization)\b`)
	productionMetrology     = rx(`(?i)\b(?:support\w* (?:to |of |for )?(?:the )?production (?:processes|lines?)|optical alignment|cleanroom (?:alignment|production))\b`)
	physicalRoleTitle       = rx(`(?i)\b(?:mechanical(?: design| test| simulation)? engineer(?:ing)?|(?:civil|chemical|structural) (?:design|engineer(?:ing)?)|manufacturing process engineer|facilities (?:cost|maintenance|plant) engineer|(?:gas[- ]insulated )?switchgear|vacuum systems? engineer|flight physics|aero[- ]?thermal|optical (?:fabrication|alignment)|mechatronics|substations?|hvdc|power systems|nuclear engineering|building engineer|environmental remediation)\b`)
	powerApplicationTitle   = rx(`(?i)\b(?:applications?|project|power systems?) engineer(?:ing)?\b`)
	powerApplicationWork    = rx(`(?i)\b(?:power (?:systems?|electronics?) (?:control|engineering|planning|studies|modelling|modeling|simulation)|grid (?:code compliance|integration|stability)|renewable (?:generation|integration studies))\b`)
	plantRoleTitle          = rx(`(?i)\b(?:applications?|project|repair|maintenance|plant)\b.{0,28}\bengineer(?:ing)?\b`)
	primaryBoardWork        = rx(`(?i)\b(?:pcbs?|printed circuit boards?|board[- ]level (?:design|test|debug)|altium|kicad|electronic circuit design)\b`)
	plantProjectWork        = rx(`(?i)\b(?:conveyors?|material handling systems?|plant (?:layout|commissioning|equipment|maintenance|production))\b`)
	physicalQualityTitle    = rx(`(?i)\b(?:qa\s*/\s*qc|quality assurance|supplier quality|quality control)\b`)
	physicalQualityWork     = rx(`(?i)\b(?:hvac\s*coil|hvac (?:equipment|component) manufacturing)\b`)
	supplierQualityWork     = rx(`(?i)\b(?:supplier qualification|supplier quality|(?:external|pharmaceutical) suppliers?)\b`)
	pharmaManufacturing     = rx(`(?i)\b(?:pharmaceutical (?:products?|manufacturing)|cgmp|gmp compliance|drug product manufacturing)\b`)
	channelEngineeringTitle = rx(`(?i)\b(?:systems?|solutions?) engineer\b`)
)

func namesTechnicalRole(title string) bool {
	return technicalRoleTitle.MatchString(businessDeveloper.ReplaceAllString(title, ""))
}

func namesSoftwareOrChipRole(title string) bool {
	return coreEngineeringTitle.MatchString(title) || softwareOrChipRole.MatchString(title)
}

// Physical and manufacturing work is a separate scope question from selling.
func outOfScopeTechnicalWork(title, duties string, roles []string) bool {
	if namesSoftwareOrChipRole(title) || boardDesignWork.MatchString(duties) && primaryBoardWork.MatchString(duties) {
		return false
	}
	if physicalQualityTitle.MatchString(title) &&
		(physicalQualityWork.MatchString(duties) || supplierQualityWork.MatchString(duties) && pharmaManufacturing.MatchString(duties)) {
		return true
	}
	if powerApplicationTitle.MatchString(title) && powerApplicationWork.MatchString(duties) ||
		plantRoleTitle.MatchString(title) && plantProjectWork.MatchString(duties) {
		return true
	}
	return powerEquipmentWork.MatchString(duties) && !hasHardwareRole(roles)
}
