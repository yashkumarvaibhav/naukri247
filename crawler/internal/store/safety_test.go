package store

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func TestSameTextDifferentRolesDoNotShareAnswer(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	plain := "Own design verification and static timing for this block. Review constraints and close timing."
	dv := sample("dv-1", "https://example.com/jobs/dv", "DV")
	dv.Title = "Design Verification Engineer"
	dv.ApplyNorm = "https://example.com/jobs/dv"
	dv.Plain = plain
	dv.Department = "Silicon"
	dv.Subdomains = []string{"hardware_general"}
	sta := sample("sta-1", "https://example.com/jobs/sta", "STA")
	sta.Title = "STA Engineer"
	sta.ApplyNorm = "https://example.com/jobs/sta"
	sta.Plain = plain
	sta.Department = "Silicon"
	sta.Subdomains = []string{"hardware_general"}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{dv, sta},
	}); err != nil {
		t.Fatal(err)
	}
	var hashes int
	if err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT description_hash) FROM jobs.jobs`).Scan(&hashes); err != nil {
		t.Fatal(err)
	}
	if hashes != 1 {
		t.Fatalf("description_hash should stay the plain text, distinct=%d", hashes)
	}
	model := filter.ModelVersion("")
	item := func(p Posting) ClassifyItem {
		return ClassifyItem{
			SourceJobID: p.SourceJobID, Title: p.Title, Department: p.Department, Plain: p.Plain,
			Requirements: p.Plain, Purpose: filter.RouteSubdomains, RulesKeep: true,
			RulesDomains: []string{"hardware_electronics"}, RulesSubdomains: []string{"hardware_general"},
			RulesStage: filter.StageTitle,
		}
	}
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{item(dv), item(sta)},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(exported) != 2 {
		t.Fatalf("export rows=%d, want 2 distinct inference keys", len(exported))
	}
	var dvHash string
	for _, row := range exported {
		if row.Title == "Design Verification Engineer" {
			dvHash = row.DescriptionHash
		}
	}
	if dvHash == "" {
		t.Fatal("dv row missing")
	}
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{
		DescriptionHash: dvHash,
		Text:            `{"keep":true,"domains":["hardware_electronics"],"subdomains":["design_verification"],"confidence":0.9,"reason":"Verification role."}`,
	}}); err != nil {
		t.Fatal(err)
	}
	var staSubs []string
	if err := s.pool.QueryRow(ctx, `SELECT subdomains FROM jobs.jobs WHERE title = 'STA Engineer'`).Scan(&staSubs); err != nil {
		t.Fatal(err)
	}
	if len(staSubs) != 1 || staSubs[0] != "hardware_general" {
		t.Fatalf("STA role took the DV answer: %v", staSubs)
	}
}

func TestModelVersionChangeMissesCache(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("se-1", "https://example.com/jobs/se", "R1")
	p.ApplyNorm = "https://example.com/jobs/se"
	p.Department = "Engineering"
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p},
	}); err != nil {
		t.Fatal(err)
	}
	item := ClassifyItem{
		SourceJobID: p.SourceJobID, Title: p.Title, Department: "Engineering", Plain: p.Plain,
		Requirements: "Build Go APIs.", Purpose: filter.RouteSubdomains, RulesKeep: true,
		RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"}, RulesStage: filter.StageTitle,
	}
	old := "model-old@p1"
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: old,
		Items: []ClassifyItem{item},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, old, 10)
	if err != nil || len(exported) != 1 {
		t.Fatalf("export %v %v", exported, err)
	}
	if _, err := s.ApplyClassify(ctx, old, []RawAnswer{{
		DescriptionHash: exported[0].DescriptionHash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.9,"reason":"APIs."}`,
	}}); err != nil {
		t.Fatal(err)
	}
	next := "model-new@p1"
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: next,
		Items: []ClassifyItem{item},
	}); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM jobs.classify_queue WHERE source_job_id = 'se-1'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status == "done" {
		t.Fatal("a model version change reused the previous answer")
	}
	pending, err := s.ExportClassify(ctx, next, 10)
	if err != nil || len(pending) != 1 {
		t.Fatalf("new version pending=%v %v", pending, err)
	}
}

func TestExpiredTagDoesNotRollbackLiveAnswer(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	dead := sample("dead-1", "https://example.com/jobs/dead", "D")
	dead.ApplyNorm = "https://example.com/jobs/dead"
	dead.Department = "Engineering"
	live := sample("live-1", "https://example.com/jobs/live", "L")
	live.Title = "Backend Engineer"
	live.ApplyNorm = "https://example.com/jobs/live"
	live.Plain = "Build Kotlin services and Kafka pipelines for the billing API."
	live.Department = "Engineering"
	live.Subdomains = []string{"backend"}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{dead, live},
	}); err != nil {
		t.Fatal(err)
	}
	model := filter.ModelVersion("")
	queue := func(p Posting) ClassifyItem {
		return ClassifyItem{
			SourceJobID: p.SourceJobID, Title: p.Title, Department: "Engineering", Plain: p.Plain,
			Requirements: p.Plain, Purpose: filter.RouteSubdomains, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"}, RulesStage: filter.StageTitle,
		}
	}
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{queue(dead), queue(live)},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(exported) != 2 {
		t.Fatalf("export %v %v", exported, err)
	}
	byTitle := map[string]string{}
	for _, row := range exported {
		byTitle[row.Title] = row.DescriptionHash
	}
	hooked := 0
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error {
		hooked++
		return nil
	})
	onlyLive := ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{live},
	}
	if _, err := s.ApplyBoard(ctx, onlyLive); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, onlyLive); err != nil {
		t.Fatal(err)
	}
	if hooked != 1 {
		t.Fatalf("expiry hook ran %d times", hooked)
	}
	stats, err := s.ApplyClassify(ctx, model, []RawAnswer{
		{DescriptionHash: byTitle["Software Engineer"], Text: `{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.4,"reason":"Stale."}`},
		{DescriptionHash: byTitle["Backend Engineer"], Text: `{"keep":true,"domains":["software_it"],"subdomains":["qa_test"],"confidence":0.9,"reason":"Tests."}`},
	})
	if err != nil {
		t.Fatalf("stale answer rolled back the batch: %v", err)
	}
	_ = stats
	var jobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 1 {
		t.Fatalf("jobs=%d", jobs)
	}
	var subs []string
	if err := s.pool.QueryRow(ctx, `SELECT subdomains FROM jobs.jobs`).Scan(&subs); err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 || subs[0] != "qa_test" {
		t.Fatalf("live answer did not apply: %v (stats %+v)", subs, stats)
	}
	var deadJobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE apply_url LIKE '%/dead'`).Scan(&deadJobs); err != nil {
		t.Fatal(err)
	}
	if deadJobs != 0 {
		t.Fatal("expired tagging job was inserted again")
	}
}

func TestVanishedRescueIsNotInserted(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	kept := sample("keep-1", "https://example.com/jobs/keep", "K")
	kept.ApplyNorm = "https://example.com/jobs/keep"
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{kept},
	}); err != nil {
		t.Fatal(err)
	}
	rescue := sample("assoc-1", "https://example.com/jobs/assoc", "A")
	rescue.Title = "Associate"
	rescue.ApplyNorm = "https://example.com/jobs/assoc"
	rescue.Plain = "Map the procurement process for the vendor team."
	rescue.Domains = nil
	rescue.Subdomains = nil
	model := filter.ModelVersion("")
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: rescue.SourceJobID, Title: rescue.Title, Plain: rescue.Plain,
			Requirements: rescue.Plain, Purpose: filter.RouteDecide, RulesKeep: false,
			RulesStage: filter.StageJD, RulesReason: "jd_not_tech", Rescue: &rescue,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	hooked := 0
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error {
		hooked++
		return nil
	})
	full := ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{kept},
	}
	if _, err := s.ApplyBoard(ctx, full); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, full); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	for _, row := range exported {
		if row.Title == "Associate" {
			hash = row.DescriptionHash
		}
	}
	if hash != "" {
		if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{
			DescriptionHash: hash,
			Text:            `{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.8,"reason":"Systems work."}`,
		}}); err != nil {
			t.Fatal(err)
		}
	} else {
		// The queue row was cancelled, so the answer has no pending row. Apply the
		// hash the enqueue stored, if export no longer lists it.
		var stored string
		err := s.pool.QueryRow(ctx, `SELECT encode(inference_key, 'hex') FROM jobs.classify_queue WHERE source_job_id = 'assoc-1'`).Scan(&stored)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{
			DescriptionHash: stored,
			Text:            `{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.8,"reason":"Systems work."}`,
		}}); err != nil {
			t.Fatal(err)
		}
	}
	var jobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE title = 'Associate'`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Fatal("an old answer inserted a listing that had already disappeared")
	}
	if hooked != 0 {
		t.Fatalf("cancelling an unstored rescue ran the expiry hook %d times", hooked)
	}
}

func TestStaleAnswerDoesNotRelabelChangedInput(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("se-1", "https://example.com/jobs/se", "R1")
	p.ApplyNorm = "https://example.com/jobs/se"
	p.Department = "Engineering"
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p},
	}); err != nil {
		t.Fatal(err)
	}
	model := filter.ModelVersion("")
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: p.SourceJobID, Title: p.Title, Department: "Engineering", Plain: p.Plain,
			Requirements: p.Plain, Purpose: filter.RouteSubdomains, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"}, RulesStage: filter.StageTitle,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(exported) != 1 {
		t.Fatalf("export %v %v", exported, err)
	}
	edited := p
	edited.Title = "Backend Engineer"
	edited.Subdomains = []string{"backend"}
	edited.Domains = []string{"software_it"}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{edited},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{
		DescriptionHash: exported[0].DescriptionHash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.7,"reason":"Old title."}`,
	}}); err != nil {
		t.Fatal(err)
	}
	var title string
	var subs []string
	if err := s.pool.QueryRow(ctx, `SELECT title, subdomains FROM jobs.jobs`).Scan(&title, &subs); err != nil {
		t.Fatal(err)
	}
	if title != "Backend Engineer" || len(subs) != 1 || subs[0] != "backend" {
		t.Fatalf("stale answer relabeled the edited job: title=%s subs=%v", title, subs)
	}
}

const keepAI = `{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.7,"reason":"Old title."}`
const dropAnswer = `{"keep":false,"domains":[],"subdomains":[],"confidence":0.9,"reason":"Not a tech role."}`
const keepQA = `{"keep":true,"domains":["software_it"],"subdomains":["qa_test"],"confidence":0.9,"reason":"Tests."}`

func openSecondStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func boardPair(t *testing.T, s *Store) (context.Context, int64, int64, string) {
	t.Helper()
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, companyID, boardID, filter.ModelVersion("")
}

func storeEngineer(t *testing.T, s *Store, ctx context.Context, companyID, boardID int64, id, title, plain string, subs []string) Posting {
	t.Helper()
	p := sample(id, "https://example.com/jobs/"+id, id)
	p.Title = title
	p.ApplyNorm = "https://example.com/jobs/" + id
	p.ApplyURL = p.ApplyNorm
	p.Plain = plain
	p.Department = "Engineering"
	p.Domains = []string{"software_it"}
	p.Subdomains = subs
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p},
	}); err != nil {
		t.Fatal(err)
	}
	return p
}

func queueDecide(t *testing.T, s *Store, ctx context.Context, companyID, boardID int64, model string, p Posting) string {
	t.Helper()
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: p.SourceJobID, Title: p.Title, Department: "Engineering", Plain: p.Plain,
			Requirements: p.Plain, Purpose: filter.RouteDecide, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"},
			RulesStage: filter.StageJD,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range exported {
		if row.Title == p.Title {
			return row.DescriptionHash
		}
	}
	t.Fatalf("export missed %s: %+v", p.Title, exported)
	return ""
}

func editTitle(t *testing.T, s *Store, ctx context.Context, companyID, boardID int64, p Posting, title, plain string, subs []string) Posting {
	t.Helper()
	p.Title = title
	p.Plain = plain
	p.Subdomains = subs
	p.Domains = []string{"software_it"}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{p},
	}); err != nil {
		t.Fatal(err)
	}
	return p
}

func jobState(t *testing.T, s *Store, ctx context.Context, title string) (subs []string, unsure bool) {
	t.Helper()
	err := s.pool.QueryRow(ctx, `SELECT subdomains, tech_unsure FROM jobs.jobs WHERE title = $1`, title).Scan(&subs, &unsure)
	if err != nil {
		t.Fatal(err)
	}
	return subs, unsure
}

func TestStaleKeepLeavesEditedJob(t *testing.T) {
	s := testStore(t)
	ctx, companyID, boardID, model := boardPair(t, s)
	edited := storeEngineer(t, s, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s, ctx, companyID, boardID, model, edited)
	edited = editTitle(t, s, ctx, companyID, boardID, edited, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	live := storeEngineer(t, s, ctx, companyID, boardID, "qa-1", "QA Engineer", "Write automated tests for the billing service.", []string{"qa_test"})
	liveHash := queueDecide(t, s, ctx, companyID, boardID, model, live)
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{
		{DescriptionHash: hash, Text: keepAI},
		{DescriptionHash: liveHash, Text: keepQA},
	}); err != nil {
		t.Fatal(err)
	}
	subs, unsure := jobState(t, s, ctx, edited.Title)
	if len(subs) != 1 || subs[0] != "backend" || unsure {
		t.Fatalf("stale keep changed the edited job: subs=%v unsure=%v", subs, unsure)
	}
	liveSubs, _ := jobState(t, s, ctx, "QA Engineer")
	if len(liveSubs) != 1 || liveSubs[0] != "qa_test" {
		t.Fatalf("live answer did not apply: %v", liveSubs)
	}
}

func TestStaleDropLeavesEditedJob(t *testing.T) {
	s := testStore(t)
	ctx, companyID, boardID, model := boardPair(t, s)
	edited := storeEngineer(t, s, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s, ctx, companyID, boardID, model, edited)
	edited = editTitle(t, s, ctx, companyID, boardID, edited, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	live := storeEngineer(t, s, ctx, companyID, boardID, "qa-1", "QA Engineer", "Write automated tests for the billing service.", []string{"qa_test"})
	liveHash := queueDecide(t, s, ctx, companyID, boardID, model, live)
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{
		{DescriptionHash: hash, Text: dropAnswer},
		{DescriptionHash: liveHash, Text: keepQA},
	}); err != nil {
		t.Fatal(err)
	}
	subs, _ := jobState(t, s, ctx, edited.Title)
	if len(subs) != 1 || subs[0] != "backend" {
		t.Fatalf("stale drop removed or retagged the edited job: %v", subs)
	}
	liveSubs, _ := jobState(t, s, ctx, "QA Engineer")
	if len(liveSubs) != 1 || liveSubs[0] != "qa_test" {
		t.Fatalf("live answer did not apply: %v", liveSubs)
	}
}

func TestStaleInvalidFallbackLeavesEditedJob(t *testing.T) {
	s := testStore(t)
	ctx, companyID, boardID, model := boardPair(t, s)
	edited := storeEngineer(t, s, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s, ctx, companyID, boardID, model, edited)
	editTitle(t, s, ctx, companyID, boardID, edited, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	live := storeEngineer(t, s, ctx, companyID, boardID, "qa-1", "QA Engineer", "Write automated tests for the billing service.", []string{"qa_test"})
	liveHash := queueDecide(t, s, ctx, companyID, boardID, model, live)
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{
		{DescriptionHash: hash, Text: "not json"},
		{DescriptionHash: hash, Text: "still not json"},
		{DescriptionHash: liveHash, Text: keepQA},
	}); err != nil {
		t.Fatal(err)
	}
	subs, unsure := jobState(t, s, ctx, "Backend Engineer")
	if len(subs) != 1 || subs[0] != "backend" || unsure {
		t.Fatalf("invalid fallback restored old labels: subs=%v unsure=%v", subs, unsure)
	}
	liveSubs, _ := jobState(t, s, ctx, "QA Engineer")
	if len(liveSubs) != 1 || liveSubs[0] != "qa_test" {
		t.Fatalf("live answer did not apply: %v", liveSubs)
	}
}

func holdBarrier(phase, want string, entered, release chan struct{}) func(string) {
	var once sync.Once
	return func(got string) {
		if got != want {
			return
		}
		once.Do(func() {
			close(entered)
			<-release
		})
	}
}

func waitEntered(t *testing.T, entered <-chan struct{}) {
	t.Helper()
	select {
	case <-entered:
	case <-time.After(15 * time.Second):
		t.Fatal("transaction barrier was not reached")
	}
}

func TestEnqueueCommitsBeforeOldCancel(t *testing.T) {
	s1 := testStore(t)
	s2 := openSecondStore(t)
	ctx, companyID, boardID, model := boardPair(t, s1)
	p := storeEngineer(t, s1, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s1, ctx, companyID, boardID, model, p)
	entered := make(chan struct{})
	release := make(chan struct{})
	s1.classifyBarrier = holdBarrier("writer-before-lock", "writer-before-lock", entered, release)
	errc := make(chan error, 1)
	go func() {
		_, err := s1.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: hash, Text: keepAI}})
		errc <- err
	}()
	waitEntered(t, entered)
	edited := editTitle(t, s2, ctx, companyID, boardID, p, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	if err := s2.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: edited.SourceJobID, Title: edited.Title, Department: "Engineering", Plain: edited.Plain,
			Requirements: edited.Plain, Purpose: filter.RouteDecide, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"backend"}, RulesStage: filter.StageJD,
		}},
	}); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	subs, _ := jobState(t, s1, ctx, "Backend Engineer")
	if len(subs) != 1 || subs[0] != "backend" {
		t.Fatalf("old keep landed on the edited job: %v", subs)
	}
	var status, key string
	if err := s1.pool.QueryRow(ctx, `SELECT status, encode(inference_key, 'hex') FROM jobs.classify_queue WHERE source_job_id = 'se-1'`).Scan(&status, &key); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("old cancel removed the new queue row: status=%s", status)
	}
	if key == hash {
		t.Fatal("queue kept the old inference key")
	}
}

func TestOldCancelCommitsBeforeEnqueue(t *testing.T) {
	s1 := testStore(t)
	s2 := openSecondStore(t)
	ctx, companyID, boardID, model := boardPair(t, s1)
	p := storeEngineer(t, s1, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s1, ctx, companyID, boardID, model, p)
	edited := editTitle(t, s1, ctx, companyID, boardID, p, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	applyEntered := make(chan struct{})
	applyRelease := make(chan struct{})
	enqEntered := make(chan struct{})
	enqRelease := make(chan struct{})
	s1.classifyBarrier = holdBarrier("writer-before-lock", "writer-before-lock", applyEntered, applyRelease)
	s2.classifyBarrier = holdBarrier("writer-before-lock", "writer-before-lock", enqEntered, enqRelease)
	errc := make(chan error, 1)
	go func() {
		_, err := s1.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: hash, Text: dropAnswer}})
		errc <- err
	}()
	waitEntered(t, applyEntered)
	go func() {
		err := s2.EnqueueClassify(ctx, ClassifyBatch{
			BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
			Items: []ClassifyItem{{
				SourceJobID: edited.SourceJobID, Title: edited.Title, Department: "Engineering", Plain: edited.Plain,
				Requirements: edited.Plain, Purpose: filter.RouteDecide, RulesKeep: true,
				RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"backend"}, RulesStage: filter.StageJD,
			}},
		})
		errc <- err
	}()
	waitEntered(t, enqEntered)
	close(applyRelease)
	if err := <-errc; err != nil {
		close(enqRelease)
		t.Fatal(err)
	}
	close(enqRelease)
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	subs, _ := jobState(t, s1, ctx, "Backend Engineer")
	if len(subs) != 1 || subs[0] != "backend" {
		t.Fatalf("old drop removed the edited job: %v", subs)
	}
	var status string
	if err := s1.pool.QueryRow(ctx, `SELECT status FROM jobs.classify_queue WHERE source_job_id = 'se-1'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("new enqueue stayed %s", status)
	}
}

func TestJobEditCommitsBeforeRelabel(t *testing.T) {
	s1 := testStore(t)
	s2 := openSecondStore(t)
	ctx, companyID, boardID, model := boardPair(t, s1)
	p := storeEngineer(t, s1, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s1, ctx, companyID, boardID, model, p)
	entered := make(chan struct{})
	release := make(chan struct{})
	s1.classifyBarrier = holdBarrier("writer-before-lock", "writer-before-lock", entered, release)
	errc := make(chan error, 1)
	go func() {
		_, err := s1.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: hash, Text: keepAI}})
		errc <- err
	}()
	waitEntered(t, entered)
	editTitle(t, s2, ctx, companyID, boardID, p, "Backend Engineer", "Build Kotlin services.", []string{"backend"})
	close(release)
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	subs, _ := jobState(t, s1, ctx, "Backend Engineer")
	if len(subs) != 1 || subs[0] != "backend" {
		t.Fatalf("old labels won after the job changed: %v", subs)
	}
}

func TestPruneTerminalQueueKeepsPendingAndFingerprints(t *testing.T) {
	s := testStore(t)
	ctx, companyID, boardID, model := boardPair(t, s)
	if TerminalQueueRetention != 14*24*time.Hour {
		t.Fatalf("retention %s", TerminalQueueRetention)
	}
	live := storeEngineer(t, s, ctx, companyID, boardID, "live-1", "Backend Engineer", "Build Go APIs.", []string{"backend"})
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: live.SourceJobID, Title: live.Title, Department: "Engineering", Plain: live.Plain,
			Requirements: live.Plain, Purpose: filter.RouteSubdomains, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"backend"}, RulesStage: filter.StageTitle,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.classify_queue (
			board_id, source_job_id, inference_key, title, purpose, rules_keep, status, model_version, payload, answered_at)
		VALUES
			($1, 'old-done', decode($2, 'hex'), 'Old', 'decide', true, 'done', $3, '{"plain":"secret"}', now() - interval '2 hours'),
			($1, 'new-done', decode($2, 'hex'), 'New', 'decide', true, 'done', $3, '{"plain":"secret"}', now()),
			($1, 'old-cancel', decode($2, 'hex'), 'Cancel', 'decide', false, 'cancelled', $3, '{"plain":"secret"}', now() - interval '2 hours'),
			($1, 'old-fallback', decode($2, 'hex'), 'Fallback', 'decide', true, 'fallback', $3, '{"plain":"secret"}', now() - interval '2 hours')`,
		boardID, "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff", model); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.classify_queue SET enqueued_at = now() - interval '30 days', payload = '{"plain":"keep"}'
		WHERE source_job_id = 'live-1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.expired_jobs (company_name, platform, source_job_id)
		VALUES ('Acme', 'greenhouse', 'finger')`); err != nil {
		t.Fatal(err)
	}
	n, err := s.PruneClassifyQueue(ctx, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("pruned %d", n)
	}
	var pending, payload string
	if err := s.pool.QueryRow(ctx, `SELECT status, payload::text FROM jobs.classify_queue WHERE source_job_id = 'live-1'`).Scan(&pending, &payload); err != nil {
		t.Fatal(err)
	}
	if pending != "pending" || !strings.Contains(payload, "keep") {
		t.Fatalf("pending work changed: %s %s", pending, payload)
	}
	var recent int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.classify_queue WHERE source_job_id = 'new-done'`).Scan(&recent); err != nil || recent != 1 {
		t.Fatalf("recent terminal row: %d %v", recent, err)
	}
	var prints int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id = 'finger'`).Scan(&prints); err != nil || prints != 1 {
		t.Fatalf("fingerprint %d %v", prints, err)
	}
}

func releaseOnce(ch chan struct{}) func() {
	var once sync.Once
	return func() { once.Do(func() { close(ch) }) }
}

func waitAdvisoryWaiter(t *testing.T, s *Store, ctx context.Context) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		err := s.pool.QueryRow(ctx, `
			SELECT count(*) FROM pg_locks
			WHERE locktype = 'advisory' AND classid = $1::int AND objid = $2::int AND NOT granted`,
			writerLockClass, writerLockObj).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("waiting writer did not block on the advisory lock")
}

func startWriter(t *testing.T, wg *sync.WaitGroup, errc chan error, fn func() error) {
	t.Helper()
	wg.Add(1)
	go func() {
		defer wg.Done()
		errc <- fn()
	}()
}

func waitWriters(t *testing.T, errc <-chan error, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case err := <-errc:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(15 * time.Second):
			t.Fatal("writer did not finish")
		}
	}
}

func TestInvalidFallbackCommitsBeforeEnqueueResumes(t *testing.T) {
	s1 := testStore(t)
	s2 := openSecondStore(t)
	ctx, companyID, boardID, model := boardPair(t, s1)
	p := storeEngineer(t, s1, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s1, ctx, companyID, boardID, model, p)
	if _, err := s1.pool.Exec(ctx, `
		UPDATE jobs.classify_queue
		SET attempts = 1, payload = '{"plain":"rescue me"}'::jsonb
		WHERE source_job_id = 'se-1'`); err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	releaseCh := make(chan struct{})
	release := releaseOnce(releaseCh)
	var wg sync.WaitGroup
	t.Cleanup(func() {
		release()
		wg.Wait()
	})
	s1.classifyBarrier = holdBarrier("writer-locked", "writer-locked", entered, releaseCh)
	errc := make(chan error, 2)
	startWriter(t, &wg, errc, func() error {
		_, err := s1.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: hash, Text: "not json"}})
		return err
	})
	waitEntered(t, entered)
	readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	exported, err := s2.ExportClassify(readCtx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(exported) != 1 {
		t.Fatalf("reader blocked or missed the pending row: %d", len(exported))
	}
	startWriter(t, &wg, errc, func() error {
		return s2.EnqueueClassify(ctx, ClassifyBatch{
			BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
			Items: []ClassifyItem{{
				SourceJobID: p.SourceJobID, Title: "Platform Engineer", Department: "Engineering",
				Plain: "Own the Kubernetes platform and the deployment pipeline.", Requirements: "Own the Kubernetes platform and the deployment pipeline.",
				Purpose: filter.RouteDecide, RulesKeep: true, RulesDomains: []string{"software_it"},
				RulesSubdomains: []string{"backend"}, RulesStage: filter.StageJD,
			}},
		})
	})
	waitAdvisoryWaiter(t, s1, ctx)
	release()
	waitWriters(t, errc, 2)
	var status, key string
	var attempts int
	var payloadNull bool
	if err := s1.pool.QueryRow(ctx, `
		SELECT status, encode(inference_key, 'hex'), attempts, payload IS NULL
		FROM jobs.classify_queue WHERE source_job_id = 'se-1'`).Scan(&status, &key, &attempts, &payloadNull); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || key == hash || attempts != 0 || !payloadNull {
		t.Fatalf("enqueue did not resume after fallback: status=%s keyChanged=%v attempts=%d payloadNull=%v", status, key != hash, attempts, payloadNull)
	}
	assertJobAndSource(t, s1, ctx, "Software Engineer", []string{"software_general"}, true)
}

func TestChangedBoardCommitsBeforeRelabelResumes(t *testing.T) {
	s1 := testStore(t)
	s2 := openSecondStore(t)
	ctx, companyID, boardID, model := boardPair(t, s1)
	p := storeEngineer(t, s1, ctx, companyID, boardID, "se-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	hash := queueDecide(t, s1, ctx, companyID, boardID, model, p)
	if _, err := s1.pool.Exec(ctx, `
		UPDATE jobs.classify_queue SET payload = '{"plain":"rescue me"}'::jsonb
		WHERE source_job_id = 'se-1'`); err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	releaseCh := make(chan struct{})
	release := releaseOnce(releaseCh)
	var wg sync.WaitGroup
	t.Cleanup(func() {
		release()
		wg.Wait()
	})
	s1.classifyBarrier = holdBarrier("writer-locked", "writer-locked", entered, releaseCh)
	errc := make(chan error, 2)
	next := p
	next.Title = "Backend Engineer"
	next.Plain = "Build Kotlin services."
	next.Domains = []string{"software_it"}
	next.Subdomains = []string{"backend"}
	startWriter(t, &wg, errc, func() error {
		_, err := s1.ApplyBoard(ctx, ApplyInput{
			BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
			Postings: []Posting{next},
		})
		return err
	})
	waitEntered(t, entered)
	startWriter(t, &wg, errc, func() error {
		_, err := s2.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: hash, Text: keepAI}})
		return err
	})
	waitAdvisoryWaiter(t, s1, ctx)
	release()
	waitWriters(t, errc, 2)
	assertJobAndSource(t, s1, ctx, "Backend Engineer", []string{"backend"}, false)
	var status string
	var payloadNull bool
	if err := s1.pool.QueryRow(ctx, `
		SELECT status, payload IS NULL FROM jobs.classify_queue WHERE source_job_id = 'se-1'`).Scan(&status, &payloadNull); err != nil {
		t.Fatal(err)
	}
	if status != "cancelled" || !payloadNull {
		t.Fatalf("stale relabel after the board commit: status=%s payloadNull=%v", status, payloadNull)
	}
	var ai int
	if err := s1.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE 'ai_ml' = ANY(subdomains)`).Scan(&ai); err != nil || ai != 0 {
		t.Fatalf("model labels landed: %d %v", ai, err)
	}
}

func TestExpireClearsPendingRescuePayload(t *testing.T) {
	s := testStore(t)
	ctx, companyID, boardID, model := boardPair(t, s)
	kept := storeEngineer(t, s, ctx, companyID, boardID, "keep-1", "Backend Engineer", "Build Go APIs.", []string{"backend"})
	dying := storeEngineer(t, s, ctx, companyID, boardID, "old-1", "Software Engineer", "Build Go APIs.", []string{"software_general"})
	body := dying
	body.Plain = "rescue payload text"
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: dying.SourceJobID, Title: dying.Title, Department: "Engineering", Plain: dying.Plain,
			Requirements: dying.Plain, Purpose: filter.RouteDecide, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"},
			RulesStage: filter.StageJD, Rescue: &body,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	var payload string
	if err := s.pool.QueryRow(ctx, `SELECT payload::text FROM jobs.classify_queue WHERE source_job_id = 'old-1'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload, "rescue payload text") {
		t.Fatalf("payload %s", payload)
	}
	miss := ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{kept},
	}
	if _, err := s.ApplyBoard(ctx, miss); err != nil {
		t.Fatal(err)
	}
	var status string
	var cleared bool
	if err := s.pool.QueryRow(ctx, `SELECT status, payload IS NULL FROM jobs.classify_queue WHERE source_job_id = 'old-1'`).Scan(&status, &cleared); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || cleared {
		t.Fatalf("first miss status=%s cleared=%v", status, cleared)
	}
	if _, err := s.ApplyBoard(ctx, miss); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT status, payload IS NULL FROM jobs.classify_queue WHERE source_job_id = 'old-1'`).Scan(&status, &cleared); err != nil {
		t.Fatal(err)
	}
	if status != "cancelled" || !cleared {
		t.Fatalf("expired queue status=%s cleared=%v", status, cleared)
	}
	var gone, keptN int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE title = 'Software Engineer'`).Scan(&gone); err != nil || gone != 0 {
		t.Fatalf("expired job left: %d %v", gone, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE title = 'Backend Engineer'`).Scan(&keptN); err != nil || keptN != 1 {
		t.Fatalf("kept job %d %v", keptN, err)
	}
}

func assertJobAndSource(t *testing.T, s *Store, ctx context.Context, title string, subs []string, unsure bool) {
	t.Helper()
	var got []string
	var gotUnsure, same bool
	err := s.pool.QueryRow(ctx, `
		SELECT j.subdomains, j.tech_unsure, j.content_hash = s.content_hash
		FROM jobs.jobs j
		JOIN jobs.job_sources s ON s.job_id = j.id
		WHERE j.title = $1`, title).Scan(&got, &gotUnsure, &same)
	if err != nil {
		t.Fatal(err)
	}
	if !same || gotUnsure != unsure || len(got) != len(subs) {
		t.Fatalf("job %s subs=%v unsure=%v sameHash=%v", title, got, gotUnsure, same)
	}
	for i := range subs {
		if got[i] != subs[i] {
			t.Fatalf("job %s subs=%v", title, got)
		}
	}
}
