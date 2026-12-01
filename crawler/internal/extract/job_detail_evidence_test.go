package extract

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
)

// TestJobDetailEvidence scores frozen role labels against the current
// extractor. Quotes are checked against the saved role text before Run is
// called. Curated excerpts, the classifier-benchmark rows, and authored
// sentences are scored apart. The 95% full-time vs internship gate stays
// closed while a corpus is small or selected.
func TestJobDetailEvidence(t *testing.T) {
	doc := loadEvidence(t)
	if doc.Baseline != "7ae00af" || doc.FrozenOn != "2026-12-01" || doc.MinClass != 30 {
		t.Fatalf("frozen header baseline=%s on=%s min=%d", doc.Baseline, doc.FrozenOn, doc.MinClass)
	}
	for _, name := range []string{"curated_public", "independent_public", "synthetic"} {
		meta, ok := doc.Corpora[name]
		if !ok || !meta.SelectionBias || meta.Reason == "" {
			t.Fatalf("corpus %s must stay a biased sample with a reason", name)
		}
	}
	checkEvidenceGate(t)

	curated, perr := bindCurated(t, doc.Curated)
	independent, ierr := bindIndependent(t, doc.Independent)
	synthetic, serr := bindSynthetic(doc.Synthetic)
	problems := append(append(perr, ierr...), serr...)
	if len(problems) > 0 {
		for _, p := range problems {
			t.Error(p)
		}
		return
	}
	fmt.Printf("02e baseline=%s frozen_on=%s min_class=%d verified_roles=%d\n",
		doc.Baseline, doc.FrozenOn, doc.MinClass, len(curated)+len(independent)+len(synthetic))

	curatedScore := scoreBound(curated, "saved_text", doc.Corpora["curated_public"].SelectionBias, false)
	independentScore := scoreBound(independent, "saved_text", doc.Corpora["independent_public"].SelectionBias, true)
	replay := scoreBound(replayBounds(independent), "structured_replay", doc.Corpora["independent_public"].SelectionBias, true)
	syntheticScore := scoreBound(synthetic, "saved_text", doc.Corpora["synthetic"].SelectionBias, false)
	for _, s := range []typeScore{curatedScore, independentScore, replay, syntheticScore} {
		fmt.Println(s.line(doc.MinClass))
		printEvidenceErrors(s.corpus+" view="+s.view, s.errors)
		if s.supports(doc.MinClass) {
			t.Errorf("%s %s claims the 95%% target", s.corpus, s.view)
		}
	}
	fmt.Println(fieldLine("experience", "curated_public", curatedScore.experience))
	fmt.Println(fieldLine("work_mode", "curated_public", curatedScore.work))
	fmt.Println(fieldLine("salary", "curated_public", curatedScore.salary))
	fmt.Println(fieldLine("stipend", "curated_public", curatedScore.stipend))
	fmt.Println(fieldLine("batch_years", "curated_public", curatedScore.batch))
	fmt.Println(fieldLine("experience", "independent_public", independentScore.experience))
	fmt.Println(fieldLine("work_mode", "independent_public", independentScore.work))
	fmt.Println(fieldLine("experience", "synthetic", syntheticScore.experience))
	fmt.Println(fieldLine("work_mode", "synthetic", syntheticScore.work))
	fmt.Println(fieldLine("salary", "synthetic", syntheticScore.salary))
	fmt.Println(fieldLine("stipend", "synthetic", syntheticScore.stipend))
	fmt.Println(fieldLine("batch_years", "synthetic", syntheticScore.batch))
	printEvidenceErrors("curated_public", curatedScore.fieldErrors)
	printEvidenceErrors("independent_public", independentScore.fieldErrors)
	printEvidenceErrors("synthetic", syntheticScore.fieldErrors)
	censusPublicFile(t, doc.Independent)
}

func checkEvidenceGate(t *testing.T) {
	t.Helper()
	pass := newTypeScore("hypothetical", "saved_text", false, true)
	for i := 0; i < 30; i++ {
		pass.observe(fmt.Sprintf("ft-%d", i), "full-time", "full-time", "Full-time")
		pass.observe(fmt.Sprintf("in-%d", i), "internship", "internship", "Intern")
	}
	if !pass.supports(30) {
		t.Fatal("gate rejected a large unbiased full-time and internship card")
	}
	pass.bias = true
	if pass.supports(30) {
		t.Fatal("gate accepted a selected sample")
	}
	small := newTypeScore("hypothetical", "saved_text", false, true)
	small.observe("only", "full-time", "full-time", "Full-time")
	if small.supports(30) {
		t.Fatal("gate accepted a one-row class")
	}
}

type evidenceDoc struct {
	FrozenOn    string                  `json:"frozen_on"`
	Baseline    string                  `json:"baseline"`
	MinClass    int                     `json:"minimum_class_count_for_95"`
	Corpora     map[string]evidenceMeta `json:"corpora"`
	Curated     []evidenceRow           `json:"curated_public"`
	Independent []evidenceRow           `json:"independent_public"`
	Synthetic   []evidenceRow           `json:"synthetic"`
}

type evidenceMeta struct {
	SelectionBias bool   `json:"selection_bias"`
	Reason        string `json:"reason"`
}

type evidenceRow struct {
	ID                   string      `json:"id"`
	Company              string      `json:"company"`
	Platform             string      `json:"platform"`
	Title                string      `json:"title"`
	Text                 string      `json:"text"`
	Employment           string      `json:"employment"`
	StructuredEmployment string      `json:"structured_employment"`
	JobType              string      `json:"job_type"`
	JobEvidence          string      `json:"job_evidence"`
	Note                 string      `json:"note"`
	Experience           *expLabel   `json:"experience"`
	WorkMode             *modeLabel  `json:"work_mode"`
	Pay                  *payLabel   `json:"pay"`
	Batch                *batchLabel `json:"batch_years"`
}

type expLabel struct {
	Stated   bool   `json:"stated"`
	Min      int    `json:"min"`
	Max      int    `json:"max"`
	Open     bool   `json:"open"`
	Evidence string `json:"evidence"`
	Note     string `json:"note"`
}

type modeLabel struct {
	Stated     bool   `json:"stated"`
	Mode       string `json:"mode"`
	DaysStated bool   `json:"days_stated"`
	Days       int    `json:"days"`
	Evidence   string `json:"evidence"`
	Judgement  bool   `json:"judgement"`
}

type payLabel struct {
	Salary   bool   `json:"salary"`
	Stipend  bool   `json:"stipend"`
	Evidence string `json:"evidence"`
}

type batchLabel struct {
	Stated   bool   `json:"stated"`
	Years    []int  `json:"years"`
	Evidence string `json:"evidence"`
}

type boundRole struct {
	row        evidenceRow
	corpus     string
	title      string
	text       string
	employment string
}

func loadEvidence(t *testing.T) evidenceDoc {
	t.Helper()
	raw, err := os.ReadFile("testdata/02e/labels.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc evidenceDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func bindCurated(t *testing.T, rows []evidenceRow) ([]boundRole, []string) {
	t.Helper()
	byName := map[string]publicRow{}
	for _, row := range publicSample() {
		byName[row.name] = row
	}
	if len(rows) != len(byName) {
		return nil, []string{fmt.Sprintf("curated labels %d public excerpts %d", len(rows), len(byName))}
	}
	var out []boundRole
	var problems []string
	seen := map[string]bool{}
	for _, row := range rows {
		src, ok := byName[row.ID]
		if !ok || seen[row.ID] || row.Company != src.company || row.Title != src.title || row.Text != "" || row.Employment != "" {
			problems = append(problems, "curated role "+row.ID)
			continue
		}
		seen[row.ID] = true
		b := boundRole{row: row, corpus: "curated_public", title: src.title, text: src.text}
		problems = append(problems, checkQuotes(b)...)
		out = append(out, b)
		logRole(t, b)
	}
	if len(seen) != len(byName) {
		problems = append(problems, "curated labels do not cover every public excerpt")
	}
	return out, problems
}

func bindIndependent(t *testing.T, rows []evidenceRow) ([]boundRole, []string) {
	t.Helper()
	table := readTitleTable(t)
	var out []boundRole
	var problems []string
	seen := map[string]bool{}
	for _, row := range rows {
		key := row.Company + "\n" + row.Title
		hits := table[key]
		if seen[row.ID] || len(hits) != 1 || hits[0].platform != row.Platform || row.Text != "" || row.Employment != "" {
			problems = append(problems, "independent role "+row.ID)
			continue
		}
		seen[row.ID] = true
		b := boundRole{row: row, corpus: "independent_public", title: hits[0].title, text: hits[0].text}
		problems = append(problems, checkQuotes(b)...)
		out = append(out, b)
		logRole(t, b)
	}
	return out, problems
}

func bindSynthetic(rows []evidenceRow) ([]boundRole, []string) {
	var out []boundRole
	var problems []string
	seen := map[string]bool{}
	for _, row := range rows {
		if seen[row.ID] || !strings.HasPrefix(row.ID, "synthetic-") || row.Company != "" || (row.Text == "" && row.Employment == "") {
			problems = append(problems, "synthetic role "+row.ID)
			continue
		}
		seen[row.ID] = true
		b := boundRole{row: row, corpus: "synthetic", title: row.Title, text: row.Text, employment: row.Employment}
		problems = append(problems, checkQuotes(b)...)
		out = append(out, b)
	}
	return out, problems
}

func replayBounds(rows []boundRole) []boundRole {
	var out []boundRole
	for _, row := range rows {
		if row.row.StructuredEmployment == "" {
			continue
		}
		row.employment = row.row.StructuredEmployment
		out = append(out, row)
	}
	return out
}

func checkQuotes(b boundRole) []string {
	blob := b.title + "\n" + b.text + "\n" + b.employment
	var problems []string
	fail := func(msg string) {
		problems = append(problems, b.corpus+" "+b.row.ID+": "+msg)
	}
	switch b.row.JobType {
	case "full-time", "internship", "contract", "part-time", "apprenticeship":
		if !strings.Contains(blob, b.row.JobEvidence) || b.row.JobEvidence == "" {
			fail("job evidence is not in the role")
		}
	case "not_stated":
		if b.row.JobEvidence != "" && !strings.Contains(blob, b.row.JobEvidence) {
			fail("job lookalike is not in the role")
		}
	default:
		fail("job type")
	}
	if b.row.StructuredEmployment != "" && !strings.Contains(b.row.JobEvidence, b.row.StructuredEmployment) {
		fail("structured employment is not inside the job evidence")
	}
	if b.row.Experience != nil {
		if b.row.Experience.Stated && !strings.Contains(blob, b.row.Experience.Evidence) {
			fail("experience evidence is not in the role")
		}
		if !b.row.Experience.Stated && b.row.Experience.Evidence != "" && !strings.Contains(blob, b.row.Experience.Evidence) {
			fail("experience lookalike is not in the role")
		}
		if !b.row.Experience.Stated && (yearCue.MatchString(blob) || fresherCue.MatchString(blob)) {
			fail("unstated experience still has a years or fresher cue")
		}
	}
	if b.row.WorkMode != nil {
		need := b.row.WorkMode.Stated || b.row.WorkMode.Evidence != ""
		if need && !strings.Contains(blob, b.row.WorkMode.Evidence) {
			fail("work-mode evidence is not in the role")
		}
		if b.row.WorkMode.Stated && b.row.WorkMode.Mode != "onsite" && b.row.WorkMode.Mode != "hybrid" && b.row.WorkMode.Mode != "remote" {
			fail("work mode")
		}
	}
	if b.row.Pay != nil && (b.row.Pay.Salary || b.row.Pay.Stipend || b.row.Pay.Evidence != "") && !strings.Contains(blob, b.row.Pay.Evidence) {
		fail("pay evidence is not in the role")
	}
	if b.row.Batch != nil && b.row.Batch.Stated && !strings.Contains(blob, b.row.Batch.Evidence) {
		fail("batch evidence is not in the role")
	}
	return problems
}

var (
	yearCue    = regexp.MustCompile(`(?i)(?:\d+\s*[-–—to]{1,3}\s*\d+\s*\+?\s*(?:years|yrs)|\d+\s*\+\s*(?:years|yrs)|(?:minimum|at least|min\.?)\s+\d+\s*\+?\s*(?:years|yrs)|\d+\s*(?:years|yrs))`)
	fresherCue = regexp.MustCompile(`(?i)\bfreshers?\b`)
)

func logRole(t *testing.T, b boundRole) {
	t.Helper()
	sum := sha256.Sum256([]byte(b.corpus + "\n" + b.row.ID + "\n" + b.title + "\n" + b.text + "\n" + b.employment))
	t.Logf("02e role %s %s %s", b.corpus, b.row.ID, hex.EncodeToString(sum[:])[:12])
}

type titleHit struct {
	platform string
	title    string
	text     string
}

func readTitleTable(t *testing.T) map[string][]titleHit {
	t.Helper()
	f, err := os.Open("../filter/testdata/labeled_titles.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 {
		t.Fatal("title file is empty")
	}
	col := map[string]int{}
	for i, h := range records[0] {
		col[strings.TrimSpace(h)] = i
	}
	for _, name := range []string{"company", "platform", "title", "requirements"} {
		if _, ok := col[name]; !ok {
			t.Fatal("missing column " + name)
		}
	}
	out := map[string][]titleHit{}
	for _, rec := range records[1:] {
		hit := titleHit{platform: rec[col["platform"]], title: rec[col["title"]], text: rec[col["requirements"]]}
		key := rec[col["company"]] + "\n" + hit.title
		out[key] = append(out[key], hit)
	}
	return out
}

type classStat struct {
	gold int
	pred int
	tp   int
	fp   int
	fn   int
}

type fieldScore struct {
	labelled int
	stated   int
	emitted  int
	correct  int
	errors   []string
}

type typeScore struct {
	corpus         string
	view           string
	bias           bool
	independent    bool
	n              int
	notStated      int
	unknowns       int
	statedCorrect  int
	abstain        int
	covered        int
	classes        map[string]*classStat
	errors         []string
	experience     fieldScore
	work           fieldScore
	salary         fieldScore
	stipend        fieldScore
	batch       fieldScore
	fieldErrors []string
}

func newTypeScore(corpus, view string, bias, independent bool) typeScore {
	s := typeScore{corpus: corpus, view: view, bias: bias, independent: independent, classes: map[string]*classStat{}}
	for _, name := range []string{"full-time", "internship", "contract", "part-time", "apprenticeship"} {
		s.classes[name] = &classStat{}
	}
	return s
}

func scoreBound(rows []boundRole, view string, bias, independent bool) typeScore {
	corpus := "empty"
	if len(rows) > 0 {
		corpus = rows[0].corpus
	}
	s := newTypeScore(corpus, view, bias, independent)
	for _, row := range rows {
		got := Run(Input{Title: row.title, Text: row.text, Employment: row.employment, LocationMode: "unknown"})
		s.observe(row.row.ID, row.row.JobType, got.JobType, row.row.JobEvidence)
		if view != "saved_text" {
			continue
		}
		if row.row.Experience != nil {
			addExperience(&s.experience, row.row.ID, *row.row.Experience, got.Exp)
		}
		if row.row.WorkMode != nil {
			addMode(&s.work, row.row.ID, *row.row.WorkMode, got.WorkMode, got.OfficeDays)
		}
		if row.row.Pay != nil {
			addFlag(&s.salary, row.row.ID, "salary", row.row.Pay.Salary, got.Pay.SalaryKnown, row.row.Pay.Evidence)
			addFlag(&s.stipend, row.row.ID, "stipend", row.row.Pay.Stipend, got.Pay.StipendKnown, row.row.Pay.Evidence)
		}
		if row.row.Batch != nil {
			addBatch(&s.batch, row.row.ID, *row.row.Batch, got.BatchYears)
		}
	}
	s.fieldErrors = append(s.fieldErrors, s.experience.errors...)
	s.fieldErrors = append(s.fieldErrors, s.work.errors...)
	s.fieldErrors = append(s.fieldErrors, s.salary.errors...)
	s.fieldErrors = append(s.fieldErrors, s.stipend.errors...)
	s.fieldErrors = append(s.fieldErrors, s.batch.errors...)
	return s
}

func (s *typeScore) observe(id, gold, pred, evidence string) {
	if pred == "" {
		pred = "unknown"
	}
	s.n++
	if pred == "unknown" {
		s.unknowns++
	}
	if gold == "not_stated" {
		s.notStated++
		if pred == "unknown" {
			s.abstain++
		}
	} else if pred == gold {
		s.statedCorrect++
	}
	if gold != "not_stated" && pred != "unknown" {
		s.covered++
	}
	for name, c := range s.classes {
		if gold == name {
			c.gold++
		}
		if pred == name {
			c.pred++
		}
		switch {
		case gold == name && pred == name:
			c.tp++
		case pred == name && gold != name:
			c.fp++
		case gold == name && pred != name:
			c.fn++
		}
	}
	if !(gold == pred || (gold == "not_stated" && pred == "unknown")) {
		s.errors = append(s.errors, fmt.Sprintf("id=%s gold=%s pred=%s evidence=%q", id, gold, pred, evidence))
	}
}

func (s typeScore) supports(minClass int) bool {
	if s.bias || !s.independent || minClass < 30 {
		return false
	}
	ft := s.classes["full-time"]
	in := s.classes["internship"]
	if ft.gold < minClass || in.gold < minClass {
		return false
	}
	stated := s.n - s.notStated
	if stated == 0 || s.covered*20 < stated*19 {
		return false
	}
	return rateOK(ft.tp, ft.tp+ft.fp) && rateOK(ft.tp, ft.tp+ft.fn) && rateOK(in.tp, in.tp+in.fp) && rateOK(in.tp, in.tp+in.fn)
}

func rateOK(num, den int) bool {
	return den > 0 && num*20 >= den*19
}

func (s typeScore) line(minClass int) string {
	ft := s.classes["full-time"]
	in := s.classes["internship"]
	ct := s.classes["contract"]
	stated := s.n - s.notStated
	return fmt.Sprintf("02e job_type corpus=%s view=%s n=%d full_time=%d internship=%d not_stated=%d unknowns=%d pred_full_time=%d pred_internship=%d pred_contract=%d ft_precision=%s ft_recall=%s intern_precision=%s intern_recall=%s accuracy_stated=%s accuracy_all=%s coverage_stated=%s supports_95=%t",
		s.corpus, s.view, s.n, ft.gold, in.gold, s.notStated, s.unknowns, ft.pred, in.pred, ct.pred,
		ratioText(ft.tp, ft.tp+ft.fp), ratioText(ft.tp, ft.tp+ft.fn), ratioText(in.tp, in.tp+in.fp), ratioText(in.tp, in.tp+in.fn),
		ratioText(s.statedCorrect, stated), ratioText(s.statedCorrect+s.abstain, s.n), ratioText(s.covered, stated), s.supports(minClass))
}

func ratioText(num, den int) string {
	if den == 0 {
		return "na"
	}
	return fmt.Sprintf("%.3f", float64(num)/float64(den))
}

func addExperience(f *fieldScore, id string, g expLabel, got parse.Experience) {
	addPresence(f, id, "experience", g.Evidence, g.Stated, got.Known, g.Stated && experienceMatch(g, got))
}

func experienceMatch(g expLabel, got parse.Experience) bool {
	if !got.Known || got.Min != g.Min {
		return false
	}
	if g.Open {
		return got.MaxNil
	}
	return !got.MaxNil && got.Max == g.Max
}

func addMode(f *fieldScore, id string, g modeLabel, mode string, days *int16) {
	if mode == "" {
		mode = "unknown"
	}
	emitted := mode != "unknown" || days != nil
	ok := false
	if !g.Stated {
		ok = mode == "unknown" && days == nil
	} else if mode == g.Mode {
		if g.DaysStated {
			ok = days != nil && int(*days) == g.Days
		} else {
			ok = days == nil
		}
	}
	addPresence(f, id, "work_mode", g.Evidence, g.Stated, emitted, ok)
}

func addFlag(f *fieldScore, id, field string, stated, emitted bool, evidence string) {
	addPresence(f, id, field, evidence, stated, emitted, stated && emitted)
}

func addBatch(f *fieldScore, id string, g batchLabel, got []int16) {
	emitted := len(got) > 0
	ok := g.Stated && yearsEqual(g.Years, got)
	addPresence(f, id, "batch_years", g.Evidence, g.Stated, emitted, ok)
}

func yearsEqual(gold []int, got []int16) bool {
	if len(gold) != len(got) {
		return false
	}
	g := append([]int(nil), gold...)
	sort.Ints(g)
	h := make([]int, len(got))
	for i, v := range got {
		h[i] = int(v)
	}
	sort.Ints(h)
	for i := range g {
		if g[i] != h[i] {
			return false
		}
	}
	return true
}

func addPresence(f *fieldScore, id, field, evidence string, stated, emitted, ok bool) {
	f.labelled++
	if stated {
		f.stated++
	}
	if emitted {
		f.emitted++
	}
	if stated && ok {
		f.correct++
	}
	if (stated && !ok) || (!stated && emitted) {
		got := "absent"
		if emitted {
			got = "emitted"
		}
		f.errors = append(f.errors, fmt.Sprintf("id=%s field=%s stated=%t pred=%s evidence=%q", id, field, stated, got, evidence))
	}
}

func fieldLine(field, corpus string, f fieldScore) string {
	return fmt.Sprintf("02e field=%s corpus=%s labelled=%d stated=%d emitted=%d correct=%d precision=%s recall=%s",
		field, corpus, f.labelled, f.stated, f.emitted, f.correct, ratioText(f.correct, f.emitted), ratioText(f.correct, f.stated))
}

func printEvidenceErrors(corpus string, errs []string) {
	const limit = 8
	n := len(errs)
	show := errs
	if n > limit {
		show = errs[:limit]
	}
	for _, err := range show {
		fmt.Printf("02e error corpus=%s %s\n", corpus, err)
	}
	if n > limit {
		fmt.Printf("02e error corpus=%s more=%d\n", corpus, n-limit)
	}
}

func censusPublicFile(t *testing.T, labels []evidenceRow) {
	t.Helper()
	f, err := os.Open("../filter/testdata/labeled_titles.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	col := map[string]int{}
	for i, h := range records[0] {
		col[strings.TrimSpace(h)] = i
	}
	labelled := map[string]evidenceRow{}
	for _, row := range labels {
		labelled[row.Company+"\n"+row.Title] = row
	}
	var rows, schedule, pay, batch, internRoles, internshipWord int
	for _, rec := range records[1:] {
		rows++
		blob := rec[col["title"]] + "\n" + rec[col["requirements"]]
		key := rec[col["company"]] + "\n" + rec[col["title"]]
		scheduled := strings.Contains(blob, "Job Schedule: Full time") || strings.Contains(blob, "Time Type: Full time") || strings.Contains(blob, "This is a Full time role")
		if scheduled {
			schedule++
			row, ok := labelled[key]
			if !ok || row.JobType != "full-time" {
				t.Errorf("unlabelled full-time schedule %s", rec[col["title"]])
			}
		}
		if payCue.MatchString(blob) {
			pay++
		}
		if batchCue.MatchString(blob) {
			batch++
		}
		if internWord.MatchString(blob) {
			internRoles++
		}
		if strings.Contains(strings.ToLower(blob), "internships") {
			internshipWord++
			if _, ok := labelled[key]; !ok {
				t.Errorf("unlabelled internship lookalike %s", rec[col["title"]])
			}
		}
	}
	fmt.Printf("02e census file=labeled_titles.csv rows=%d schedule_full_time=%d pay_cues=%d batch_cues=%d intern_word=%d internships_word=%d\n",
		rows, schedule, pay, batch, internRoles, internshipWord)
	if pay > 0 || batch > 0 || internRoles > 0 {
		t.Fatal("freeze labels for the new pay, batch, or intern cues before scoring")
	}
}

var (
	payCue     = regexp.MustCompile(`(?i)(?:\blpa\b|\bctc\b|\bstipend\b|₹|\bsalary\b)`)
	batchCue   = regexp.MustCompile(`(?i)(?:\bbatch\b|class of 20\d{2})`)
	internWord = regexp.MustCompile(`(?i)\bintern\b`)
)
