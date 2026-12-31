package htmltext

import "testing"

func TestStorageBoundaries(t *testing.T) {
	for _, tc := range []struct{ src, plain, want string }{
		{"<tr><td>Experience</td><td>Bachelor</td></tr>", "ExperienceBachelor", "Experience Bachelor"},
		{"&lt;th&gt;Domain&lt;/th&gt;&lt;th&gt;Skills&lt;/th&gt;", "DomainSkills", "Domain Skills"},
		{"<article>Experience<hr>Bachelor</article>", "ExperienceBachelor", "Experience Bachelor"},
		{"<header>Our People</header>We hire", "Our PeopleWe hire", "Our People We hire"},
		{"<dl><dt>Experience</dt><dd>Bachelor</dd></dl>", "ExperienceBachelor", "Experience Bachelor"},
		{"<b>Gen</b>AI <span>i</span>OS", "GenAI iOS", "GenAI iOS"},
		{"<td>A</td><td>B</td>", "AB and more", "AB and more"},
		{"<p>ExperienceBachelor</p>", "ExperienceBachelor", "ExperienceBachelor"},
		{"<li>C++</li><li>C#</li>", "• C++\n\n• C#", "• C++\n\n• C#"},
	} {
		if got := Storage(tc.src, tc.plain); got != tc.want {
			t.Errorf("%s => %q, want %q", tc.src, got, tc.want)
		}
	}
}
