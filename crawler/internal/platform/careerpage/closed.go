package careerpage

import "regexp"

// A bare badge needs its own line or a job-type label. Keep sentence
// continuations (including hours of business) outside the status grammar.
var closedMark = regexp.MustCompile(`(?im)(?:^[ \t]*|\b(?:full[ -]?time|part[ -]?time|internship|contract)[ \t]+)` +
	`(?:(?:this )?(?:applications?|position|job|vacancy)[ \t]+(?:is |are )?)?closed[.!]?[ \t]*$|` +
	`\bposition closed\s+view job openings\b`)
