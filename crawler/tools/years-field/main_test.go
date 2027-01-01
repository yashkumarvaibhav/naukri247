package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestExportBounds(t *testing.T) {
	input := `{"id":9,"site_field":"7 to ","text":"Experience: 9-11 years"}
{"id":"abc","site_field":"7 to 9","text":"Experience: 3-5 years"}`
	var b bytes.Buffer
	if err := run(strings.NewReader(input), &b); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&b)
	for _, want := range []output{
		{json.RawMessage("9"), "7", "", "api", "site field retained"},
		{json.RawMessage(`"abc"`), "3", "5", "rules", "text over site field"},
	} {
		var got output
		if err := dec.Decode(&got); err != nil || !bytes.Equal(got.ID, want.ID) || got.From != want.From || got.To != want.To || got.Source != want.Source || got.Reason != want.Reason {
			t.Errorf("%+v %v", got, err)
		}
	}
}
