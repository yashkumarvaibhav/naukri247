package filter

import (
	"bytes"
	"testing"
)

// Identical JD text for two roles must not share an inference key. The prompt
// sees the title and the department, and description_hash stays the plain text.
func TestCacheKeyIncludesTitleAndDepartment(t *testing.T) {
	plain := "Own design verification and static timing for this block. Review constraints, close timing, and file bugs against the RTL."
	dv := CacheKey("Design Verification Engineer", "Silicon", plain)
	sta := CacheKey("STA Engineer", "Silicon", plain)
	if bytes.Equal(dv, sta) {
		t.Fatal("identical text with different titles shares one inference key")
	}
	dept := CacheKey("Design Verification Engineer", "Physical Design", plain)
	if bytes.Equal(dv, dept) {
		t.Fatal("a department edit reused the inference key")
	}
	if bytes.Equal(dv, DescriptionHash(plain)) || bytes.Equal(sta, DescriptionHash(plain)) {
		t.Fatal("inference key collapsed to description_hash")
	}
	if !bytes.Equal(DescriptionHash(plain), DescriptionHash(plain)) {
		t.Fatal("description hash changed")
	}
}

func TestCacheKeyReusesIdenticalDecisionInputs(t *testing.T) {
	plain := "Build REST APIs in Go and PostgreSQL."
	a := CacheKey("Backend Engineer", "Engineering", plain)
	b := CacheKey("Backend Engineer", "Engineering", plain)
	if !bytes.Equal(a, b) {
		t.Fatal("identical decision inputs did not reuse a key")
	}
}
