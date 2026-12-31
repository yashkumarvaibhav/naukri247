package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestOffline(t *testing.T) {
	const row = `{"id":42,"title":"Engineer","platform":"unknown","text":"PRIVATE_MARKER Experience: 6-9 years. Required skills: SQL.","right":{"bounds":"20:21"}`
	var out bytes.Buffer
	if err := compare(strings.NewReader(row+"}\n"+row+`,"structured_experience":"5-30"}`+"\n"+row+`,"structured_experience":"invalid"}`), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "PRIVATE_MARKER") {
		t.Fatal("description leaked")
	}
	dec := json.NewDecoder(&out)
	var digest string
	for i, status := range []string{"missing", "parsed", "invalid"} {
		var r result
		if err := dec.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			digest = r.Other
		}
		if !r.Stored || digest == "" || digest != r.Other || r.Field != status || r.Min == nil || r.Max == nil {
			t.Fatalf("row %d %+v", i, r)
		}
		if i == 1 {
			if *r.Min != 5 || *r.Max != 30 || r.Source != "api" {
				t.Fatal(r)
			}
		} else if *r.Min != 6 || *r.Max != 9 {
			t.Fatal(r)
		}
	}
}
