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

func TestComposedStorage(t *testing.T) {
	const src = "<table><tr><th>Education</th><td>Diploma</td></tr></table>"
	for _, tc := range []struct{ plain, want string }{
		{"EducationDiploma\nPune", "Education Diploma\nPune"},
		{"Details\nEducationDiploma\nPune", "Details\nEducation Diploma\nPune"},
		{"EducationDiplomaX", "EducationDiplomaX"},
		{"OtherEducationDiploma", "OtherEducationDiploma"},
		{"EducationDiploma\nEducationDiploma", "EducationDiploma\nEducationDiploma"},
	} {
		if got := Storage(src, tc.plain); got != tc.want {
			t.Errorf("%q => %q", tc.plain, got)
		}
	}
}
