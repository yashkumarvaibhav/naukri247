// Command careercompare emits one offline reader snapshot per supplied list.
// Run via crawler/cmd/careercompare/compare.py to compare revisions and survey rows.
package main

import (
	"encoding/csv"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
)

type snapshot struct {
	Page     string
	Open     map[string]string
	Requests int
	Error    string
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: careercompare INPUT")
	}
	dir := filepath.Join(os.Args[1], "pages")
	root, err := os.OpenRoot(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()
	f, err := root.Open("status.tsv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	out := json.NewEncoder(os.Stdout)
	for _, row := range rows {
		n, err := strconv.Atoi(row[0])
		if err != nil || n < 1 {
			log.Fatal("invalid page number")
		}
		s := snapshot{Page: row[0], Open: map[string]string{}}
		if row[1] != "200" {
			s.Error = "HTTP " + row[1]
		} else {
			data, err := root.ReadFile(strconv.Itoa(n) + ".html")
			if err != nil {
				log.Fatal(err)
			}
			b := platform.Board{Site: "page", Token: row[2]}
			result, err := careerpage.Read(b, func(url string) ([]byte, error) {
				if url == b.Token {
					return data, nil
				}
				s.Requests++
				return nil, os.ErrNotExist
			})
			if err != nil {
				s.Error = err.Error()
			}
			for _, p := range result.Postings {
				if !p.Closed {
					s.Open[p.SourceJobID] = p.Title
				}
			}
		}
		if err := out.Encode(s); err != nil {
			log.Fatal(err)
		}
	}
}
