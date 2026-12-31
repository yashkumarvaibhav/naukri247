// Package roles scores a public job with the table fitted to MA-12 vectors.
package roles

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

//go:embed role-table.json
var data []byte

const Dimensions = 384
const none = "none"

var tokens = regexp.MustCompile(`[a-z0-9+#.]+`)

// Column order is part of the fitted model, independent of display order.
var columns = strings.Fields(`
 ai_ml analog_mixed_signal asic_digital_design backend board_hardware cad_eda
 data_analytics data_engineering data_science design_verification devops_cloud
 devrel_techwriting dft embedded_firmware engineering_management fpga frontend
 full_stack hardware_general it_systems mobile none physical_design post_silicon_validation
 product_management qa_test security semiconductor_process software_general
 solutions_architecture technical_program ui_ux`)

type file struct {
	Shared     []byte
	Ordinary   *file
	Roles      []string
	Title      []string `json:"title_words"`
	Skills     []string
	Rules      []string `json:"rule_labels"`
	Base       []float64
	Scale, Gap float64
	Weights    []byte
	Technical  *technicalFit
	RoleCutoff float64 `json:"role_cutoff"`
}

type Table struct {
	ordinary             *Table
	Version              string
	technical            *technicalFit
	roleCutoff           float64
	base                 []float64
	gap                  float64
	dense                [][Dimensions]float64
	rows                 [][]float64
	title, skills, rules map[string]int
}

func Load() (*Table, error) {
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return decode(f)
}

func decode(f file) (*Table, error) {
	if f.Ordinary == nil || f.Technical == nil || f.Ordinary.Technical == nil || len(f.Shared) == 0 || len(f.Shared)%24 != 0 {
		return nil, fmt.Errorf("invalid shared role vocabulary")
	}
	// Each shared key carries independent IDF and coefficient pairs. Absent
	// words must stay out of the norm, even if present in the other fit.
	for i, fit := range []*technicalFit{f.Technical, f.Ordinary.Technical} {
		fit.Words = make(map[string][2]float64, len(f.Shared)/24)
		for row := f.Shared; len(row) > 0; row = row[24:] {
			pair := row[8+i*8:]
			idf := math.Float32frombits(binary.LittleEndian.Uint32(pair))
			if idf != 0 {
				coef := math.Float32frombits(binary.LittleEndian.Uint32(pair[4:]))
				fit.Words[hex.EncodeToString(row[:8])] = [2]float64{float64(idf), float64(coef)}
			}
		}
	}
	t, err := decodeRole(f)
	if err != nil {
		return nil, err
	}
	t.ordinary, err = decodeRole(*f.Ordinary)
	return t, err
}

// JudgeLead uses the ordinary description fit without changing the role
// prediction or passing ordinary jobs through the unsure return policy.
func (t *Table) JudgeLead(job *Features, text string) float64 {
	copyJob := *job
	copyJob.UnsureText = &text
	return t.ordinary.technical.lead(&copyJob)
}

func decodeRole(f file) (*Table, error) {
	rules := slices.DeleteFunc(slices.Clone(columns), func(s string) bool { return s == none })
	if f.Gap <= 0 {
		return nil, fmt.Errorf("invalid role gap")
	}
	if f.RoleCutoff < 0.2 || f.Technical == nil || f.Technical.Cutoff != 1.90 || len(f.Technical.Vector) != Dimensions || len(f.Technical.Words) == 0 {
		return nil, fmt.Errorf("invalid technical fit")
	}
	return decodeFit(f, data, columns, rules)
}

func decodeFit(f file, raw []byte, outcomes, rules []string) (*Table, error) {
	n := len(outcomes)
	inputs := Dimensions + len(f.Title) + len(f.Skills) + len(f.Rules)
	if !slices.Equal(f.Roles, outcomes) || !slices.Equal(f.Rules, rules) || len(f.Base) != n ||
		len(f.Weights) != 2*n*inputs || f.Scale <= 0 {
		return nil, fmt.Errorf("role table does not match the input dimensions or role order")
	}
	t := &Table{Version: fmt.Sprintf("%x", sha256.Sum256(raw)), technical: f.Technical, roleCutoff: f.RoleCutoff, base: f.Base, gap: f.Gap, rows: make([][]float64, inputs)}
	// Store the dense vector coefficients contiguously per outcome. The sparse
	// title, skill and rule features are still accessed one input row at a time.
	t.dense = make([][Dimensions]float64, n)
	for i := range t.rows {
		row := make([]float64, n)
		for j := range row {
			weight := int16(binary.LittleEndian.Uint16(f.Weights[2*(i*n+j):])) // #nosec G115 -- signed two's complement
			row[j] = float64(weight) * f.Scale
		}
		if i < Dimensions {
			for j, w := range row {
				t.dense[j][i] = w
			}
		} else {
			t.rows[i] = row
		}
	}
	offset := Dimensions
	for _, group := range []struct {
		names []string
		index *map[string]int
	}{{f.Title, &t.title}, {f.Skills, &t.skills}, {f.Rules, &t.rules}} {
		index := make(map[string]int, len(group.names))
		for _, name := range group.names {
			if name == "" || index[name] != 0 {
				return nil, fmt.Errorf("empty or repeated role input %q", name)
			}
			index[name] = offset
			offset++
		}
		*group.index = index
	}
	return t, nil
}

type Prediction struct {
	Labels []string
	Best   string
	Gap    float64
	Lead   float64 // Best real role minus none, including when none wins.
}

func (t *Table) Predict(job *Features, rules []string) Prediction {
	scores := t.scores(job, rules)
	lead := t.combine(scores, job)
	best, second := top(scores)
	p := Prediction{Best: columns[best], Gap: scores[best] - scores[second], Lead: lead}
	if p.Best != none {
		p.Labels = []string{p.Best}
		if p.Gap < t.gap && columns[second] != none {
			p.Labels = append(p.Labels, columns[second])
		}
	}
	return p
}

// Strict comparisons preserve column order on ties.
func top(scores []float64) (int, int) {
	a, b := 0, 1
	if scores[b] > scores[a] {
		a, b = b, a
	}
	for i := 2; i < len(scores); i++ {
		if scores[i] > scores[a] {
			a, b = i, a
		} else if scores[i] > scores[b] {
			b = i
		}
	}
	return a, b
}

// Features are shared by the two fits. Each keeps its own vocabulary.
type Features struct {
	unit          [Dimensions]float64
	words, skills []string
	UnsureText    *string // Only for tech_unsure. Nil keeps ordinary MA-13 scoring.
}

func Prepare(vector []byte, title string, skills []string) (*Features, error) {
	if len(vector) != Dimensions {
		return nil, fmt.Errorf("role vector length %d", len(vector))
	}
	var norm float64
	for _, v := range vector {
		x := float64(int8(v)) // #nosec G115 -- signed vector bytes
		norm += x * x
	}
	if norm == 0 {
		return nil, fmt.Errorf("zero role vector")
	}
	norm = math.Sqrt(norm)
	words := tokens.FindAllString(strings.ToLower(title), -1)
	for i, n := 1, len(words); i < n; i++ {
		words = append(words, words[i-1]+"_"+words[i])
	}
	job := &Features{words: words, skills: skills}
	for i, v := range vector {
		job.unit[i] = float64(int8(v)) / norm // #nosec G115 -- signed vector bytes
	}
	return job, nil
}

func (t *Table) scores(job *Features, rules []string) []float64 {
	if job.UnsureText == nil && t.ordinary != nil {
		t = t.ordinary
	}
	scores := make([]float64, len(t.base))
	for j := range t.dense {
		sum := t.base[j]
		weights := &t.dense[j]
		for i := range job.unit {
			sum += job.unit[i] * weights[i]
		}
		scores[j] = sum
	}
	features := func(names []string, index map[string]int, weight float64, normalize bool) {
		var kept []int
		for _, name := range names {
			if i, ok := index[name]; ok && !slices.Contains(kept, i) {
				kept = append(kept, i)
			}
		}
		if normalize && len(kept) > 0 {
			weight /= math.Sqrt(float64(len(kept)))
		}
		// Stable even if the stored lists are reordered.
		slices.Sort(kept)
		for _, i := range kept {
			for j, w := range t.rows[i] {
				scores[j] += weight * w
			}
		}
	}
	words := job.words
	if t.technical != nil {
		// The level table still uses its original clear-text title vocabulary.
		words = make([]string, len(job.words))
		for i, word := range job.words {
			words[i] = tokenID(word)
		}
	}
	features(words, t.title, 1, true)
	features(job.skills, t.skills, 0.7, true)
	features(rules, t.rules, 0.5, false)
	return scores
}

// combine preserves real-role order and moves only none for unsure jobs.
// Return the margin directly so subtraction cannot lose an inclusive boundary.
func (t *Table) combine(scores []float64, job *Features) float64 {
	i := slices.Index(columns, none)
	best := max(slices.Max(scores[:i]), slices.Max(scores[i+1:]))
	raw := best - scores[i]
	if job.UnsureText == nil {
		return raw
	}
	margin := -1.0
	if *job.UnsureText != "" {
		role := 0.2 + (raw - t.roleCutoff)
		margin = max(role, t.technical.lead(job))
	}
	scores[i] = best - margin
	return margin
}
