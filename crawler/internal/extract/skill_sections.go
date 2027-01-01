package extract

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
)

const (
	skillSecOther = iota
	skillFact
	skillSecIgnore
	skillSecResp
	skillSecReq
	skillSecPref
)

const maxDutySkills = 40

type skillLine struct {
	kind int
	text string
}

type skillHeadingRule struct {
	kind int
	re   *regexp.Regexp
}

// A spaced dash can separate a heading from a list. Keep internal hyphens
// in headings (Nice-to-have) and skill spellings intact.
var skillHeadingSeparator = regexp.MustCompile(`:|\s+[-–—]\s+`)
var skillLeadingMark = regexp.MustCompile(`^((?:\d+|[a-z])[\.\)])\s+`)

var skillHeadings = []skillHeadingRule{
	{skillSecPref, regexp.MustCompile(`(?i)^ideally,? you(?:'ll| will) have$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:required|the experience we need|what you(?:'ll| will)? (?:need (?:to (?:succeed|thrive|be successful|excel|bring|have|know|get started|do well)(?: (?:in|for|to))?|for)|bring (?:to|into))(?: (?:this|the|our|your))?(?: (?:role|team|position|job|table|organization|company))?)\??$`)},
	// Required headings that name "preferred" must match before preferred rules.
	{skillSecReq, regexp.MustCompile(`(?i)^(?:requirements|required qualifications|required skills)\s*(?:&|and|/)\s*preferred(?:\s+(?:qualifications|skills|experience|requirements))?$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^about you$`)},
	// Role-specific "about" headings belong to duties; company "about" headings are ignored.
	{skillSecResp, regexp.MustCompile(`(?i)^about\s+(?:the\s+|this\s+|your\s+)?(?:role|job|position|opportunity)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:about(?: us| (?:our |the )?(?:company|team|products?|business|organization))?|who we are|who are we\??|company overview|our story|meet the team|our mission|our purpose|our values|our philosophy|our core offerings|get to know us|we are proud of|but that's just the beginning|who thrives here|our products?|our (?:technology|platform|customers|solutions|services|portfolio)|company values|our core values|belonging at .+|.+ inclusion statement|commitment to diversity.*|equal (?:employment )?opportunity.*|come as you are)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:benefits|perks|our benefits|what we offer|what we can offer(?: you)?|why join(?: us| [a-z0-9.&-]+)?\??|why you'?ll love(?: it| working here)?|compensation(?: (?:and|&) benefits)?|what'?s in it for you|what you'?ll gain|what you'?ll get in return|beyond a competitive compensation package.*|what sets us apart|annual base salary.*|what can you expect from .*|what .+ can offer you|the employee experience)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:hiring process|interview process|recruitment process|selection process|the process|how we hire|ai use guidelines for interviews)$`)},
	{skillSecIgnore, regexp.MustCompile(`(?i)^(?:disclaimer|job disclaimer.*|(?:our |candidate )?(?:applicant|data|your) privacy(?: policy| notice| statement)?|privacy(?: policy| notice)?|(?:beware of )?recruitment (?:scams?|fraud)|scam alert|[a-z0-9&.-]+(?: [a-z0-9&.-]+){0,3} does not|a job at \S+|let'?s stay connected|stay connected|mail, hotmail and others)$`)},
	{skillFact, regexp.MustCompile(`(?i)^(?:company|company name|location|job id|date posted|job schedule|time type|employment type|employee type|job level|job family|job family group|remote|relocation eligible|travel|shift information|working conditions|profession \(job category\)|additional information)$`)},

	{skillSecPref, regexp.MustCompile(`(?i)^(?:additional responsibilities\s*(?:&|and)\s*preferred qualifications|(?:additional|optional)\s+(?:qualifications?|skills?)|skills desired)$`)},
	{skillSecPref, regexp.MustCompile(`(?i)^(?:(?:strongly )?preferred|nice[- ]to[- ]haves?|good[- ]to[- ]haves?|desirable|desired|bonus|plus|recommended|beneficial|optional|extra awesome|strong plus)(?:\s+(?:qualifications?|skills?|requirements?|experience|certifications?|attributes?|education(?:\s*(?:&|and)\s*experience)?|points?|characteristics?|candidate profile|competencies))?(?:\s*(?:&|and|/|,)\s*(?:qualifications?|skills?|requirements?|experience|certifications?|competencies))*$`)},
	{skillSecPref, regexp.MustCompile(`(?i)^(?:bonus points?(?: for)?|plus points?|(?:how|ways) to stand out(?: from the crowd)?|what will make you stand out(?: \(preferred qualifications\))?|what we would love|who you might be \(nice[- ]to[- ]haves?\)|an ideal candidate also has|(?:especially strong candidates may|it would be great if you|(?:the preferred - )?you might) also have)$`)},

	{skillSecReq, regexp.MustCompile(`(?i)^(?:your |core |key )?(?:technical |professional )?(?:strengths|proficiencies|skill set|know-how|competencies required)$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:must[- ]haves?|what we(?: are|'re) looking for in you|what you(?:'ll| will)? bring to the table|you are likely to succeed if you|competencies \(skills essential to the role\))$`)},

	{skillSecReq, regexp.MustCompile(`(?i)^(?:(?:required(?: technical)?|must[- ]have|key|technical|soft|cross-org|basic|minimum|essential|core|professional|functional|qualified|candidate|job|other)\s+)?(?:skills?|qualifications?|requirements?|competencies|competency|expertise|certifications?|knowledge|capabilities|training)(?:\s*(?:,|/|&|and)\s*(?:demonstrated\s+)?(?:skills?|qualifications?|requirements?|experience|competencies|expertise|certifications?|knowledge|capabilities|training))*(?:\s+(?:required|recommended|you(?:'ll| will)? need))?$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:(?:required|minimum|basic|key|essential|work|job)\s+)?experience(?:\s+(?:you(?:'ll| will) need|includes|required))?(?:\s*(?:&|and|/)\s*(?:skills?|qualifications?|requirements?|competencies|certifications?))*$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:education(?:\s*(?:&|and|/)\s*(?:experience|professional certifications?|other requirement))(?:\s+(?:required|recommended))?|educational?\s+qualifications?(?:\s*/\s*other requirement)?)$`)},
	{skillSecReq, regexp.MustCompile(`(?i)^(?:your\s+(?:qualifications?|experience(?:\s+includes)?|background)|you(?:'ll| will)\s+have|what\s+you(?:'ll| will)?\s+(?:need|bring(?:\s+in)?|have)(?:\s+to\s+(?:bring|succeed))?|what'?s\s+required|what\s+we(?:'re|\s+are)\s+looking\s+for(?:\s*\((?:required|qualifications|skills|must[- ]haves?)\))?|what\s+we\s+look\s+for|some\s+of\s+the\s+things\s+we\s+look\s+for|what\s+we\s+need\s+to\s+see|what\s+do\s+we\s+expect\s+from\s+you\??|who\s+you\s+are(?:\s*\((?:required|qualifications|skills|must[- ]haves?)\))?|all\s+about\s+you|you\s+have|you\s+are|(?:our\s+)?ideal\s+candidate|you\s+might\s+be\s+a\s+good\s+fit\s+if(?: you)?|what\s+makes\s+you\s+a\s+great\s+fit|the\s+essentials(?:\s*-\s*you\s+will\s+have)?|the\s+qualifications\s+you\s+need|for\s+this\s+position\s+the\s+following\s+skills\s+are\s+requested|programming|cloud\s+platforms|(?:ideal\s+)?tech(?:nical)?\s+stack)$`)},

	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:key|main|role|core|essential|job|your)\s+)?(?:responsibilities|duties)(?:\s*(?:&|and)\s*(?:responsibilities|duties))?$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:roles?\s*(?:&|and)\s*responsibilities|your role responsibilities and duties|responsibilities will include,? but are not limited to)$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:what\s+)?you(?:'ll| will)(?:\s+be)?\s+(?:do|doing|work on|working on|build|own|be responsible for)|what will you (?:do|build)\??|you(?:'ll| will)|in this role,?\s*you will|the work you(?:'ll| will) do)$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:(?:the|your)\s+)?(?:role|job|position)(?:\s+(?:description|overview|summary|and impact|expectations))?$|^description$|^overview$|^the opportunity$|^essential functions$|^accountabilities$`)},
	{skillSecResp, regexp.MustCompile(`(?i)^(?:your mission|(?:your\s+)?impact(?:\s*&\s*scope)?|scope and expected impact|how you(?:'ll| will) make an impact|the impact you bring(?: to [a-z0-9.&-]+)?|what success looks like(?:\s+in this role)?|technical leadership(?:\s*&\s*architecture)?|why join our engineering team\??)$`)},
}

var skillEligibilityHeading = regexp.MustCompile(`(?i)^(?:who can apply|who should apply|eligibility|eligibility criteria)$`)

// Keep original order for the duty cap. A heading applies to subsequent
// lines, whereas an optional cue in prose applies only to its clause.
func skillSections(text string) []skillLine {
	var lines []skillLine
	cur := skillSecOther
	for _, raw := range strings.Split(htmltext.Normalize(text), "\n") {
		line := strings.TrimSpace(raw)
		if jobtext.ApplicantInstruction(line) {
			continue
		}
		if kind, rest, ok := skillHeadingKind(line); ok {
			// A reviewed clause may itself look like a heading with
			// inline text. Do not strip its prefix or change section.
			if reviewedBoilerplate(line) {
				continue
			}
			if kind == skillFact {
				// Metadata ends on this line. Keep flattened prose in the
				// surrounding section, even when another label follows.
				if !strings.ContainsAny(rest, ":;.!?") && len(strings.Fields(rest)) <= 3 {
					continue
				}
				line = rest
			} else {
				cur, line = kind, rest
			}
		} else if cur == skillSecIgnore {
			body := strings.TrimLeft(line, " •*-–—>·●")
			switch {
			case restartsSkillSection(body) &&
				!excludedSkill.MatchString(body) && !isIgnoredSkillClause(body):
				cur = skillSecOther
			case unknownSkillHeading(line):
				// A short heading can itself name the skill, e.g. Windows Server.
				cur = skillSecOther
			}
		}
		if cur != skillSecIgnore && line != "" {
			lines = append(lines, skillLine{cur, line})
		}
	}
	return lines
}

// In flattened descriptions a short, unfamiliar label may precede the
// candidate cue. Only cross an ignored section on evidence of work or skill.
var (
	skillLeadIn  = regexp.MustCompile(`(?i)^(?:depth (?:on|in)|you can|responsible for|participate in|conduct|define|drive|apply|demonstrated|proficient on|go deep (?:in|on))\b`)
	skillListCue = regexp.MustCompile(`(?i)(?:^|[–—:]\s*|\s-\s+)(?:strong|solid|deep|advanced|expert|hands[- ]on|proven|good|excellent)\s+|\b(?:proficiency|fluency|expertise|knowledge|experience|skills?)\s*(?:[(:–—\[]| - )`)
)

func restartsSkillSection(body string) bool {
	if skillRestart.MatchString(body) || explicitRequiredSkill.MatchString(body) || skillLeadIn.MatchString(body) {
		return true
	}
	return !companySubheading.MatchString(body) && skillListCue.MatchString(body) &&
		len(coverageSkills.Extract(body)) > 0
}

// Require a heading shape for an unfamiliar section, and keep company
// subheadings inside the ignored block.
func unknownSkillHeading(line string) bool {
	words := strings.Fields(line)
	if len(words) == 0 || len(words) > 10 || companySubheading.MatchString(line) {
		return false
	}
	return strings.HasSuffix(line, ":") || (len(words) > 1 && titleHeading.MatchString(line))
}

func skillHeadingKind(line string) (int, string, bool) {
	s := strings.TrimSpace(line)
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsSymbol(r) || strings.ContainsRune("•*-–—>·●Ø", r)
	})
	s = strings.TrimSpace(skillLeadingMark.ReplaceAllString(s, ""))
	if s == "" {
		return 0, "", false
	}
	if kind, ok := matchSkillHeading(strings.TrimRightFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsSymbol(r) || strings.ContainsRune(":*-–—", r)
	})); ok {
		return kind, "", true
	}
	if sep := skillHeadingSeparator.FindStringIndex(s); sep != nil && sep[0] > 0 {
		head := strings.TrimSpace(s[:sep[0]])
		rest := strings.TrimSpace(s[sep[1]:])
		if kind, ok := matchSkillHeading(head); ok {
			return kind, rest, true
		}
	}
	return 0, "", false
}

var skillQuotes = strings.NewReplacer("’", "'", "‘", "'", "”", `"`, "“", `"`)

func normalizeHeadingText(s string) string {
	s = skillQuotes.Replace(s)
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
		return skillSecReq, true
	}
	for _, h := range skillHeadings {
		if h.re.MatchString(s) {
			return h.kind, true
		}
	}
	if companyNameHeading.MatchString(s) {
		return skillSecIgnore, true
	}
	return 0, false
}

var (
	companySubheading = regexp.MustCompile(`(?i)^(?:our|company|products?|services?|customers?|benefits?|perks?|culture|awards?|offices?|technologies|solutions|platform|health|life at|why|about)\b`)
	titleHeading      = regexp.MustCompile(`^\p{Lu}[\pL-]*(?: (?:\p{Lu}[\pL-]*|and|&|the|of|in|to))+$`)
	skillRestart      = regexp.MustCompile(`(?i)^(?:(?:you |candidates? |applicants? )?(?:must|should|need to)|you(?: will|['’]ll) (?:build|design|develop|implement|deploy|administer|maintain|use|manage|operate|work|be responsible)|(?:this|the) role requires|(?:(?:strong|good|solid|deep|proven|prior|hands-on|extensive|practical|working|excellent|demonstrated|technical) )*(?:experience|knowledge|understanding|expertise|proficien(?:t|cy)|familiarity|skilled|background) (?:in|with|of|using|working|building|developing)|\d+\+? years? (?:of|in|with)|build|design|develop|implement|deploy|administer|maintain|use|manage|operate)\b`)
	// Proper names are bounded. "About 3 years ..." and "Validate JSON
	// values" are prose even when they are short enough for headings.
	companyNameHeading      = regexp.MustCompile(`^(?:(?i:about) (?:[\pL&.-]+|\p{Lu}[\pL\d&.-]*(?: \p{Lu}[\pL\d&.-]*){1,4})|\p{Lu}[\pL\d&.-]* (?i:values))$`)
	skillEmployerIntro      = regexp.MustCompile(`(?i)^(?:at [^,.:]{2,50},? (?:we|our)\b|our (?:vision|mission|purpose) is\b|we (?:are (?:a|an|the) (?:global|leading|world|technology|multinational)|were founded|believe\b|unite\b|work with the world)|[^.!?:]{2,55} (?:is|are) (?:a|an|the) (?:global|leading|premier|world|trusted|frontier|full-service|enterprise software|development platform|pioneering|largest|industry-leading|agentic and advanced technology)\b)`)
	skillEmployerTransition = regexp.MustCompile(`(?i)^(?:if you thrive in a fast-moving|for more information,? visit|ready to turn bold ideas|join [^.!?]{2,55}[’']s mission|equal (?:employment )?opportunity|as an equal opportunity)`)
	skillCompanyPitch       = regexp.MustCompile(`(?i)\b(?:headquartered in|founded in \d{4}|fastest[- ]growing compan(?:y|ies)|empowers? (?:our )?(?:customers|clients|businesses|enterprises|teams)|unifies [^.]{5,80} so businesses)\b`)
	skillLegalFraud         = regexp.MustCompile(`(?i)\b(?:equal (?:employment )?opportunity|eeo\b|affirmative action|reasonable accommodations?|applicant privacy|privacy policy|privacy notice|personal information you submit|as part of your application|recruitment (?:scams?|fraud)|scam alert|bogus (?:job )?offers?|does not (?:charge|send job offers)|security deposit|free email services?|authenticity of an email|protected characteristic|us immigration and other legal requirements|create your candidate login|official careers page|for more information,? visit|learn (?:more )?about [^.]{2,50}(?:mission|here)|know more about [^.]{2,50} here)\b`)
	skillRoleSignals        = regexp.MustCompile(`(?i)\b(?:seeking|experience|proficient|knowledge|familiarity|expertise|build|design|develop|maintain|manage|administer|deploy|implement|you will|you['’]ll|this role|the role)\b`)
	teamBoundary            = regexp.MustCompile(`(?i)(?:^|\s)(?:for|in|on|across|using|within|through|alongside|to|via|by|with the help of|(?:microsoft|ms) teams)\b`)
	otherTeamRE             = regexp.MustCompile(`(?i)\b(?:partner(?:ing)?|collaborat(?:e|ing)|coordinat(?:e|ing)|liais(?:e|ing)|interfac(?:e|ing)|align(?:ing)?|work(?:ing)?(?:\s+closely)?)\s+with\s+[^.;\n]{1,65}?\bteams?\b`)
)

func isIgnoredSkillClause(clause string) bool {
	if reviewedBoilerplate(clause) {
		return true
	}
	clause = strings.TrimLeft(clause, " •*-–—>·●")
	if skillEmployerTransition.MatchString(clause) || skillLegalFraud.MatchString(clause) || employerCopy(clause) {
		return true
	}
	if (strings.Contains(clause, "™") || strings.Contains(clause, "®")) && !skillRoleSignals.MatchString(clause) {
		return true
	}
	return false
}

func stripOtherTeamSkills(clause string) string {
	// Stop at the end of the object of "with". In "with Kafka in agile
	// teams", Kafka belongs to the candidate, not the team name.
	return otherTeamRE.ReplaceAllStringFunc(clause, func(phrase string) string {
		if teamBoundary.MatchString(phrase) {
			return phrase
		}
		return " "
	})
}
