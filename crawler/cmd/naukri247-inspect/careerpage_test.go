package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectCareerFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("list", `<a href="/a">Backend Engineer</a>`)
	write("index.json", `{"https://lilac.example/a":"detail"}`)
	write("detail", "Requirements: "+strings.Repeat("日", 230)+" Apply")
	var out bytes.Buffer
	args := []string{"--mode", "links", "--file", filepath.Join(dir, "list"), "--details", dir, "--base", "https://lilac.example/jobs"}
	if err := inspectCareer(args, &out); err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(&out)
	var job map[string]string
	var end map[string]bool
	if d.Decode(&job) != nil || d.Decode(&end) != nil || !end["complete"] || len([]rune(job["description"])) != 200 || job["title"] != "Backend Engineer" {
		t.Fatal(job, end)
	}
	write("index.json", `{"https://lilac.example/a":"../private"}`)
	if inspectCareer(args, &out) == nil {
		t.Fatal("accepted traversal")
	}
}
