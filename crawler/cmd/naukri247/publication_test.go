package main

import (
	"strings"
	"testing"
)

func TestPartialJSONCommandGuards(t *testing.T) {
	token := strings.Repeat("a", 64)
	for _, args := range [][]string{
		{"--partial-json", "--apply"},
		{"--partial-json", "--apply", "--review", "bad"},
		{"--partial-json", "--review", token},
		{"--review", token, "--apply"},
		{"--partial-json", "--stored-only"},
		{"--partial-json", "--undo-batch", "1", "--apply", "--review", token},
	} {
		if code := runPublicationDates(append([]string{"--board-id", "3"}, args...)); code != 2 {
			t.Fatalf("%v: got %d", args, code)
		}
	}
}
