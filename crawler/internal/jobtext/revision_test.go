package jobtext

import "testing"

func TestSecondPass(t *testing.T) {
	const prose = "Maintain Rust services for our customers across all Indian regions."
	const long = "Coordinate international telecommunications infrastructure modernization programmes."
	const block = "Responsibilities\n\n" + prose + "\n" + long
	const constraints = "Upload CV (PDF only, max 2MB)\nPortfolio summary (min 80 characters)"
	const form = "Full   Name *\n  This field is required.\n\n Email Address *\nPlease enter a valid email address.\n" + constraints + "\nSubmit Application"
	for _, tc := range []struct{ in, want string }{
		{block + "\n\n\n" + block + "\n\n" + facts, block + "\n\n" + facts},
		{prose + "\n\n" + prose, prose},
		{long + "\n" + long, long},
		{duty + "\n\uf0b7 " + duty + "\n• " + duty, duty},
		{facts + "\n" + form, facts + "\n" + constraints},
		{form + "\nClose\n" + facts, constraints + "\n" + facts},
		{duty + "\n" + form + "\nClose\n" + facts, duty + "\n" + constraints + "\n" + facts},
		{facts + "\nName\nEmail\nUpload Resume\nChoose File\nNo file chosen\nSubmit", facts},
		{facts + "\nApply here\n  Back  to jobs ", facts + "\nApply here"},
		{"Home\nCareers\nView all jobs\n" + facts, facts},
		{facts + "\nShare this job\nLinkedIn\nBack to jobs", facts},
		{"Requirements:\\r\\n\\r\\n" + prose, "Requirements:\n\n" + prose},
		{"Name\nEmail\nUpload CV\nPlease select a file.\nSubmit\nClose\n" + facts, facts},
		{facts + "\nFull Name\nEmail\nPlease upload your CV\nSubmit", facts + "\nPlease upload your CV"},
		{"Skills:\\\\\\\\r\\\\\\\\n\\\\\\\\r\\\\\\\\nGo", "Skills:\n\nGo"},
		{"Skills:\\n• Go\\n• Rust", "Skills:\n• Go\n• Rust"},
		{"Weâ€™re hiring â€“ Bengaluru â‚¹50000", "We’re hiring – Bengaluru ₹50000"},
	} {
		got := Stored("careerpage", tc.in)
		if again := Stored("careerpage", got); got != tc.want || again != got {
			t.Errorf("%q => %q => %q, want %q", tc.in, got, again, tc.want)
		}
	}
}

func TestAmbiguity(t *testing.T) {
	for _, s := range []string{
		"Tasks\n" + duty + "\nMandatory experience\n" + duty,
		"Tasks\n" + duty + "\n\nPreferred\n" + duty + "\nRust",
		"Delhi\nGo\nDelhi\nGo", "Mandatory\nGo\nPreferred\nGo",
		"Example: \u0060a\u00adb\u0060", "Code: \u0060\\n\\n\u0060", "Example:\\r\\n\\nMixed",
		"client\u00adside", "cross\u00adplatform", "हिन्दी 👩\u200d💻",
		"Use `\\r\\n\\r\\n` in HTTP", "C:\\new\\notes", "Use \"a\\nb\\nc\" in tests", "Teach `â€™` decoding", "Build menus and Back to jobs controls.",
		facts + "\nBack to jobs\n" + duty, "Home\nCareers\n" + duty,
		duty + "\nName\nEmail\nUpload CV (PDF only, max 2MB)\n" + facts,
		"Upload CV (PDF only, max 2MB)\nSend to hiring@example.test", "Portfolio summary (min 80 characters)",
	} {
		if got := Stored("careerpage", s); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
}

func TestApplicationContext(t *testing.T) {
	for _, line := range []string{
		"By applying their knowledge of Python, engineers automate reporting.",
		"Communicate findings in document format (Word) and presentation format (PowerPoint).",
		"Design PDF only reports with SQL.",
	} {
		if ApplicantInstruction(line) {
			t.Errorf("treated duty as application instruction: %q", line)
		}
	}
	for _, line := range []string{
		"By applying, you agree to our recruitment privacy policy.",
		"Upload your document in Microsoft Word format.",
		"Allowed formats: Word, PDF",
	} {
		if !ApplicantInstruction(line) {
			t.Errorf("missed instruction: %q", line)
		}
	}
}
