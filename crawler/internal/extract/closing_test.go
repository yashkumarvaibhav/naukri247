package extract

import (
	"testing"
	"time"
)

func TestClosingDates(t *testing.T) {
	for text, want := range map[string]string{
		"Applications close on 15/11/26. Apply by 18/11/26":                     "2026-11-18",
		"Applications close on 05/06/26. Posted 14/02/2026":                     "",
		"Closing date: 05/06/26. Posted 14/02/26":                               "2026-06-05",
		"Closing date: 05/06/26. Posted 14/02/26. Also 02/14/26":                "",
		"Applications close 12/12/26":                                           "2026-12-12",
		"Office close 2026-12-01":                                               "",
		"Apply by 15-Nov-2026. New closing date: 18-Nov-":                       "",
		"Apply by 15-Nov-2026. New closing date: 18-Nov-2026":                   "2026-11-18",
		"Apply by 05/06/2026/27":                                                "",
		"Job fair closes on 30 November 2026":                                   "",
		"For this role, see another position: closing date 11/28/2026":          "",
		"Company-wide recruitment drive. Closing date for this role: 15 Nov 26": "2026-11-15",
		"All vacancies: applications close on 28/11/26":                         "",
		"Apply by 12th December 26 for all roles":                               "",
		"Closing date 11st Dec 26":                                              "",
		"Deadline for applications: December 1st, 26":                           "2026-12-01",
		"Applications close on: 11/28/2026":                                     "2026-11-28",
		"Closing Date 17-Nov-2026":                                              "2026-11-17",
		"Last Date to Apply : 9th June 26":                                      "2026-06-09",
		"Closing date: 28.11.2026":                                              "2026-11-28",
		"Apply before November 28, 2026":                                        "2026-11-28",
		"Application deadline: 21st/Dec/26":                                     "2026-12-21",
		"Apply by 28-11-26. Applications close 17 November 2026":                "2026-11-28",
		"Apply by 05/06/2026":                                                   "",
		"Posted 18/04/2026. Apply by 05/06/2026":                                "2026-06-05",
		"Apply by 05/06/2026. Start 06/18/2026":                                 "2026-05-06",
		"18/04/2026 and 06/18/2026. Apply by 05/06/2026":                        "",
		"18-04-2026. Apply by 05/06/2026":                                       "",
		"31/04/2026. Apply by 05/06/2026":                                       "",
		"Closing date 29 Feb 2026":                                              "",
		"Closing date 2026-11-310":                                              "",
		"Closing date 12/30/2099":                                               "",
		"Closing date 12 Nov 2026. Extended closing date: 05/06/2027":           "",
		"Job End Date 2027-05-31. Start date 2026-01-01. Posted 2026-01-01":     "",
		"Project closing date 17-Nov-2026":                                      "",
		"Event registration closes on 17 November 2026":                         "",
		"Financial year closing date: 31 March 2026":                            "",
		"Another job: Applications close on 11/28/2026":                         "",
		"Other positions\nClosing Date 17-Nov-2026":                             "",
		"Careers page: Apply by 28 November 2026":                               "",
		"Recruitment drive\nApplications close on: 11/28/2026":                  "",
		"Recruitment drive. For this position, apply by 28 November 2026":       "2026-11-28",
		"Closing date for project planning: 2026-11-28":                         "",
		"Apply by email. Posted 28 November 2026":                               "",
	} {
		r := Run(Input{Text: text})
		got := ""
		if r.ApplyBy != nil {
			got = r.ApplyBy.Format(time.DateOnly)
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestClosingBounds(t *testing.T) {
	posted := time.Date(2026, 11, 28, 19, 0, 0, 0, time.UTC)
	if Run(Input{PostedAt: &posted, Text: "Apply by 28 November 2026"}).ApplyBy != nil {
		t.Fatal("deadline before the IST posting day")
	}
	now := time.Date(2026, 12, 10, 20, 0, 0, 0, time.UTC)
	if closingDate("Apply by 2028-12-11", nil, now) == nil || closingDate("Apply by 2028-12-12", nil, now) != nil {
		t.Fatal("two calendar years from today in India")
	}
}

func TestClosingContextBoundaries(t *testing.T) {
	for text, want := range map[string]bool{
		"Joining date: 12 November 2026. Application deadline: Nov 16, 2026": true,
		"2025 batch eligible. Last date : Dec. 30, 2026":                     true,
		"Batch closing date: 16/11/2026":                                     false,
		"Joining deadline: 16/11/2026":                                       false,
		"Last date: 16/11/2026 for joining":                                  false,
	} {
		if got := closingDate(text, nil, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)); (got != nil) != want {
			t.Errorf("%s: %v", text, got)
		}
	}
}

func TestAssignmentEvidence(t *testing.T) {
	for text, want := range map[string]bool{
		"NO OTHER RESOURCE SHOULD BE ASSIGNED ON THIS PRF":            true,
		"This position is reserved for assignment PRF-123":            true,
		"This role is reserved for Riya Sen.":                         true,
		"This position is reserved for Indian Citizens":               false,
		"This position is reserved for Fresh Graduates":               false,
		"No other resource should be assigned on this support ticket": false,
	} {
		if ExplicitInternalOnly("", text) != want {
			t.Error(text)
		}
	}
}

func TestDocumentAndNoticeLabels(t *testing.T) {
	for label, want := range map[string]string{
		"Notice period closes on 18/11/2026":                                     "",
		"Passport valid through 18 Nov 2026":                                     "",
		"Passport valid through:\n18 Nov 2026":                                   "",
		"Work permit valid through 18 Nov 2026":                                  "",
		"Expected joining date: 20 Nov 2026 • Application deadline: 18 Nov 2026": "2026-11-18",
		"Application deadline: 18 Nov 2026 • Expected joining date: 20 Nov 2026": "2026-11-18",
	} {
		got := ""
		if day := closingDate(label, nil, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); day != nil {
			got = day.Format(time.DateOnly)
		}
		if got != want {
			t.Errorf("%q got %q want %q", label, got, want)
		}
	}
}
