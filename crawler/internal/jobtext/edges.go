package jobtext

import (
	"regexp"
	"strings"
)

// Constraints remain verbatim even when the surrounding form goes.
var constraint = regexp.MustCompile(
	`^(?:(?:upload|attach)(?: your)? (?:cv|resume|résumé)|resume|cv|portfolio(?: summary)?|cover (?:letter|note)|list of your skills & experience) *\(.+\)|` +
		`^(?:please upload (?:your )?(?:cv|resume)|(?:accepted|allowed) (?:file )?type(?:s|\(s\))|max(?:imum)?\.? file size|file size|pdf, docx|click to upload or drag & drop)(?:[: ]|$)|` +
		`^(?:upload|attach) .*(?: / |allowed type|accepted file|\(\.|\bmax(?:imum)?\b)|` +
		`^(?:select a document|you (?:may|can) (?:upload|attach) .+)$|^[0-9]+(?:\.[0-9]+)? *(?:kb|mb|gb)\b`)
var validation = regexp.MustCompile(`^(?:(?:this field|full name|name|email(?: address)?|phone(?: number)?|mobile(?: number)?|resume|cv) is required|please enter (?:a valid |your )?(?:email(?: address)?|phone(?: number)?|mobile(?: number)?|full name)|invalid (?:email(?: address)?|phone number)|please select a file)[.!]?$`)

func label(line string) string { return strings.ToLower(strings.Join(strings.Fields(line), " ")) }

// ApplicationLimit identifies a line to retain, never a reason to cut.
// The whole original line is kept, including an inline field and its terms.
func ApplicationLimit(line string) bool { return constraint.MatchString(label(line)) }

// Match whole controls only. Keep original bytes for the retained lines.
func edges(s string) string { return careerEdges(s, true) }

// AfterCareerCuts respects the storage detector's rejected forms. The
// standalone preview has its own form scanner for previously stored text.
func AfterCareerCuts(text string) string {
	s := duplicates(careerEdges(characters(text), false))
	if strings.TrimSpace(s) == "" {
		return text
	}
	return s
}

func careerEdges(s string, scanForms bool) string {
	lines := strings.Split(s, "\n")
	labels := make([]string, len(lines))
	for i, line := range lines {
		labels[i] = label(line)
	}
	first := 0
	for first < len(lines) && labels[first] == "" {
		first++
	}
	start := first
	if first+2 < len(labels) && labels[first] == "home" && labels[first+1] == "careers" && labels[first+2] == "view all jobs" {
		first += 2
	}
	for first < len(lines) {
		switch labels[first] {
		case "back to jobs", "skip to content", "skip to main content", "back to all jobs", "back to search", "view all jobs", "toggle main site navigation", "toggle search panel":
		case "home", "careers", "/ careers", "← all roles", "search", "close this search box.":
			if first == start {
				goto body
			}
		default:
			goto body
		}
		first++
		for first < len(lines) && labels[first] == "" {
			first++
		}
	}
body:
	end := previous(lines, len(lines)) + 1
	for end > first && (labels[end-1] == "back to jobs" || labels[end-1] == "back to all jobs" || labels[end-1] == "view all jobs") {
		end = previous(lines, end-1) + 1
	}
	for i := end - 1; i >= first; i-- {
		switch labels[i] {
		case "", "linkedin", "facebook", "twitter", "whatsapp", "copy link":
			continue
		case "share this job", "share this job:", "share job", "share on linkedin", "share on facebook", "back to all jobs", "view all jobs":
			end = previous(lines, i) + 1
		}
		break
	}
	if first >= end {
		return s
	}
	if first == start {
		first = 0
	}
	if end == previous(lines, len(lines))+1 {
		end = len(lines)
	}
	if !scanForms {
		return strings.Join(lines[first:end], "\n")
	}
	var kept []string
	from := first
	for i := first; i < end; i++ {
		if labels[i] == "" {
			continue
		}
		j := form(labels[:end], i, i <= start || i == first)
		if j == i {
			continue
		}
		formStart := i
		for i > from && labels[i-1] == "" {
			i--
		}
		kept = append(kept, lines[from:i]...)
		for k := formStart; k < j; k++ {
			if constraint.MatchString(labels[k]) {
				kept = append(kept, lines[k])
			}
		}
		from = j
		i = j - 1
	}
	if from == 0 && end == len(lines) {
		return s
	}
	kept = append(kept, lines[from:end]...)
	return strings.Join(kept, "\n")
}

// Require a name, email and an upload or submission control. Between
// retained sections require both submission and an explicit close.
func form(labels []string, i int, leading bool) int {
	name, email, upload, submit, closed := false, false, false, false, false
	j := i
	for ; j < len(labels) && j-i < 100; j++ {
		if labels[j] == "" {
			continue
		}
		field := strings.TrimSpace(strings.TrimSuffix(labels[j], "*"))
		field = strings.TrimSpace(strings.TrimSuffix(field, "(required)"))
		if (closed && field != "×") || (submit && field != "close" && field != "×" && field != "✕") {
			break
		}
		switch field {
		case "name", "full name", "your name", "first name":
			name = true
		case "full name* email address":
			name, email = true, true
		case "email", "email address", "your email":
			email = true
		case "position", "location", "contact number", "primary skill set", "years of experience",
			"consent", "a valid phone number is required.", "gender", "state in india", "qualification",
			"speaking languages", "male female", "mobile (0 to 9) only", "list of your skills & experience (min: 100 chars)",
			"phone", "phone number", "your phone number", "last name", "your message", "message",
			"enter your message", "linkedin profile", "linkedin / portfolio url", "bio", "cover note",
			"cover note (optional)", "tell us about yourself", "role", "department", "current location", "contact", "linkedin":
			if !name {
				return i
			}
		case "resume / cv", "resume", "cv", "upload cv", "upload resume", "upload your cv", "upload your resume", "attach your cv", "attach your resume", "attach cv", "attach resume", "upload cv/resume":
			upload = true
		case "choose file", "no file chosen", "no file selected", "browse", "browse files":
			if !upload {
				return i
			}
		case "submit", "submit application", "submit application →", "send", "send to us":
			submit = true
		case "close", "×", "✕":
			closed = true
		default:
			if name && validation.MatchString(field) {
				continue
			}
			if name && !strings.Contains(field, "@") && constraint.MatchString(field) {
				if strings.HasPrefix(field, "upload ") || strings.HasPrefix(field, "attach ") || strings.HasPrefix(field, "please upload ") {
					upload = true
				}
				continue
			}
			goto done
		}
	}
done:
	if name && email && (upload || submit) && (leading || j == len(labels) || submit && closed) {
		return j
	}
	return i
}
