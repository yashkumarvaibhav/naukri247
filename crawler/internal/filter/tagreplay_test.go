package filter

import (
	"bufio"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Offline tag replay for 01f-r. Nothing here is called from the crawler.
// Clear drops stay on the rules. Both policies keep the p3 keep/drop decision.

func rulesOnClearKeep(rules, p3 Decision) Decision {
	if Route(rules) != RouteSubdomains {
		return p3
	}
	out := p3
	out.Keep = true
	out.Subdomains = append([]string(nil), rules.Subdomains...)
	out.Domains = append([]string(nil), rules.Domains...)
	return out
}

// singleSpecificTitleTag is the one non-general sub-domain the title stage
// assigned before JD refinement. Zero or several specific tags are not an anchor.
func singleSpecificTitleTag(title string) (string, bool) {
	d, ok := fromTitle(title)
	if !ok || !d.Keep || d.Stage != StageTitle {
		return "", false
	}
	var spec []string
	for _, s := range d.Subdomains {
		if s != "software_general" && s != "hardware_general" {
			spec = append(spec, s)
		}
	}
	if len(spec) != 1 {
		return "", false
	}
	return spec[0], true
}

func anchorOmittedTitleTag(title string, rules, p3 Decision) Decision {
	if Route(rules) != RouteSubdomains {
		return p3
	}
	tag, ok := singleSpecificTitleTag(title)
	if !ok || contains(p3.Subdomains, tag) {
		return p3
	}
	out := p3
	out.Keep = true
	out.Subdomains = unique(append(append([]string(nil), p3.Subdomains...), tag))
	out.Domains = domainsOf(out.Subdomains)
	return out
}

func TestTagReplayPoliciesKeepP3Decisions(t *testing.T) {
	clear := Classify("Backend Engineer", "Engineering", "Build REST APIs in Go.")
	if Route(clear) != RouteSubdomains {
		t.Fatalf("route %s", Route(clear))
	}
	model := Answer{Keep: true, Subdomains: []string{"frontend"}, Domains: []string{DomainSoftware}, Confidence: 0.9}
	p3 := Combine(clear, &model, true)
	if !p3.Keep || !sameSet(p3.Subdomains, []string{"frontend"}) {
		t.Fatalf("p3 %+v", p3)
	}
	rulesTags := rulesOnClearKeep(clear, p3)
	if !rulesTags.Keep || !sameSet(rulesTags.Subdomains, clear.Subdomains) {
		t.Fatalf("rules tags %+v", rulesTags)
	}
	anchored := anchorOmittedTitleTag("Backend Engineer", clear, p3)
	if !anchored.Keep || !sameSet(anchored.Subdomains, []string{"backend", "frontend"}) {
		t.Fatalf("anchor %+v", anchored)
	}
	already := anchorOmittedTitleTag("Backend Engineer", clear, Combine(clear, &Answer{
		Keep: true, Subdomains: []string{"backend", "devops_cloud"}, Confidence: 0.9,
	}, true))
	if !sameSet(already.Subdomains, []string{"backend", "devops_cloud"}) {
		t.Fatalf("present tag changed %+v", already)
	}

	drop := Classify("Pharmacy Intern", "Pharmacy", "Dispense medication.")
	if Route(drop) != RouteClearDrop {
		t.Fatalf("drop route %s", Route(drop))
	}
	kept := Combine(drop, &model, true)
	if kept.Keep || rulesOnClearKeep(drop, kept).Keep || anchorOmittedTitleTag("Pharmacy Intern", drop, kept).Keep {
		t.Fatal("clear drop moved")
	}

	ambiguous := Classify("Associate", "", "Map the procurement process and write requirements documents.")
	if Route(ambiguous) != RouteDecide {
		t.Fatalf("ambiguous route %s stage %s", Route(ambiguous), ambiguous.Stage)
	}
	decided := Combine(ambiguous, &Answer{Keep: false, Confidence: 0.8}, true)
	if rulesOnClearKeep(ambiguous, decided).Keep || anchorOmittedTitleTag("Associate", ambiguous, decided).Keep {
		t.Fatal("ambiguous keep changed")
	}
}

func TestDevelopmentTagReplay(t *testing.T) {
	root := os.Getenv("N247_REPLAY_ROOT")
	if root == "" {
		t.Skip("N247_REPLAY_ROOT is not set")
	}
	csvPath := filepath.Join(root, "app/docs/reports/01f-q-dev-labelled.csv")
	promptPath := filepath.Join(root, "out/01f-q/p3/dev-prompts.jsonl")
	resultPath := filepath.Join(root, "out/01f-q/p3-try2/dev-results.jsonl")
	manifestPath := resultPath + ".run.json"
	summaryPath := filepath.Join(root, "out/01f-q/p3-try2/dev-summary.json")
	for _, pair := range []struct{ path, want string }{
		{csvPath, "b78235e9ad5192f0370eddb5906058ec304a3cc35f03adc16d8a635ee08fa089"},
		{promptPath, "282091b72f56aa6192fe72896c7fd5b1b1d660af8e9440ddf4c037a66bfbb796"},
		{resultPath, "9fbac7257d0046c5ff742109175517d77640d8e5b3258303826273c3c493a81b"},
		{summaryPath, "0512a0d4b0b6c6f43320447b5b98a7737171a75896cbd49a520f3ff0f9e573b7"},
		{manifestPath, "8b2c7e104ead992d13aa40b2f924f2c9fff377dac56ae909a67fa3bef109207d"},
	} {
		sum := sha256File(t, pair.path)
		if sum != pair.want {
			t.Fatalf("%s hash %s", pair.path, sum)
		}
		t.Logf("sha256 %s %s", sum, pair.path)
	}
	var manifest struct {
		RunID        string `json:"run_id"`
		ModelVersion string `json:"model_version"`
		InputSHA     string `json:"input_sha256"`
	}
	readJSON(t, manifestPath, &manifest)
	const model = "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03"
	if manifest.RunID != "01f-q-p3-dev" || manifest.ModelVersion != model || manifest.InputSHA != "282091b72f56aa6192fe72896c7fd5b1b1d660af8e9440ddf4c037a66bfbb796" {
		t.Fatalf("manifest %+v", manifest)
	}

	body := mustRead(t, csvPath)
	rows := loadReplayRows(t, csvPath)
	prompts := loadReplayPrompts(t, promptPath)
	answers, valid := loadReplayAnswers(t, resultPath)
	if err := ValidatePromptSet(rows, model, DatasetSHA(body), prompts); err != nil {
		t.Fatal(err)
	}
	got := ScoreCandidate(rows, prompts, completions(rows, prompts, answers, valid))
	if got.Covered != got.Needed || got.Needed != 48 || got.Rejected != 0 {
		t.Fatalf("coverage %+v", got)
	}
	wantP3 := "benchmark precision=0.972 recall=1.000 domain=1.000 subdomain_f1=0.824 keep_tp=35 keep_fp=1 keep_fn=0 sub_tp=35 sub_fp=11 sub_fn=4"
	wantRules := "benchmark precision=0.967 recall=0.829 domain=0.800 subdomain_f1=0.595 keep_tp=29 keep_fp=1 keep_fn=6 sub_tp=22 sub_fp=13 sub_fn=17"
	if got.Model.String() != wantP3 || got.Fallback.String() != wantRules {
		t.Fatalf("p3 %s\nrules %s", got.Model.String(), got.Fallback.String())
	}
	t.Logf("p3 %s", got.Model.String())
	t.Logf("rules %s", got.Fallback.String())
	t.Logf("coverage %d/%d clear_check=%d", got.Covered, got.Needed, countClear(rows))

	rulesScore := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return rulesOnClearKeep(rules, p3)
	})
	anchorScore := scorePolicy(rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return anchorOmittedTitleTag(row.Title, rules, p3)
	})
	t.Logf("rules-on-clear-keep %s", rulesScore.String())
	t.Logf("title-anchor %s", anchorScore.String())
	logRouteTags(t, rows, answers, valid)
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		if shortText(row.Requirements) || len(unique(row.WantSubs)) > 1 {
			p3 := combined(row, rules, answers, valid)
			t.Logf("flag id=%d route=%s stage=%s short=%v multi=%v req_runes=%d keep=%v title=%s",
				row.Index, Route(rules), rules.Stage, shortText(row.Requirements), len(unique(row.WantSubs)) > 1,
				len([]rune(strings.TrimSpace(row.Requirements))), row.WantKeep, row.Title)
			t.Logf("  gold %s p3 %s", join(row.WantSubs), join(p3.Subdomains))
		}
	}
	logPolicyDiffs(t, "rules-on-clear-keep", rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return rulesOnClearKeep(rules, p3)
	})
	logPolicyDiffs(t, "title-anchor", rows, answers, valid, func(row BenchRow, rules, p3 Decision) Decision {
		return anchorOmittedTitleTag(row.Title, rules, p3)
	})
}

func completions(rows []BenchRow, prompts map[int]PromptRef, answers map[int]Answer, valid map[int]bool) []Completion {
	var out []Completion
	for _, row := range rows {
		ref, ok := prompts[row.Index]
		if !ok {
			continue
		}
		ans, exists := answers[row.Index]
		out = append(out, Completion{
			Index: row.Index, Answer: ans, Parsed: exists && valid[row.Index],
			InferenceKey: ref.InferenceKey, ModelVersion: ref.ModelVersion, RunID: ref.RunID,
		})
	}
	return out
}

func countClear(rows []BenchRow) int {
	n := 0
	for _, row := range rows {
		if Route(Classify(row.Title, row.Department, row.Requirements)) == RouteClearDrop {
			n++
		}
	}
	return n
}

type policy func(row BenchRow, rules, p3 Decision) Decision

func scorePolicy(rows []BenchRow, answers map[int]Answer, valid map[int]bool, apply policy) Score {
	var tp, fp, fn, domainHit, domainN, subTP, subFP, subFN int
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		var ans *Answer
		ok := valid[row.Index]
		if a, exists := answers[row.Index]; exists && ok {
			cp := a
			ans = &cp
		}
		p3 := Combine(rules, ans, ok && ans != nil)
		got := apply(row, rules, p3)
		if got.Keep != p3.Keep {
			panic("policy changed keep")
		}
		switch {
		case row.WantKeep && got.Keep:
			tp++
		case !row.WantKeep && got.Keep:
			fp++
		case row.WantKeep && !got.Keep:
			fn++
		}
		if row.WantKeep {
			domainN++
			if sameSet(got.Domains, row.WantDomains) {
				domainHit++
			}
			a, b, c := micro(got.Subdomains, row.WantSubs)
			subTP += a
			subFP += b
			subFN += c
		}
	}
	return Score{
		Precision: ratio(tp, tp+fp), Recall: ratio(tp, tp+fn),
		Domain: ratio(domainHit, domainN), SubdomainF1: microF1(subTP, subFP, subFN),
		TP: tp, FP: fp, FN: fn, DomainHit: domainHit, DomainN: domainN,
		SubTP: subTP, SubFP: subFP, SubFN: subFN,
	}
}

func logRouteTags(t *testing.T, rows []BenchRow, answers map[int]Answer, valid map[int]bool) {
	t.Helper()
	type bag struct{ tp, fp, fn, rows, short, multi int }
	by := map[string]*bag{}
	for _, row := range rows {
		if !row.WantKeep {
			continue
		}
		rules := Classify(row.Title, row.Department, row.Requirements)
		route := Route(rules)
		b := by[route]
		if b == nil {
			b = &bag{}
			by[route] = b
		}
		b.rows++
		if shortText(row.Requirements) {
			b.short++
		}
		if len(unique(row.WantSubs)) > 1 {
			b.multi++
		}
		p3 := combined(row, rules, answers, valid)
		a, extra, miss := micro(p3.Subdomains, row.WantSubs)
		b.tp += a
		b.fp += extra
		b.fn += miss
	}
	for _, route := range []string{RouteSubdomains, RouteDecide, RouteClearDrop} {
		b := by[route]
		if b == nil {
			continue
		}
		t.Logf("route %s gold_keeps=%d short=%d multi=%d sub_tp=%d sub_fp=%d sub_fn=%d", route, b.rows, b.short, b.multi, b.tp, b.fp, b.fn)
	}
}

func logPolicyDiffs(t *testing.T, name string, rows []BenchRow, answers map[int]Answer, valid map[int]bool, apply policy) {
	t.Helper()
	var fixedMiss, newMiss, removedExtra, newExtra int
	anchors := map[string]int{}
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		p3 := combined(row, rules, answers, valid)
		got := apply(row, rules, p3)
		if sameSet(got.Subdomains, p3.Subdomains) && sameSet(got.Domains, p3.Domains) {
			continue
		}
		tag, anchored := singleSpecificTitleTag(row.Title)
		if anchored && !contains(p3.Subdomains, tag) {
			anchors[tag]++
		}
		fm, nm, re, ne := tagDelta(p3.Subdomains, got.Subdomains, row.WantSubs)
		fixedMiss += len(fm)
		newMiss += len(nm)
		removedExtra += len(re)
		newExtra += len(ne)
		titleTags, _ := titleOnly(row.Title)
		t.Logf("diff %s id=%d route=%s stage=%s short=%v multi=%v req_runes=%d title=%s",
			name, row.Index, Route(rules), rules.Stage, shortText(row.Requirements), len(unique(row.WantSubs)) > 1, len([]rune(row.Requirements)), row.Title)
		t.Logf("  gold %s", join(row.WantSubs))
		t.Logf("  rules %s title_only %s", join(rules.Subdomains), join(titleTags))
		t.Logf("  p3 %s -> %s", join(p3.Subdomains), join(got.Subdomains))
		t.Logf("  fixed_miss=%s new_miss=%s removed_extra=%s new_extra=%s anchor=%s",
			join(fm), join(nm), join(re), join(ne), tag)
	}
	t.Logf("delta %s fixed_miss=%d new_miss=%d removed_extra=%d new_extra=%d anchors=%v",
		name, fixedMiss, newMiss, removedExtra, newExtra, anchors)
}

func titleOnly(title string) ([]string, bool) {
	d, ok := fromTitle(title)
	if !ok || !d.Keep {
		return nil, false
	}
	return d.Subdomains, true
}

func combined(row BenchRow, rules Decision, answers map[int]Answer, valid map[int]bool) Decision {
	var ans *Answer
	ok := valid[row.Index]
	if a, exists := answers[row.Index]; exists && ok {
		cp := a
		ans = &cp
	}
	return Combine(rules, ans, ok && ans != nil)
}

func tagDelta(before, after, gold []string) (fixedMiss, newMiss, removedExtra, newExtra []string) {
	b, a, g := setOf(before), setOf(after), setOf(gold)
	for s := range g {
		_, was := b[s]
		_, now := a[s]
		if !was && now {
			fixedMiss = append(fixedMiss, s)
		}
		if was && !now {
			newMiss = append(newMiss, s)
		}
	}
	for s := range b {
		if _, goldHas := g[s]; goldHas {
			continue
		}
		if _, now := a[s]; !now {
			removedExtra = append(removedExtra, s)
		}
	}
	for s := range a {
		if _, goldHas := g[s]; goldHas {
			continue
		}
		if _, was := b[s]; !was {
			newExtra = append(newExtra, s)
		}
	}
	return unique(fixedMiss), unique(newMiss), unique(removedExtra), unique(newExtra)
}

func setOf(xs []string) map[string]struct{} {
	m := map[string]struct{}{}
	for _, s := range xs {
		if s != "" {
			m[s] = struct{}{}
		}
	}
	return m
}

func shortText(s string) bool {
	return len([]rune(strings.TrimSpace(s))) < 200
}

func join(xs []string) string {
	if len(xs) == 0 {
		return "-"
	}
	return strings.Join(unique(xs), "|")
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	b := mustRead(t, path)
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum[:])
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- path is the replay input under N247_REPLAY_ROOT.
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func readJSON(t *testing.T, path string, dest any) {
	t.Helper()
	if err := json.Unmarshal(mustRead(t, path), dest); err != nil {
		t.Fatal(err)
	}
}

func loadReplayRows(t *testing.T, path string) []BenchRow {
	t.Helper()
	f, err := os.Open(path) // #nosec G304 -- path is the replay input under N247_REPLAY_ROOT.
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	col := map[string]int{}
	for i, h := range recs[0] {
		col[strings.TrimSpace(h)] = i
	}
	var out []BenchRow
	n := 0
	for _, row := range recs[1:] {
		if len(row) == 0 || strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		field := func(name string) string {
			i, ok := col[name]
			if !ok || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		keep := strings.ToLower(field("keep"))
		out = append(out, BenchRow{
			Index: n, Title: field("title"), Department: field("department"), Requirements: field("requirements"),
			WantKeep:    keep == "true" || keep == "1" || keep == "yes" || keep == "keep",
			WantDomains: splitSet(field("domains")), WantSubs: splitSet(field("subdomains")),
		})
		n++
	}
	return out
}

func loadReplayPrompts(t *testing.T, path string) map[int]PromptRef {
	t.Helper()
	out := map[int]PromptRef{}
	scanJSONL(t, path, func(line []byte) {
		var row struct {
			ID           int    `json:"id"`
			InferenceKey string `json:"inference_key"`
			ModelVersion string `json:"model_version"`
			RunID        string `json:"run_id"`
			DatasetSHA   string `json:"dataset_sha256"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		out[row.ID] = PromptRef{
			Index: row.ID, InferenceKey: row.InferenceKey, ModelVersion: row.ModelVersion,
			RunID: row.RunID, DatasetSHA: row.DatasetSHA,
		}
	})
	return out
}

func loadReplayAnswers(t *testing.T, path string) (map[int]Answer, map[int]bool) {
	t.Helper()
	answers := map[int]Answer{}
	valid := map[int]bool{}
	scanJSONL(t, path, func(line []byte) {
		var row struct {
			ID   int    `json:"id"`
			Text string `json:"text"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		ans, err := ParseAnswer(row.Text)
		if err != nil {
			t.Fatalf("parse id %d: %v", row.ID, err)
		}
		answers[row.ID] = ans
		valid[row.ID] = true
	})
	return answers, valid
}

func scanJSONL(t *testing.T, path string, fn func([]byte)) {
	t.Helper()
	f, err := os.Open(path) // #nosec G304 -- path is the replay input under N247_REPLAY_ROOT.
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := bytesTrim(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		fn(line)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}

func bytesTrim(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}
