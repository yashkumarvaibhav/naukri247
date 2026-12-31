// Command years-compare reads public postings from stdin. Unknown keys
// (including annotations) are discarded before extraction.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

type posting struct {
	ID                    json.RawMessage `json:"id"`
	Title, Platform, Text string
	JobType               string  `json:"job_type"`
	Experience            *string `json:"structured_experience"`
}

type result struct {
	ID        json.RawMessage `json:"id"`
	Min       *int16          `json:"min"`
	Max       *int16          `json:"max"`
	MonthsMin *int            `json:"months_min"`
	MonthsMax *int            `json:"months_max"`
	Field     string          `json:"field"`
	Source    string          `json:"source"`
	Conflict  bool            `json:"conflict"`
	Reason    string          `json:"reason"`
	Stored    bool            `json:"stored_equal"`
	Other     string          `json:"non_years_sha256"`
	Coupled   string          `json:"coupled_sha256"`
}

func read(p posting) (result, error) {
	in := extract.Input{Title: p.Title, Text: p.Text, Employment: p.JobType}
	out := result{ID: p.ID, Field: "missing", Source: "none", Reason: "unstated"}
	if p.Experience != nil {
		in.Experience = *p.Experience
		out.Field = "invalid"
	}
	r := extract.Run(in)
	stored, err := extract.ExtractStoredCoverage(in.Title, in.Text, r.JobType, r.DetailsJSON)
	if err != nil {
		return out, err
	}
	out.Stored = reflect.DeepEqual(stored, r.Coverage)
	out.Min, out.Max = r.YearBounds()
	e := r.Exp
	if e.MonthsKnown {
		if !e.MonthsMinOnly {
			out.MonthsMax = &e.MonthsMax
		}
		if !e.MonthsMaxOnly {
			out.MonthsMin = &e.MonthsMin
		}
	}
	out.Conflict = e.Conflict
	switch {
	case r.ExpSource == "api":
		out.Field, out.Source, out.Reason = "parsed", "api", "structured"
	case e.Conflict:
		out.Reason = "incompatible_requirements"
	case r.EarlyCareerCue != "":
		out.Source, out.Reason = "description", "early_career"
	case e.Known:
		out.Source, out.Reason = e.Selected, "numeric"
		if out.Source == "" {
			out.Source = "description"
		}
	}
	// Keep all other result columns and details, including skill years.
	// Report downstream consequences independently of unrelated changes.
	var details map[string]json.RawMessage
	if err := json.Unmarshal(r.DetailsJSON, &details); err != nil {
		return out, err
	}
	coupled := map[string]json.RawMessage{}
	for _, key := range []string{"seniority", "fresher_friendly", "fresher_friendly_reason", "suggested_experience"} {
		coupled[key] = details[key]
		delete(details, key)
	}
	for _, key := range []string{"exp_min", "exp_max", "exp_months_min", "exp_months_max", "experience_provenance", "experience_requirements", "employer_numeric_experience", "employer_early_career_cue", "structured_experience"} {
		delete(details, key)
	}
	r.Coverage = extract.Coverage{}
	r.DetailsJSON = nil
	out.Other, err = digest([]any{r, details})
	if err != nil {
		return out, err
	}
	out.Coupled, err = digest(coupled)
	return out, err
}

func digest(v any) (string, error) {
	b, err := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b)), err
}

func compare(input io.Reader, output io.Writer) error {
	scan := bufio.NewScanner(input)
	scan.Buffer(nil, 16<<20)
	enc := json.NewEncoder(output)
	for line := 1; scan.Scan(); line++ {
		var p posting
		if json.Unmarshal(scan.Bytes(), &p) != nil || len(p.ID) == 0 || p.ID[0] != '"' && (p.ID[0] < '0' || p.ID[0] > '9') {
			return fmt.Errorf("invalid posting on line %d", line)
		}
		r, err := read(p)
		if err != nil {
			return fmt.Errorf("extraction failed on line %d", line)
		}
		if err := enc.Encode(r); err != nil {
			return errors.New("output failed")
		}
	}
	return scan.Err()
}

func main() {
	if err := compare(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
