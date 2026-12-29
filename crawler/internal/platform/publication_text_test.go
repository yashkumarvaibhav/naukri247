package platform

import (
	"testing"
	"time"
)

func TestExactPublicationText(t *testing.T) {
	defer publicationFailure(t)
	observed := time.Date(2025, 1, 1, 19, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ text, day string }{
		{"Posted on\n\n  2024-07-21", "2024-07-21"},
		{"Job Posting Date:\r\n \t\r\n: 21 July, 2024.", "2024-07-21"},
		{"📅 Date Posted\n– 21st Jul, 2024", "2024-07-21"},
		{"• Published on:\n21/Jul/2024,", "2024-07-21"},
		{"Posted - 21-July-2024.", "2024-07-21"},
		{"Posted: July 21st, 2024", "2024-07-21"},
		{"Published: 1st March, 2024", "2024-03-01"},
		{"Advertised on 2nd March 2024", "2024-03-02"},
		{"Posted on 3rd Mar 2024", "2024-03-03"},
		{"Posted: 11th March, 2024", "2024-03-11"},
		{"Posted: 12th March, 2024", "2024-03-12"},
		{"Posted: 13th March, 2024", "2024-03-13"},
		{"Publication Date: 29/February/2024", "2024-02-29"},
		{"Posted: Feb/29/2024", "2024-02-29"},
		{"Posted on 29-2-2024", "2024-02-29"},
		{"Job ID: JR-72 | Posted on: 21 July, 2024", "2024-07-21"},
		{"Job Ref: 7412 • Date Posted: 21/07/2024", "2024-07-21"},
		{"Requisition ID: R-32 — Published on\nJuly 21, 2024", "2024-07-21"},
	} {
		for _, text := range []string{tc.text, "Posted 3+ years ago\n" + tc.text, tc.text + "\nPublished yesterday"} {
			for _, now := range []time.Time{observed, {}} {
				p := Posting{Title: "Engineer", DescriptionPlain: text}
				f := p.ResolveDate(now)
				if f == nil || f.Date != tc.day || f.Source != "text.label" || f.Precision != "day" || f.Kind != "posted" || f.Approximate || f.ObservedAt != "" || p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != tc.day+"T00:00:00Z" {
					t.Errorf("%q: %+v, %v", text, f, p.PostedAt)
				}
			}
		}
	}
	p := Posting{Title: "Engineer | Published on 23rd May, 2024"}
	if f := p.ResolveDate(time.Time{}); f == nil || f.Source != "title.label" || f.Date != "2024-05-23" {
		t.Errorf("title: %+v", f)
	}
}

func TestPublicationTextBoundary(t *testing.T) {
	defer publicationFailure(t)
	for _, text := range []string{
		"Posted:\n2024", "Posted:\nJuly 2024", "Posted:\n21 July\n2024", "Posted:\nJuly 2024-07-21",
		"Posted:\nUpdated\n2024-07-21", "Posted:\nClosing Date: 2024-07-21", "Posted on\nJoining: 21 Jul, 2024",
		"Posted:\n2024-07-21 at another company", "Posted:\n21 July, 2024 | Apply by tomorrow",
		"Posted:\n2024-07-21T10:00:00Z", "Posted:\n2024-07-21-1", "Posted:\n21 July, 20245",
		"Related jobs\nPosted on:\n2024-07-21", "Posted on\nBackend Developer\n2024-07-21",
		"Posted: 11st March, 2024", "Posted: 12nd Mar 2024", "Posted: 13rd Mar 2024",
		"Published: 22th March, 2024", "Posted: July 21th, 2024", "Posted: 29/Feb/2023",
		"Posted: 02-03-2024", "Posted:\n2/3/2024", "Posted: 31-04-2024", "Posted: 01-01-1970",
		"Updated | Posted on 21 July, 2024", "Job ID: 42 Posted: 2024-07-21",
		"Job ID: 42 | Closing Date: 21-Jul-2024", "Job ID: 42 | Apply now | Posted: 2024-07-21",
		"Job ID: 42 | Posted: 2024-07-21 at another company", "2024 | Posted: 2024-07-21",
		"Posted yesterday", "Published 3+ months ago",
	} {
		p := Posting{DescriptionPlain: text}
		if f := p.ResolveDate(time.Time{}); f != nil || p.PostedAt != nil {
			t.Errorf("%q: %+v", text, f)
		}
	}
	for _, p := range []Posting{{SharedApply: true}, {ScopedDates: true}} {
		p.DescriptionPlain = "Posted:\n21 July, 2024"
		if f := p.ResolveDate(time.Time{}); f != nil {
			t.Errorf("unattributable description: %+v", f)
		}
	}
	var p Posting
	p.LabelledDates("Posted on:")
	p.LabelledDates("2024-07-21")
	p.LabelledDates("Other openings\nPosted on: 21 July, 2024")
	if p.PostedAt != nil {
		t.Fatal("crossed a job boundary", p.PostedAt)
	}
}

func TestScopedPublicationTextDays(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ body, want string }{
		{"<h1>Engineer</h1><p>Posted on</p><p>: 21st July, 2024.</p>", "2024-07-21"},
		{"<h1>Engineer</h1><p>Posted on\n\n21/Jul/2024</p>", "2024-07-21"},
		{"<h1>Engineer</h1><p>Posted on\n21st July,\n2024</p>", ""},
		{"<h1>Engineer</h1><p>Posted on</p><p hidden>21st July, 2024</p>", ""},
		{"<h1>Engineer</h1><p style='display:none'>Published: 21st July, 2024</p>", ""},
		{"<h1>Engineer</h1><p>Posted on</p><p class='closing-date'>21/Jul/2024</p>", ""},
		{"<h1>Other</h1><p>Published: 21st July, 2024</p>", ""},
		{"<h1>Engineer</h1><p>Posted on</p><h2>Data Scientist</h2><p>21/Jul/2024</p>", ""},
	} {
		p := Posting{Title: "Engineer"}
		p.DetailDates([]byte(tc.body))
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format(time.DateOnly)
		}
		if got != tc.want {
			t.Errorf("%s: %s", tc.body, got)
		}
	}
}
