package jobtext

import "strings"

// Match whole controls only. Keep original bytes for the retained lines.
func edges(s string) string {
	lines := strings.Split(s, "\n")
	labels := make([]string, len(lines))
	for i, line := range lines {
		labels[i] = strings.ToLower(strings.Join(strings.Fields(line), " "))
	}
	first := 0
	for first < len(lines) && labels[first] == "" {
		first++
	}
	start := first
	for first < len(lines) {
		switch labels[first] {
		case "skip to content", "skip to main content", "back to all jobs", "back to search", "view all jobs", "toggle main site navigation", "toggle search panel":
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
		for i > from && labels[i-1] == "" {
			i--
		}
		kept = append(kept, lines[from:i]...)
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
		if closed && field != "×" {
			break
		}
		switch field {
		case "name", "full name", "your name", "first name":
			name = true
		case "full name* email address":
			name, email = true, true
		case "email", "email address", "your email":
			email = true
		case "phone", "phone number", "your phone number", "contact number", "last name", "your message", "message", "enter your message", "linkedin profile", "linkedin / portfolio url", "bio", "cover note", "cover note (optional)", "tell us about yourself", "role", "department", "current location", "contact", "linkedin":
			if !name {
				return i
			}
		case "upload cv", "upload your cv", "upload resume", "upload your resume", "attach resume", "upload cv/resume", "resume / cv", "upload resume (pdf only)", "attach your cv / resume / cover letter (.doc / .docx / .pdf / max 5mb)":
			upload = true
		case "submit", "submit application", "submit application →", "send", "send to us":
			submit = true
		case "close", "×", "✕":
			closed = true
		default:
			goto done
		}
	}
done:
	if name && email && (upload || submit) && (leading || j == len(labels) || submit && closed) {
		return j
	}
	return i
}
