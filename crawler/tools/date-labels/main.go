// Command date-labels reads one job per line. No board, network or database access.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func main() {
	if err := run(os.Stdin, os.Stdout, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer, now time.Time) error {
	ist := time.FixedZone("IST", 19800)
	today := now.In(ist).Format(time.DateOnly)
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, 16<<20)
	enc := json.NewEncoder(out)
	for line := 1; scanner.Scan(); line++ {
		var row struct {
			ID           json.RawMessage
			System, Text string
			First        string `json:"first_seen"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil || len(row.ID) == 0 {
			return fmt.Errorf("invalid job on line %d", line)
		}
		first, err := time.Parse(time.DateOnly, row.First)
		if err != nil {
			first, err = time.Parse(time.RFC3339, row.First)
			if err != nil {
				return fmt.Errorf("invalid first_seen on line %d", line)
			}
		}
		result := struct {
			ID  json.RawMessage `json:"id"`
			Day string          `json:"day"`
		}{ID: row.ID}
		p := platform.Posting{DescriptionPlain: row.Text}
		if f := p.ResolveDate(time.Time{}); f != nil && f.Precision == "day" && !f.Approximate && f.Date <= today && f.Date <= first.In(ist).Format(time.DateOnly) {
			result.Day = f.Date
		}
		if err := enc.Encode(result); err != nil {
			return err
		}
	}
	return scanner.Err()
}
