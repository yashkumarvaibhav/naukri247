package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestHiddenTechFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.json")
	picks := []store.HiddenTechPick{{ID: 7, Title: "Engineers, \"II\"", Company: "Fixture", Roles: []string{"embedded_firmware"}, Fields: []string{"software_it", "hardware_electronics"}, Lead: 0.2}}
	if err := writeHiddenTechPreview(path, picks); err != nil {
		t.Fatal(err)
	}
	if err := writeHiddenTechPreview(path, nil); err == nil {
		t.Fatal("overwrote review")
	}
	b, err := os.ReadFile(path) // #nosec G304 G122 -- fixture
	if err != nil {
		t.Fatal(err)
	}
	var got []store.HiddenTechPick
	if err = json.Unmarshal(b, &got); err != nil || !reflect.DeepEqual(got, picks) {
		t.Fatalf("preview %v: %v", got, err)
	}
}
