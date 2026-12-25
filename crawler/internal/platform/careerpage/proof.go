package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var (
	role         = regexp.MustCompile(`(?i)\b(engineers?|developers?|programmers?|architects?|sdet|testers?|analysts?|scientists?|administrators?|devops|designers?|consultants?|interns?|internship|trainees?|lead|managers?|executives?|specialists?|associates?|officers?|accountants?|recruiters?|coordinators?|technicians?|writers?|editors?|head|director|counsel(l?or)?|representative|assistants?|supervisors?|operators?|full[- ]?stack|sre|sde|qa|sales rep|sdr)\b`)
	noise        = regexp.MustCompile(`(?i)^(hire|meet|how|why|what|about|our|become|learn|read|watch|download|contact|book|get|request|experience|working|develop|manage|ensure|build|create|ability|knowledge|minimum|you|we|as|the|for|to|and|is|are|in|looking|collaborate|join|apply|requirements?|responsibilities|qualifications|must|strong|should|your|developers upgrading)\b|\b(courses?|certifications?|training|case stud\w*|stor(y|ies)|testimonials?|webinars?|blogs?|services?|outsourcing|staffing|interview questions?|academy|documentation|portal|community|pricing|login|resources?|biography|profile|instructor|you will|must|should|years? of|for (developers|engineers))\b|[.!?]$`)
	prefix       = regexp.MustCompile(`(?i)^(\(?\d{1,2}[).]\s*|(job )?(position|role|title|post)\s*:\s*)`)
	suffix       = regexp.MustCompile(`(?i)\b(apply|view (role|details|job)|read more|learn more|know more|more details|full[- ]time|location:|experience:|\d+\+? years?)\b.*$`)
	duties       = regexp.MustCompile(`(?i)\b(responsibilit\w*|duties|requirements?|qualifications?|what you(.ll| will) (do|bring|need)|must[- ]have|skills? (required|needed)|required skills|key skills|job description|you will|we(.re| are) looking for|about the role|role description|your tasks)\b`)
	apply        = regexp.MustCompile(`(?i)\b(apply|send (us )?your (cv|resume)|submit (your )?(application|resume|cv)|upload (your )?(resume|cv)|share your (cv|resume))\b|\[email\]|[\w.+-]+@[\w.-]+\.\w+`)
	empty        = regexp.MustCompile(`(?i)\b(no (current(ly)? |available |open |active |job )*(jobs?|openings?|positions?|vacancies|roles|opportunities)\b|currently (have )?no openings|not (currently )?hiring)\b`)
	locationLine = regexp.MustCompile(`(?im)^\s*(?:(?:job|work|office) )?locations?\s*[:–-]\s*([^\n|;•]{2,95})`)
	city         = regexp.MustCompile(`(?i)\b(india|bengaluru|bangalore|hyderabad|chennai|pune|mumbai|gurgaon|gurugram|noida|new delhi|delhi|kolkata|ahmedabad|coimbatore|kochi|cochin|trivandrum|thiruvananthapuram|jaipur|indore|vadodara|mysore|mysuru|nagpur|bhubaneswar|visakhapatnam|vizag|chandigarh|mohali|surat|lucknow|calicut|kozhikode|thrissur|madurai|nashik|goa|vijayawada|remote|london|uk|usa|united states|canada|singapore|new york|toronto|berlin|australia|brazil|germany|dubai)\b`)
)

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func title(s string) string {
	s = clean(s)
	if len(s) > 220 {
		return ""
	}
	s = strings.Trim(prefix.ReplaceAllString(s, ""), " -–|•→>:*")
	s = strings.Trim(suffix.ReplaceAllString(s, ""), " -–|•→>:,(")
	if len(s) > 110 || len(strings.Fields(s)) > 13 || !role.MatchString(s) || noise.MatchString(s) {
		return ""
	}
	return s
}

func location(text string) string {
	if m := locationLine.FindStringSubmatch(text); m != nil {
		return clean(m[1])
	}
	return ""
}

func locate(p *platform.Posting, loc string) {
	if loc != "" {
		p.Locations = []platform.Location{{Text: loc}}
	}
}

func identify(p *platform.Posting) {
	if p.SourceJobID != "" {
		return
	}
	loc := ""
	if len(p.Locations) > 0 {
		loc = platform.JoinFields(p.Locations[0].Text, p.Locations[0].Country)
	}
	p.SourceJobID = digest(strings.ToLower(p.Title), strings.ToLower(loc))
}
