package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

func TestSweepFailureKeepsReportAndFinalLines(t *testing.T) {
	sum := crawl.Summary{
		BoardsOK: 2, BoardsFailed: 1, Duration: time.Second, Bytes: 450, DecisionRows: 4,
		Failures:  []crawl.BoardFailure{{Platform: "lever", Board: "example", Reason: "timeout"}},
		Truncated: []string{"sample"}, Robots: []httpclient.Finding{{Host: "example.test", Status: 200}},
		DropLocation: 1, DropTech: 2,
	}
	want, err := json.MarshalIndent(sum, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	for status, runErr := range []error{nil, crawl.ErrAgeSweep} {
		path := filepath.Join(t.TempDir(), "report.json")
		var out bytes.Buffer
		if got := writeCrawlResult(t.Context(), sum, runErr, path, &out); got != status {
			t.Fatalf("exit=%d want=%d", got, status)
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("report=%s err=%v", got, err)
		}
		for _, line := range []string{sum.String(), "failed platform=lever", "truncated sample", "robots host=example.test", "drop_location=1 drop_tech=2"} {
			if !strings.Contains(out.String(), line) {
				t.Fatalf("missing %q in %s", line, out.String())
			}
		}
	}
}
