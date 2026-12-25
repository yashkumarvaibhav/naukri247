package enterprise

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSparseRippleCapture(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"index.json": `{"host":"fern.ripplehire.com","site":"Garden","answers":[
 {"file":"first","url":"https://fern.ripplehire.com/candidate/candidatejobsearch","form":{"lang":"en","careerSiteUrlParams":"{\"page\":0,\"source\":\"CAREERSITE\",\"search\":\"*:*\",\"token\":\"Garden\"}"}},
 {"file":"last","url":"https://fern.ripplehire.com/candidate/candidatejobsearch","form":{"lang":"en","careerSiteUrlParams":"{\"page\":3,\"source\":\"CAREERSITE\",\"search\":\"*:*\",\"token\":\"Garden\"}"}},
 {"file":"job","url":"https://fern.ripplehire.com/candidate/candidatejobdetail?token=Garden&jobSeq=1&source=CAREERSITE&lang=en"}]}`,
		"first": `{"totalJobCount":4,"jobVoList":[{"jobTitle":"Engineer","jobSeq":"1"}]}`,
		"last":  `{"totalJobCount":4,"jobVoList":[{"jobTitle":"Developer","jobSeq":"4"}]}`,
		"job":   `{"jobVO":{"jobSeq":"1","jobDesc":"Build APIs"},"company":{"password":"canary"}}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var rows, summary bytes.Buffer
	if err := Inspect("ripplehire", dir, &rows, &summary); err != nil {
		t.Fatal(err)
	}
	if strings.Count(rows.String(), "\n") != 2 || !strings.Contains(rows.String(), `"text_found":true`) || !strings.Contains(rows.String(), "#detail/job/4") || strings.Contains(rows.String()+summary.String(), "canary") || !strings.Contains(summary.String(), `"complete":false`) {
		t.Fatal("unexpected capture projection")
	}
}
