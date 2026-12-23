package extract

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Context excerpts retain the headings, duration sentences and neighboring
// sentences. Trial values are reference outputs only, never parser inputs.
type contextJob struct {
	Rule, Title, Text, Expected, Trial string
}

func contextJobs(t *testing.T, file string, count int) []contextJob {
	t.Helper()
	data, err := os.ReadFile("testdata/" + file + ".jsonl") // #nosec G304 -- fixed test paths below.
	if err != nil {
		t.Fatal(err)
	}
	var jobs []contextJob
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var j contextJob
		if err := json.Unmarshal([]byte(line), &j); err != nil || j.Rule == "" || j.Text == "" || j.Expected == "" {
			t.Fatalf("%s row %d invalid: %v", file, len(jobs)+1, err)
		}
		jobs = append(jobs, j)
	}
	if len(jobs) != count {
		t.Fatalf("%s has %d rows", file, len(jobs))
	}
	return jobs
}

func (j contextJob) prediction(minimumOnly bool) string {
	got := ExtractCoverage(j.Title, j.Text, "")
	if minimumOnly {
		if !got.Exp.Known || got.Exp.MaxOnly || got.EarlyCareerCue != "" {
			return "?"
		}
		lo, _ := got.YearBounds()
		return bound(lo)
	}
	if prediction := numericPrediction(got); len(prediction) > 0 {
		return prediction[0]
	}
	return ":"
}

func TestKeepExperienceDecisions(t *testing.T) {
	marked, correct := 0, 0
	for i, j := range contextJobs(t, "experience-context2", 100) {
		if j.Rule == "already right, keep" {
			marked++
		} else if j.Trial != j.Expected {
			continue
		}
		correct++
		if got := j.prediction(false); got != j.Trial || got != j.Expected {
			t.Errorf("row %d changed from %s to %s", i+1, j.Trial, got)
		}
	}
	if marked != 42 || correct != 43 {
		t.Fatalf("marked=%d correct=%d", marked, correct)
	}
}

func scoreExperienceContexts(t *testing.T) {
	// Always score the original labels. The separate behavioral tests guard
	// policy disagreements without substituting alternative fixture labels.
	for _, sample := range []struct {
		file        string
		n, minimum  int
		minimumOnly bool
		preserved   int
	}{{"experience-context", 98, 90, false, 90}, {"experience-context2", 100, 97, false, 97}, {"experience-context3", 168, 160, true, 128}} {
		file, n := sample.file, sample.n
		t.Run(file, func(t *testing.T) {
			type score struct{ correct, total int }
			counts := map[string]score{}
			var rules []string
			// Baselines for dev and dev2 come from run 51439299149 at 16883cb.
			// Dev3 includes the owner's original trial minimum in each row.
			var baseline []string
			if !sample.minimumOnly {
				b, err := os.ReadFile("testdata/" + file + ".baseline") // #nosec G304 -- fixed sample paths.
				if err != nil {
					t.Fatal(err)
				}
				baseline = strings.Fields(string(b))
				if len(baseline) != n {
					t.Fatal("wrong baseline length")
				}
			}
			kept, total := 0, 0
			for i, j := range contextJobs(t, file, n) {
				result := counts[j.Rule]
				if result.total == 0 {
					rules = append(rules, j.Rule)
				}
				result.total++
				got := j.prediction(sample.minimumOnly)
				previous := j.Trial
				if !sample.minimumOnly {
					previous = baseline[i]
				}
				if previous == j.Expected {
					if got != previous {
						t.Errorf("%s regression row=%d old=%s new=%s", file, i+1, previous, got)
					} else {
						kept++
					}
				}
				if got == j.Expected {
					result.correct++
					total++
				} else {
					t.Logf("%s row=%d expected=%s got=%s rule=%s", file, i+1, j.Expected, got, j.Rule)
				}
				counts[j.Rule] = result
			}
			for _, rule := range rules {
				c := counts[rule]
				t.Logf("%s %s %d/%d", file, rule, c.correct, c.total)
			}
			t.Logf("%s exact %d/%d", file, total, n)
			t.Logf("%s preserved %d/%d", file, kept, sample.preserved)
			if kept != sample.preserved {
				t.Errorf("%s retained %d of %d", file, kept, sample.preserved)
			}
			if total < sample.minimum {
				t.Errorf("%s exact matches %d below %d", file, total, sample.minimum)
			}
		})
	}
}

func TestCampusExperience(t *testing.T) {
	c := ExtractCoverage("Graduate Engineer", "What we offer\nLearn from mentors with cumulative 50+ years in software.\nOur founding team:\nArchitect, 18+ yrs tech exp\nRequirements\nFreshers can apply.", "")
	if !c.Fresher || c.Exp.HasTwoYearMinimum || c.Suggested != nil || c.EarlyCareerCue == "" || len(c.requirements) != 0 {
		t.Fatalf("campus eligibility %+v", c)
	}
}
