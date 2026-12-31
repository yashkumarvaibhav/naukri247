package roles

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

func TestParity(t *testing.T) {
	checkParity(t, "testdata/role-parity.json", false)
}

func TestLeadParity(t *testing.T) {
	checkParity(t, "testdata/lead-parity.json", true)
}

func checkParity(t *testing.T, path string, unsure bool) {
	t.Helper()
	table, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path) // #nosec G304 G122 -- committed parity fixtures
	if err != nil {
		t.Fatal(err)
	}
	var jobs []struct {
		Title, Text           string
		Vector                []byte
		Skills, Labels        []string
		Rules                 []string `json:"rule_labels"`
		Scores                []float64
		Lead, Technical, Role *float64
		LeadReaches           *bool `json:"lead_reaches"`
	}
	if err := json.Unmarshal(raw, &jobs); err != nil || len(jobs) != 60 {
		t.Fatalf("parity jobs %d: %v", len(jobs), err)
	}
	for i, j := range jobs {
		job, err := Prepare(j.Vector, j.Title, j.Skills)
		if err != nil {
			t.Fatal(err)
		}
		if unsure {
			job.UnsureText = &j.Text
		}
		scores := table.scores(job, j.Rules)
		noneIndex := slices.Index(columns, none)
		role := max(slices.Max(scores[:noneIndex]), slices.Max(scores[noneIndex+1:])) - scores[noneIndex]
		if unsure {
			role = 0.2 + (role - table.roleCutoff)
			if j.Technical == nil || math.Abs(table.technical.lead(job)-*j.Technical) > 1e-8 {
				t.Fatalf("job %d technical lead mismatch", i)
			}
		}
		if !unsure {
			if j.Technical == nil || math.Abs(table.JudgeLead(job, j.Text)-*j.Technical) > 1e-8 {
				t.Fatalf("job %d ordinary technical lead mismatch", i)
			}
		}
		if j.Role == nil || math.Abs(role-*j.Role) > 1e-8 {
			t.Fatalf("job %d role lead mismatch", i)
		}
		margin := table.combine(scores, job)
		if len(scores) != len(j.Scores) {
			t.Fatalf("job %d score count %d", i, len(scores))
		}
		for k, want := range j.Scores {
			if !(math.Abs(scores[k]-want) <= 1e-8) {
				t.Errorf("job %d %s got %g want %g", i, columns[k], scores[k], want)
			}
		}
		a, b := top(scores)
		want := []string{columns[a]}
		if scores[a]-scores[b] < table.gap {
			want = append(want, columns[b])
		}
		if !slices.Equal(want, j.Labels) {
			t.Fatalf("job %d picked %v want %v", i, want, j.Labels)
		}
		p := table.Predict(job, j.Rules)
		real := math.Inf(-1)
		for k, name := range columns {
			if name != none {
				real = max(real, scores[k])
			}
		}
		if p.Lead != margin || math.Abs(p.Lead-(real-scores[noneIndex])) > 1e-12 {
			t.Errorf("job %d lead %g", i, p.Lead)
		}
		if j.Lead == nil || j.LeadReaches == nil {
			t.Fatalf("job %d missing lead or lead_reaches", i)
		}
		if !(math.Abs(p.Lead-*j.Lead) <= 1e-8) {
			t.Errorf("job %d lead %g want %g", i, p.Lead, *j.Lead)
		}
		// Freeze the 88454c3b decisions independently of regenerated scores.
		// Its 60 synthetic cases enter at indices 0..29 and retain at 0..44.
		if unsure && ((p.Lead >= 0.2) != (i < 30) || (p.Lead >= 0.15) != (i < 45)) {
			t.Errorf("job %d changed the original unsure decision", i)
		}
		if reaches := p.Lead >= 0.2; reaches != *j.LeadReaches {
			t.Errorf("job %d lead_reaches %t want %t", i, reaches, *j.LeadReaches)
		}
		if j.Labels[0] == none {
			want = nil
		} else {
			want = slices.DeleteFunc(want, func(s string) bool { return s == none })
		}
		if p.Best != j.Labels[0] || !slices.Equal(p.Labels, want) {
			t.Errorf("job %d published %+v", i, p)
		}
	}
}

func TestContract(t *testing.T) {
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if f.Ordinary == nil || len(f.Shared) == 0 {
		t.Fatal("missing ordinary fit")
	}
	order := strings.Join(f.Ordinary.Title, "\n") + "\x00" + strings.Join(f.Ordinary.Skills, "\n")
	if fmt.Sprintf("%x", sha256.Sum256([]byte(order))) != "b1f601a9b0021ff51a7a9f975206d1201727d522e4bf54010e06f3e0b2146ac3" {
		t.Fatal("ordinary vocabulary changed")
	}
	broken := f
	broken.Shared = broken.Shared[1:]
	if _, err := decode(broken); err == nil {
		t.Fatal("accepted truncated shared vocabulary")
	}
	// Pin even vocabulary rows that none of the parity jobs happen to use.
	// Update only with a reviewed new ordered vocabulary and parity fixture.
	const vocabulary = "ce6ca0565851958469ee21380c0cac3ed5c02ffd61f79ce69b0d880d437f0c00"
	namesInOrder := strings.Join(f.Title, "\n") + "\x00" + strings.Join(f.Skills, "\n")
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(namesInOrder))); got != vocabulary {
		t.Errorf("title or skill row count, name or order changed: %s", got)
	}
	taxonomy, err := os.ReadFile("../../../docs/TAXONOMY.md")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, line := range strings.Split(string(taxonomy), "\n") {
		if strings.HasPrefix(line, "| `") {
			names = append(names, strings.Split(line, "`")[1])
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, f.Rules) {
		t.Errorf("role names disagree with taxonomy: %v", names)
	}
	for _, list := range [][]string{f.Roles, f.Rules} {
		list[0], list[1] = list[1], list[0]
		if _, err := decode(f); err == nil {
			t.Fatal("accepted reordered roles")
		}
		list[0], list[1] = list[1], list[0]
	}
	if len(data) >= 1_000_000 {
		t.Fatal("role table too large")
	}
	if f.RoleCutoff != 0.2 || f.Technical.Cutoff != 1.90 {
		t.Fatal("unexpected role or technical cutoff")
	}
	missing := f
	missing.RoleCutoff = 0
	if _, err := decode(missing); err == nil {
		t.Fatal("accepted missing role cutoff")
	}
	f.Technical.Vector = f.Technical.Vector[:Dimensions-1]
	if _, err := decode(f); err == nil {
		t.Fatal("accepted short technical vector")
	}
	f.Technical.Vector = f.Technical.Vector[:Dimensions]
	f.Weights = f.Weights[2:]
	if _, err := decode(f); err == nil {
		t.Fatal("accepted short table")
	}
	a, b := top([]float64{1, 2, 2, 2})
	if a != 1 || b != 2 {
		t.Fatal(a, b)
	}
	known := map[string]bool{}
	for _, s := range skills.LoadExtraction().Skills() {
		known[s.Name] = true
	}
	for _, s := range f.Skills {
		if !known[s] {
			t.Logf("role table skill no longer in registry: %s", s)
		}
	}
}

func TestLevelParity(t *testing.T) {
	l, err := LoadLevels()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/level-parity.json")
	if err != nil {
		t.Fatal(err)
	}
	var jobs []struct {
		Title  string
		Vector []byte
		Skills []string
		Rules  []string `json:"rule_labels"`
		Scores []float64
		Level  float64
	}
	if err := json.Unmarshal(raw, &jobs); err != nil || len(jobs) != 60 {
		t.Fatalf("level jobs %d: %v", len(jobs), err)
	}
	for i, j := range jobs {
		job, err := Prepare(j.Vector, j.Title, j.Skills)
		if err != nil {
			t.Fatal(err)
		}
		scores := l.fit.scores(job, j.Rules)
		if len(j.Scores) != 5 || len(scores) != len(j.Scores) {
			t.Fatalf("job %d score count %d", i, len(scores))
		}
		for k, want := range j.Scores {
			if math.Abs(scores[k]-want) > 0.0005 {
				t.Errorf("job %d column %d got %g want %g", i, k, scores[k], want)
			}
		}
		var years *int
		var seniority *string
		for _, rule := range j.Rules {
			if strings.HasPrefix(rule, "y") && rule != "y?" {
				var y int
				if _, err := fmt.Sscanf(rule, "y%d", &y); err != nil {
					t.Fatal(err)
				}
				if y == 12 {
					y = 15
				}
				years = &y
			}
			if strings.HasPrefix(rule, "l_") && rule != "l_none" {
				value := rule[2:]
				seniority = &value
			}
		}
		got := l.Predict(job, years, seniority)
		if math.Abs(got-j.Level) > 0.0005 {
			t.Errorf("job %d got level %g want %g", i, got, j.Level)
		}
	}
}

func TestTechnicalLead(t *testing.T) {
	fit := technicalFit{Vector: make([]float64, Dimensions), Base: -1, Cutoff: 1,
		Words: map[string][2]float64{tokenID("alpha"): {3, 2}, tokenID("beta"): {4, 1}}}
	body := strings.Repeat("क", 5978) + "Alpha beta ALPHA!     " + "gamma"
	fit.Words[tokenID("gamma")] = [2]float64{1, 90}
	job := &Features{UnsureText: &body}
	// -1 + (3*2 + 4*1)/5 equals the cutoff exactly.
	if got := fit.lead(job); got != 0.2 {
		t.Fatalf("boundary lead %g", got)
	}
	body = ""
	if got := fit.lead(job); got >= 0 {
		t.Fatalf("missing text lead %g", got)
	}
}

// Isolate both inclusive boundaries from the fitted weights. A second real
// role within 0.15 must survive either route to publication.
func TestCombinedLead(t *testing.T) {
	table := Table{
		base: make([]float64, len(columns)), dense: make([][Dimensions]float64, len(columns)),
		gap: 0.15, roleCutoff: 0.2,
		technical: &technicalFit{Vector: make([]float64, Dimensions), Cutoff: 1.90},
	}
	body, empty := "Example duties", ""
	for _, tc := range []struct {
		name              string
		text              *string
		role, logit, want float64
		qualifies         bool
	}{
		{"role boundary", &body, 0.2, -2, 0.2, true},
		{"just below role boundary", &body, math.Nextafter(0.2, 0), -2, math.Nextafter(0.2, 0), false},
		{"role only", &body, 0.32, 1.8, 0.32, true},
		{"technical boundary", &body, -0.4, 1.90, 0.2, true},
		{"role stronger", &body, 0.76, 2.9, 0.76, true},
		{"technical stronger", &body, 0.30, 3.9, 0.40, true},
		{"both below", &body, 0.19, 1.85, 0.195, false},
		{"missing text", &empty, 0.95, 9, -1, false},
		{"shown", nil, 0.48, 9, 0.48, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table.base[0], table.base[1] = tc.role, tc.role-0.1
			table.technical.Base = tc.logit
			// The two selected roles must also beat every other real column.
			for i := 2; i < len(columns); i++ {
				table.base[i] = -2
			}
			table.base[slices.Index(columns, none)] = 0
			p := table.Predict(&Features{UnsureText: tc.text}, nil)
			if math.Abs(p.Lead-tc.want) > 1e-12 || (p.Lead >= 0.2) != tc.qualifies {
				t.Fatalf("lead %g want %g, reaches %t", p.Lead, tc.want, tc.qualifies)
			}
			if tc.text == &empty {
				if p.Best != none || len(p.Labels) != 0 {
					t.Fatalf("missing description returned labels: %+v", p)
				}
			} else if !slices.Equal(p.Labels, columns[:2]) {
				t.Fatalf("changed real-role pair: %+v", p)
			}
		})
	}
}
