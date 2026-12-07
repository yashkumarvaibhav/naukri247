package receiptreview

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestReplayOrder(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "checkpoints.tar.gz")
	body := gzipTar(t, map[string]string{
		"run/checkpoint.jsonl": `{"canonical_key":"greenhouse:one","pilot_outcome":"confirmed_eligible_witness","total":1}` + "\n",
		"full-run/001/checkpoint.jsonl": `{"canonical_key":"greenhouse:one","pilot_outcome":"complete_empty","total":0}` + "\n" +
			`{"canonical_key":"greenhouse:two","pilot_outcome":"confirmed_eligible_witness","total":2}` + "\n",
		"workable-slow-2026-12-07/run/001/checkpoint.jsonl": `{"canonical_key":"greenhouse:two","pilot_outcome":"deferred_cap","total":2}` + "\n",
	})
	if err := os.WriteFile(archive, body, 0o600); err != nil {
		t.Fatal(err)
	}
	registry := map[string]RegistryRow{
		"greenhouse:one": {Key: "greenhouse:one", Class: "queued"},
		"greenhouse:two": {Key: "greenhouse:two", Class: "queued"},
		"teamtailor:old": {Key: "teamtailor:old", Class: "reused_receipt"},
		"ashby:new":      {Key: "ashby:new", Class: "queued"},
	}
	pilot := []byte(`{"canonical_key":"teamtailor:old","admission_mode":"live","pilot_outcome":"confirmed_eligible_witness","total":4}` + "\n")
	robots := []byte(`[{"Board":{"HowFound":"robots-recheck|ashby:new"},"Status":"ok","Tech":1,"India":1,"Total":3,"Truncated":false}]`)
	outcomes, err := Replay(registry, pilot, archive,
		[]string{"run", "full-run"},
		[]string{"workable-slow-2026-12-07/run"},
		[][]byte{robots},
	)
	if err != nil {
		t.Fatal(err)
	}
	if outcomes["greenhouse:one"] != "complete_empty" {
		t.Fatalf("later full-run should replace the first witness: %s", outcomes["greenhouse:one"])
	}
	if outcomes["greenhouse:two"] != "confirmed_eligible_witness" {
		t.Fatalf("a later placeholder must not erase a witness: %s", outcomes["greenhouse:two"])
	}
	if outcomes["teamtailor:old"] != "confirmed_eligible_witness" || outcomes["ashby:new"] != "confirmed_eligible_witness" {
		t.Fatalf("pilot and robots = %#v", outcomes)
	}
}

func TestSampleAndRecruiteeLocations(t *testing.T) {
	sample := []byte(`[{"key":"greenhouse:cmc","locations":{"Chattanooga, TN":3},"titles_and_locations":[["Dental","Chattanooga, TN"]]}]`)
	got, err := SampleLocations(sample)
	if err != nil {
		t.Fatal(err)
	}
	if review := ClassifyLocations(got["greenhouse:cmc"]).Review; review != LocationAmbiguous {
		t.Fatalf("sample review = %s", review)
	}
	summary := []byte(`{"job_evidence_boards":[{"board":"recruitee:example","roles":[{"locations":["Chennai, TN","India"]}]}]}`)
	roles, err := RecruiteeRoleLocations(summary, false)
	if err != nil {
		t.Fatal(err)
	}
	if review := ClassifyLocations(roles["recruitee:example"]).Review; review != LocationClear {
		t.Fatalf("recruitee review = %s", review)
	}
}

func gzipTar(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
