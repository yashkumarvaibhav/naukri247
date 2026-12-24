// Package meaning_test runs the Python tests of the text recipe with the runner's own python3.
package meaning_test

import (
	"os/exec"
	"testing"
)

func TestRecipe(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "python3", "-I", "-B", "test_recipe.py").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
