package crawl

import (
	"encoding/csv"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// decisionLog is one row per India posting, kept or dropped.
type decisionLog struct {
	mu sync.Mutex
	f  *os.File
	w  *csv.Writer
	n  int
}

func newDecisionLog(path string) (*decisionLog, error) {
	f, err := os.Create(path) // #nosec G304 -- path is the --decisions flag the operator passed.
	if err != nil {
		return nil, err
	}
	w := csv.NewWriter(f)
	if err := w.Write([]string{
		"company", "platform", "title", "department", "keep",
		"domains", "subdomains", "stage", "drop_reason", "apply_url", "requirements",
	}); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &decisionLog{f: f, w: w}, nil
}

func decisionRow(company, platformName string, p platform.Posting, dec filter.Decision, plain string) []string {
	if dec.NeedsJD {
		dec.Stage = filter.StageJD
		dec.DropReason = "no_description"
		dec.Keep = false
	}
	keep := "false"
	if dec.Keep {
		keep = "true"
	}
	return []string{
		company,
		platformName,
		oneLine(p.Title),
		deptLabel(p.Department, p.Team),
		keep,
		strings.Join(dec.Domains, "|"),
		strings.Join(dec.Subdomains, "|"),
		dec.Stage,
		dec.DropReason,
		p.ApplyURL,
		requirementsClip(plain),
	}
}

func (d *decisionLog) Write(rows [][]string) {
	if len(rows) == 0 {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, row := range rows {
		if err := d.w.Write(row); err != nil {
			return
		}
		d.n++
	}
}

func (d *decisionLog) N() int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n
}

func (d *decisionLog) Close() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.w.Flush()
	err := d.w.Error()
	if cerr := d.f.Close(); err == nil {
		err = cerr
	}
	return err
}

func deptLabel(department, team string) string {
	department = strings.TrimSpace(department)
	team = strings.TrimSpace(team)
	if department == "" {
		return team
	}
	if team == "" || strings.EqualFold(department, team) {
		return department
	}
	return department + " / " + team
}

func requirementsClip(plain string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return ""
	}
	sec := jd.Split(plain)
	text := sec.Requirements
	if strings.TrimSpace(text) == "" {
		text = sec.SkillText()
	}
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= 800 {
		return text
	}
	runes := []rune(text)
	return string(runes[:800])
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
