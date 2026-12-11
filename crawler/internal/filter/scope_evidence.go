package filter

var (
	securityRoleTitle            = rx(`(?i)\b(?:threat (?:research(?:er|ing)?|hunt(?:er|ing)?|intelligence)|security (?:operations|incident respond(?:er|ing)|incident response|risk (?:management|analyst|specialist|lead|consultant)|grc)|incident response (?:analyst|engineer|specialist|lead|consultant)|security\s*(?:and|&)\s*compliance|(?:technical|cyber) security consultant|vulnerability management|(?:mdr|soc) (?:analyst|manager)|(?:mdr|(?-i:SOC)) (?:engineer|lead|specialist)|(?:lead|manager|head) of (?:mdr|soc)|grc (?:engineer|analyst|specialist)|(?:engineer|analyst)\s*[-–,:]\s*grc)\b`)
	cloudArchitectTitle          = rx(`(?i)\barchitect\b.{0,22}\b(?:cloud (?:technolog(?:y|ies)|infrastructure|platforms?)|platform engineering)\b|\b(?:cloud|platform) (?:solutions? )?architect\b`)
	databaseEngineTitle          = rx(`(?i)\b(?:distributed databases?|database engines?|distributed storage|storage systems?)\b.{0,30}\b(?:engineer|developer|architect)\b|\b(?:engineer|developer|architect)\b.{0,28}\b(?:distributed databases?|database engines?|distributed storage|storage systems?)\b`)
	aiRuntimeTitle               = rx(`(?i)\b(?:agent(?:ic)?|llm|model inference) (?:runtime|serving) (?:engineer|developer|architect)|ai[- ]native (?:builder|architect)\b`)
	hardwareContext              = rx(`(?i)\b(hardware|electronics|silicon|semiconductor|chip|vlsi|electrical engineer(?:ing)?|thermal)\b`)
	nonTechOccupation            = rx(`(?i)\b(?:trainer|training (?:consultant|instructor|specialist)|faculty|instructor|teacher|tutor|learning[- ]experience\s*[-–]?\s*designer|instructional designer|content creator|(?:proposal|bid) (?:technical )?writer|admissions? counsell?or|unpaid (?:intern|volunteer)|volunteer(?:ing)?|biostatisticians?|mechanical test engineer|civil (?:design|engineering)|radiological safety|(?:(?:junior|senior|lead) )?buyer|investment (?:manager|management|analyst)|(?:manager|director|head)\s*[-–,:]?\s*investments?|(?:material|freight) handler|site quality (?:manager|supervisor)|(?:project )?warranty manager|market access|digital asset librarian|omnichannel content|channel (?:sales |partner )?manager|(?:insurance|cash management) operations)\b`)
	powerEquipmentWork           = rx(`(?i)\b(?:hvdc (?:projects?|solution line|converter stations?|transmission)|ehv substations?|(?:electrical|transmission|high[- ]voltage) substations?|substation (?:projects?|engineering|design|equipment)|hv\s*/\s*ehv switchyard|power (?:transformers?|switchyards?|quality solutions)|gas[- ]insulated switchgear|flexible a\.?c\.? transmission systems|(?:gis )?local control cabinets?|gis lcc|balance of plant|plant commissioning|hybrid plant control|factory (?:test rooms?|acceptance tests?)\b[^.!?\n]{0,65}\btransformers?|type test(?:ing)?\b[^.!?\n]{0,65}\b(?:grid automation|switchgear|transformers?|protection relays?)|(?:grid automation|switchgear|transformers?|protection relays?)\b[^.!?\n]{0,65}\btype test(?:ing)?)\b`)
	physicalTestWork             = rx(`(?i)\b(?:wind tunnel|aero[- ]?thermal|cfd|thermal (?:analysis|simulation|modelling|modeling)|mechanical (?:test|assembly|design))\b`)
	channelPartners              = rx(`(?i)\b(?:channel partners?|resellers?|distributors?)\b`)
	channelSalesResponsibilities = rx(`(?i)\b(?:rfps?|rfqs?|sales pipeline|opportunity management|pre[- ]?sales|win (?:deals|switching|wireless)|bids and documentation)\b`)
	industrialContext            = rx(`(?i)\b(?:manufacturing|supply chain|warehouse|logistics)\b`)
	technicalLeadershipTitle     = rx(`(?i)\b(?:(?:principal|staff|lead) engineer|technical (?:lead|architect))\b`)
	enterpriseBuildWork          = rx(`(?i)\b(?:design|implement|integrat|develop|architect)\w*\b[^.!?\n]{0,95}\b(?:erp|mes|enterprise (?:applications?|systems?)|integration architecture|middleware|business systems|software)\b`)
	technicalInternTitle         = rx(`(?i)\b(?:intern(?:ship)?\b.{0,35}\b(?:research|technology|computer science)|(?:research|technology|computer science)\b.{0,25}\bintern(?:ship)?)\b`)
	computerScienceResearch      = rx(`(?i)\b(?:computer science|computer engineering|machine learning|artificial intelligence|software development|computational (?:imaging|graphics))\b`)
	nonTechWork                  = rx(`(?i)\b(?:accounts? payable|general ledger|(?:review|process|adjudicat)\w* (?:insurance )?claims|(?:verify|match|process|post)\w* invoices?|clinical trials?|lab protocols?|(?:financial|statutory) (?:statements?|filings?)|(?:tax|audit) (?:filings?|reports?)|(?:ifrs|gaap|kyc|aml)|(?:conduct|handle|perform|carry out)\w*\s+(?:portfolio monitoring|customer outreach|procurement|supplier negotiations?)|industrial insulation|program enrollment|(?:prepare|write|develop)\w*\s+(?:training materials|course content|sales proposals)|deliver\w* (?:classroom|remote) train\w*|drug (?:discovery|development) assays?|procurement experience|cash management (?:processing|operations|services)|financial (?:crime|services)\b[^.!?\n]{0,65}\b(?:compliance|controls?|sanctions)|(?:sanctions|export) and (?:export controls|trade compliance)|operational risk management\b[^.!?\n]{0,80}\bfinancial services|clinical medicine|mbbs degree|cell\s*(?:and|&)\s*gene therapy|health economics|maintain\w* (?:all )?plant equipment|plant (?:maintenance|productivity)|automation\s*(?:and|&)\s*instrumentation|returnable packaging|(?:material purchase requests|inventory replenishment)|factory production scheduling|(?:product lifecycle|new product introduction) management\b[^.!?\n]{0,65}\b(?:methodologies|manufacturing|project management))\b`)
)

func hasContraryWork(duties string) bool {
	return contraryDuty.MatchString(duties) || nonTechWork.MatchString(duties) ||
		sellingDuty.MatchString(duties) || channelSalesWork(duties)
}

func channelSalesWork(duties string) bool {
	return channelPartners.MatchString(duties) && channelSalesResponsibilities.MatchString(duties)
}

func credibleTechWork(duties string) bool {
	return engineeringDuty.MatchString(duties) || enterpriseBuildWork.MatchString(duties)
}
