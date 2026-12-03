package extract

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
)

var (
	fresherSeniorTitle = regexp.MustCompile(`(?i)\b(?:senior|sr|lead(?:er)?|staff|principal|managers?|directors?|architects?|head|chief|[aes]?vp|vice[ -]+president)\b`)
	graduateTitle      = regexp.MustCompile(`\b(?:graduate (?:[a-z0-9]+\s+){0,2}(?:engineer|developer|analyst|programmer)|new (?:college |university )?grad(?:uate)?s?)\b`)
	apprenticeTitle    = regexp.MustCompile(`\bapprentice(?:ship)?s?\b`)
	trainingAdminTitle = regexp.MustCompile(`\b(?:intern(?:ship)?s?|trainees?|apprentice(?:ship)?s?)\s+(?:(?:program(?:me)?|cohort)\s+)?(?:coordinat(?:or|ion)|recruiter|recruitment|trainer|supervisor|mentor)\b|\b(?:mentor|trainer|supervisor|recruiter|coordinator)\s+(?:for|of)\s+(?:junior|trainees?|interns?|entry[- ]level)\b`)

	candidateWord      = regexp.MustCompile(`(?i)\b(?:freshers?|(?:new|recent|fresh) (?:grads?|graduates?))\b`)
	entryRole          = regexp.MustCompile(`(?i)\bentry[ -]+level(?: (?:role|position|opportunity|job|candidates?))?\b`)
	invitesBefore      = regexp.MustCompile(`(?i)\b(?:open to|welcome(?:s)?|welcoming|encourag(?:e|es|ing)|accept(?:s|ing)?|recruiting|hiring|seeking|looking for|suitable for|you are (?:a )?|(?:the )?candidate is (?:a )?)\s*(?:(?:qualified|eligible|engineering)\s+)?$`)
	invitesAfter       = regexp.MustCompile(`(?i)^\s*(?:(?:are|will be|can be|may be)\s+)?(?:can apply|may apply|should apply|eligible|welcome|encouraged|considered)\b`)
	statedEntry        = regexp.MustCompile(`(?i)\b(?:this|the) (?:is an? |role is |position is )(?:an? )?entry[ -]+level\b|^\s*entry[ -]+level(?: (?:role|position|opportunity|job|candidates?))?\s*$`)
	statedTraining     = regexp.MustCompile(`(?i)\b(?:this is|(?:this|the) (?:role|position) is) (?:an? )?(?:(?:paid|unpaid|summer|winter|part-time|full-time) )?(internship|apprenticeship)\b|^\s*(internship|apprenticeship)(?:\s*[:–—-]\s*|\s*$)`)
	noExperience       = regexp.MustCompile(`(?i)\bno (?:prior |work |professional )?experience (?:is )?(?:required|needed|necessary)\b`)
	earlyCareerDenied  = regexp.MustCompile(`(?i)\b(?:experienced candidates only|no (?:freshers?|new grads?|recent graduates?)|not (?:an? )?(?:entry[ -]+level|internship|apprenticeship)(?: role| position)?|(?:freshers?|(?:new|recent|fresh) (?:grads?|graduates?))\s+(?:(?:are|will be)\s+)?(?:not (?:being )?(?:eligible|welcome|considered|accepted)|(?:cannot|can.t|must not|should not) apply))\b`)
	incidentalTraining = regexp.MustCompile(`(?i)\b(?:mentor(?:s|ed|ing|ship)?|manag(?:e|es|ed|ing)|guid(?:e|es|ed|ing|ance)|train(?:s|ed|ing)?|coach(?:es|ed|ing)?|supervis(?:e|es|ed|ing)|working with|work with|collaborat(?:e|ing) with)\b`)
	batchHeading       = regexp.MustCompile(`(?i)^\s*(?:eligible (?:batches|batch|graduation years?)|graduation (?:years?|batches)|class of 20\d{2}\s*$|batch of 20\d{2}\s*$|(?:candidates from )?20\d{2}(?:\s*/\s*20\d{2})?\s+(?:batches|batch|graduates|passing out)\s*$)`)
	batchInvitation    = regexp.MustCompile(`(?i)\b(?:can apply|may apply|are eligible|will be considered|open to|welcome(?:s)?|eligible|only)\b`)
)

// HasSeniorTitle is shared by the badge veto and the dry-run diagnostics.
func HasSeniorTitle(title string) bool {
	return fresherSeniorTitle.MatchString(title)
}

func fresherEvidence(title, eligibility string, exp parse.Experience) *strFact {
	if HasSeniorTitle(title) || exp.Conflict || exp.HasTwoYearMinimum || earlyCareerDenied.MatchString(eligibility) {
		return nil
	}
	title = strings.ToLower(title)
	if !trainingAdminTitle.MatchString(title) {
		switch {
		case internTitle.MatchString(title):
			return fresherFact("internship", "title")
		case apprenticeTitle.MatchString(title):
			return fresherFact("apprenticeship", "title")
		}
	}
	for _, raw := range skillClauses.Split(eligibility, -1) {
		clause := strings.Trim(raw, " \t\r\n.*•·▪-–—:;")
		if reason := eligibilityReason(clause); reason != "" {
			return fresherFact(reason, "rules")
		}
	}
	if months, stated := exp.MinimumMonths(); stated && months <= 12 {
		return fresherFact("low_experience_minimum", "rules")
	}
	if !trainingAdminTitle.MatchString(title) &&
		(juniorTitle.MatchString(title) || entryWords.MatchString(title) || graduateTitle.MatchString(title)) {
		return fresherFact("early_career_title", "title")
	}
	return nil
}

func fresherFact(reason, source string) *strFact {
	return &strFact{Value: reason, Source: source, Confidence: "high"}
}

func eligibilityReason(clause string) string {
	if clause == "" {
		return ""
	}
	if m := statedTraining.FindStringSubmatch(clause); m != nil {
		return strings.ToLower(m[1] + m[2])
	}
	switch {
	case noExperience.MatchString(clause):
		return "no_experience_required"
	case invitesCandidates(clause, candidateWord):
		if strings.Contains(strings.ToLower(candidateWord.FindString(clause)), "fresher") {
			return "freshers_can_apply"
		}
		return "graduate_eligibility"
	case statedEntry.MatchString(clause) || invitesCandidates(clause, entryRole):
		return "entry_level_eligibility"
	case (batchHeading.MatchString(clause) || batchInvitation.MatchString(clause) && !incidentalTraining.MatchString(clause)) && len(batchYears(clause)) > 0:
		return "eligible_batch"
	}
	return ""
}

func invitesCandidates(clause string, words *regexp.Regexp) bool {
	for _, loc := range words.FindAllStringIndex(clause, -1) {
		before, after := clause[:loc[0]], clause[loc[1]:]
		if invitesBefore.MatchString(before) ||
			(strings.TrimSpace(before) == "" && strings.TrimSpace(after) == "") ||
			invitesAfter.MatchString(after) && !incidentalTraining.MatchString(before) {
			return true
		}
	}
	return false
}
