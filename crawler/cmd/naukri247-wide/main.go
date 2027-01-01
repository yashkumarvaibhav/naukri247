// Command naukri247-wide compares a cityless job export without database access.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"io"
	"log"
	"os"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: naukri247-wide jobs.jsonl[.gz]")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(os.Args[1], ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			log.Fatal(err)
		}
		defer z.Close()
		r = z
	}
	w := csv.NewWriter(os.Stdout)
	if err := w.Write([]string{"id", "old line", "new line", "new city"}); err != nil {
		log.Fatal(err)
	}
	s := bufio.NewScanner(r)
	s.Buffer(nil, 16<<20)
	for s.Scan() {
		var j struct {
			ID                json.RawMessage
			Mode, Description string
			Sources           []struct{ Raw string }
		}
		if err := json.Unmarshal(s.Bytes(), &j); err != nil {
			log.Fatal(err)
		}
		var raw []string
		for _, source := range j.Sources {
			raw = append(raw, source.Raw)
		}
		line, city := filter.WidePlace(raw, j.Description, j.Mode)
		const old = "Location not stated"
		if city != "" {
			line = city
		} else if line == "" {
			line = old
		}
		if err := w.Write([]string{strings.Trim(string(j.ID), "\""), old, line, city}); err != nil {
			log.Fatal(err)
		}
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		log.Fatal(err)
	}
}
