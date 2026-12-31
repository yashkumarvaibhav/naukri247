// Command naukri247-clean-text previews stored-text edits on JSON Lines.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 1 {
		return preview(os.Stdin, os.Stdout)
	}
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: naukri247-clean-text [input.jsonl]")
	}
	f, err := os.Open(os.Args[1]) // #nosec G304 G703 -- local operator-selected input.
	if err != nil {
		return err
	}
	defer f.Close()
	return preview(f, os.Stdout)
}

func preview(r io.Reader, w io.Writer) error {
	scan := bufio.NewScanner(r)
	scan.Buffer(nil, 32<<20)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	n := 0
	for scan.Scan() {
		n++
		var row struct {
			Title    string  `json:"title"`
			Platform string  `json:"platform"`
			Text     *string `json:"text"`
		}
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil || row.Text == nil {
			return fmt.Errorf("line %d: expected JSON object with text string", n)
		}
		*row.Text = jobtext.Stored(row.Platform, *row.Text)
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return scan.Err()
}
