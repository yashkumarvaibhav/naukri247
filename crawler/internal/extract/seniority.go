package extract

import (
	"regexp"
	"strings"
)

// titleSeniority reads a role-qualified seniority signal from the title.
// Lead generation, growth/sales/marketing/business lead, project or group
// leader, and generic "support staff" are not evidence. A full-time,
// contract, or part-time employment value suppresses the intern word so
// "Internship Program Manager" stays a manager.
func titleSeniority(title, jobType string) (string, bool) {
	title = strings.ToLower(title)
	skipIntern := jobType == "full-time" || jobType == "contract" || jobType == "part-time"
	switch {
	case !skipIntern && internTitle.MatchString(title):
		return "intern", true
	case directorTitle.MatchString(title):
		return "director+", true
	case principalTitle.MatchString(title):
		return "principal", true
	case managerTitle.MatchString(title):
		return "manager", true
	case staffLevel(title) || leadLevel(title):
		return "lead/staff", true
	case seniorTitle.MatchString(title):
		return "senior", true
	case entryTitle(title):
		return "entry", true
	case midTitle.MatchString(title) || secondLevel.MatchString(title):
		return "mid", true
	default:
		return "", false
	}
}

var (
	titleAlternatives = regexp.MustCompile(`(?i)\s*(?:/|\||\bor\b)\s*`)
	internTitle       = regexp.MustCompile(`\bintern(?:ship)?s?\b`)
	directorTitle     = regexp.MustCompile(`\b(?:director|vice[\s-]+president|vp|head of|chief|avp)\b`)
	principalTitle    = regexp.MustCompile(`\bprincipal\b`)
	managerTitle      = regexp.MustCompile(`\bmanagers?\b`)
	seniorTitle       = regexp.MustCompile(`(?:^|[^a-z0-9])(?:senior|sr\.?)(?:[^a-z0-9]|$)`)
	juniorTitle       = regexp.MustCompile(`(?:^|[^a-z0-9])(?:junior|jr\.?)(?:[^a-z0-9]|$)`)
	entryWords        = regexp.MustCompile(`\b(?:freshers?|trainees?|new\s+grads?|new\s+graduates?|entry[\s-]?level)\b`)
	associateRole     = regexp.MustCompile(`\bassociate\s+(?:[a-z0-9]+\s+){0,3}(?:engineers?|developers?|designers?|scientists?|programmers?)\b`)
	secondLevel       = regexp.MustCompile(`\b(?:sde|software (?:development )?engineer|software developer)[ -]+(?:ii|2)\b`)
	midTitle          = regexp.MustCompile(`\bmid[\s-]+level\b`)
	titleWord         = regexp.MustCompile(`[a-z0-9]+`)
	leadNoise         = regexp.MustCompile(`\blead[\s-]+gen(?:eration)?\b|\b(?:growth|sales|marketing|business)\s+leads?\b`)
	techLeadPhrase    = regexp.MustCompile(`\b(?:tech\.?|technical)(?:[\s-]+[a-z0-9]+){0,2}[\s-]+lead(?:ers?|s)?\b|\bteam[\s-]+lead(?:ers?|s)?\b`)
	mtsPhrase         = regexp.MustCompile(`\bmember of technical staff\b|\bmts\b`)
)

// roleNoun is a neighbouring word that makes "staff" or "lead" a level.
var roleNoun = map[string]bool{
	"engineer": true, "engineers": true,
	"developer": true, "developers": true,
	"designer": true, "designers": true,
	"architect": true, "architects": true,
	"scientist": true, "scientists": true,
	"programmer": true, "programmers": true,
	"analyst": true, "analysts": true,
	"consultant": true, "consultants": true,
	"researcher": true, "researchers": true,
	"sre": true, "devops": true,
	"software": true, "engineering": true,
	"qa": true, "verification": true,
}

// leadCue is the wider neighbourhood used only for lead/leader, including
// "Power Apps Lead" and "Technical Leader". It is not used for staff.
var leadCue = map[string]bool{
	"apps": true, "app": true, "automation": true,
	"system": true, "systems": true, "intelligence": true,
	"ai": true, "data": true, "cloud": true, "security": true,
	"platform": true, "silicon": true, "java": true, "python": true,
	"science": true, "research": true, "ml": true, "learning": true,
	"fullstack": true, "stack": true, "techno": true, "technical": true,
	"tech": true, "sap": true, "integrity": true,
}

// leadDenyPrev blocks a lead word whose previous token is one of these,
// unless a team/technical-lead phrase already matched.
var leadDenyPrev = map[string]bool{
	"project": true, "group": true, "growth": true, "sales": true,
	"marketing": true, "business": true, "generation": true, "gen": true,
}

func entryTitle(title string) bool {
	return juniorTitle.MatchString(title) || entryWords.MatchString(title) || associateRole.MatchString(title)
}

func tokens(title string) []string {
	return titleWord.FindAllString(title, -1)
}

func staffLevel(title string) bool {
	if mtsPhrase.MatchString(title) {
		return true
	}
	toks := tokens(title)
	for i, w := range toks {
		if w != "staff" {
			continue
		}
		if i > 0 && toks[i-1] == "support" {
			continue
		}
		if near(toks, i, 5, roleNoun) {
			return true
		}
	}
	return false
}

func leadLevel(title string) bool {
	cleaned := leadNoise.ReplaceAllString(title, " ")
	if techLeadPhrase.MatchString(cleaned) {
		return true
	}
	toks := tokens(cleaned)
	for i, w := range toks {
		if w != "lead" && w != "leader" && w != "leads" && w != "leaders" {
			continue
		}
		if i > 0 && leadDenyPrev[toks[i-1]] {
			continue
		}
		if near(toks, i, 5, roleNoun) || near(toks, i, 5, leadCue) {
			return true
		}
	}
	return false
}

func near(toks []string, i, dist int, set map[string]bool) bool {
	from := i - dist
	if from < 0 {
		from = 0
	}
	to := i + dist + 1
	if to > len(toks) {
		to = len(toks)
	}
	for j := from; j < to; j++ {
		if j == i {
			continue
		}
		if set[toks[j]] {
			return true
		}
	}
	return false
}

// A role-qualified second level and an explicitly junior or senior title
// can describe different jobs in a combined advertisement. Bare L-codes
// are employer-specific and never identify a cohort by themselves.
func conflictingTitle(title string) bool {
	title = strings.ToLower(title)
	rank, _ := titleSeniority(title, "unknown")
	advanced := rank == "senior" || rank == "lead/staff" || rank == "principal"
	if advanced && (entryTitle(title) || secondLevel.MatchString(title)) {
		return true
	}
	alternativeRank := ""
	for _, part := range titleAlternatives.Split(title, -1) {
		rank, ok := titleSeniority(part, "unknown")
		if part == "staff" || part == "lead" {
			rank, ok = "lead/staff", true
		}
		if !ok {
			continue
		}
		if alternativeRank != "" && rank != alternativeRank {
			return true
		}
		alternativeRank = rank
	}
	return false
}

// estimateCohort is the title group used for suggested-year calibration.
// VP, AVP, director, and head/chief are measured separately. Associate and
// Assistant Vice President are AVP. Senior and Executive Vice President are VP.
// A title that mixes executive grades, or mixes one of them with a different
// technical rank, stays out of every group. Display seniority is unchanged.
func estimateCohort(title, jobType string) (string, bool) {
	if mixedEstimateTitle(title) {
		return "", false
	}
	if cohort, ok := executiveCohort(title); ok {
		return cohort, true
	}
	return titleSeniority(title, jobType)
}

func executiveCohort(title string) (string, bool) {
	switch {
	case avpEstimate.MatchString(title):
		return "avp", true
	case vpEstimate.MatchString(title):
		return "vp", true
	case directorEstimate.MatchString(title):
		return "director", true
	case headEstimate.MatchString(title):
		return "head", true
	default:
		return "", false
	}
}

func mixedEstimateTitle(title string) bool {
	if mixedExecutiveGrades(title) {
		return true
	}
	if _, ok := executiveCohort(title); !ok {
		return false
	}
	if conflictingTitle(title) {
		return true
	}
	rest := executivePhrase.ReplaceAllString(title, " ")
	rank, ok := titleSeniority(rest, "unknown")
	return ok && (rank == "senior" || rank == "lead/staff" || rank == "principal" || rank == "manager" || rank == "director+")
}

// mixedExecutiveGrades catches VP / Director and AVP / VP. Both parts display
// as director+, so the display-rank comparison does not see the difference.
// Repeated labels of one grade, such as AVP / Assistant Vice President, stay together.
func mixedExecutiveGrades(title string) bool {
	grade := ""
	for _, part := range titleAlternatives.Split(title, -1) {
		cohort, ok := executiveCohort(part)
		if !ok {
			continue
		}
		if grade == "" {
			grade = cohort
			continue
		}
		if cohort != grade {
			return true
		}
	}
	return false
}

var (
	avpEstimate      = regexp.MustCompile(`(?i)\b(?:avp|(?:assistant|associate)[\s-]+vice[\s-]+president)\b`)
	vpEstimate       = regexp.MustCompile(`(?i)\b(?:[se]vp|vice[\s-]+president|\bvp\b)\b`)
	directorEstimate = regexp.MustCompile(`(?i)\bdirectors?\b`)
	headEstimate     = regexp.MustCompile(`(?i)\b(?:head\s+of|heads?\b|chief)\b`)
	executivePhrase  = regexp.MustCompile(`(?i)\b(?:(?:assistant|associate)[\s-]+vice[\s-]+president|avp|senior[\s-]+vice[\s-]+president|executive[\s-]+vice[\s-]+president|group[\s-]+vice[\s-]+president|[se]vp|vice[\s-]+president|vp|senior\s+director|directors?|head\s+of|heads?\b|chief)\b`)
)
