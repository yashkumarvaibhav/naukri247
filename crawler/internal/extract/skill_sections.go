package extract

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
)

const (
	skillSecOther = iota
	skillSecIgnore
	skillSecResp
	skillSecReq
	skillSecPref
)

const maxDutySkills = 40

type skillSectionSet struct {
	responsibilities string
	requirements     string
	preferred        string
	eligibility      string
	other            string
}

type skillHeadingRule struct {
	kind int
	re   *regexp.Regexp
}

var skillLeadingMark = regexp.MustCompile(`^((?:\d+|[a-z])[\.\)])\s+`)

var skillHeadings = []skillHeadingRule{
	// Required headings that name "preferred" must match before preferred rules.
	{skillSecReq, regexp.MustCompile(`(?i)^(?:requirements|required qualifications|required skills)\s*(?:&|and|/)\s*preferred(?:\s+(?:qualifications|skills|experience|requirements))?$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^about you$`)},
	// Role-specific "about" headings belong to duties; company "about" headings are ignored.
	{skillSecResp, regexp.MustCompile(`(?i)^about\s+(?:the\s+|this\s+|your\s+)?(?:role|job|position|opportunity)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:about\b.*|who we are|who are we\??|company overview|our story|meet the team|our mission|our purpose|our values|our philosophy|our core offerings|get to know us|we are proud of|but that's just the beginning|who thrives here|[a-z0-9& .-]+ values|belonging at .+|.+ inclusion statement|commitment to diversity.*|equal (?:employment )?opportunity.*|come as you are)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:benefits|perks|our benefits|what we offer|what we can offer(?: you)?|why join(?: us| [a-z0-9.&-]+)?|why you'?ll love(?: it| working here)?|compensation(?: (?:and|&) benefits)?|what'?s in it for you|what you'?ll gain|what you'?ll get in return|beyond a competitive compensation package.*|what sets us apart|annual base salary.*|what can you expect from .*|what .+ can offer you|the \S+ experience)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:hiring process|interview process|recruitment process|selection process|the process|how we hire|ai use guidelines for interviews)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:disclaimer|job disclaimer.*|.*(?:applicant|data|your) privacy.*|privacy(?: policy| notice)?|.*recruitment scams?.*|.*scam alert.*|.+ does not|a job at \S+|let'?s stay connected|stay connected|mail, hotmail and others)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:company|company name|location|job id|date posted|job schedule|time type|employment type|employee type|job level|job family|job family group|remote|relocation eligible|travel|shift information|working conditions|profession \(job category\)|additional information)$`)},

	{skillSecPref, regexp.MustCompile(`(?i)^(?:additional responsibilities\s*(?:&|and)\s*preferred qualifications|(?:additional|optional)\s+(?:qualifications?|skills?)|skills desired)$`)},
	{skillSecPref, regexp.MustCompile(`(?i)^(?:preferred|nice[- ]to[- ]haves?|good[- ]to[- ]haves?|desirable|desired|bonus|plus|recommended|beneficial|optional|extra awesome|strong plus)(?:\s+(?:qualifications?|skills?|requirements?|experience|certifications?|attributes?|education(?:\s*(?:&|and)\s*experience)?|points?|characteristics?|candidate profile|competencies))?(?:\s*(?:&|and|/|,)\s*(?:qualifications?|skills?|requirements?|experience|certifications?|competencies))*$`)},
	{skillSecPref, regexp.MustCompile(`(?i)(?:nice[- ]to[- ]haves?|good[- ]to[- ]haves?|bonus points?(?: for)?|plus points?|strong plus|extra awesome|(?:how|ways) to stand out(?: from the crowd)?|what will make you stand out.*|also has|also have|\bpreferred\b)`)},

	{skillSecReq, regexp.MustCompile(`(?i)^(?:(?:required|must[- ]have|key|technical|basic|minimum|essential|core|professional|functional|qualified|candidate|job|other)\s+)?(?:skills?|qualifications?|requirements?|competencies|competency|expertise|certifications?|knowledge|capabilities|training)(?:\s*(?:,|/|&|and)\s*(?:demonstrated\s+)?(?:skills?|qualifications?|requirements?|experience|competencies|expertise|certifications?|knowledge|capabilities|training))*(?:\s+(?:required|recommended|you(?:'ll| will)? need))?$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:(?:required|minimum|basic|key|essential|work|job)\s+)?experience(?:\s+(?:you(?:'ll| will) need|includes|required))?(?:\s*(?:&|and|/)\s*(?:skills?|qualifications?|requirements?|competencies|certifications?))*$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:education(?:\s*(?:&|and|/)\s*(?:experience|professional certifications?|other requirement))(?:\s+(?:required|recommended))?|educational?\s+qualifications?(?:\s*/\s*other requirement)?)$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:your\s+(?:qualifications?|experience(?:\s+includes)?|background)|(?:ideally,?\s*)?you(?:'ll| will)\s+have|what\s+you(?:'ll| will)?\s+(?:need|bring(?:\s+in)?|have)(?:\s+to\s+(?:bring|succeed))?|what'?s\s+required|what\s+we(?:'re|\s+are)\s+looking\s+for(?:\s*\([^)]+\))?|what\s+we\s+look\s+for|some\s+of\s+the\s+things\s+we\s+look\s+for|what\s+we\s+need\s+to\s+see|what\s+do\s+we\s+expect\s+from\s+you\??|who\s+you\s+are(?:\s*\([^)]+\))?|all\s+about\s+you|you\s+have|you\s+are|(?:our\s+)?ideal\s+candidate|you\s+might\s+be\s+a\s+good\s+fit\s+if|what\s+makes\s+you\s+a\s+great\s+fit|the\s+essentials(?:\s*-\s*you\s+will\s+have)?|the\s+qualifications\s+you\s+need|for\s+this\s+position\s+the\s+following\s+skills\s+are\s+requested|programming|ai/ml|cloud\s*&\s*mlops|generative\s+ai|cloud\s+platforms|(?:ideal\s+)?tech(?:nical)?\s+stack)$`)},

	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:key|main|role|core|essential|job|your)\s+)?(?:responsibilities|duties)(?:\s*(?:&|and)\s*(?:responsibilities|duties))?$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:roles?\s*(?:&|and)\s*responsibilities|your role responsibilities and duties|responsibilities will include,? but are not limited to)$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:what\s+)?you(?:'ll| will)(?:\s+be)?\s+(?:do|doing|work on|working on|build|own|be responsible for)|what will you (?:do|build)\??|you(?:'ll| will)|in this role,?\s*you will|the work you(?:'ll| will) do)$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:the|your)\s+)?(?:role|job|position)(?:\s+(?:description|overview|summary|and impact|expectations))?$|^description$|^overview$|^the opportunity$|^essential functions$|^accountabilities$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:your\s+)?impact(?:\s*&\s*scope)?|scope and expected impact|how you(?:'ll| will) make an impact|the impact you bring.*|what success looks like(?:\s+in this role)?|technical leadership(?:\s*&\s*architecture)?|why join our engineering team.*)$`)},
}

var skillEligibilityHeading = regexp.MustCompile(`(?i)^(?:who can apply|who should apply|eligibility|eligibility criteria)$`)

func skillSections(text string) skillSectionSet {
	text = htmltext.Normalize(text)
	cur := skillSecOther
	var resp, req, pref, elig, other []string
	appendLine := func(kind int, line string) {
		switch kind {
		case skillSecResp:
			resp = append(resp, line)
		case skillSecReq:
			req = append(req, line)
		case skillSecPref:
			pref = append(pref, line)
		case skillSecOther:
			if cur == skillSecOther {
				other = append(other, line)
			}
		case -1:
			elig = append(elig, line)
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if kind, rest, ok := skillHeadingKind(line); ok {
			cur = kind
			if strings.TrimSpace(rest) != "" {
				appendLine(cur, rest)
			}
			continue
		}
		appendLine(cur, line)
	}
	return skillSectionSet{
		responsibilities: joinSkillLines(resp),
		requirements:     joinSkillLines(req),
		preferred:        joinSkillLines(pref),
		eligibility:      joinSkillLines(elig),
		other:            joinSkillLines(other),
	}
}

func skillHeadingKind(line string) (int, string, bool) {
	s := strings.TrimSpace(line)
	s = strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsSymbol(r) || strings.ContainsRune("•*-–—>·●Ø", r)
	})
	s = strings.TrimSpace(skillLeadingMark.ReplaceAllString(s, ""))
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", false
	}
	if kind, ok := matchSkillHeading(strings.TrimRight(s, ":")); ok {
		return kind, "", true
	}
	if i := strings.IndexAny(s, ":"); i > 0 {
		head := strings.TrimSpace(strings.TrimRight(s[:i], " "))
		rest := strings.TrimSpace(s[i+1:])
		if kind, ok := matchSkillHeading(head); ok {
			return kind, rest, true
		}
	}
	return 0, "", false
}

func normalizeHeadingText(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'", "”", `"`, "“", `"`).Replace(s)
	fields := strings.Fields(s)
	for i, f := range fields {
		fields[i] = strings.Trim(f, `'"`)
	}
	return strings.TrimSpace(strings.Join(fields, " "))
}

func matchSkillHeading(s string) (int, bool) {
	s = normalizeHeadingText(s)
	if s == "" || len([]rune(s)) > 90 || len(strings.Fields(s)) > 10 {
		return 0, false
	}
	if skillEligibilityHeading.MatchString(s) {
		return -1, true
	}
	for _, h := range skillHeadings {
		if h.re.MatchString(s) {
			return h.kind, true
		}
	}
	return 0, false
}

func joinSkillLines(lines []string) string {
	var kept []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

var (
	skillEmployerIntro      = regexp.MustCompile(`(?i)^(?:about [^:]{2,55}:|at [^,.:]{2,50},? (?:we|our)\b|our (?:vision|mission|purpose) is\b|we (?:are (?:a|an|the) (?:global|leading|world|technology|multinational)|were founded|believe\b|unite\b|work with the world)|[^.!?:]{2,55} (?:is|are) (?:a|an|the) (?:global|leading|premier|world|trusted|frontier|full-service|enterprise software|development platform|pioneering|largest|industry-leading|agentic and advanced technology)\b)`)
	skillEmployerTransition = regexp.MustCompile(`(?i)^(?:if you thrive in a fast-moving|for more information,? visit|ready to turn bold ideas|join [^.!?]{2,55}[’']s mission|equal (?:employment )?opportunity|as an equal opportunity)`)
	skillCompanyPitch       = regexp.MustCompile(`(?i)\b(?:headquartered in|founded in \d{4}|fastest[- ]growing compan(?:y|ies)|empowers? (?:our )?(?:customers|clients|businesses|enterprises|teams)|unifies [^.]{5,80} so businesses)\b`)
	skillLegalFraud         = regexp.MustCompile(`(?i)\b(?:equal (?:employment )?opportunity|eeo\b|affirmative action|reasonable accommodations?|applicant privacy|privacy policy|privacy notice|personal information you submit|as part of your application|recruitment scams?|scam alert|bogus (?:job )?offers?|does not (?:charge|send job offers)|security deposit|free email services?|authenticity of an email|protected characteristic|us immigration and other legal requirements|create your candidate login|official careers page|for more information,? visit|learn (?:more )?about [^.]{2,50}(?:mission|here)|know more about [^.]{2,50} here)\b`)
	skillRoleSignals        = regexp.MustCompile(`(?i)\b(?:seeking|experience|proficient|knowledge|familiarity|expertise|build|design|develop|maintain|manage|administer|deploy|implement|you will|you['’]ll|this role|the role)\b`)
	otherTeamRE             = regexp.MustCompile(`(?i)\b(?:partner(?:ing)?|collaborat(?:e|ing)|coordinat(?:e|ing)|liais(?:e|ing)|interfac(?:e|ing)|align(?:ing)?|work(?:ing)?(?:\s+closely)?)\s+with\s+[^.;\n]{1,65}?\bteams?\b`)
)

func isIgnoredSkillClause(clause string) bool {
	if skillEmployerIntro.MatchString(clause) || skillEmployerTransition.MatchString(clause) ||
		skillCompanyPitch.MatchString(clause) || skillLegalFraud.MatchString(clause) {
		return true
	}
	if (strings.Contains(clause, "™") || strings.Contains(clause, "®")) && !skillRoleSignals.MatchString(clause) {
		return true
	}
	return false
}

func stripOtherTeamSkills(clause string) string {
	return otherTeamRE.ReplaceAllString(clause, " ")
}
