package jobtext

import (
	"strings"
	"testing"
)

const duty = "Design resilient payment services with our engineering team and monitor deployments across regions."
const facts = "Bengaluru · 4–6 years · ₹20 LPA · C++ C# .NET Node.js CI/CD GenAI iOS 17.2\nApply by 12 May via jobs@example.org."

func TestStored(t *testing.T) {
	for _, tc := range []struct{ source, in, want string }{
		{"keka", "\uf0b7 Build\n  \uf0a7 Test\n\uf0d8 Ship\n\uf0fc Go\nA\ue12cB", "• Build\n  • Test\n• Ship\n• Go\nA - B"},
		{"lever", "co\u00adop\u034f\u200b\ufeff\u2060", "co\u00adop"},
		{"keka", "A \ue12c \ue12c B", "A - B"},
		{"lever", "teamâ\u0080\u0099s tools", "team’s tools"},
		{"oracle", duty + "\nOther duties\n" + duty, duty + "\nOther duties\n" + duty},
		{"successfactors", facts + "\n\nSkill Requirements\nnull\nOther Requirements\nNA", facts},
		{"successfactors", facts + "\nOther Requirements:", facts},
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
		"null\nNA", "Skill Requirements\n.NET", "Other Requirements\nNA region", "Skill Requirements\nnull\n" + facts,
	} {
		for _, source := range []string{"successfactors", "careerpage"} {
			if got := Stored(source, s); got != s {
				t.Errorf("%s changed %q to %q", source, s, got)
			}
		}
	}
}

func TestExactPassages(t *testing.T) {
	const first = "Maintain our shared service and its public API."
	const second = "Check deployments and record the results."
	const block = first + "\n" + second
	const heading = "Requirements"
	const longHeading = "Technical Requirements and Preferred Qualifications for the Engineering Team"
	plain := strings.Repeat("a", 70)
	line := strings.Repeat("界", 69) + "."
	short := strings.Repeat("界", 68) + "."
	for _, tc := range []struct{ in, want string }{
		{line + "\n" + line, line},
		{plain + "\n" + plain, plain},
		{duty + "\n\n" + duty + "\n" + duty + "\n\nNext", duty + "\n\nNext"},
		{heading + "\n" + block + "\n\n" + block, heading + "\n" + block},
		{block + "\n" + block + "\n" + block, block},
	} {
		got := Stored("careerpage", tc.in)
		if got != tc.want || Stored("careerpage", got) != got {
			t.Errorf("%q => %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, s := range []string{
		short + "\n" + short,
		first + "\n" + first,
		duty + "\n• " + duty,
		duty + "\n " + duty,
		duty + "\n" + strings.TrimSuffix(duty, "."),
		first + "\n\n" + second + "\n" + block,
		longHeading + "\n" + longHeading,
		longHeading + ".\n" + longHeading + ".",
		heading + "\n" + duty + "\n" + heading + "\n" + duty,
		"Required\n" + block + "\nPreferred\n" + block,
		"Required\n" + duty + "\nPreferred\n" + duty + "\nPreferred\n" + duty,
	} {
		if got := Stored("careerpage", s); got != s {
			t.Errorf("changed %q to %q", s, got)
		}
	}
}

func TestInlineSymbols(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Aptitude test\uf0d8Technical round  ➢  HR round\t\ue12c Offer", "Aptitude test · Technical round · HR round · Offer"},
		{"C++ \uf0b7  .NET", "C++ - .NET"},
		{"Go➔Rust", "Go - Rust"},
		{"  ➤ Design\n\uf0b7 Build", "  • Design\n• Build"},
		{"Eng\u034fine\u200ber", "Engineer"},
		{"\uf0d8 Py\u200bthon\u034f \uf0a7 SQL\u00ad", "• Python - SQL"},
		{"A\ue12cB\nC➢D➢E\nF\uf0d8G", "A - B\nC · D · E\nF - G"},
		{"Apply →\nInput → Output", "Apply →\nInput → Output"},
	} {
		got := Stored("careerpage", tc.in)
		if again := Stored("careerpage", got); got != tc.want || again != got {
			t.Errorf("%q => %q => %q, want %q", tc.in, got, again, tc.want)
		}
	}
}

func TestSymbolRuns(t *testing.T) {
	const prose = "Design resilient payment services, monitor deployments and document incidents across regions."
	for _, tc := range []struct{ in, want string }{
		{"Go➢\uf0d8Rust", "Go - Rust"},
		{"Go  ➢  \uf0d8  Rust", "Go - Rust"},
		{"Python, ➢ SQL", "Python, SQL"},
		{"(Go ➢)", "(Go )"},
		{"Go ➢ \uf0d8  ", "Go"},
		{"A➢➢ B➢➢ C➢➢", "A · B · C"},
		{"  ➢ ➢ Build", "  • Build"},
		{"• ➢ Build ➢ - ➢ Test", "• Build - Test"},
		{"A;➢B:➢C|➢D–➢E·➢F/➢G", "A; B: C| D– E· F/ G"},
		{prose + "\n" + strings.Replace(prose, ", ", ",➢ ", 1), prose},
		{prose + " ➢\n" + prose, prose},
	} {
		got := Stored("careerpage", tc.in)
		if again := Stored("careerpage", got); got != tc.want || again != got {
			t.Errorf("%q => %q => %q, want %q", tc.in, got, again, tc.want)
		}
	}
}
