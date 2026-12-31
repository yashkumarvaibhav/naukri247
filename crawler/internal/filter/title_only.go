package filter

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

const MissingTitleReason = "technical_title_without_description"

var (
	gluedArea          = rx(`([a-z])(Machine Learning|Computer Vision|Software|Backend|Frontend|Android|Cloud|Database|Platform|Data Engineering)\b`)
	packageNames       = rx(`(?i)\b(?:manufacturing execution|transport(?:ation)? management|warehouse management) systems?\b`)
	identityManagement = rx(`(?i)\b(?:identity (?:and |& )?access|privileged access|identity) (?:management|mgmt)\b`)
	gradeSeparators    = strings.NewReplacer("_", " ", ",", " ", "-", " ", "–", " ", "—", " ", "/", " ", ":", " ")
	contractEnd        = rx(`(?i)(?:\s+\(?(?:sub ?contractor|offshore)\)?)+$`)
	technicalSpelling  = rx(`(?i)\b(?:tehnical|techincal|techinical|techncial|techanical|tecnical|techncal|techical|technial|techinal|tehcnical|technicle|technikal|techinacal|technichal)\b`)
	technoFunctional   = rx(`(?i)\btechno ?functional\b`)
	missingConflict    = rx(`(?i)\b(?:sub ?contractors?|business (?:analysts?|development)|project|program(?:me)?|delivery|management|sales(?:man|person|woman)?|writers?|training|trainer|content|recruit\w*|developer relations|rcm|medical|coder|coding|plants?|assembly|quality|maintenance|electrical|solar|fib(?:er|re)|tower|data entry|mis|production|operations?|mechanical|civil|manufacturing|industrial|construction|field service|support executive|functional|pharma\w*|hospital|healthcare|store|retail|crane|seaming|packaging|merchandis\w*|textiles?|installation|kitchen|doors?|kyc|document|security guard|process engineer|mobile service|shop|repair|physical security|dyeing|sourcing|formulation|regulatory|operator|supervisor)\b`)
	engineeringManager = rx(`(?i)\b(?:data|cloud(?: (?:(?:&|and) )?infra(?:structure)?)?|platform|software)(?: development)? (?:engg|engineering)\b`)
	managerGrade       = rx(`(?i)\bmanagers?\b`)
	technicalFunction  = rx(`(?i)\b(?:developers?|programmers?|(?:test)?engineers?|engr|admins?|administrators?|administration|architects?|testers?|dba|tech(?:nical)? (?:team )?(?:leads?|specialists?|consultants?)|technofunctional|associate technology l[1-9])\b`)
	productSecurity    = rx(`(?i)\bsecurity consultant\b`)
	technicalWord      = rx(`(?i)\btechnical(?:\s*\d+[a-z]?)?$`)
	engineeringDept    = rx(`(?i)^(?:(?:software|product|platform|technology) )?engineering$`)
	searchEngineer     = rx(`(?i)\b(?:sr\.?|senior|staff|principal) engineer (?:search|recommendations?|payments|distributed systems|developer experience|messaging|identity|observability|compute|storage|runtime|developer tools)\b`)
)

// A broader grade is usable only within its own family. In particular
// "analyst" is not a general software grade and "lead" cannot admit an ERP role.
func family(area, grade, sub string) titleRule {
	return titleRule{rx(`(?i)\b(?:(?:` + area + `) (?:` + grade + `)|(?:` + grade + `) (?:` + area + `))\b`), sub}
}

const languages = `java|java ?script|type ?script|python|php|golang|rust|kotlin|scala|ruby|swift|dart|dot[ .]?net|\.net|c\+\+|c#|sql`
const aiAreas = `gen(?:erative)? ?ai|ai(?: ?(?:& ?)?ml)?|ml|tinyml|machine learning|deep learning|computer vision|natural language processing|nlp`
const securityAreas = `iam|ciam|pam|soc|dfir|siem|identity (?:and |& )?access|identity governance|privileged access|password vaults?|(?:digital |cyber |computer |network )?forensics?|incident response|cyber ?(?:sec(?:urity)?|threat|defen[sc]e)|information security|infosec|appsec|cloud security|security incident response`
const dataAreas = `data ?base|data model(?:l?ing)?|data (?:engg|engineering|warehouse|warehousing)|dwh|etl|elt|fabric|informatica|databricks|snowflake`

var adjacentGrades = []titleRule{
	family(securityAreas, `(?:(?:sr\.?|senior|l[1-3]) )?(?:analyst|consultant|specialist|lead)|l[1-3]`, "security"),
	family(`windows|linux|network|database|cloud`, `l[1-3]`, "it_systems"),
	family(`go|c`, `developer|programmer|trainee|intern|fresher`, "software_general"),
	family(`software (?:development|engineering)`, `intern(?:ship)?|trainee|freshers?`, "software_general"),
	family(`design verification|silicon validation|hardware test`, `lead|specialist`, "hardware_general"),
	family(`hardware`, `(?:test|validation|verification|development) engineer`, "hardware_general"),
	{rx(`(?i)\bdata modell?er\b`), "data_engineering"},
	family(dataAreas, `lead|consultant|specialist|modell?er`, "data_engineering"),
	family(aiAreas, `research scientist|research engineer|scientist|lead`, "ai_ml"),
	family(`associate`, `software engineering`, "software_general"),
	{rx(`(?i)\bsoftware test(?:ing| ?engineer|er)\b`), "qa_test"},
	{rx(`(?i)(?:^|\s)(?:(?:software|` + languages + `) (?:intern(?:ship)?|trainee|freshers?)\b|(?:intern(?:ship)?|trainee|freshers?) (?:software|` + languages + `)(?:\s|$))`), "software_general"},
}

// Product shorthand can end in "Technical". Work areas below require a function.
var missingProducts = []titleRule{
	{rx(`(?i)\b(playwright|selenium|cypress|appium|j ?meter|test ?ng|test ?complete|pytest|junit|tosca|load ?runner|robot framework|web ?driver(?:io)?|soap ?ui|postman|rest assured|uft|qtp|katalon|ranorex|cucumber)\b`), "qa_test"},
	{rx(`(?i)\b(splunk|cyber ?ark|okta|sailpoint|crowdstrike|fortinet|palo alto networks|burp suite|wireshark|qradar|tenable|qualys|sentinelone|zscaler|netskope)\b`), "security"},
	{rx(`(?i)\b(databricks|snowflake|bigquery|hadoop|kafka|airflow|informatica|apache spark|(?:ms|microsoft) fabric|ssis|talend|datastage)\b`), "data_engineering"},
	{rx(`(?i)\b(aws|azure|gcp|google cloud|kubernetes|openshift|terraform|docker|ansible|jenkins|linux|unix|windows server|vmware|red hat)\b`), "devops_cloud"},
	{rx(`(?i)\b(autosar|rtos|freertos|embedded|firmware)\b`), "embedded_firmware"},
	{rx(`(?i)\b(otm|g ?tms|tms|wms|blue yonder|manhattan active|jda|temenos|t24|transact|finacle|flex ?cube|murex|calypso|finastra|bancs|avaloq|mes|apriso|delmia|opcenter|windchill|infor(?: ln| m3)?|epicor|ifs|erp|ebs|epm|odoo|netsuite|ramco|people ?soft|siebel|edi|b2b|esb|tibco|webmethods|sterling integrator|sap|abap|oracle|oic|boomi|mulesoft|biztalk|service ?now|salesforce|sfdc|pega|workday|dynamics 365|d365|teamcenter|endur|palantir foundry|jira|sharepoint|mq|websphere|power bi|tableau|jde|jd edwards)\b`), "software_general"},
	{rx(`(?i)\b(mariadb|dynamodb|couchbase|elasticsearch|postgres(?:ql)?|mysql|mongodb|sql server|pl sql|redis|cassandra|db2|react(?:\.?js)?|angular(?:\.?js)?|vue(?:\.?js)?|node\.? ?js|next\.?js|express\.?js|spring ?boot|django|flask|flutter|laravel|symfony|android|ios|asp\.?net|asp dot net|mern|mean stack|rails|xamarin|blazor)\b|(?:^|[^a-z0-9])(?:` + languages + `)(?:$|[^a-z0-9])`), "software_general"},
}

var missingLines = []titleRule{
	{rx(`(?i)\b(?:asic|vlsi|rfic|mixed ?signal|fpga|rtl|soc (?:design|verification|validation)|semiconductor|chip|silicon|design verification|hardware (?:test(?:ing)?|development|design|validation|verification))\b`), "hardware_general"},
	{rx(`(?i)\b(?:` + securityAreas + `)\b`), "security"},
	{rx(`(?i)\b(?:` + dataAreas + `|data modell?er)\b`), "data_engineering"},
	{rx(`(?i)\b(?:` + aiAreas + `)\b`), "ai_ml"},
	{rx(`(?i)\b(?:windows|network|systems and storage|active directory)\b`), "it_systems"},
	{rx(`(?i)\b(?:api|back ?end|front ?end|mobile|web|ui|software|platform engineering|app(?:lication)? development|enterprise app(?:lication)?s|service integration|microservices|full ?stack)\b`), "software_general"},
	{rx(`(?i)\b(?:cloud|observability platform)\b`), "devops_cloud"},
	{rx(`(?i)\btesting services\b`), "qa_test"},
	{rx(`(?i)\b(?:bi|business intelligence)\b`), "data_analytics"},
	{rx(`\b(?:CAN|LIN|SPI|I2C|UART)\b`), "embedded_firmware"},
}

func missingTitleRole(title, department string) string {
	title = strings.Join(strings.Fields(gradeSeparators.Replace(title)), " ")
	title = technicalSpelling.ReplaceAllString(contractEnd.ReplaceAllString(title, ""), "technical")
	title = gluedArea.ReplaceAllString(title, "${1} ${2}")
	title = packageNames.ReplaceAllString(title, "ERP")
	title = identityManagement.ReplaceAllString(title, "IAM")
	title = technoFunctional.ReplaceAllString(title, "technofunctional")
	if commercialTitle.MatchString(title) || missingConflict.MatchString(title) {
		return ""
	}
	manager := managerGrade.MatchString(title)
	if manager && !engineeringManager.MatchString(title) {
		return ""
	}
	if engineeringDept.MatchString(strings.TrimSpace(department)) && searchEngineer.MatchString(title) {
		return "software_general"
	}
	for _, pair := range adjacentGrades {
		if pair.re.MatchString(title) {
			return pair.sub
		}
	}
	function := technicalFunction.MatchString(title) || manager
	if function || technicalWord.MatchString(title) || productSecurity.MatchString(title) {
		for _, product := range missingProducts {
			if product.re.MatchString(title) {
				return product.sub
			}
		}
	}
	if function {
		for _, line := range missingLines {
			if line.re.MatchString(title) {
				return line.sub
			}
		}
	}
	return ""
}

var descriptionWords = rx(`[\pL\pM\pN]+`)

// Shared with the Worker job panel. Match whole phrases before title words.
//
//go:embed description_headings.json
var descriptionHeadings []byte

var headingWords = func() [][]string {
	var headings []string
	if err := json.Unmarshal(descriptionHeadings, &headings); err != nil {
		panic(err)
	}
	parts := make([][]string, len(headings))
	for i, heading := range headings {
		parts[i] = strings.Fields(heading)
	}
	return parts
}()

// EmptyDescription accepts only headings, placeholders and repeated title words.
func EmptyDescription(title, text string) bool {
	if text == "" {
		return true
	}
	words := descriptionWords.FindAllString(strings.ToLower(text), -1)
	titleWords := descriptionWords.FindAllString(strings.ToLower(title), -1)
nextWord:
	for len(words) > 0 {
		for _, parts := range headingWords {
			if len(words) >= len(parts) && slices.Equal(words[:len(parts)], parts) {
				words = words[len(parts):]
				continue nextWord
			}
		}
		if !slices.Contains(titleWords, words[0]) {
			return false
		}
		words = words[1:]
	}
	return true
}
