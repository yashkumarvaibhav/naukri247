package filter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exports and scores are for the LSA follow-up. CI skips both.
// The scorer uses the same keep/drop as saved p3 and only swaps tags.

type lsaRow struct {
	ID           int      `json:"id"`
	Title        string   `json:"title"`
	Department   string   `json:"department"`
	Requirements string   `json:"requirements"`
	Route        string   `json:"route"`
	P3Keep       bool     `json:"p3_keep"`
	P3Subs       []string `json:"p3_subs"`
	GoldKeep     bool     `json:"gold_keep"`
	GoldSubs     []string `json:"gold_subs"`
	GoldDomains  []string `json:"gold_domains"`
}

func TestExportDecisionsForLSA(t *testing.T) {
	dir := os.Getenv("N247_LSA_EXPORT")
	if dir == "" {
		t.Skip("N247_LSA_EXPORT is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	qRows, qDec := loadQ(t, root)
	sRows, sDec := loadS(t, root)
	writeExport(t, filepath.Join(dir, "q.jsonl"), qRows, qDec)
	writeExport(t, filepath.Join(dir, "s.jsonl"), sRows, sDec)
}

func TestScoreLSAPredictions(t *testing.T) {
	predPath := os.Getenv("N247_LSA_PRED")
	if predPath == "" {
		t.Skip("N247_LSA_PRED is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	var rows []BenchRow
	var decisions map[int]Decision
	switch os.Getenv("N247_LSA_SPLIT") {
	case "q":
		rows, decisions = loadQ(t, root)
	case "s":
		rows, decisions = loadS(t, root)
	default:
		t.Fatal("N247_LSA_SPLIT must be q or s")
	}
	pred := loadPred(t, predPath)
	var tp, fp, fn, dHit, dN, subTP, subFP, subFN int
	for _, row := range rows {
		base := decisions[row.Index]
		got := TagsFromModel(base, pred[row.Index])
		switch {
		case row.WantKeep && got.Keep:
			tp++
		case !row.WantKeep && got.Keep:
			fp++
		case row.WantKeep && !got.Keep:
			fn++
		}
		if row.WantKeep {
			dN++
			if sameSet(got.Domains, row.WantDomains) {
				dHit++
			}
			a, b, c := micro(got.Subdomains, row.WantSubs)
			subTP += a
			subFP += b
			subFN += c
		}
	}
	got := Score{
		Precision: ratio(tp, tp+fp), Recall: ratio(tp, tp+fn),
		Domain: ratio(dHit, dN), SubdomainF1: microF1(subTP, subFP, subFN),
		TP: tp, FP: fp, FN: fn, DomainHit: dHit, DomainN: dN,
		SubTP: subTP, SubFP: subFP, SubFN: subFN,
	}
	t.Logf("%s", got.String())
}

func loadQ(t *testing.T, root string) ([]BenchRow, map[int]Decision) {
	t.Helper()
	rows, answers, valid := loadSavedDevelopment(t, root)
	return rows, decisionsOf(rows, answers, valid)
}

func loadS(t *testing.T, root string) ([]BenchRow, map[int]Decision) {
	t.Helper()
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
	return rows, decisionsOf(rows, answers, valid)
}

func decisionsOf(rows []BenchRow, answers map[int]Answer, valid map[int]bool) map[int]Decision {
	out := map[int]Decision{}
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		out[row.Index] = combined(row, rules, answers, valid)
	}
	return out
}

func writeExport(t *testing.T, path string, rows []BenchRow, decisions map[int]Decision) {
	t.Helper()
	f, err := os.Create(path) // #nosec G304 -- path is the export directory named by the test.
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		got := decisions[row.Index]
		rec := lsaRow{
			ID: row.Index, Title: row.Title, Department: row.Department, Requirements: row.Requirements,
			Route: Route(rules), P3Keep: got.Keep, P3Subs: append([]string(nil), got.Subdomains...),
			GoldKeep: row.WantKeep, GoldSubs: append([]string(nil), row.WantSubs...),
			GoldDomains: append([]string(nil), row.WantDomains...),
		}
		b, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(append(b, '\n')); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("wrote %s", path)
}

func TestCollapseStack(t *testing.T) {
	if !sameSet(CollapseStack([]string{"backend", "frontend", "devops_cloud"}), []string{"devops_cloud", "full_stack"}) {
		t.Fatal("split")
	}
	if !sameSet(CollapseStack([]string{"full_stack", "backend", "software_general"}), []string{"full_stack"}) {
		t.Fatal("covered")
	}
	if !sameSet(CollapseStack([]string{"backend"}), []string{"backend"}) {
		t.Fatal("single")
	}
}
func loadBenchDecisions(t *testing.T, root string) ([]BenchRow, map[int]Decision) {
	t.Helper()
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
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if err := ValidatePromptSet(rows, model, DatasetSHA(mustRead(t, csvPath)), prompts); err != nil {
		t.Fatal(err)
	}
	return rows, decisionsOf(rows, answers, valid)
}

func TestEditSavedTagsOnBenchmark(t *testing.T) {
	if os.Getenv("N247_EDIT_BENCH") == "" {
		t.Skip("N247_EDIT_BENCH is not set")
	}
	rows, decisions := loadBenchDecisions(t, os.Getenv("N247_REPLAY_ROOT"))
	p3 := map[int][]string{}
	edited := map[int][]string{}
	for _, row := range rows {
		base := decisions[row.Index]
		p3[row.Index] = append([]string(nil), base.Subdomains...)
		edited[row.Index] = EditSavedTags(row.Title, row.Requirements, base).Subdomains
	}
	p3Score := scoreTagMap(rows, decisions, p3)
	editScore := scoreTagMap(rows, decisions, edited)
	t.Logf("p3 %s", p3Score.String())
	t.Logf("edit %s", editScore.String())
	extra, miss := map[string]int{}, map[string]int{}
	for _, row := range rows {
		if !row.WantKeep {
			continue
		}
		got := TagsFromModel(decisions[row.Index], edited[row.Index])
		have := map[string]struct{}{}
		for _, s := range got.Subdomains {
			have[s] = struct{}{}
		}
		gold := map[string]struct{}{}
		for _, s := range row.WantSubs {
			gold[s] = struct{}{}
			if _, ok := have[s]; !ok {
				miss[s]++
			}
		}
		for s := range have {
			if _, ok := gold[s]; !ok {
				extra[s]++
			}
		}
	}
	t.Logf("edit extra=%v miss=%v", extra, miss)
}

func TestBlindEdit(t *testing.T) {
	if os.Getenv("N247_BLIND") == "" {
		t.Skip("N247_BLIND is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	base := filepath.Join(root, "01f-s")
	csvPath := filepath.Join(base, "docs/reports/01f-s-blind-labelled.csv")
	promptPath := filepath.Join(base, "out/blind/prompts.jsonl")
	resultPath := filepath.Join(base, "out/blind/results.jsonl")
	if sha256File(t, csvPath) != "72083e0c29dfdf55d78c2a756524040b2a9cbd2b89321d262cf6180d98a89c17" {
		t.Fatal("blind csv hash")
	}
	rows := loadReplayRows(t, csvPath)
	prompts := loadReplayPrompts(t, promptPath)
	answers, valid := loadReplayAnswers(t, resultPath)
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if err := ValidatePromptSet(rows, model, DatasetSHA(mustRead(t, csvPath)), prompts); err != nil {
		t.Fatal(err)
	}
	decisions := decisionsOf(rows, answers, valid)
	p3 := map[int][]string{}
	edited := map[int][]string{}
	for _, row := range rows {
		baseDec := decisions[row.Index]
		p3[row.Index] = append([]string(nil), baseDec.Subdomains...)
		edited[row.Index] = EditSavedTags(row.Title, row.Requirements, baseDec).Subdomains
	}
	t.Logf("blind p3 %s", scoreTagMap(rows, decisions, p3).String())
	t.Logf("blind edit %s", scoreTagMap(rows, decisions, edited).String())
	for _, row := range rows {
		base := decisions[row.Index]
		got := EditSavedTags(row.Title, row.Requirements, base)
		if row.WantKeep == got.Keep && sameSet(got.Subdomains, row.WantSubs) && (!row.WantKeep || sameSet(got.Domains, row.WantDomains)) {
			continue
		}
		t.Logf("blind id=%d keep %v->%v gold=%s pred=%s | %s", row.Index, row.WantKeep, got.Keep, join(row.WantSubs), join(got.Subdomains), row.Title)
	}
}

func TestEditSavedTagsOnDevelopment(t *testing.T) {
	if os.Getenv("N247_EDIT") == "" {
		t.Skip("N247_EDIT is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	for _, split := range []string{"q", "s"} {
		var rows []BenchRow
		var decisions map[int]Decision
		if split == "q" {
			rows, decisions = loadQ(t, root)
		} else {
			rows, decisions = loadS(t, root)
		}
		pred := map[int][]string{}
		for _, row := range rows {
			pred[row.Index] = EditSavedTags(row.Title, row.Requirements, decisions[row.Index]).Subdomains
		}
		t.Logf("%s edit %s", split, scoreTagMap(rows, decisions, pred).String())
	}
}

func TestCandidateCeiling(t *testing.T) {
	if os.Getenv("N247_CEILING") == "" {
		t.Skip("N247_CEILING is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	for _, split := range []string{"q", "s"} {
		var rows []BenchRow
		var decisions map[int]Decision
		if split == "q" {
			rows, decisions = loadQ(t, root)
		} else {
			rows, decisions = loadS(t, root)
		}
		reportPool(t, split, rows, decisions)
		collapsed := map[int][]string{}
		for _, row := range rows {
			collapsed[row.Index] = CollapseStack(decisions[row.Index].Subdomains)
		}
		t.Logf("%s stack-collapse %s", split, scoreTagMap(rows, decisions, collapsed).String())
		repaired := map[int][]string{}
		for _, row := range rows {
			repaired[row.Index] = RepairTags(row.Title, row.Requirements, decisions[row.Index]).Subdomains
		}
		t.Logf("%s repair %s", split, scoreTagMap(rows, decisions, repaired).String())
		logTagGaps(t, split, rows, decisions, repaired)
	}
}

// CollapseStack applies the taxonomy rule that full_stack already covers the UI and the API.
// It does not add tags and it does not look at the benchmark.
func CollapseStack(tags []string) []string {
	tags = unique(tags)
	if contains(tags, "backend") && contains(tags, "frontend") {
		tags = without(without(tags, "backend"), "frontend")
		if !contains(tags, "full_stack") {
			tags = append(tags, "full_stack")
		}
	}
	if contains(tags, "full_stack") {
		tags = without(without(without(tags, "backend"), "frontend"), "software_general")
	}
	return unique(tags)
}

// RepairTags edits a kept model's tags with the taxonomy's own signals.
// Full stack replaces a frontend-plus-backend split. A title specialty the
// model omitted is added. Engineering management that the title did not name
// is removed when another specialty remains. Skill families with two hits are
// added, with UI plus API counted as full stack.
func RepairTags(title, plain string, model Decision) Decision {
	if !model.Keep {
		return model
	}
	tags := CollapseStack(model.Subdomains)
	titled, titleOK := fromTitle(title)
	if titleOK && titled.Keep {
		for _, s := range titled.Subdomains {
			if s == "full_stack" && !contains(tags, s) {
				tags = append(tags, s)
			}
		}
		spec := specificOnly(titled.Subdomains)
		if len(spec) == 1 && !contains(tags, spec[0]) {
			tags = append(tags, spec[0])
			if spec[0] == "data_science" {
				tags = without(tags, "ai_ml")
			}
			if spec[0] == "ai_ml" {
				tags = without(tags, "data_science")
			}
		}
		if !contains(titled.Subdomains, "engineering_management") && specificCount(tags) > 1 {
			tags = without(tags, "engineering_management")
		}
		if len(spec) == 0 && contains(titled.Subdomains, "software_general") && contains(tags, "engineering_management") && specificCount(tags) == 1 {
			tags = without(tags, "engineering_management")
			tags = append(tags, "software_general")
		}
	}
	_, count, _ := signals(skillText(plain))
	add := subsFrom(count)
	if contains(add, "backend") && contains(add, "frontend") {
		add = without(without(add, "backend"), "frontend")
		add = append(add, "full_stack")
	}
	for _, s := range add {
		if s == "software_general" || s == "hardware_general" || s == "backend" || s == "frontend" || s == "devops_cloud" || s == "ai_ml" {
			continue
		}
		if !contains(tags, s) {
			tags = append(tags, s)
		}
	}
	// A tag the title did not name and the skills did not support is dropped
	// when it is one of the tags the model adds beside the real role.
	// qa_test stays if the title or the skills name testing.
	for _, s := range []string{"qa_test", "devops_cloud", "frontend", "backend"} {
		if !contains(tags, s) {
			continue
		}
		titleHas := titleOK && contains(titled.Subdomains, s)
		if !titleHas && count[s] < 2 {
			tags = without(tags, s)
		}
	}
	tags = CollapseStack(tags)
	if len(tags) == 0 {
		tags = append([]string(nil), model.Subdomains...)
	}
	return TagsFromModel(model, tags)
}

func specificOnly(tags []string) []string {
	var out []string
	for _, s := range tags {
		if s != "software_general" && s != "hardware_general" {
			out = append(out, s)
		}
	}
	return out
}

func specificCount(tags []string) int {
	return len(specificOnly(tags))
}

func reportPool(t *testing.T, name string, rows []BenchRow, decisions map[int]Decision) {
	t.Helper()
	var tp, fn, outside int
	for _, row := range rows {
		if !row.WantKeep {
			continue
		}
		base := decisions[row.Index]
		pool := map[string]struct{}{}
		if base.Keep {
			for _, s := range base.Subdomains {
				pool[s] = struct{}{}
			}
		}
		if titled, ok := fromTitle(row.Title); ok && titled.Keep {
			for _, s := range titled.Subdomains {
				if s != "software_general" && s != "hardware_general" {
					pool[s] = struct{}{}
				}
			}
		}
		_, count, _ := signals(skillText(row.Requirements))
		for _, s := range subsFrom(count) {
			pool[s] = struct{}{}
		}
		for _, g := range row.WantSubs {
			if _, ok := pool[g]; ok {
				tp++
			} else {
				fn++
				outside++
			}
		}
	}
	// A perfect chooser emits only pool tags that are gold, so extra tags are zero.
	// Gold tags outside the pool stay missed. Clear-drop keeps are outside if the title did not name them.
	f1 := microF1(tp, 0, fn)
	t.Logf("%s pool-ceiling tp=%d fn=%d outside=%d f1=%.3f", name, tp, fn, outside, f1)
}

func logTagGaps(t *testing.T, name string, rows []BenchRow, decisions map[int]Decision, pred map[int][]string) {
	t.Helper()
	for _, row := range rows {
		if !row.WantKeep {
			continue
		}
		base := decisions[row.Index]
		pool := map[string]struct{}{}
		if base.Keep {
			for _, s := range base.Subdomains {
				pool[s] = struct{}{}
			}
		}
		var titleSpec []string
		if titled, ok := fromTitle(row.Title); ok && titled.Keep {
			for _, s := range titled.Subdomains {
				if s != "software_general" && s != "hardware_general" {
					pool[s] = struct{}{}
					titleSpec = append(titleSpec, s)
				}
			}
		}
		_, count, _ := signals(skillText(row.Requirements))
		skills := subsFrom(count)
		for _, s := range skills {
			pool[s] = struct{}{}
		}
		got := TagsFromModel(base, pred[row.Index])
		var miss, extra, missIn, missOut []string
		have := map[string]struct{}{}
		for _, s := range got.Subdomains {
			have[s] = struct{}{}
		}
		gold := map[string]struct{}{}
		for _, s := range row.WantSubs {
			gold[s] = struct{}{}
			if _, ok := have[s]; !ok {
				miss = append(miss, s)
				if _, in := pool[s]; in {
					missIn = append(missIn, s)
				} else {
					missOut = append(missOut, s)
				}
			}
		}
		for s := range have {
			if _, ok := gold[s]; !ok {
				extra = append(extra, s)
			}
		}
		if len(miss) == 0 && len(extra) == 0 {
			continue
		}
		t.Logf("%s id=%d keep=%v miss=%s extra=%s in_pool=%s out_pool=%s title=%s skills=%s p3=%s | %s",
			name, row.Index, base.Keep, join(miss), join(extra), join(missIn), join(missOut), join(titleSpec), join(skills), join(base.Subdomains), row.Title)
	}
}

func scoreTagMap(rows []BenchRow, decisions map[int]Decision, pred map[int][]string) Score {
	var tp, fp, fn, dHit, dN, subTP, subFP, subFN int
	for _, row := range rows {
		got := TagsFromModel(decisions[row.Index], pred[row.Index])
		switch {
		case row.WantKeep && got.Keep:
			tp++
		case !row.WantKeep && got.Keep:
			fp++
		case row.WantKeep && !got.Keep:
			fn++
		}
		if row.WantKeep {
			dN++
			if sameSet(got.Domains, row.WantDomains) {
				dHit++
			}
			a, b, c := micro(got.Subdomains, row.WantSubs)
			subTP += a
			subFP += b
			subFN += c
		}
	}
	return Score{
		Precision: ratio(tp, tp+fp), Recall: ratio(tp, tp+fn),
		Domain: ratio(dHit, dN), SubdomainF1: microF1(subTP, subFP, subFN),
		TP: tp, FP: fp, FN: fn, DomainHit: dHit, DomainN: dN,
		SubTP: subTP, SubFP: subFP, SubFN: subFN,
	}
}

func loadPred(t *testing.T, path string) map[int][]string {
	t.Helper()
	out := map[int][]string{}
	scanJSONL(t, path, func(line []byte) {
		var row struct {
			ID   int      `json:"id"`
			Subs []string `json:"subdomains"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		out[row.ID] = row.Subs
	})
	return out
}

func TestSubsetPromptListsOnlyCandidates(t *testing.T) {
	system, user := BuildSubsetPrompt("Backend Engineer", "Engineering", "Build APIs.", "", []string{"backend", "devops_cloud"})
	if !strings.Contains(system, "\n- backend:") || !strings.Contains(system, "\n- devops_cloud:") || strings.Contains(system, "\n- qa_test:") {
		t.Fatal(system)
	}
	if !strings.Contains(user, "Backend Engineer") || !strings.Contains(user, "Build APIs") {
		t.Fatal(user)
	}
}

const chooserVersion = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p5+2026-11-03"

func candidatePool(title, plain string, model Decision) []string {
	var tags []string
	if model.Keep {
		tags = append(tags, model.Subdomains...)
	}
	if titled, ok := fromTitle(title); ok && titled.Keep {
		tags = append(tags, titled.Subdomains...)
	}
	_, count, _ := signals(skillText(plain))
	tags = append(tags, subsFrom(count)...)
	if contains(tags, "backend") && contains(tags, "frontend") {
		tags = append(tags, "full_stack")
	}
	return unique(tags)
}

func TestExportChooserPrompts(t *testing.T) {
	dir := os.Getenv("N247_CHOOSER_DIR")
	if dir == "" {
		t.Skip("N247_CHOOSER_DIR is not set")
	}
	root := os.Getenv("N247_REPLAY_ROOT")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, split := range []string{"q", "s"} {
		var rows []BenchRow
		var decisions map[int]Decision
		if split == "q" {
			rows, decisions = loadQ(t, root)
		} else {
			rows, decisions = loadS(t, root)
		}
		writeChooser(t, filepath.Join(dir, split), rows, decisions)
	}
}

func writeChooser(t *testing.T, prefix string, rows []BenchRow, decisions map[int]Decision) {
	t.Helper()
	prompts, err := os.Create(prefix + "-prompts.jsonl") // #nosec G304 -- test export path from the environment.
	if err != nil {
		t.Fatal(err)
	}
	defer prompts.Close()
	cands, err := os.Create(prefix + "-candidates.jsonl") // #nosec G304 -- test export path from the environment.
	if err != nil {
		t.Fatal(err)
	}
	defer cands.Close()
	n, sizes := 0, 0
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		if Route(rules) == RouteClearDrop {
			continue
		}
		model := decisions[row.Index]
		pool := candidatePool(row.Title, row.Requirements, model)
		req, resp := SectionText(row.Requirements)
		system, user := BuildSubsetPrompt(row.Title, row.Department, req, resp, pool)
		pb, err := json.Marshal(map[string]any{
			"id": row.Index, "inference_key": "chooser", "description_hash": "chooser",
			"model_version": chooserVersion, "run_id": "01f-s-p5",
			"system": system, "user": user,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := prompts.Write(append(pb, '\n')); err != nil {
			t.Fatal(err)
		}
		cb, err := json.Marshal(map[string]any{"id": row.Index, "candidates": pool})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cands.Write(append(cb, '\n')); err != nil {
			t.Fatal(err)
		}
		n++
		sizes += len(pool)
	}
	if n == 0 {
		t.Fatal("no prompts")
	}
	t.Logf("%s prompts=%d mean_candidates=%.2f", filepath.Base(prefix), n, float64(sizes)/float64(n))
}

func TestScoreChooser(t *testing.T) {
	results := os.Getenv("N247_CHOOSER_RESULTS")
	if results == "" {
		t.Skip("N247_CHOOSER_RESULTS is not set")
	}
	cands := os.Getenv("N247_CHOOSER_CANDIDATES")
	root := os.Getenv("N247_REPLAY_ROOT")
	var rows []BenchRow
	var decisions map[int]Decision
	switch os.Getenv("N247_LSA_SPLIT") {
	case "q":
		rows, decisions = loadQ(t, root)
	case "s":
		rows, decisions = loadS(t, root)
	default:
		t.Fatal("N247_LSA_SPLIT must be q or s")
	}
	allowed := map[int]map[string]struct{}{}
	scanJSONL(t, cands, func(line []byte) {
		var row struct {
			ID         int      `json:"id"`
			Candidates []string `json:"candidates"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		set := map[string]struct{}{}
		for _, s := range row.Candidates {
			set[s] = struct{}{}
		}
		allowed[row.ID] = set
	})
	pred := map[int][]string{}
	for id, base := range decisions {
		pred[id] = append([]string(nil), base.Subdomains...)
	}
	scanJSONL(t, results, func(line []byte) {
		var row struct {
			ID   int    `json:"id"`
			Text string `json:"text"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		ans, err := ParseAnswer(row.Text)
		base := decisions[row.ID]
		if err != nil || !base.Keep {
			return
		}
		var chosen []string
		for _, s := range ans.Subdomains {
			if _, ok := allowed[row.ID][s]; ok {
				chosen = append(chosen, s)
			}
		}
		if len(chosen) == 0 {
			return
		}
		pred[row.ID] = chosen
	})
	t.Logf("chooser %s", scoreTagMap(rows, decisions, pred).String())
}
