package jd

import (
	"strings"
	"testing"
)

func TestSplitRequirementsAndPreferred(t *testing.T) {
	in := `
About the company
We build tools.

What you'll do
Design APIs.

Requirements
5 years of Java.
Python and SQL.

Good to have
Kubernetes.

Perks
Health insurance.

Who can apply
2026 graduates.
`
	s := Split(in)
	if s.About == "" || s.Responsibilities == "" || s.Requirements == "" || s.Preferred == "" || s.Benefits == "" || s.Eligibility == "" {
		t.Fatalf("%+v", s)
	}
	if strings.Contains(s.Requirements, "Kubernetes") || !strings.Contains(s.Preferred, "Kubernetes") {
		t.Fatalf("req %q pref %q", s.Requirements, s.Preferred)
	}
	skill := s.SkillText()
	if !strings.Contains(skill, "Java") || !strings.Contains(skill, "Design APIs") || strings.Contains(skill, "Kubernetes") || strings.Contains(skill, "Health insurance") {
		t.Fatalf("skill text %q", skill)
	}
}

func TestNoHeadingsStayInOther(t *testing.T) {
	s := Split("Build services in Go and Java.\nShip them.")
	if s.Requirements != "" || s.Other == "" {
		t.Fatalf("%+v", s)
	}
	if s.SkillText() != s.Other {
		t.Fatalf("skill %q", s.SkillText())
	}
}

func TestHeadingOnTheSameLine(t *testing.T) {
	s := Split("Requirements: Java, Python, and Kubernetes")
	if !strings.Contains(s.Requirements, "Java") || !strings.Contains(s.Requirements, "Kubernetes") {
		t.Fatalf("req %q", s.Requirements)
	}
}

func TestHTMLRequirementsAreFound(t *testing.T) {
	in := `<div class="content-intro"><p>About the company</p><p>We build payments.</p></div><h3>Requirements</h3><ul><li>Java</li><li>Python</li><li>Kubernetes</li></ul>`
	s := Split(in)
	if !strings.Contains(s.Requirements, "Java") || strings.Contains(s.Requirements, "payments") {
		t.Fatalf("req %q about %q", s.Requirements, s.About)
	}
	if strings.Contains(s.SkillText(), "<") || !strings.Contains(s.SkillText(), "Kubernetes") {
		t.Fatalf("skill %q", s.SkillText())
	}
}

func TestPreferredDoesNotOverrideRequirements(t *testing.T) {
	s := Split("Requirements\nPython\n\nPreferred\nJava, Kubernetes, React, and SQL\n")
	skill := s.SkillText()
	if skill != "Python" {
		t.Fatalf("skill %q", skill)
	}
}

func TestEmptyWithAttachment(t *testing.T) {
	ok, url := EmptyWithAttachment("See attached JD", `<p><a href="https://cdn.example.com/roles/jd.pdf">JD</a></p>`)
	if !ok || url != "https://cdn.example.com/roles/jd.pdf" {
		t.Fatalf("ok=%v url=%q", ok, url)
	}
	long := "We need a backend engineer who has shipped Java services, written SQL, and run them on Kubernetes in production for several years."
	if ok, _ := EmptyWithAttachment(long, `<a href="https://cdn.example.com/jd.pdf">x</a>`); ok {
		t.Fatal("long text counted as empty")
	}
	if ok, _ := EmptyWithAttachment("A full description of the role with many words about building software for customers in India and mentoring the team.", ""); ok {
		t.Fatal("no attachment")
	}
}
