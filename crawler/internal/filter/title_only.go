package filter

import "strings"

const MissingTitleReason = "technical_title_without_description"

// These signals are for a completed observation only. A list without detail
// must still request the description, even for an exact product match.
var (
	missingConflict   = rx(`(?i)\b(?:sub[ -]?contractors?|business[ -](?:analysts?|development)|project|program(?:me)?|delivery|managers?|management|sales(?:man|person|woman)?|writers?|training|trainer|content|recruit\w*|developer relations|rcm|medical|coder|coding|plants?|assembly|quality|maintenance|electrical|solar|fib(?:er|re)|tower|data[ -]entry|mis|production|operations?|mechanical|civil|manufacturing|industrial|construction|field service|support executive)\b`)
	technoFunctional  = rx(`(?i)\btechno[ -]?functional\b`)
	functionalOnly    = rx(`(?i)\bfunctional\b`)
	technicalFunction = rx(`(?i)\b(?:developers?|engineers?|admins?|administrators?|architects?|testers?|tech(?:nical)? (?:team )?(?:leads?|specialists?|consultants?)|associate technology l[1-9])\b`)
	technicalWord     = rx(`(?i)\btechnical(?:\s*[-:/]?\s*\d+[a-z]?)?\s*$`)
)

// Match technologies independently of job grades. Avoid ambiguous words
// such as Go, R, Spring and Spark on their own.
var missingProducts = []titleRule{
	{rx(`(?i)\b(playwright|selenium|cypress|appium|jmeter|testng|pytest|junit|tosca|loadrunner|robot framework|webdriverio)\b`), "qa_test"},
	{rx(`(?i)\b(splunk|cyberark|okta|sailpoint|crowdstrike|fortinet|palo alto networks|burp suite|wireshark|qradar|tenable|qualys|sentinelone|zscaler|netskope)\b`), "security"},
	{rx(`(?i)\b(databricks|snowflake|bigquery|hadoop|kafka|airflow|informatica|apache spark|(?:ms|microsoft) fabric)\b`), "data_engineering"},
	{rx(`(?i)\b(aws|azure|gcp|google cloud|kubernetes|openshift|terraform|docker|ansible|jenkins|linux|unix|windows server|vmware|red hat)\b`), "devops_cloud"},
	{rx(`(?i)\b(autosar|rtos|freertos|embedded|firmware)\b`), "embedded_firmware"},
	{rx(`(?i)\b(jde|jd edwards|sap|abap|oracle|oic|boomi|mulesoft|biztalk|service ?now|salesforce|sfdc|pega|workday|dynamics 365|d365|teamcenter|endur|palantir foundry|jira|sharepoint|mq|websphere|power bi|tableau|mariadb|dynamodb|couchbase|elasticsearch|postgres(?:ql)?|mysql|mongodb|sql server|pl/sql|redis|cassandra|db2|java|javascript|typescript|python|php|golang|rust|kotlin|scala|ruby|react(?:js)?|angular(?:js)?|vue(?:\.js)?|node\.?js|next\.?js|express\.?js|spring boot|django|flask|flutter|laravel|symfony|android|ios)\b|(?:^|[^a-z0-9])(?:\.net\b|c(?:\+\+|#)(?:$|[^a-z0-9]))`), "software_general"},
}

var missingLines = []titleRule{
	{rx(`(?i)\b(?:app(?:lication)? development|enterprise app(?:lication)?s|service integration|robotics software|software engineering)\b`), "software_general"},
	{rx(`(?i)\b(?:cloud(?: (?:& |and )?infra(?:structure)?)?|observability platform)\b`), "devops_cloud"},
	{rx(`(?i)\btesting services\b`), "qa_test"},
	{rx(`(?i)\bdata (?:engg|engineering)\b`), "data_engineering"},
	{rx(`(?i)\b(?:bi|business intelligence)\b`), "data_analytics"},
	{rx(`(?i)\b(?:gen(?:erative)? ai|ai|tinyml|machine learning)\b`), "ai_ml"},
	{rx(`(?i)\b(?:asic|vlsi|semiconductor|chip(?: design)?|hardware development)\b`), "hardware_general"},
}

func missingTitleRole(title string) string {
	title = strings.Join(strings.Fields(strings.ReplaceAll(title, "_", " ")), " ")
	if commercialTitle.MatchString(title) || missingConflict.MatchString(title) || functionalOnly.MatchString(technoFunctional.ReplaceAllString(title, "")) {
		return ""
	}
	function := technicalFunction.MatchString(title) || technoFunctional.MatchString(title)
	if function || technicalWord.MatchString(title) {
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
