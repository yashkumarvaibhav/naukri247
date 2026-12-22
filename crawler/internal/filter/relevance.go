package filter

import (
	"regexp"
	"strings"
)

const (
	shippingVerb  = `(?:ship(?:s|ped|ping)?|releas(?:e|es|ed|ing))`
	featureObject = `((?:[\w-]+,? ){0,5})(?:variants?|features?|flows?|experiences?|surfaces?)\b`
)

var (
	shipFeature = rx(`(?i)\b` + shippingVerb + ` ` + featureObject)
	// Allow an implementation note between the object and a coordinated
	// shipping verb. A new clause with its own object breaks the reference.
	buildAndShip = rx(`(?i)\b(?:(?:build|develop|implement)(?:s|ing)?|creat(?:e|es|ing)) ` + featureObject +
		`(?: \([^()•●\n]{1,120}\))?,? (?:and (?:then )?|then )` + shippingVerb + ` (?:it|them)\b`)
	ownFeature     = rx(`(?i)\bown(?:s|ing)? ((?:[\w-]+ ){0,5})(?:surfaces?|features?|journeys?|experiences?|flows?)\b`)
	indirectObject = rx(`(?i)\b(?:on|about|of|for|from|across)\b`)
)

var (
	inlineDuties              = rx(`(?i)\bkey responsibilities\b`)
	automationRole            = rx(`(?i)\bautomation\b`)
	automationWork            = rx(`(?i)\b(?:configur(?:e|ing)|maintain|monitor)\b[^.!?]{0,45}\bautomated (?:[a-z]+ ){0,2}(?:captures?|processes|workflows?|pipelines?)\b`)
	webTechnology             = rx(`(?i)\b(?:html|css|javascript|scripting)\b`)
	datasetAnalysis           = rx(`(?i)\banaly[sz](?:e|ing)\b[^.!?]{0,100}\bdata ?sets?\b`)
	experimentDesign          = rx(`(?i)\b(?:a/b testing|test/control design|design of experiments|incrementality analysis)\b`)
	analyticsClauses          = rx(`[•;\n]|[.!?]\s+`)
	mlRoleTitle               = rx(`(?i)\b(machine learning|mlops|ml engineer|ai engineer|nlp engineer)\b`)
	nonTechTradeTitle         = rx(`(?i)\b(export[- /]import|energy trading|electricity futures)\b`)
	dutyDependentTitle        = rx(`(?i)\b(?:value engineer|engagement manager)\b`)
	strongAnalyticsTitle      = rx(`(?i)\b(analytics|insights|credit risk|intelligence analyst|quantitative analyst)\b`)
	enterpriseIntegrationWork = rx(`(?i)\b(?:business systems|enterprise systems|enterprise applications|systems integration)\b`)
	technicalDeliveryWork     = rx(`(?i)\b(?:software engineering|software development|software systems design|platform engineering|cloud[- ]native (?:architecture|development|solutions?))\b`)
	mlImplementation          = rx(`(?i)\b(?:machine learning models?|generative ai (?:services?|platforms?|solutions?)|genai and computational platforms?|hands[- ]on experience integrating generative ai|(?:model|llm) inference|vector rag|mlops pipelines?)\b`)
	gigTitle                  = rx(`(?i)\b(ai trainer|ai training|data (?:label(?:l)?er|annotator)|(?:ai|llm) (?:rater|response evaluator)|transcriptionist|dubbing artist|(?:transcription|dubbing|annotation|data labell?ing) (?:gig|task)|record videos? (?:at home|with your)|paid (?:survey|recording) task)\b`)
	gigDepartment             = rx(`(?i)^\s*(?:ai training|data labell?ing|transcription tasks?|dubbing tasks?)(?:\s*/.*)?\s*$`)
	languageDesk              = rx(`(?i)\b(spanish|french|german|italian|japanese|portuguese|arabic|mandarin|korean|language)\b`)
	supportDeskTitle          = rx(`(?i)\b(support|service desk|help ?desk)\b`)
	frontlineDesk             = rx(`(?i)\b(?:l1|level[ -]1|tier[ -]1)\b`)
	electricalTitle           = rx(`(?i)\b(electrical engineer(?:ing)?|thermal)\b`)
	weakTitle                 = rx(`(?i)\b(principal engineer|systems? engineer|delivery manager|program(?:me)? manager|research (?:scientist|engineer)|tech(?:nical)? lead)\b`)
	explicitTechTitle         = rx(`(?i)\b(it|enterprise applications|software|finance systems|financial systems|salesforce|sap|servicenow|workday|object storage|distributed systems|cyber ?security|information security|security (?:engineer|analyst|compliance)|(?:data|analytics) engineer(?:ing)?|data scientist|technical program|backend|full[- ]stack|devops|cloud|firmware|embedded|asic|rtl|soc|pcb|fpga)\b`)
	explicitDigitalTitle      = rx(`(?i)\b(rtl|verilog|vhdl|chip design|digital design)\b`)
	shiftTitle                = rx(`(?i)\bfront[- ]end (?:days?|nights?|shift)\b`)
	tradeTitle                = rx(`(?i)\b(export[- /]import|vacuum|thermal|power systems?|substation|metrology|mechatronics|optical fabrication)\b`)
	aptitudeTitle             = rx(`(?i)\b(faculty|aptitude|teacher|tutor|qa[ ,/]+di[ ,/]+lr)\b`)
	financeDelivery           = rx(`(?i)\b(f&a|i2c|finance and accounting|accounts? payable)\b`)
	nonITDepartment           = rx(`(?i)\bnon[- ]+(?:it|tech(?:nical)?)\b`)
	additionalExcluded        = rx(`(?i)\b(f&a|i2c|accounts? payable|ap & expenses|actuar\w*|underwrit\w*|credit risk|risk advisory|enterprise risk|strategy|strategist|operations (?:specialist|manager|lead|analyst)|growth manager|partnerships?|seo|aeo|content manager|campaign|pricing|insights|forecasting|commercial|trader|trading|mortgage|loan|benefits|talent|facilitator|faculty|teacher|tutor|sourcing|purchase|e-?commerce|compliance specialist|value engineer|gtm|go-to-market|mechatronics|optical|optics|aero|flight physics|nuclear|building engineer|remediation|power systems|vacuum|proto operations|client support agent|non-technical|fixed income|corporate actions|wealth|demand|supply|planning|export|import|clinician|mbbs|account se|enablement specialist|adoption specialist|engagement manager|publisher|studio manager|qa[ ,/]+di[ ,/]+lr|learning and workforce transformation)\b`)
	businessAnalyticsTitle    = rx(`(?i)\b(analyst|analytics|insights|credit risk|forecasting|engagement manager)\b`)
	analyticsTool             = rx(`(?i)\b(sql|python|pyspark|tableau|power\s*bi|looker|qlik|alteryx|structured query language|(?:sas|r) (?:programming|scripting))\b|\bhands[- ]on (?:experience |work )?(?:with|in) bi (?:tools|and visualization|& visualization)`)
	analyticsDuty             = rx(`(?i)\b(?:perform(?:ing)?|run(?:ning)?|conduct(?:ing)?|deliver(?:ing)?|carry(?:ing)? out)\b[^.!?]{0,65}\b(?:quantitative|statistical|predictive|commercial|root[- ]cause|scenario) (?:analysis|analytics|forecasting)|\b(?:develop|build|design|apply|train|create)\b[^.!?]{0,55}\b(?:analytics (?:solutions?|models?)|(?:predictive|statistical|credit risk|forecasting) models?|risk scorecards?)|\b(?:analy[sz]e|model|translate) (?:large |complex |market |portfolio )?data (?:to|into|for)\b|\b(?:build|develop|design)\b[^.!?]{0,45}\b(?:power\s*bi|tableau|looker|bi) (?:and |or |tableau )?(?:reports?|dashboards?)\b|\b(?:portfolio|statistical|predictive|scenario) (?:analysis|forecasting)\b|\b(?:estimate probability of default|loss given default|forecast deviations|credit[- ]risk scorecards?)\b`)
	pipelineBuild             = rx(`(?i)\b(?:build|design|develop|implement|maintain|orchestrat|own)\w* (?:(?:the|new|production|scalable|robust|reliable|automated|batch|streaming|real[- ]time|end[- ]to[- ]end|complex|distributed) ){0,3}(?:(?:elt|etl)(?: (?:workflows?|jobs?|processes?|pipelines?))?|(?:data|ingestion|transformation) pipelines?)\b`)
	roadmapOwner              = rx(`(?i)\b(?:own|defin|manag|prioriti[sz]|driv)\w* (?:(?:the|our|a|feature|product|moneti[sz]ation|pricing|growth) ){0,3}(?:roadmaps?|backlogs?|moneti[sz]ation strategy)\b`)
	productContext            = rx(`(?i)\b(?:products?|moneti[sz]ation|pm)\b`)
	automatedDashboards       = rx(`(?i)\b(?:build|develop|creat|design)\w*\b[^.!?;•\n]{0,35}\bautomated (?:[\w-]+ ){0,2}dashboards?\b`)
	analysisWork              = rx(`(?i)\b(?:perform|conduct|undertak|run|carry out)\w*\b[^.!?;•\n]{0,35}\b(?:exploratory|descriptive|inferential) data analysis\b|\b(?:analy[sz]|visuali[sz]|interpret)\w*\b[^.!?;•\n]{0,50}\b(?:model|simulation|experiment) (?:results?|outputs?|predictions?)\b`)
	analyticsOutput           = rx(`(?i)\b(data (?:analysis|manipulation|visuali[sz]ation|modell?ing)|(?:statistical|predictive|risk) (?:analysis|modell?ing)|reporting and analytics)\b`)
	analyticsOptionalTool     = rx(`(?i)\b(?:preferred|desirable|nice[- ]to[- ]have|optional|a plus)\b`)
	routineOperations         = rx(`(?i)\b(?:claims submissions?|review(?:ing)? claims|data scrub(?:bing)?|policy terms and conditions|day[- ]to[- ]day process steps|logistics network operations|(?:customer|client)[- ]facing investigations)\b`)
	productOwnerWork          = rx(`(?i)\b(product (?:owner|ownership)|(?:own|define|manage|prioriti[sz]e|drive)\b.{0,45}\b(?:product (?:roadmap|backlog)|feature backlog))\b`)
	boardDesignWork           = rx(`(?i)\b(schematics?|schematic capture|pcb (?:design|layout|development)|printed circuit board design|board[- ]level (?:design|test|debug)|electrical test bench(?:es)?|design(?:ing)? (?:and troubleshooting )?(?:pcbs?|circuits?|electronics))\b`)
	electronicsContext        = rx(`(?i)\b(pcb|printed circuit boards?|(?:analog|digital|electronic) circuits?|circuit design|schematic capture|schematics|board[- ]level|kicad|altium|electrical test bench)\b`)
	manufacturingWork         = rx(`(?i)\b(npi|new product introduction|manufacturing and design tools|pcb (?:fabrication|assembly process)|factory production|power plants?|power quality|power systems|substation|hvdc|turbines?|grid (?:integration|stability))\b`)
	physicalSystemsWork       = rx(`(?i)\b(power quality|power plants?|grid (?:integration|stability)|vacuum (?:equipment|systems?)|thermal (?:analysis|simulation|modelling|modeling)|computational fluid dynamics|hvdc|substation|turbines?)\b`)
	mlWork                    = rx(`(?i)\b(?:train(?:ing)?|fine[- ]tun\w+|develop\w*|build\w*|architect\w*|implement\w*|deploy\w*|evaluat\w*|research\w*)\b[^.!?\n]{0,85}\b(?:models?|model training|inference|pytorch|tensorflow|generative ai (?:applications|systems|products)|genai and computational platforms?|machine learning|ai (?:products?|agents?|systems?)|multi[- ]agent systems?|agentic workflows?|llm[- ](?:powered|based) (?:systems|applications|models)|(?:rag|retrieval[- ]augmented generation) (?:systems|pipelines|workflows))\b|\b(?:model training|model serving|fine[- ]tuning|mlops|multi[- ]agent systems?|model inference|prompt engineering|ai product development)\b`)
	mlProductWork             = rx(`(?i)\b(?:lead|own|drive)\b[^.!?\n]{0,35}\b(?:ai|machine learning) product development\b`)
	fullStackWork             = rx(`(?i)\bfull[- ]stack (?:software |web )?(?:engineering|development|applications?|engineer|conventions)\b`)
	labResearch               = rx(`(?i)\b(research (?:scientist|engineer)|research associate)\b`)
	labDuties                 = rx(`(?i)\b(adme|dmpk|clinical trials?|in vitro|patients?|plasma (?:stability|samples)|drug discovery|wet lab|cell culture|clinical research)\b`)
)

func hasHardwareRole(roles []string) bool {
	for _, sub := range roles {
		if hardwareSub[sub] {
			return true
		}
	}
	return false
}

func dutyDecision(title, department, duties, actions string) (Decision, bool) {
	switch {
	case metrologyTitle.MatchString(title):
		if semiconductorMetrology.MatchString(duties) && metrologyDevelopment.MatchString(duties) {
			return kept(StageJD, []string{"semiconductor_process"}, false), true
		}
		if productionMetrology.MatchString(duties) {
			return Decision{Stage: StageJD, DropReason: "physical_production_duties"}, true
		}
	case channelEngineeringTitle.MatchString(title) && !coreEngineeringTitle.MatchString(title) && channelSalesWork(duties):
		return Decision{Stage: StageJD, DropReason: "channel_sales_duties"}, true
	case electricalTitle.MatchString(title) && !explicitTechTitle.MatchString(title):
		if boardDesignWork.MatchString(duties) && electronicsContext.MatchString(duties) &&
			!manufacturingWork.MatchString(duties) {
			return kept(StageJD, []string{"board_hardware"}, false), true
		}
		if manufacturingWork.MatchString(duties) || physicalSystemsWork.MatchString(duties) || physicalTestWork.MatchString(duties) {
			return Decision{Stage: StageJD, DropReason: "non_electronics_duties"}, true
		}
	case weakTitle.MatchString(title) && physicalSystemsWork.MatchString(duties) && !credibleTechWork(duties):
		return Decision{Stage: StageJD, DropReason: "physical_production_duties"}, true
	case labResearch.MatchString(title) && labDuties.MatchString(duties) && !mlWork.MatchString(duties) && !credibleTechWork(duties):
		return Decision{Stage: StageJD, DropReason: "clinical_research_duties"}, true
	}
	if weakTitle.MatchString(title) && technicalDeliveryWork.MatchString(duties) &&
		rx(`(?i)\b(program(?:me)?|delivery) manager\b`).MatchString(title) {
		return kept(StageJD, []string{"technical_program"}, false), true
	}
	if dutyDependentTitle.MatchString(title) && enterpriseIntegrationWork.MatchString(duties) && analyticsOutput.MatchString(duties) {
		return kept(StageJD, []string{"it_systems"}, false), true
	}
	if automationRole.MatchString(title) && automationWork.MatchString(duties) && webTechnology.MatchString(duties) {
		return kept(StageJD, []string{"software_general"}, false), true
	}
	if strongAnalyticsTitle.MatchString(title) && datasetAnalysis.MatchString(duties) && experimentDesign.MatchString(duties) && !routineOperations.MatchString(duties) {
		return kept(StageJD, []string{"data_analytics"}, false), true
	}
	quality := correctiveWork.MatchString(actions) &&
		(qualityProcedure.MatchString(actions) || qualityProgram.MatchString(actions)) &&
		(procedureDuty.MatchString(actions) || processCompliance.MatchString(actions))
	analysis := duties
	if quality {
		// Investigating process deviations is part of corrective work. Look
		// for an independent analytics deliverable before accepting tool use.
		analysis = rootCauseAnalysis.ReplaceAllString(duties, "")
	}
	if hasAnalyticsTool(duties) && !routineOperations.MatchString(duties) &&
		(analyticsDuty.MatchString(analysis) || analysisWork.MatchString(actions) || automatedDashboards.MatchString(actions)) {
		// Exploratory work and experiment reporting can support a different
		// primary deliverable. Require ownership in duties, not tool mentions.
		if pipelineBuild.MatchString(actions) {
			return kept(StageJD, []string{"data_engineering"}, false), true
		}
		// Experiment analysis also belongs to the person shipping and owning
		// the feature. Running an A/B test alone does not establish ownership.
		if (roadmapOwner.MatchString(actions) || ownsShippedFeature(actions)) &&
			productContext.MatchString(title+" "+department+" "+actions) {
			return kept(StageJD, []string{"product_management"}, false), true
		}
		return kept(StageJD, []string{"data_analytics"}, false), true
	}
	if d, ok := implementationDecision(title, department, actions, duties, quality); ok {
		return d, true
	}
	if duties != "" && businessAnalyticsTitle.MatchString(title) && !namesTechnicalRole(title) &&
		(additionalExcluded.MatchString(title) || routineOperations.MatchString(duties)) {
		return Decision{Stage: StageJD, DropReason: "no_core_analytics_duties"}, true
	}
	if productOwnerWork.MatchString(duties) && strings.Contains(strings.ToLower(duties), "software") {
		return kept(StageJD, []string{"product_management"}, false), true
	}

	if enterpriseBuildWork.MatchString(duties) && (industrialContext.MatchString(title) || weakTitle.MatchString(title)) {
		return kept(StageJD, []string{"it_systems"}, false), true
	}
	if technicalInternTitle.MatchString(title) && (computerScienceResearch.MatchString(duties) || engineeringDuty.MatchString(duties)) {
		return kept(StageJD, []string{"software_general"}, false), true
	}
	if labResearch.MatchString(title) && mlWork.MatchString(duties) {
		return kept(StageJD, []string{"ai_ml"}, false), true
	}
	return Decision{}, false
}

func ownsShippedFeature(actions string) bool {
	return directFeature(ownFeature, actions) &&
		(directFeature(shipFeature, actions) || directFeature(buildAndShip, actions))
}

// The first capture contains the words between the verb and the feature.
// Building reports on a feature or owning analytics for it is indirect.
func directFeature(pattern *regexp.Regexp, actions string) bool {
	for _, match := range pattern.FindAllStringSubmatch(actions, -1) {
		if !indirectObject.MatchString(match[1]) {
			return true
		}
	}
	return false
}

func hasAnalyticsTool(text string) bool {
	for _, clause := range analyticsClauses.Split(text, -1) {
		if analyticsTool.MatchString(clause) && !analyticsOptionalTool.MatchString(clause) {
			return true
		}
	}
	return false
}
