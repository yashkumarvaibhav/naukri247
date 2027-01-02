// Command years-field compares extraction revisions using one JSON object per line.
// It uses only the public extraction surface present before the rule change.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

type input struct {
	ID        json.RawMessage `json:"id"`
	System    string          `json:"system"`
	Title     string          `json:"title"`
	SiteField string          `json:"site_field"`
	Text      string          `json:"text"`
}

type output struct {
	ID     json.RawMessage `json:"id"`
	From   string          `json:"from"`
	To     string          `json:"to"`
	Source string          `json:"source"`
	Reason string          `json:"reason"`
}

func compare(in input) output {
	field := strings.TrimSpace(in.SiteField)
	// The export uses a blank upper endpoint for an unbounded minimum.
	if lo, ok := strings.CutSuffix(field, " to"); ok {
		field = strings.TrimSpace(lo) + "+"
	}
	r := extract.Run(extract.Input{Title: in.Title, Text: in.Text, Experience: field})
	out := output{ID: in.ID, Source: r.ExpSource, Reason: "no parsed site field"}
	lo, hi := r.YearBounds()
	if lo != nil {
		out.From = strconv.Itoa(int(*lo))
	}
	if hi != nil {
		out.To = strconv.Itoa(int(*hi))
	}
	if r.ExpSource == "api" {
		out.Reason = "site field retained"
	} else if strings.Contains(string(r.DetailsJSON), `"experience_override":`) {
		out.Reason = "text over site field"
	} else if !r.Exp.Known {
		out.Reason = "unknown"
	}
	return out
}

func run(reader io.Reader, writer io.Writer) error {
	lines := bufio.NewScanner(reader)
	lines.Buffer(nil, 16<<20)
	enc := json.NewEncoder(writer)
	for n := 1; lines.Scan(); n++ {
		var in input
		if err := json.Unmarshal(lines.Bytes(), &in); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		if err := enc.Encode(compare(in)); err != nil {
			return err
		}
	}
	return lines.Err()
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
