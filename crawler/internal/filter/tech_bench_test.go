package filter

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestLabeledBenchmark scores testdata/labeled_titles.csv against the
// taxonomy bar (precision, recall, and domain at least 95%, sub-domain
// micro-F1 at least 0.90). It prints one score line. The workflow runs this
// test with -v so that line shows up when the test passes.
func TestLabeledBenchmark(t *testing.T) {
	// The Actions sample step uses -v without race instrumentation.
	if testing.Verbose() {
		t.Run("city cost", measureCityText)
	}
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
		got := ClassifyWithBoilerplate(title, dept, jd, nil)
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

func splitSet(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '|' || r == ';' }) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return unique(out)
}

func sameSet(a, b []string) bool {
	a, b = unique(a), unique(b)
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func micro(pred, gold []string) (tp, fp, fn int) {
	p := map[string]struct{}{}
	g := map[string]struct{}{}
	for _, s := range pred {
		p[s] = struct{}{}
	}
	for _, s := range gold {
		g[s] = struct{}{}
	}
	for s := range p {
		if _, ok := g[s]; ok {
			tp++
		} else {
			fp++
		}
	}
	for s := range g {
		if _, ok := p[s]; !ok {
			fn++
		}
	}
	return tp, fp, fn
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 1
	}
	return float64(n) / float64(d)
}

func microF1(tp, fp, fn int) float64 {
	p := ratio(tp, tp+fp)
	r := ratio(tp, tp+fn)
	if p+r == 0 {
		return 0
	}
	v := 2 * p * r / (p + r)
	// Keep a stable value for the log line.
	parsed, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 4, 64), 64)
	return parsed
}
