package migrations

import (
	"strings"
	"testing"
)

// The migration has to repeat the whole trigger. Compare the embedded SQL
// outside the keyed read and its scoped planner setting with the 043 source.
func TestMatchingLookupScope(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := FS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cut := func(sql, marker string) (string, string) {
		t.Helper()
		before, after, ok := strings.Cut(sql, marker)
		if !ok {
			t.Fatalf("missing %q", marker)
		}
		return before, after
	}
	const signature = "FUNCTION jobs.refresh_matching() RETURNS trigger"
	_, old := cut(read("043_ready_matching.sql"), signature)
	_, installed := cut(read("050_matching_lookup.sql"), "CREATE OR REPLACE "+signature)
	oldPrefix, old := cut(old, "    WITH wanted AS MATERIALIZED (")
	newPrefix, installed := cut(installed, "    -- An empty statistics sample")
	if oldPrefix != newPrefix {
		t.Fatal("050 changed 043 before the keyed lookup")
	}
	// Compare through the final insert, allowing the extra block indentation.
	const previous = "), previous AS MATERIALIZED ("
	_, old = cut(old, previous)
	_, installed = cut(installed, previous)
	oldWrite, _ := cut(old, "    RETURN NULL;")
	newWrite, tail := cut(installed, "        IF prior_mode IS NOT NULL THEN")
	if strings.Join(strings.Fields(oldWrite), " ") != strings.Join(strings.Fields(newWrite), " ") {
		t.Fatal("050 changed how matching rows are compared or replaced")
	}
	_, tail = cut(tail, "PERFORM set_config('plan_cache_mode', prior_mode, true);")
	const end = `END IF;
    END;
    RETURN NULL;
END $$;

REVOKE ALL ON FUNCTION jobs.refresh_matching() FROM PUBLIC;`
	if strings.TrimSpace(tail) != end {
		t.Fatal("unexpected statement after planner restoration")
	}
}
