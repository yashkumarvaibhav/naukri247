package filter

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestLabeledBenchmark scores testdata/labeled_titles.csv against the
// taxonomy bar (precision, recall, and domain at least 95%, sub-domain
// micro-F1 at least 0.90). It prints one score line. The workflow runs this
// test with -v so that line shows up when the test passes.
func TestLabeledBenchmark(t *testing.T) {
	f, err := os.Open("testdata/labeled_titles.csv")
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("labeled benchmark is not in the tree yet")
		}
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("benchmark has no rows")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	for _, name := range []string{"title", "department", "keep", "domains", "subdomains"} {
		if _, ok := col[name]; !ok {
			t.Fatalf("missing column %s", name)
		}
	}
	var tp, fp, fn int
	var domainHit, domainN int
	var subTP, subFP, subFN int
	for _, row := range rows[1:] {
		if len(row) == 0 || strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		title := field(row, col, "title")
		dept := field(row, col, "department")
		jd := field(row, col, "requirements")
		wantKeep := truth(field(row, col, "keep"))
		wantDomains := splitSet(field(row, col, "domains"))
		wantSubs := splitSet(field(row, col, "subdomains"))
		got := Classify(title, dept, jd)
		if os.Getenv("BENCH_MISSES") == "1" {
			miss := (wantKeep != got.Keep) || (wantKeep && (!sameSet(got.Domains, wantDomains) || !sameSet(got.Subdomains, wantSubs)))
			if miss {
				t.Logf("MISS keep want=%v got=%v stage=%s reason=%s title=%q dept=%q\n  wantDom=%v gotDom=%v\n  wantSub=%v gotSub=%v",
					wantKeep, got.Keep, got.Stage, got.DropReason, title, dept, wantDomains, got.Domains, wantSubs, got.Subdomains)
			}
		}
		switch {
		case wantKeep && got.Keep:
			tp++
		case !wantKeep && got.Keep:
			fp++
		case wantKeep && !got.Keep:
			fn++
		}
		if wantKeep {
			domainN++
			if sameSet(got.Domains, wantDomains) {
				domainHit++
			}
			tpS, fpS, fnS := micro(got.Subdomains, wantSubs)
			subTP += tpS
			subFP += fpS
			subFN += fnS
		}
	}
	prec := ratio(tp, tp+fp)
	rec := ratio(tp, tp+fn)
	dom := ratio(domainHit, domainN)
	f1 := microF1(subTP, subFP, subFN)
	fmt.Printf("benchmark precision=%.3f recall=%.3f domain=%.3f subdomain_f1=%.3f keep_tp=%d keep_fp=%d keep_fn=%d sub_tp=%d sub_fp=%d sub_fn=%d\n", prec, rec, dom, f1, tp, fp, fn, subTP, subFP, subFN)
	if prec < 0.95 || rec < 0.95 || dom < 0.95 || f1 < 0.90 {
		t.Fatalf("below taxonomy bar: precision=%.3f recall=%.3f domain=%.3f subdomain_f1=%.3f", prec, rec, dom, f1)
	}
}

func TestRulesPassIsNotAModelPass(t *testing.T) {
	rows := benchRows(t)
	prompts := map[int]PromptRef{}
	for _, row := range rows {
		if Route(Classify(row.Title, row.Department, row.Requirements)) == RouteClearDrop {
			continue
		}
		prompts[row.Index] = PromptRef{Index: row.Index, InferenceKey: "k", ModelVersion: "m", RunID: "r"}
	}
	got := ScoreCandidate(rows, prompts, nil)
	if !got.Fallback.Pass() {
		t.Fatalf("rules fallback should still clear the bar: %s", got.Fallback)
	}
	if got.Covered != 0 || got.ModelPass() {
		t.Fatalf("zero model answers met the bar: covered=%d pass=%v", got.Covered, got.ModelPass())
	}
	one := rows[0]
	for _, row := range rows {
		if _, ok := prompts[row.Index]; ok {
			one = row
			break
		}
	}
	got = ScoreCandidate(rows, prompts, []Completion{{
		Index: one.Index, Parsed: true, InferenceKey: "k", ModelVersion: "m", RunID: "r",
		Answer: Answer{Keep: true, Subdomains: []string{"backend"}, Confidence: 0.9},
	}})
	if got.Covered != 1 || got.ModelPass() {
		t.Fatalf("a partial file met the bar: %+v", got)
	}
}

func benchRows(t *testing.T) []BenchRow {
	t.Helper()
	f, err := os.Open("testdata/labeled_titles.csv")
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
	var out []BenchRow
	n := 0
	for _, row := range records[1:] {
		if len(row) == 0 || strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		out = append(out, BenchRow{
			Index: n, Title: field(row, col, "title"), Department: field(row, col, "department"),
			Requirements: field(row, col, "requirements"), WantKeep: truth(field(row, col, "keep")),
			WantDomains: splitSet(field(row, col, "domains")), WantSubs: splitSet(field(row, col, "subdomains")),
		})
		n++
	}
	return out
}

func TestMicroF1Math(t *testing.T) {
	if microF1(2, 0, 0) != 1 {
		t.Fatal(microF1(2, 0, 0))
	}
	// one missed label and one extra label: tp=1 fp=1 fn=1 → 0.5
	if f := microF1(1, 1, 1); f < 0.49 || f > 0.51 {
		t.Fatal(f)
	}
}

func field(row []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func truth(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes" || s == "keep"
}
