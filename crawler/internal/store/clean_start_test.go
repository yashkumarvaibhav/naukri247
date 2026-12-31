package store

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const cleanStartBody = "Work closely with product and platform engineers to design, build, test, and operate reliable backend services.\n" +
	"Review code changes carefully, document operational runbooks, monitor latency budgets, and fix production issues quickly.\n" +
	"Collaborate on architecture decisions and keep automated regression suites fast and trustworthy."

func cutText(texts, titles []string, places [][]string, company string, idx int) string {
	cuts := sharedStartCuts(texts, titles, places, company)
	return texts[idx][cuts[idx]:]
}

func TestSharedStartCommonClutter(t *testing.T) {
	titles := []string{"Backend Engineer", "Data Analyst", "Security Engineer"}
	chat := "Virtual Assistant\nHello! Ask anything about our products, pricing plans, support hours, billing portal, or documentation.\n" +
		strings.Repeat("Choose a topic from the quick help drawer to continue chatting with support. ", 8) + "\nClose drawer"
	if len(chat) < 700 {
		t.Fatalf("chat fixture only %d chars", len(chat))
	}
	cases := []struct {
		name   string
		prefix string
	}{
		{"menu", "Skip to content\nHome\nProducts\nSolutions\nResources\nCareers\nContact Us"},
		{"cookie", "Cookie preferences\nThis site uses essential and functional cookies to remember your language and measure traffic.\nNecessary\nFunctional\nAccept all\nReject all"},
		{"chat", chat},
		{"login", "Member Portal Sign In\nUsername\nPassword\nRemember this device\nForgot password?\nSign in\nCreate account"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			texts := make([]string, len(titles))
			wants := make([]string, len(titles))
			for i, title := range titles {
				wants[i] = title + "\n" + cleanStartBody
				texts[i] = tc.prefix + "\n" + wants[i]
			}
			cuts := sharedStartCuts(texts, titles, nil, "Example")
			for i := range titles {
				if got := texts[i][cuts[i]:]; got != wants[i] {
					t.Fatalf("job %d got %q want %q", i, got, wants[i])
				}
			}
		})
	}
}

func TestSharedStartTitleLineRules(t *testing.T) {
	const menu = "Skip to content\nHome\nProducts\nSolutions\nCareers\nContact"
	t.Run("title inside sentence rejected", func(t *testing.T) {
		titles := []string{"Security Analyst", "Backend Developer", "Data Engineer"}
		texts := []string{
			menu + "\nWe are looking for a Security Analyst to join\n" + cleanStartBody,
			menu + "\nWe are looking for a Backend Developer to join\n" + cleanStartBody,
			menu + "\nWe are looking for a Data Engineer to join\n" + cleanStartBody,
		}
		for i, cut := range sharedStartCuts(texts, titles, nil, "") {
			if cut != 0 {
				t.Fatalf("job %d unexpectedly cut at %d: %q", i, cut, texts[i][cut:])
			}
		}
	})

	t.Run("title in sentence then standalone line", func(t *testing.T) {
		titles := []string{"Security Analyst", "Backend Developer", "Data Engineer"}
		texts := []string{
			menu + "\nWe are looking for a Security Analyst to join\nSecurity Analyst\n" + cleanStartBody,
			menu + "\nWe are looking for a Backend Developer to join\nBackend Developer\n" + cleanStartBody,
			menu + "\nWe are looking for a Data Engineer to join\nData Engineer\n" + cleanStartBody,
		}
		cuts := sharedStartCuts(texts, titles, nil, "")
		for i, title := range titles {
			want := title + "\n" + cleanStartBody
			if got := texts[i][cuts[i]:]; got != want {
				t.Fatalf("job %d got %q want %q", i, got, want)
			}
		}
	})

	t.Run("trailing words limit on title line", func(t *testing.T) {
		titles := []string{"Security Analyst", "Backend Developer", "Data Engineer"}
		okTexts := []string{
			menu + "\nSecurity Analyst one two three four\n" + cleanStartBody,
			menu + "\nBackend Developer\n" + cleanStartBody,
			menu + "\nData Engineer\n" + cleanStartBody,
		}
		if got := cutText(okTexts, titles, nil, "", 0); !strings.HasPrefix(got, "Security Analyst one two three four\n") {
			t.Fatalf("expected 4 trailing words accepted, got %q", got)
		}
		badTexts := []string{
			menu + "\nSecurity Analyst one two three four five\n" + cleanStartBody,
			menu + "\nBackend Developer\n" + cleanStartBody,
			menu + "\nData Engineer\n" + cleanStartBody,
		}
		if cut := sharedStartCuts(badTexts, titles, nil, "")[0]; cut != 0 {
			t.Fatalf("expected 5 trailing words rejected, got %d", cut)
		}
	})

	t.Run("punctuation title and menu mention", func(t *testing.T) {
		titles := []string{"C++ / .NET Developer", "Site Reliability Engineer", "Product Designer"}
		puncMenu := "Skip to content\nHome | C++ / .NET Developer | Careers\nSolutions\nAbout Us\nLocations\nContact Us"
		texts := []string{
			puncMenu + "\n• C++ / .NET Developer (Hybrid)\n" + cleanStartBody,
			puncMenu + "\nRole: Site Reliability Engineer\nSite Reliability Engineer\n" + cleanStartBody,
			puncMenu + "\nProduct Designer\n" + cleanStartBody,
		}
		cuts := sharedStartCuts(texts, titles, nil, "")
		if got := texts[0][cuts[0]:]; !strings.HasPrefix(got, "• C++ / .NET Developer (Hybrid)\n") {
			t.Fatalf("punctuation title got %q", got)
		}
		if got := texts[1][cuts[1]:]; !strings.HasPrefix(got, "Role: Site Reliability Engineer\nSite Reliability Engineer\n") {
			t.Fatalf("explicit role label not kept, got %q", got)
		}
		if got := texts[2][cuts[2]:]; !strings.HasPrefix(got, "Product Designer\n") {
			t.Fatalf("third title got %q", got)
		}
	})

	t.Run("window bounds", func(t *testing.T) {
		titles := []string{"Cloud Platform Engineer", "Mobile Engineer", "QA Engineer"}
		// Title starts exactly len(title) words before shared end.
		exactBefore := []string{
			"Home\nAbout\nCareers\nCloud Platform Engineer\n" + cleanStartBody,
			"Home\nAbout\nCareers\nCloud Platform Engineer\nMobile Engineer\n" + cleanStartBody,
			"Home\nAbout\nCareers\nCloud Platform Engineer\nQA Engineer\n" + cleanStartBody,
		}
		if got := cutText(exactBefore, titles, nil, "", 0); !strings.HasPrefix(got, "Cloud Platform Engineer\n") {
			t.Fatalf("exact shared end got %q", got)
		}
		// Title starts 12 words after shared end (accepted) vs 13 words (rejected).
		gap12 := strings.Repeat("alpha ", 12)
		gap13 := strings.Repeat("alpha ", 13)
		in12 := []string{
			menu + "\n" + gap12 + "\nCloud Platform Engineer\n" + cleanStartBody,
			menu + "\nMobile Engineer\n" + cleanStartBody,
			menu + "\nQA Engineer\n" + cleanStartBody,
		}
		if got := cutText(in12, titles, nil, "", 0); !strings.HasPrefix(got, "Cloud Platform Engineer\n") {
			t.Fatalf("12-word gap rejected: %q", got)
		}
		in13 := []string{
			menu + "\n" + gap13 + "\nCloud Platform Engineer\n" + cleanStartBody,
			menu + "\nMobile Engineer\n" + cleanStartBody,
			menu + "\nQA Engineer\n" + cleanStartBody,
		}
		if cut := sharedStartCuts(in13, titles, nil, "")[0]; cut != 0 {
			t.Fatalf("13-word gap accepted: %d", cut)
		}
		// Title begins 1 word earlier than len(title) before shared end.
		tooEarly := []string{
			menu + "\nCloud Platform Engineer extra\n" + cleanStartBody,
			menu + "\nCloud Platform Engineer extra\nMobile Engineer\n" + cleanStartBody,
			menu + "\nCloud Platform Engineer extra\nQA Engineer\n" + cleanStartBody,
		}
		if cut := sharedStartCuts(tooEarly, titles, nil, "")[0]; cut != 0 {
			t.Fatalf("title starting len(title)+1 words before shared end was cut: %d", cut)
		}
	})
}

func TestSharedStartProtectedLines(t *testing.T) {
	const head = "Skip to content\nHome\nProducts\nCareers\nAbout Us\nLocations\nContact Us"
	titles := []string{"Systems Engineer", "Frontend Engineer", "Data Scientist"}
	protected := []string{
		"Location: Bengaluru",
		"Place: Hyderabad",
		"Experience: Mid-level",
		"Salary: Competitive",
		"CTC: 18 LPA",
		"Stipend: 30000 monthly",
		"Shift: Night",
		"Posted date: 12 May 2026",
		"Closing date: 30 May 2026",
		"Last date: 25 May 2026",
		"Walk-in interview Saturday",
		"Job ID: 4821",
		"Reference No. REF-77",
		"Requisition Number: REQ-9",
		"Company overview",
		"About the company",
		"Scheduled maintenance: portal outage tonight.",
		"How to apply for this opening",
		"Notice: applications close soon.",
		"Minimum 5+ years required",
		"Bengaluru",
		"Founded in 2015, Acme Labs builds scalable cloud software used by engineers across India.",
		"We are building reliable payment infrastructure for millions of merchants across India today.",
		"At our engineering hub we design resilient distributed systems supporting global customer traffic.",
	}
	for _, line := range protected {
		t.Run(line, func(t *testing.T) {
			prefix := head + "\n" + line + "\n"
			texts := []string{
				prefix + "Systems Engineer\n" + cleanStartBody,
				prefix + "Frontend Engineer\n" + cleanStartBody,
				prefix + "Data Scientist\n" + cleanStartBody,
			}
			places := [][]string{{"Bengaluru"}, {"Pune"}, {"Pune"}}
			got := cutText(texts, titles, places, "Acme Labs", 0)
			if !strings.HasPrefix(got, line+"\nSystems Engineer\n") {
				t.Fatalf("line %q not kept: %q", line, got)
			}
			// Own place must protect only the job with that place.
			if line == "Bengaluru" {
				other := cutText(texts, titles, places, "Acme Labs", 1)
				if !strings.HasPrefix(other, "Frontend Engineer\n") {
					t.Fatalf("other job place leaked: %q", other)
				}
			}
		})
	}
	// Short sentences (< 12 words) and substring place collisions must not stop a cut.
	for _, line := range []string{
		"We are hiring talented engineers",
		"At Acme Labs we ship fast",
		"Acme Labs Careers Portal",
		"Our mission is your goal",
	} {
		prefix := head + "\n" + line + "\n"
		texts := []string{
			prefix + "Systems Engineer\n" + cleanStartBody,
			prefix + "Frontend Engineer\n" + cleanStartBody,
			prefix + "Data Scientist\n" + cleanStartBody,
		}
		places := [][]string{{"Goa"}, {"Goa"}, {"Goa"}}
		if got := cutText(texts, titles, places, "Acme Labs", 0); !strings.HasPrefix(got, "Systems Engineer\n") {
			t.Fatalf("non-protected line %q stopped cut: %q", line, got)
		}
	}
}

func TestSharedStartGuardsAndOrder(t *testing.T) {
	const menu = "Skip to content\nHome\nProducts\nCareers\nContact Us"
	t.Run("two jobs only", func(t *testing.T) {
		texts := []string{menu + "\nRole One\n" + cleanStartBody, menu + "\nRole Two\n" + cleanStartBody}
		cuts := sharedStartCuts(texts, []string{"Role One", "Role Two"}, nil, "")
		if cuts[0] != 0 || cuts[1] != 0 {
			t.Fatalf("expected no cuts for two jobs, got %v", cuts)
		}
	})

	t.Run("equal titles", func(t *testing.T) {
		same := []string{"Software Engineer", "Software Engineer", "Software Engineer"}
		texts := []string{menu + "\nSoftware Engineer\n" + cleanStartBody, menu + "\nSoftware Engineer\n" + cleanStartBody, menu + "\nSoftware Engineer\n" + cleanStartBody}
		if cuts := sharedStartCuts(texts, same, nil, ""); cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 {
			t.Fatalf("equal titles cut: %v", cuts)
		}
		mixed := []string{"Software Engineer", "Software Engineer", "Software Engineer", "Data Engineer"}
		mtexts := append(texts, menu+"\nData Engineer\n"+cleanStartBody)
		cuts := sharedStartCuts(mtexts, mixed, nil, "")
		if cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 || cuts[3] == 0 {
			t.Fatalf("mixed equal titles unexpected cuts: %v", cuts)
		}
	})

	t.Run("short remainder and short prefix", func(t *testing.T) {
		shortBody := "Build and maintain APIs."
		titles := []string{"Go Engineer", "Java Engineer", "Rust Engineer"}
		texts := []string{menu + "\nGo Engineer\n" + shortBody, menu + "\nJava Engineer\n" + shortBody, menu + "\nRust Engineer\n" + shortBody}
		if cuts := sharedStartCuts(texts, titles, nil, ""); cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 {
			t.Fatalf("short remainder cut: %v", cuts)
		}
		tiny := "Home Jobs Now"
		ttexts := []string{tiny + "\nGo Engineer\n" + cleanStartBody, tiny + "\nJava Engineer\n" + cleanStartBody, tiny + "\nRust Engineer\n" + cleanStartBody}
		if cuts := sharedStartCuts(ttexts, titles, nil, ""); cuts[0] != 0 {
			t.Fatalf("short prefix cut: %v", cuts)
		}
	})

	t.Run("no change and less than 3 words", func(t *testing.T) {
		titles := []string{"Alpha Role", "Beta Role", "Gamma Role"}
		texts := []string{
			"Home Careers\nAlpha Role\n" + cleanStartBody,
			"Home Careers\nBeta Role\n" + cleanStartBody,
			"Home Careers\nGamma Role\n" + cleanStartBody,
		}
		if cuts := sharedStartCuts(texts, titles, nil, ""); cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 {
			t.Fatalf("2-word prefix cut: %v", cuts)
		}
		distinct := []string{"One\n" + cleanStartBody, "Two\n" + cleanStartBody, "Three\n" + cleanStartBody}
		if cuts := sharedStartCuts(distinct, titles, nil, ""); cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 {
			t.Fatalf("distinct texts cut: %v", cuts)
		}
	})

	t.Run("order independent", func(t *testing.T) {
		titles := []string{"Backend Engineer", "Data Engineer", "Frontend Engineer", "Frontend Engineer"}
		texts := []string{
			menu + "\nBackend Engineer\n" + cleanStartBody,
			menu + "\nData Engineer\n" + cleanStartBody,
			menu + "\nFrontend Engineer\n" + cleanStartBody,
			menu + "\nFrontend Engineer\n" + cleanStartBody,
		}
		want := sharedStartCuts(texts, titles, nil, "")
		perms := [][]int{{3, 1, 2, 0}, {2, 0, 3, 1}, {1, 3, 0, 2}, {0, 2, 1, 3}}
		for _, perm := range perms {
			pt, pti := make([]string, len(perm)), make([]string, len(perm))
			for i, src := range perm {
				pt[i], pti[i] = texts[src], titles[src]
			}
			got := sharedStartCuts(pt, pti, nil, "")
			for i, src := range perm {
				if got[i] != want[src] {
					t.Fatalf("perm %v job %d got %d want %d", perm, src, got[i], want[src])
				}
			}
		}
	})

	t.Run("9000 byte limit", func(t *testing.T) {
		huge := strings.Repeat("navitem ", 1150) + "\n"
		if len(huge) <= 9000 {
			t.Fatalf("expected > 9000 bytes, got %d", len(huge))
		}
		titles := []string{"Backend Engineer", "Data Engineer", "Security Engineer"}
		texts := []string{
			huge + "Backend Engineer\n" + cleanStartBody,
			huge + "Data Engineer\n" + cleanStartBody,
			huge + "Security Engineer\n" + cleanStartBody,
		}
		if cuts := sharedStartCuts(texts, titles, nil, ""); cuts[0] != 0 || cuts[1] != 0 || cuts[2] != 0 {
			t.Fatalf("cut past 9000 bytes: %v", cuts)
		}
	})
}

func TestSharedStartBoard1000Speed(t *testing.T) {
	const n = 1000
	menu := strings.Repeat("Skip to content Home Products Solutions Resources Careers Contact Us\n", 12)
	texts := make([]string, n)
	titles := make([]string, n)
	places := make([][]string, n)
	for i := range n {
		titles[i] = fmt.Sprintf("Software Engineer %d", i%250)
		places[i] = []string{"Bengaluru"}
		texts[i] = menu + titles[i] + "\n" + cleanStartBody
	}
	start := time.Now()
	cuts := sharedStartCuts(texts, titles, places, "Example Corp")
	elapsed := time.Since(start)
	for i, cut := range cuts {
		if cut != len(menu) {
			t.Fatalf("job %d cut=%d want=%d", i, cut, len(menu))
		}
	}
	t.Logf("1000 jobs elapsed=%v", elapsed)
	if elapsed >= 100*time.Millisecond {
		t.Fatalf("1000 jobs took %v, limit 100ms", elapsed)
	}
}

func TestSharedStartMaterializeAndHash(t *testing.T) {
	const menu = "Portal Overview\nExplore Solutions\nCustomer Stories\nPartner Network\nEngineering Blog"
	const form = "Full Name *\nPhone *\nEmail *\nSubmit"
	raw := menu + "\nBackend Engineer\n" + sampleDuties + "\n" + form
	s := &Store{skillID: map[string]int32{"Linux": 7}}

	// Unchanged (startCut == 0) produces the exact same description hash and posting hash as before.
	base := Posting{Title: "Backend Engineer", Plain: raw, HasPlain: true, careerPage: true, ExtractionVersion: 1}
	base.Details = []byte(`{"skills_required":{"value":["Linux"]}}`)
	_, baseDescHash, baseSkills := s.materialize(base, nil)
	baseSum := hashPosting(base, baseDescHash, baseSkills)

	same := base
	same.startCut = 0
	_, sameDescHash, sameSkills := s.materialize(same, nil)
	if !bytes.Equal(baseDescHash, sameDescHash) || !bytes.Equal(baseSum, hashPosting(same, sameDescHash, sameSkills)) {
		t.Fatal("startCut == 0 changed stored hash")
	}

	// Start cut runs before cleanCareerText, and p.Plain remains untouched for skills/identity.
	cut := base
	cut.startCut = len(menu) + 1
	desc, descHash, skills := s.materialize(cut, nil)
	want := "Backend Engineer\n" + sampleDuties
	if gunzipText(desc) != want {
		t.Fatalf("got %q want %q", gunzipText(desc), want)
	}
	if cut.Plain != raw || len(skills) != 1 || skills[0] != 7 || bytes.Equal(baseDescHash, descHash) {
		t.Fatal("expected untouched Plain, preserved skills, and updated descHash")
	}
}

func TestSharedStartPartialNoFlap(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	companyID, boardID, err := s.EnsureBoard(ctx, "Example", "example.test", platform.CareerPage, "https://example.test/careers", "", "page", "", true)
	if err != nil {
		t.Fatal(err)
	}
	const menu = "Skip to content\nHome\nProducts\nSolutions\nCareers\nContact Us"
	makePost := func(id, title, body string) Posting {
		p := sample(id, "https://example.test/jobs/"+id, id)
		p.Title = title
		p.Plain = menu + "\n" + title + "\n" + body
		p.HasPlain = true
		return p
	}
	readDesc := func(id string) (string, []byte) {
		t.Helper()
		var desc, sum []byte
		if err := s.pool.QueryRow(ctx, `SELECT j.description, j.description_hash FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id WHERE s.source_job_id=$1`, id).Scan(&desc, &sum); err != nil {
			t.Fatal(err)
		}
		return gunzipText(desc), sum
	}
	full := []Posting{
		makePost("1", "Backend Engineer", cleanStartBody),
		makePost("2", "Data Analyst", cleanStartBody),
		makePost("3", "Security Engineer", cleanStartBody),
	}
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Example", Platform: platform.CareerPage, Postings: full}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	wantText, wantHash := readDesc("1")
	if wantText != "Backend Engineer\n"+cleanStartBody {
		t.Fatalf("full crawl stored %q", wantText)
	}

	// Partial crawl reads only job 1; stored clean text and hash must not flap back.
	partial := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Example", Platform: platform.CareerPage, Truncated: true, Postings: []Posting{full[0]}}
	res, err := s.ApplyBoard(ctx, partial)
	if err != nil {
		t.Fatal(err)
	}
	gotText, gotHash := readDesc("1")
	if res.Updated != 0 || res.Unchanged != 1 || gotText != wantText || !bytes.Equal(gotHash, wantHash) {
		t.Fatalf("partial flapped: res=%+v text=%q", res, gotText)
	}

	// Non-truncated incremental crawl reusing jobs 2 and 3 without bodies must not flap job 1 either.
	reused := []Posting{full[0], full[1], full[2]}
	reused[1].HasPlain, reused[1].Plain = false, ""
	reused[2].HasPlain, reused[2].Plain = false, ""
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Example", Platform: platform.CareerPage, Postings: reused})
	if err != nil {
		t.Fatal(err)
	}
	gotText, gotHash = readDesc("1")
	if res.Updated != 0 || res.Unchanged != 3 || gotText != wantText || !bytes.Equal(gotHash, wantHash) {
		t.Fatalf("incremental reuse flapped: res=%+v text=%q", res, gotText)
	}

	// A second full crawl stays identical with zero updates.
	res, err = s.ApplyBoard(ctx, in)
	if err != nil || res.Updated != 0 || res.Unchanged != 3 {
		t.Fatalf("repeat full res=%+v err=%v", res, err)
	}

	// A real body edit during a partial crawl still updates.
	edited := makePost("1", "Backend Engineer", strings.Replace(cleanStartBody, "reliable", "scalable", 1))
	partial.Postings = []Posting{edited}
	res, err = s.ApplyBoard(ctx, partial)
	if err != nil || res.Updated != 1 {
		t.Fatalf("partial edit res=%+v err=%v", res, err)
	}
	if got, _ := readDesc("1"); !strings.Contains(got, "scalable") {
		t.Fatalf("partial edit lost: %q", got)
	}

	// Non-careerpage boards are never cut.
	ghCompany, ghBoard, err := s.EnsureBoard(ctx, "GH", "gh.test", platform.Greenhouse, "gh", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	ghPosts := []Posting{
		makePost("g1", "Backend Engineer", cleanStartBody),
		makePost("g2", "Data Analyst", cleanStartBody),
		makePost("g3", "Security Engineer", cleanStartBody),
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: ghBoard, CompanyID: ghCompany, Company: "GH", Platform: platform.Greenhouse, Postings: ghPosts}); err != nil {
		t.Fatal(err)
	}
	if got, _ := readDesc("g1"); !strings.HasPrefix(got, "Skip to content\n") {
		t.Fatalf("non-careerpage board was cut: %q", got)
	}
}
