package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Only a status field can say "Closed" by itself. In ordinary text the
// subject must be the vacancy or its applications, not a service or schedule.
var (
	jobStatus   = regexp.MustCompile(`(?im)(?:^[ \t]*(?:(?:this )?(?:role|position|job|vacancy|applications?)\s+(?:(?:is|are)\s+)?(?:now\s+)?|(?:[^\n·]*·\s*)?(?:full[ -]?time|part[ -]?time|internship)\s+)|\bapply on linkedin\s+position\s+)closed[.!]?[ \t]*(?:$|view job openings\b)|\bposition closed\s+view job openings\b`)
	statusClass = regexp.MustCompile(`(?i)(?:^|[ _-])(?:badge|status|jobstatus|closed)(?:$|[ _-])`)
)

func closedBadge(n *html.Node) bool {
	return (statusClass.MatchString(attr(n, "class")) || attr(n, "role") == "status" || n.Data == "button") && strings.EqualFold(visible(n), "closed")
}

// ClosedStatus checks the contents of one verified job description.
func ClosedStatus(text string) bool { return jobStatus.MatchString(text) }
