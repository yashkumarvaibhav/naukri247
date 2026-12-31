package jobtext

import (
	"strings"
	"testing"
)

const duty = "Design resilient payment services with our engineering team and monitor deployments across regions."
const facts = "Bengaluru · 4–6 years · ₹20 LPA · C++ C# .NET Node.js CI/CD GenAI iOS 17.2\nApply by 12 May via jobs@example.org."

func TestStored(t *testing.T) {
	for _, tc := range []struct{ source, in, want string }{
		{"keka", "\uf0b7 Build\n  \uf0a7 Test\n\uf0d8 Ship\n\uf0fc Go\nA\ue12cB", "• Build\n  • Test\n• Ship\n• Go\nA B"},
		{"lever", "co\u00adop\u034f\u200b\ufeff\u2060", "co\u00adop"},
		{"lever", "teamâ\u0080\u0099s tools", "team’s tools"},
		{"oracle", duty + "\nOther duties\n" + duty, duty + "\nOther duties\n" + duty},
		{"successfactors", facts + "\n\nSkill Requirements\nnull\nOther Requirements\nNA", facts},
		{"successfactors", facts + "\nOther Requirements:", facts},
		{"careerpage", "Skip to main content\nHome\nCareers\n" + facts + "\nShare this job\nLinkedIn\nFacebook", facts},
		{"careerpage", facts + "\nFull Name *\nEmail *\nPhone *\nUpload Your Resume *\nSubmit", facts},
		{"careerpage", "Name\nEmail\nUpload CV\nSubmit\n" + facts, facts},
		{"careerpage", duty + "\nName\nEmail\nAttach Resume\nSubmit\nClose\n" + facts, duty + "\n" + facts},
	} {
		if got := Stored(tc.source, tc.in); got != tc.want || Stored(tc.source, got) != got {
			t.Errorf("%q => %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPreserve(t *testing.T) {
	for _, s := range []string{
		"👩🏽\u200d💻 👨\u200d👩\u200d👧\u200d👦 ❤️", "हिन्दी क्\u200dष فارسی می\u200cروم", "A\u009dB â\u0080 Ã ©", "a\u0301\u034f\u0300",
		"Bengaluru\nBengaluru", "Required\nPython\nPreferred\nPython", duty + "\n" + strings.ToLower(duty), duty + "\n" + strings.Replace(duty, "regions", "cities", 1),
		"ExperienceBachelor", "Key Responsibilities1. Debug", "GenAI.iOS Node.js 2.5",
		duty + "\nEmail\n" + facts, duty + "\nName\nEmail\nUpload CV\n" + facts, facts + "\nSend your resume to careers@example.org", facts + "\nName\nEmail\nUpload CV by 5 June",
		duty + "\nSkip to content\n" + facts, facts + "\nHome", "Search\n" + facts, facts + "\nShare this job with friends.",
		"null\nNA", "Skill Requirements\n.NET", "Other Requirements\nNA region", "Skill Requirements\nnull\n" + facts,
	} {
		for _, source := range []string{"successfactors", "careerpage"} {
			if got := Stored(source, s); got != s {
				t.Errorf("%s changed %q to %q", source, s, got)
			}
		}
	}
}

func TestOnlyNamedLossPerStep(t *testing.T) {
	body := duty + "\n" + facts
	raw := "Skip to content\n" + duty + "\n" + body + "\nFull Name\nEmail\nUpload CV\nSubmit"
	for _, tc := range []struct {
		step     func(string) string
		in, want string
	}{
		{duplicates, raw, strings.Replace(raw, duty+"\n", "", 1)},
		{edges, "Skip to content\n" + body + "\nFull Name\nEmail\nUpload CV\nSubmit", body},
		{emptyFields, body + "\nSkill Requirements\nnull", body},
		{characters, "\uf0b7 " + body + "\u00ad", "• " + body},
	} {
		if got := tc.step(tc.in); got != tc.want {
			t.Errorf("unexpected edit %q => %q", tc.in, got)
		}
	}
	if got := Stored("careerpage", raw); got != body {
		t.Fatal(got)
	}
}

func TestBoundedControls(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{facts + "\nName *\nEmail *\nLocation\nContact Number *\nYears of Experience\nUpload Your Resume *", facts},
		{facts + "\nFull Name\nEmail\nUpload Resume (Docx / PDF)\nAccepted file types: pdf, docx, doc, Max. file size: 10 MB.\nSubmit", facts + "\nUpload Resume (Docx / PDF)\nAccepted file types: pdf, docx, doc, Max. file size: 10 MB."},
		{facts + "\nFull Name\nEmail\nUpload Resume\nAccepted file types: pdf, send to me@example.org", facts + "\nFull Name\nEmail\nUpload Resume\nAccepted file types: pdf, send to me@example.org"},
		{"Name\nEmail\nSubmit\nRole\n" + facts, "Role\n" + facts},
		{duty + "\nFull Name *\nPhone Number *\nA valid phone number is required.\nEmail *\nConsent *\nAttach Resume *\nSubmit\nClose\n" + facts, duty + "\n" + facts},
		{"A \ue12c \ue12c B", "A B"},
	} {
		if got := Stored("careerpage", tc.in); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}
