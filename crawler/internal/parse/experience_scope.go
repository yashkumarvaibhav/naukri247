package parse

import "regexp"

// This ceiling applies to stated minima in every source, including months.
// It does not truncate an upper bound or invent a minimum for "up to".
const excludedMinimumYears = 25

var (
	// Common ATS labels and list forms. A duration in parentheses needs
	// a skill-list heading, so a benefit or contract term is not enough.
	listedExperience    = regexp.MustCompile(`(?i)\bexperience\s+(?:of|in|with)\s*:\s*$`)
	listedAmount        = regexp.MustCompile(`(?i)^(.{2,72})\s*[(\[]\s*$`)
	listEnd             = regexp.MustCompile(`(?i)^(?:benefits|compensation|our offer|what we offer|about us|responsibilities|perks)\b`)
	graduateStart       = regexp.MustCompile(`(?i)\b(?:freshers?|(?:new|fresh|recent) (?:graduates?|grads?))\s*(?:[-–—~]|to)\s*$`)
	nextExperienceLabel = regexp.MustCompile(`(?i)\b(years?|yrs?)\.[ \t]+(experience[ \t]*:)`)
	unitAbbreviation    = regexp.MustCompile(`(?i)\b(years?|yrs?|ph\.d|b\.e|m\.e)\.([ \t]+)(of|with|and|in|experience|exp|using|as)\b`)
	postEducation       = regexp.MustCompile(`(?i)^\s+post[- ](?:graduation|qualification|degree)\b`)
	rolePurpose         = regexp.MustCompile(`(?i)^\s+to\s+(?:lead|build|develop|manage|drive|design|support|deliver|work)\b`)
	relativeBefore      = regexp.MustCompile(`(?i)\brelevant experience\s*[:–-]?\s*$`)
	relativeAfter       = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:recent|relevant|hands[- ]on)\b`)
	fieldDuration       = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:[\pL+#./-]+\s+){0,6}(?:experience\s+(?:in|with|using|building|developing)|administration|management|scripting|development|engineering|integration|testing|automation|design)\b`)
	teamHeading         = regexp.MustCompile(`(?i)^(?:meet (?:the |our )?|our |the )?(?:(?:founding|leadership|management|executive) team|founders?|mentors?|team bios?)\s*:?$`)
	teamEnd             = regexp.MustCompile(`(?i)^(?:what we are looking for|your (?:experience|profile)|who you are|about the role|role overview|job description|skills required|candidate profile|eligibility)\b`)
	claimSubject        = regexp.MustCompile(`(?i)\b(?:mentors?|co[- ]?founders?|cumulative|team members? (?:have|bring)|(?:has|have) spent the (?:last|past)|(?:company|firm|team|business|organization) (?:with|brings?|offers?)|(?:delivers?|provides?|builds?) [^,;]{1,50} with|(?:award|winner|ranked|recognized|recognised|voted|named))\b`)
	claimTail           = regexp.MustCompile(`(?i)^\s*(?:in a row|consecutively\b|of (?:\w+ ){0,5}(?:experience|expertise)[^.;]{0,90},\s*(?:we|our|the company|the team|[\d,]+\+?\s+(?:professionals|employees|clients|customers|partners|offices))\b)`)
	monthContext        = regexp.MustCompile(`(?i)^\s*['’]?\s*(?:of\s+)?(?:[\pL+#./-]+\s+){0,7}(?:experience|exp)\b`)
	experienceLabel     = regexp.MustCompile(`(?i)\bexperience(?: level)?\s*[:–—-]?\s*$`)
	requiredList        = regexp.MustCompile(`(?im)^[ \t•●*-]*(?:requirements (?:and|&) skills|qualifications (?:and|&) requirements|(?:required|mandatory|basic|minimum|essential) (?:qualifications?|requirements|skills|experience|knowledge)\b|must[- ]haves?|requirements (?:and|&) preferred experience|what (?:you(?:['’]ll)? bring|we['’]re looking for)|(?:qualifications?|requirements)\b[ \t]*(?::|$)|required\b[ \t]*$)`)
	desiredList         = regexp.MustCompile(`(?i)^desired (?:experience|candidate profile|(?:skills|qualifications) (?:and|&) experience)\b`)
	amountPreferred     = regexp.MustCompile(`(?i)^[\s,:(\[]*(?:of\s+)?(?:(?:relevant|professional|work|overall|total)\s+)?(?:experience\s+)?(?:(?:is|are|would be|strongly|highly)\s+)*(?:preferred|preferable|optional)\b`)
	bracketPreferred    = regexp.MustCompile(`(?i)^\s*[(\[]\s*preferred\s*[])]`)
)

// A preference attached to a named technology or field does not qualify
// the preceding number. A labelled band remains an employer header even
// when the source adds "(preferred)" immediately after it.
func optionalAmount(before, after string, e Experience) bool {
	if experienceLabel.MatchString(before) && e.Min < e.Max && !e.MaxOnly && bracketPreferred.MatchString(after) {
		return false
	}
	return preferredDuration.MatchString(after) || amountPreferred.MatchString(after) || otherOptional.MatchString(after)
}

var preferredDuration = regexp.MustCompile(`(?i)^\s+of\s+(?:[\pL-]+\s+){1,5}experience\s+(?:is\s+)?preferred\b`)
var courseDuration = regexp.MustCompile(`(?i)^\s+(?:of\s+)?(?:full[- ]time|undergraduate|postgraduate|graduate|college|university)\s+(?:course|study|education|degree)\b`)

var otherOptional = regexp.MustCompile(`(?i)^[^,;:]{0,110}\b(?:desired|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|a plus|not (?:required|necessary))\b`)

func nonApplicant(before, after string) bool {
	return courseDuration.MatchString(after) || companyClaim.MatchString(before) || claimSubject.MatchString(before) || claimTail.MatchString(after)
}

// These labels carry their own unit. Accept a bare value only when it
// fills the whole field, never a number embedded in the following prose.
var (
	levelBand           = regexp.MustCompile(`(?i)^experience level\s+\d{1,2}\s*[-–—]\s*\d{1,2}\s*(?:years?|yrs?)$`)
	shortLimit          = regexp.MustCompile(`(?i)^\s*(min|max)\.?\s+exp\.?\s*[:–-]?\s*$`)
	rangeLabel          = regexp.MustCompile(`(?i)\bmin(?:imum)?\s*[-–—/]\s*max(?:imum)?\s+experience\s*[:–-]?\s*$`)
	independentHeading  = regexp.MustCompile(`(?i)^(?:experience (?:criteria|(?:&|and) education)|qualifications? (?:&|and) (?:years of experience|requirements)|requirements (?:&|and) skills)\s*:?$`)
	fieldValue          = regexp.MustCompile(`(?i)^\d{1,2}(?:\s*\+|\s*(?:[-–—]|to)\s*\d{1,2})?(?:\s*(?:years?|yrs?))?$`)
	yearsField          = regexp.MustCompile(`(?i)^experience[ \t]*\(years?\)[ \t]*:?[ \t]*`)
	bareYears           = regexp.MustCompile(`(?i)^\d{1,2}(?:\s*\+|\s*(?:[-–—]|to)\s*\d{1,2})?$`)
	wrappedBand         = regexp.MustCompile(`(?i)(\b\d{1,2}[ \t]*(?:[-–—]|to)[ \t]*\d{1,2})[ \t]*\n[ \t]*(years?|yrs?)\b`)
	localPreference     = regexp.MustCompile(`(?i)^preferred (?:locations?|cities|city|tools?|technolog(?:y|ies))\b`)
	preferenceObject    = regexp.MustCompile(`(?i)^[ \t]*(?:in|with|for|using)\b`)
	applicantSubject    = regexp.MustCompile(`(?i)\b(?:candidates?|applicants?|you)\s+(?:(?:has|have|need|needs|with|bring|brings|must have|should have)\s+)?(?:over\s+)?$`)
	companyClaim        = regexp.MustCompile(`(?i)\bour\s*$|\b(?:(?:firm|organization|organisation|business|enterprise|team|company) (?:has|have|brings?|boasts?)|we (?:bring|have|offer|boast)|our (?:combined )?expertise (?:of|spans?))\b`)
	experienceCodeRange = regexp.MustCompile(`(?i)[a-z_][0-9]+\s*[-–—]\s*$`)
	gluedLabel          = regexp.MustCompile(`(?i)(\brequired|^experience)[0-9]{1,2}[-–—][0-9]{1,2}\s*(?:years?|yrs?)\b`)
)

var (
	priorRole        = regexp.MustCompile(`(?i)^\s*(?:of experience )?as (?:an? )?[\pL -]{2,50} or (?:a )?similar role\b`)
	levelArm         = regexp.MustCompile(`(?i)^\s*\((?:junior|senior)\)\s*(?:or\s*|of experience\b.*)?$`)
	graduateDiscount = regexp.MustCompile(`(?i)^\s*\(\d{1,2}\s+with (?:an? )?(?:advanced degree|master['’]?s|ph\.?d)\)`)
)

// Match from the digit following a complete label. Keep offsets into
// the original clause for evidence, even when the space is missing.
func durationMatches(clause string) [][]int {
	matches := experienceNumber.FindAllStringSubmatchIndex(clause, -1)
	for _, loc := range gluedLabel.FindAllStringSubmatchIndex(clause, -1) {
		start := loc[3]
		for i, m := range matches {
			if m[0] < start || m[0] >= loc[1] {
				continue
			}
			full := experienceNumber.FindStringSubmatchIndex(clause[start:])
			if full != nil && full[0] == 0 {
				for j, n := range full {
					if n >= 0 {
						full[j] += start
					}
				}
				matches[i] = full
			}
			break
		}
	}
	return matches
}
