package filter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvidenceKind(t *testing.T) {
	if EvidenceKind("") != EvidenceMissing || EvidenceKind("Build APIs.") != EvidenceMissing {
		t.Fatal("short text should be missing")
	}
	about := "We are passionate about our mission. For more than 25 years our company has changed how people use computers. " +
		"Equal opportunity employer. We consider applicants without regard to race, color, religion, sex, or veteran status. " +
		"This legacy of innovation is fueled by great technology and a unique culture."
	if !ThinEvidence(about) || EvidenceKind(about) != EvidenceBoilerplate {
		t.Fatalf("boilerplate kind %s thin %v", EvidenceKind(about), ThinEvidence(about))
	}
	rich := "Requirements\nBuild platform services with Kubernetes, Docker, and Terraform.\n" +
		"Responsibilities\nOwn the CI/CD pipelines and the cloud accounts. The work is the production platform, the release process, and the on-call rotation for those services."
	if ThinEvidence(rich) || EvidenceKind(rich) != EvidenceRole {
		t.Fatalf("rich kind %s", EvidenceKind(rich))
	}
	unsectioned := "Hands-on Kubernetes, Docker, and Terraform. Design the cloud platform and the release pipelines for the product. " +
		"Five years of infrastructure work. On-call for the production clusters and the accounts those services run in. This paragraph is the whole posting and it has no section heading."
	if ThinEvidence(unsectioned) {
		t.Fatal("unsectioned skills should count as role text")
	}
}

func TestRestoreThinTitleLeavesRichTextAndDrops(t *testing.T) {
	rich := "Requirements\nBuild platform services with Kubernetes, Docker, and Terraform.\n" +
		"Responsibilities\nOwn the CI/CD pipelines and the cloud accounts. The work is the production platform, the release process, and the on-call rotation for those services."
	model := Decision{Keep: true, Stage: "model", Domains: []string{DomainSoftware}, Subdomains: []string{"ai_ml"}}
	if got := RestoreThinTitle("Backend Engineer", rich, model); !sameSet(got.Subdomains, []string{"ai_ml"}) || !got.Keep {
		t.Fatalf("rich text changed %+v", got)
	}
	dropped := Decision{Stage: "model", DropReason: "model"}
	if got := RestoreThinTitle("Data Scientist", "", dropped); got.Keep || got.DropReason != "model" {
		t.Fatalf("drop changed %+v", got)
	}
	about := "We are passionate about our mission. For more than 25 years our company has changed how people use computers. " +
		"Equal opportunity employer. We consider applicants without regard to race, color, religion, sex, or veteran status."
	got := RestoreThinTitle("Backend Engineer", about, model)
	if !got.Keep || !sameSet(got.Subdomains, []string{"backend"}) {
		t.Fatalf("thin title %+v", got)
	}
	unclear := RestoreThinTitle("Associate", about, model)
	if !sameSet(unclear.Subdomains, []string{"ai_ml"}) {
		t.Fatalf("unclear title should stay %+v", unclear)
	}
	swapped := TagsFromModel(model, []string{"backend", "backend"})
	if !swapped.Keep || !sameSet(swapped.Subdomains, []string{"backend"}) || !sameSet(swapped.Domains, []string{DomainSoftware}) {
		t.Fatalf("retagged %+v", swapped)
	}
	if TagsFromModel(dropped, []string{"backend"}).Keep {
		t.Fatal("drop grew tags")
	}
}

func TestEditSavedTagsUsesTitleAndSkillCounts(t *testing.T) {
	model := Decision{Keep: true, Subdomains: []string{"backend", "frontend"}, Domains: []string{DomainSoftware}}
	got := EditSavedTags("Full Stack Engineer", "Ship the UI and the APIs.", model)
	if !sameSet(got.Subdomains, []string{"full_stack"}) {
		t.Fatalf("full stack %+v", got.Subdomains)
	}
	lead := Decision{Keep: true, Subdomains: []string{"engineering_management", "solutions_architecture"}}
	got = EditSavedTags("Solutions Architect", "Design the system the customer will run.", lead)
	if contains(got.Subdomains, "engineering_management") || !contains(got.Subdomains, "solutions_architecture") {
		t.Fatalf("leadership %+v", got.Subdomains)
	}
	drop := Decision{DropReason: "model"}
	if EditSavedTags("Backend Engineer", "Build APIs.", drop).Keep {
		t.Fatal("drop changed")
	}
}

func TestThinTitleReplay(t *testing.T) {
	root := os.Getenv("N247_REPLAY_ROOT")
	if root == "" {
		t.Skip("N247_REPLAY_ROOT is not set")
	}
	rows, answers, valid := loadSavedDevelopment(t, root)
	base := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return p3
	})
	got := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return RestoreThinTitle(row.Title, row.Requirements, p3)
	})
	if got.TP != base.TP || got.FP != base.FP || got.FN != base.FN {
		t.Fatalf("keep changed base %s got %s", base.String(), got.String())
	}
	var changed, thinKeep int
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		p3 := combined(row, rules, answers, valid)
		if p3.Keep && ThinEvidence(row.Requirements) {
			thinKeep++
		}
		next := RestoreThinTitle(row.Title, row.Requirements, p3)
		if next.Keep != p3.Keep {
			t.Fatalf("id %d keep changed", row.Index)
		}
		if !sameSet(next.Subdomains, p3.Subdomains) {
			changed++
			if !ThinEvidence(row.Requirements) {
				t.Fatalf("id %d changed despite role text", row.Index)
			}
			t.Logf("dev id=%d title=%s gold=%s p3=%s title_stage=%s", row.Index, row.Title, join(row.WantSubs), join(p3.Subdomains), join(next.Subdomains))
		}
	}
	t.Logf("p3 %s", base.String())
	t.Logf("thin-title %s changed=%d thin_keeps=%d", got.String(), changed, thinKeep)
}

func TestBenchmarkEvidenceSplit(t *testing.T) {
	if os.Getenv("N247_ERROR_SPLIT") == "" {
		t.Skip("N247_ERROR_SPLIT is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	if root == "" {
		t.Fatal("N247_REPLAY_ROOT is required with N247_ERROR_SPLIT")
	}
	csvPath := "testdata/labeled_titles.csv"
	promptPath := filepath.Join(root, "out/01f-q/bench-p3/prompts.jsonl")
	resultPath := filepath.Join(root, "out/01f-q/bench-p3-try1/results.jsonl")
	for _, pair := range []struct{ path, want string }{
		{csvPath, "8dacd010c77c51a43068cd9b487bf94f5d2b1c08c81151499056069efebce327"},
		{promptPath, "39c92eead7a975fc7737a8d6f50fad591a7ff13b51f6b19720510bb85866357a"},
		{resultPath, "e7ec8c47acda6733d1d05773874cc9098a512d09322b8d1db288d54db23dacaa"},
	} {
		if sha256File(t, pair.path) != pair.want {
			t.Fatalf("hash %s", pair.path)
		}
	}
	rows := loadReplayRows(t, csvPath)
	prompts := loadReplayPrompts(t, promptPath)
	answers, valid := loadReplayAnswers(t, resultPath)
	body := mustRead(t, csvPath)
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if err := ValidatePromptSet(rows, model, DatasetSHA(body), prompts); err != nil {
		t.Fatal(err)
	}
	classKeep := map[string]int{}
	classErr := map[string]int{}
	var errRows int
	for _, row := range rows {
		if !row.WantKeep {
			continue
		}
		kind := EvidenceKind(row.Requirements)
		classKeep[kind]++
		rules := Classify(row.Title, row.Department, row.Requirements)
		p3 := combined(row, rules, answers, valid)
		tagsDiffer := !sameSet(p3.Subdomains, row.WantSubs)
		keepDiffer := p3.Keep != row.WantKeep
		if !tagsDiffer && !keepDiffer {
			continue
		}
		errRows++
		classErr[kind]++
		t.Logf("err id=%d class=%s route=%s keep_model=%v runes=%d title=%s", row.Index, kind, Route(rules), p3.Keep, len([]rune(row.Requirements)), row.Title)
		t.Logf("  gold=%s p3=%s", join(row.WantSubs), join(p3.Subdomains))
	}
	var keepMiss, falseKeep int
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		p3 := combined(row, rules, answers, valid)
		if row.WantKeep && !p3.Keep {
			keepMiss++
			t.Logf("keep-miss id=%d class=%s title=%s gold=%s", row.Index, EvidenceKind(row.Requirements), row.Title, join(row.WantSubs))
		}
		if !row.WantKeep && p3.Keep {
			falseKeep++
			t.Logf("false-keep id=%d class=%s title=%s p3=%s", row.Index, EvidenceKind(row.Requirements), row.Title, join(p3.Subdomains))
		}
	}
	t.Logf("gold_keeps_by_class %v", classKeep)
	t.Logf("tag_or_keep_errors %d by_class %v keep_miss=%d false_keep=%d", errRows, classErr, keepMiss, falseKeep)
}

func loadSavedDevelopment(t *testing.T, root string) ([]BenchRow, map[int]Answer, map[int]bool) {
	t.Helper()
	csvPath := filepath.Join(root, "app/docs/reports/01f-q-dev-labelled.csv")
	promptPath := filepath.Join(root, "out/01f-q/p3/dev-prompts.jsonl")
	resultPath := filepath.Join(root, "out/01f-q/p3-try2/dev-results.jsonl")
	for _, pair := range []struct{ path, want string }{
		{csvPath, "b78235e9ad5192f0370eddb5906058ec304a3cc35f03adc16d8a635ee08fa089"},
		{promptPath, "282091b72f56aa6192fe72896c7fd5b1b1d660af8e9440ddf4c037a66bfbb796"},
		{resultPath, "9fbac7257d0046c5ff742109175517d77640d8e5b3258303826273c3c493a81b"},
	} {
		if sha256File(t, pair.path) != pair.want {
			t.Fatalf("hash %s", pair.path)
		}
	}
	rows := loadReplayRows(t, csvPath)
	prompts := loadReplayPrompts(t, promptPath)
	answers, valid := loadReplayAnswers(t, resultPath)
	body := mustRead(t, csvPath)
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if err := ValidatePromptSet(rows, model, DatasetSHA(body), prompts); err != nil {
		t.Fatal(err)
	}
	return rows, answers, valid
}

func TestFreshDevelopmentThinTitle(t *testing.T) {
	if os.Getenv("N247_S_DEV") == "" {
		t.Skip("N247_S_DEV is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	base := filepath.Join(root, "01f-s")
	csvPath := filepath.Join(base, "docs/reports/01f-s-dev-labelled.csv")
	promptPath := filepath.Join(base, "out/p3-dev/prompts.jsonl")
	resultPath := filepath.Join(base, "out/p3-dev/results.jsonl")
	for _, pair := range []struct{ path, want string }{
		{csvPath, "614086a80a2a2afadd26c9bd4ab07b59ef084683389a0189bf36c2ecc31f7ab3"},
		{promptPath, "79825ec5c14bdeb0250f842300d98c735eeb22d293a227d90b2406eb809aba87"},
		{resultPath, "c1a9e5e011aaa3010fcd9e630a6943d030ea43039b8bc1cc8e2014030bc23709"},
	} {
		if sha256File(t, pair.path) != pair.want {
			t.Fatalf("hash %s", pair.path)
		}
	}
	rows := loadReplayRows(t, csvPath)
	prompts := loadReplayPrompts(t, promptPath)
	answers, valid := loadReplayAnswers(t, resultPath)
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if err := ValidatePromptSet(rows, model, DatasetSHA(mustRead(t, csvPath)), prompts); err != nil {
		t.Fatal(err)
	}
	baseScore := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision { return p3 })
	got := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return RestoreThinTitle(row.Title, row.Requirements, p3)
	})
	t.Logf("p3 %s", baseScore.String())
	t.Logf("thin-title %s", got.String())
}
