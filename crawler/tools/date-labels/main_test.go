package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestKnownLabels(t *testing.T) {
	data, err := os.ReadFile("testdata/labels.ndjson")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(bytes.NewReader(data), &out, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	counts := map[string]int{}
	for line := range bytes.Lines(data) {
		var input struct {
			ID           json.RawMessage
			System, Want string
		}
		var result struct {
			ID  json.RawMessage
			Day string
		}
		if err := json.Unmarshal(line, &input); err != nil {
			t.Fatal(err)
		}
		if err := dec.Decode(&result); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(input.ID, result.ID) || input.Want != result.Day {
			t.Errorf("%s: got %s want %s", input.ID, result.Day, input.Want)
		}
		if result.Day != "" {
			counts[input.System]++
		} else {
			counts["empty"]++
		}
	}
	if counts["workday"] != 54 || counts["careerpage"] != 6 || counts["empty"] != 8 || dec.More() {
		t.Fatal(counts)
	}
}

func TestIndiaBounds(t *testing.T) {
	const lines = `{"id":"a","system":"workday","text":"Posted on November 30, 2026","first_seen":"2026-11-29T18:30:00Z"}
{"id":2,"system":"careerpage","text":"Posted on November 30, 2026","first_seen":"2026-11-29"}
{"id":3,"system":"workday","text":"Posted: 2026-12-01","first_seen":"2026-12-02"}
`
	var out bytes.Buffer
	if err := run(strings.NewReader(lines), &out, time.Date(2026, 11, 29, 18, 30, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if out.String() != `{"id":"a","day":"2026-11-30"}
{"id":2,"day":""}
{"id":3,"day":""}
` {
		t.Fatal(out.String())
	}
}
