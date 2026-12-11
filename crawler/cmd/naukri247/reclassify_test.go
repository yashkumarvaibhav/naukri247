package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestReclassifyFilesUseHoldManifestFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.json")
	input := []store.HoldManifest{
		{BatchID: "one", Jobs: []store.HoldJob{{JobID: 1, Action: "hold", Reason: "excluded"}}},
		{BatchID: "two", Jobs: []store.HoldJob{{JobID: 2, Action: "relabel", Reason: "title_role"}}},
	}
	var log bytes.Buffer
	if err := writeReclassifyManifests(path, input, &log); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{path, path + ".002.json"} {
		m, err := readHoldManifest(name)
		if err != nil || m.BatchID != input[i].BatchID || len(m.Jobs) != 1 || m.Jobs[0].JobID != input[i].Jobs[0].JobID {
			t.Fatalf("manifest %s = %+v, %v", name, m, err)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := writeReclassifyManifests(path, input, &log); !os.IsExist(err) {
		t.Fatalf("expected existing second path to stop the write, got %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("partial first file remains: %v", err)
	}
	if m, err := readHoldManifest(path + ".002.json"); err != nil || m.BatchID != "two" {
		t.Fatalf("existing manifest changed: %+v, %v", m, err)
	}
}
