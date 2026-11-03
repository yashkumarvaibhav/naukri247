package filter

import (
	"fmt"
	"strconv"
	"strings"
)

// Score is the CR-6 bar on one labelled set.
type Score struct {
	Precision   float64
	Recall      float64
	Domain      float64
	SubdomainF1 float64
	TP, FP, FN  int
	DomainHit   int
	DomainN     int
	SubTP       int
	SubFP       int
	SubFN       int
}

// Pass is the taxonomy bar: 95%, 95%, 95%, 0.90.
func (s Score) Pass() bool {
	return s.Precision >= 0.95 && s.Recall >= 0.95 && s.Domain >= 0.95 && s.SubdomainF1 >= 0.90
}

func (s Score) String() string {
	return fmt.Sprintf("benchmark precision=%.3f recall=%.3f domain=%.3f subdomain_f1=%.3f keep_tp=%d keep_fp=%d keep_fn=%d sub_tp=%d sub_fp=%d sub_fn=%d",
		s.Precision, s.Recall, s.Domain, s.SubdomainF1, s.TP, s.FP, s.FN, s.SubTP, s.SubFP, s.SubFN)
}

// BenchRow is one labelled posting. Index is the row the model result file uses.
type BenchRow struct {
	Index        int
	Title        string
	Department   string
	Requirements string
	WantKeep     bool
	WantDomains  []string
	WantSubs     []string
}

// PromptRef is one benchmark row the model was asked to label.
// DatasetSHA is the benchmark file the key was computed from.
type PromptRef struct {
	Index        int
	InferenceKey string
	ModelVersion string
	RunID        string
	DatasetSHA   string
}

// Completion is one result line. It counts only when it matches the prompt's key, model, and run.
type Completion struct {
	Index        int
	Answer       Answer
	Parsed       bool
	InferenceKey string
	ModelVersion string
	RunID        string
}

// CandidateScore separates a model-quality result from the rules fallback.
// ModelPass requires a valid answer for every row the model was asked to label.
// Fallback is the rules-only score and is never a model pass.
type CandidateScore struct {
	Model    Score
	Fallback Score
	Needed   int
	Covered  int
	Rejected int
}

// ModelPass is true only when every requested row has a matching answer and that score clears the bar.
func (c CandidateScore) ModelPass() bool {
	return c.Needed > 0 && c.Covered == c.Needed && c.Model.Pass()
}

// ValidatePromptSet checks the prompt file against this CSV and model.
// The file must list each non-clear-drop row once, with the inference key
// recomputed from that row, the selected model, one run id, and this file's hash.
// A custom run id is accepted. It does not replace the dataset hash.
func ValidatePromptSet(rows []BenchRow, model, datasetSHA string, prompts map[int]PromptRef) error {
	if model == "" || datasetSHA == "" {
		return fmt.Errorf("prompt identity")
	}
	required := map[int]string{}
	for _, row := range rows {
		if Route(Classify(row.Title, row.Department, row.Requirements)) == RouteClearDrop {
			continue
		}
		required[row.Index] = fmt.Sprintf("%x", InferenceKey(row.Title, row.Department, row.Requirements, model))
	}
	if len(prompts) != len(required) {
		return fmt.Errorf("prompt rows do not match this csv")
	}
	runID := ""
	for id, ref := range prompts {
		want, ok := required[id]
		if !ok || ref.Index != id || ref.InferenceKey != want || ref.ModelVersion != model || ref.DatasetSHA != datasetSHA || ref.RunID == "" {
			return fmt.Errorf("prompt rows do not match this csv")
		}
		if runID == "" {
			runID = ref.RunID
		} else if ref.RunID != runID {
			return fmt.Errorf("prompt rows do not match this csv")
		}
	}
	return nil
}

// ScoreCandidate scores model answers that match the prompt manifest.
// Rows without a matching answer stay on the rules inside Model, which is the runtime fallback.
// That fallback cannot by itself satisfy ModelPass.
func ScoreCandidate(rows []BenchRow, prompts map[int]PromptRef, lines []Completion) CandidateScore {
	needed := 0
	for _, row := range rows {
		if Route(Classify(row.Title, row.Department, row.Requirements)) != RouteClearDrop {
			needed++
		}
	}
	accepted := map[int]Answer{}
	valid := map[int]bool{}
	covered := map[int]bool{}
	rejected := 0
	for _, line := range lines {
		ref, ok := prompts[line.Index]
		if !ok || !line.Parsed || line.InferenceKey == "" || line.InferenceKey != ref.InferenceKey ||
			line.ModelVersion == "" || line.ModelVersion != ref.ModelVersion ||
			line.RunID == "" || line.RunID != ref.RunID {
			rejected++
			continue
		}
		if covered[line.Index] {
			rejected++
			continue
		}
		covered[line.Index] = true
		accepted[line.Index] = line.Answer
		valid[line.Index] = true
	}
	got := 0
	for _, row := range rows {
		if Route(Classify(row.Title, row.Department, row.Requirements)) == RouteClearDrop {
			continue
		}
		if covered[row.Index] {
			got++
		}
	}
	return CandidateScore{
		Model: ScoreBench(rows, accepted, valid), Fallback: ScoreBench(rows, nil, nil),
		Needed: needed, Covered: got, Rejected: rejected,
	}
}

// ScoreBench scores the rules on clear drops and the model everywhere else.
// A missing or invalid model answer falls back to the rules and counts as unsure.
func ScoreBench(rows []BenchRow, answers map[int]Answer, valid map[int]bool) Score {
	var tp, fp, fn int
	var domainHit, domainN int
	var subTP, subFP, subFN int
	for _, row := range rows {
		rules := Classify(row.Title, row.Department, row.Requirements)
		var ans *Answer
		ok := valid[row.Index]
		if a, exists := answers[row.Index]; exists && ok {
			cp := a
			ans = &cp
		}
		got := Combine(rules, ans, ok && ans != nil)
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
	parsed, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 4, 64), 64)
	return parsed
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
