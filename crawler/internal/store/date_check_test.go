package store

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDateCheckComparison(t *testing.T) {
	before := dateSnapshot{At: time.Date(2026, 12, 30, 18, 29, 59, 0, time.UTC)}
	after := dateSnapshot{At: before.At.Add(time.Second)}
	for i := int64(1); i <= 50; i++ {
		r := dateRow{ID: i, Company: 1, System: "ashby", Kind: "posted", Day: "2026-12-29", name: "Acme"}
		before.Rows = append(before.Rows, r)
		if i == 50 {
			continue
		} // closed
		switch {
		case i <= 6:
			r.Kind, r.Day = "first_seen", ""
			r.read = i != 1
		case i == 7:
			r.Day = "2026-12-28"
		case i == 8:
			r.Day = "2026-12-31"
		case i <= 33:
			r.Day = "2026-12-30"
		}
		after.Rows = append(after.Rows, r)
	}
	after.Rows = append(after.Rows, dateRow{ID: 51, Company: 1, System: "ashby", Kind: "posted", Day: "2026-12-28", name: "Acme"})
	report := compareDates(before, after)
	for k, want := range map[string]int{"lost": 5, "later": 26, "future": 0, "concentration": 25, "coverage_drop": 1} {
		if report.Counts[k] != want {
			t.Fatalf("%s: %+v", k, report)
		}
	}
	if compareDates(after, after).dirty() {
		t.Fatal("persistent concentration")
	}
	if coverageFell(dateShare{50, 50}, dateShare{50, 45}) || coverageFell(dateShare{49, 49}, dateShare{50, 0}) ||
		coverageFell(dateShare{50, 50}, dateShare{49, 0}) {
		t.Fatal("coverage boundary")
	}
}

func TestDateCheckFiles(t *testing.T) {
	dir := t.TempDir()
	state, report := filepath.Join(dir, "state"), filepath.Join(dir, "report")
	s := testStore(t)
	vectorBoard(t, s, 4)
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at='2024-01-01',date_fact='{"kind":"posted","precision":"instant","source":"test"}';
 INSERT INTO jobs.boards(company_id,platform,token) VALUES(1,'ashby','one'),(1,'ashby','two');
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
 SELECT 1,id,'copy','',now() FROM jobs.boards WHERE platform='ashby'`)
	run := func(fail, dirty bool) string {
		t.Helper()
		line, found, err := s.DateCheck(t.Context(), state, report)
		if (err != nil) != fail || dirty != found || fail && line != "" {
			t.Fatalf("line=%q found=%t err=%v", line, found, err)
		}
		return line
	}
	if !strings.Contains(run(false, false), "baseline") {
		t.Fatal("missing baseline notice")
	}
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at=NULL,date_fact='{"kind":"posted","precision":"month","date":"2024-01"}' WHERE id=1;
 UPDATE jobs.job_sources SET last_seen_at=now() WHERE board_id>1;
 UPDATE jobs.jobs SET date_fact='{"kind":"posted","precision":"text"}' WHERE id=2;
 UPDATE jobs.jobs SET posted_at=now()+interval '2 days',date_fact='{"kind":"posted","precision":"instant","source":"test"}' WHERE id=3;
 UPDATE jobs.jobs SET posted_at=NULL,date_fact='{"kind":"posted","precision":"day"}' WHERE id=4`)
	line := run(false, true)
	for _, part := range []string{"lost=1", "invalid_eligibility=1", "future=1", "missing=1", "ashby"} {
		if !strings.Contains(line, part) {
			t.Fatal(line)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal(info, err)
		}
		b, err := os.ReadFile(path) // #nosec G304 -- test directory
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if !json.Valid(read(report)) {
		t.Fatal("bad report")
	}
	original := read(state)
	unchanged := func(want []byte) {
		t.Helper()
		run(true, false)
		if !bytes.Equal(read(state), want) {
			t.Fatal("replaced on failure")
		}
	}
	unlock, err := lockDateState(state)
	if err != nil {
		t.Fatal(err)
	}
	unchanged(original)
	unlock()
	report = state
	unchanged(original)
	report = filepath.Join(dir, "absent", "out")
	unchanged(original)
	report = ""
	cutoverExec(t, s, `UPDATE jobs.jobs SET date_fact='{"kind":"posted","precision":"day","date":"bad"}' WHERE id=4`)
	unchanged(original)
	cutoverExec(t, s, `UPDATE jobs.jobs SET date_fact=NULL WHERE id=4`)
	var newer bytes.Buffer
	w := gzip.NewWriter(&newer)
	if _, err := w.Write([]byte(`{"version":999,"at":"2026-12-31T00:00:00Z","rows":[]}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, []byte("broken"), original[:len(original)-1], newer.Bytes()} {
		if err := os.WriteFile(state, bad, 0600); err != nil {
			t.Fatal(err)
		}
		unchanged(bad)
	}
}

func TestDateCheckBefore048(t *testing.T) {
	s, _ := cutover047(t)
	path := filepath.Join(t.TempDir(), "state")
	if line, _, err := s.DateCheck(t.Context(), path, ""); err == nil || line != "" {
		t.Fatal(line, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// Measure an isolated production binary, excluding fixture setup and the race-enabled test process.
func TestDateCheckCost(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("Actions only")
	}
	s := testStore(t)
	dir := t.TempDir()
	bin, state, report := filepath.Join(dir, "naukri247"), filepath.Join(dir, "state"), filepath.Join(dir, "report")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../cmd/naukri247").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	cutoverExec(t, s, `INSERT INTO jobs.companies(name,domain) SELECT 'Employer '||i,'e'||i||'.test' FROM generate_series(1,300) i;
 INSERT INTO jobs.boards(company_id,platform,token) SELECT id,CASE id%2 WHEN 0 THEN 'ashby' ELSE 'greenhouse' END,id::text FROM jobs.companies`)
	for _, n := range []int{30000, 100000} {
		_, err := s.pool.Exec(t.Context(), `INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
 content_hash,description_hash,posted_at,apply_url)
 SELECT i%300+1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
 'x','x',CASE WHEN i%7<>0 THEN timestamptz '2024-12-31'-(i%367)*interval '1 day' END,'https://jobs.test/'||i
 FROM generate_series((SELECT count(*)::int+1 FROM jobs.jobs),$1::int) i`, n)
		if err != nil {
			t.Fatal(err)
		}
		cutoverExec(t, s, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
 SELECT j.id,b.id,j.id::text,'x',now() FROM jobs.jobs j JOIN jobs.boards b ON b.company_id=j.company_id
 WHERE NOT EXISTS(SELECT FROM jobs.job_sources s WHERE s.job_id=j.id);
 ANALYZE jobs.jobs; ANALYZE jobs.job_sources`)
		for pass := 1; pass <= 2; pass++ {
			// Isolate the peak from the race-enabled parent footprint at fork.
			usage := filepath.Join(dir, "peak")
			start := time.Now()
			cmd := exec.CommandContext(t.Context(), "/usr/bin/time", "-f", "%M", "-o", usage, bin, "date-check", "--state", state, "--report", report) // #nosec G204 -- freshly built fixture
			out, err := cmd.CombinedOutput()
			elapsed := time.Since(start)
			if err != nil || !strings.Contains(string(out), fmt.Sprintf("jobs=%d ", n)) {
				t.Fatalf("%v %s", err, out)
			}
			info, err := os.Stat(state)
			if err != nil {
				t.Fatal(err)
			}
			peak, err := os.ReadFile(usage) // #nosec G304 -- private temporary test directory
			if err != nil {
				t.Fatal(err)
			}
			rss, err := strconv.ParseInt(strings.TrimSpace(string(peak)), 10, 64)
			if err != nil || rss <= 0 {
				t.Fatalf("invalid peak RSS %q: %v", peak, err)
			}
			t.Logf("date-check jobs=%d pass=%d state_bytes=%d peak_KiB=%d elapsed=%s", n, pass, info.Size(), rss, elapsed)
			if n == 30000 && (rss*1024 > 200000000 || elapsed > time.Minute) {
				t.Fatal("date-check budget")
			}
		}
	}
	// Check the executable contract, including failures before any summary.
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at=now()+interval '2 days',date_fact='{"kind":"posted","precision":"instant","source":"test"}' WHERE id=1`)
	for _, want := range []int{3, 1} {
		if want == 1 {
			if err := os.WriteFile(state, []byte("corrupt"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.CommandContext(t.Context(), bin, "date-check", "--state", state) // #nosec G204 -- freshly built fixture
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want ||
			want == 3 && !bytes.Contains(out, []byte("future=1")) || want == 1 && (len(out) != 0 || stderr.Len() == 0) {
			t.Fatalf("expected exit %d: %v stdout=%s stderr=%s", want, err, out, stderr.String())
		}
	}
}

func TestDateCheckMidnightAndLimits(t *testing.T) {
	before := dateSnapshot{At: time.Date(2026, 12, 31, 18, 29, 59, 0, time.UTC)}
	after := dateSnapshot{At: before.At.Add(time.Second)}
	for i := int64(1); i <= 164; i++ {
		after.Rows = append(after.Rows, dateRow{ID: i, Company: (i-1)/4 + 1, name: "Test\nEmployer", System: "ashby", Kind: "first_seen", display: "2027-01-01"})
	}
	before.Rows = after.Rows
	report := compareDates(dateSnapshot{At: before.At.Add(-time.Hour)}, before)
	if report.Counts["future"] != 164 || len(report.Findings) != 41 || len(report.Findings[40].IDs) != 4 ||
		strings.Count(report.summary(), "\n") != 40 || !strings.Contains(report.summary(), "ids=[1 2 3]") {
		t.Fatal(report.summary())
	}
	if compareDates(before, after).dirty() {
		t.Fatal("today in India")
	}
}

func TestDateCheckCrossPostedThreshold(t *testing.T) {
	old := dateSnapshot{At: time.Unix(1, 0)}
	current := dateSnapshot{At: time.Unix(2, 0)}
	for i := int64(1); i <= 41; i++ {
		for _, system := range []string{"ashby", "lever"} {
			r := dateRow{ID: i, Company: 1, System: system, Kind: "first_seen"}
			if i <= 20 {
				r.Kind, r.Day = "posted", "2024-02-01"
			}
			current.Rows = append(current.Rows, r)
		}
	}
	if compareDates(old, current).dirty() {
		t.Fatal("less than half")
	}
	current.Rows = current.Rows[:80]
	result := compareDates(old, current)
	if result.Counts["concentration"] != 20 || len(result.Findings) != 2 {
		t.Fatal(result)
	}
	current.Rows = current.Rows[2:40]
	if compareDates(old, current).dirty() {
		t.Fatal("only 19 distinct jobs")
	}
}
