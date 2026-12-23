package parse

import "regexp"

// This ceiling applies to stated minima in every source, including months.
// It does not truncate an upper bound or invent a minimum for "up to".
const excludedMinimumYears = 25

var (
	relativeBefore   = regexp.MustCompile(`(?i)\brelevant experience\s*[:–-]?\s*$`)
	relativeAfter    = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:relevant|hands[- ]on)\b`)
	fieldDuration    = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:[\pL+#./-]+\s+){0,6}(?:experience\s+(?:in|with|using|building|developing)|administration|management|scripting|development|engineering|integration|testing|automation|design)\b`)
	teamHeading      = regexp.MustCompile(`(?i)^(?:meet (?:the |our )?|our |the )?(?:(?:founding|leadership|management|executive) team|founders?|mentors?|team bios?)\s*:?$`)
	teamEnd          = regexp.MustCompile(`(?i)^(?:what we are looking for|your (?:experience|profile)|who you are|about the role|role overview|job description|skills required|candidate profile|eligibility)\b`)
	claimSubject     = regexp.MustCompile(`(?i)\b(?:mentors?|co[- ]?founders?|cumulative|team members? (?:have|bring)|(?:has|have) spent the (?:last|past)|(?:company|firm|team|business|organization) (?:with|brings?|offers?)|(?:delivers?|provides?|builds?) [^,;]{1,50} with|(?:award|winner|ranked|recognized|recognised|voted|named))\b`)
	claimTail        = regexp.MustCompile(`(?i)^\s*(?:in a row|consecutively\b|of (?:\w+ ){0,5}(?:experience|expertise)[^.;]{0,90},\s*(?:we|our|the company|the team)\b)`)
	monthContext     = regexp.MustCompile(`(?i)^\s*['’]?\s*(?:of\s+)?(?:[\pL+#./-]+\s+){0,7}(?:experience|exp)\b`)
	experienceLabel  = regexp.MustCompile(`(?i)\bexperience(?: level)?\s*[:–—-]?\s*$`)
	requiredList     = regexp.MustCompile(`(?im)^[ \t•●*-]*(?:(?:required|mandatory|basic|minimum|essential) (?:qualifications?|requirements|skills|experience|knowledge)\b|must[- ]haves?|requirements (?:and|&) preferred experience|what (?:you(?:['’]ll)? bring|we['’]re looking for)|(?:qualifications?|requirements)\b[ \t]*(?::|$)|required\b[ \t]*$)`)
	desiredList      = regexp.MustCompile(`(?i)^desired (?:experience|candidate profile|(?:skills|qualifications) (?:and|&) experience)\b`)
	amountPreferred  = regexp.MustCompile(`(?i)^[\s,:(\[]*(?:of\s+)?(?:(?:relevant|professional|work)\s+)?(?:experience\s+)?(?:(?:is|are|would be|strongly|highly)\s+)*(?:preferred|optional)\b`)
	bracketPreferred = regexp.MustCompile(`(?i)^\s*[(\[]\s*preferred\s*[])]`)
)

// A preference attached to a named technology or field does not qualify
// the preceding number. A labelled band remains an employer header even
// when the source adds "(preferred)" immediately after it.
func optionalAmount(before, after string, e Experience) bool {
	if experienceLabel.MatchString(before) && e.Min < e.Max && !e.MaxOnly && bracketPreferred.MatchString(after) {
		return false
	}
	return amountPreferred.MatchString(after) || otherOptional.MatchString(after)
}

var otherOptional = regexp.MustCompile(`(?i)^[^,;:]{0,110}\b(?:desired|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|a plus|not (?:required|necessary))\b`)

func nonApplicant(before, after string) bool {
	return claimSubject.MatchString(before) || claimTail.MatchString(after)
}
