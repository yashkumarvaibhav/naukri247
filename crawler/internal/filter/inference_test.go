package filter

import (
	"bytes"
	"strings"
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

func TestModelVersionPinsRevisionPromptAndTaxonomy(t *testing.T) {
	rev, err := ApprovedRevision(DefaultModelID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rev) != 40 || strings.Contains(rev, "-") {
		t.Fatalf("revision %q is not a snapshot commit", rev)
	}
	other, err := ApprovedRevision("Qwen/Qwen2.5-32B-Instruct-AWQ")
	if err != nil || other == rev {
		t.Fatalf("32B snapshot %q err %v", other, err)
	}
	if ModelVersion("not-a-model") != "" {
		t.Fatal("an unknown model received a version")
	}
	got := ModelVersion("")
	for _, part := range []string{DefaultModelID, rev, PromptVersion(), TaxonomyVersion()} {
		if !strings.Contains(got, part) {
			t.Fatalf("model version %q missing %s", got, part)
		}
	}
	plain := "Build REST APIs in Go and PostgreSQL."
	title, dept := "Backend Engineer", "Engineering"
	same := InferenceKey(title, dept, plain, got)
	if !bytes.Equal(same, CacheKey(title, dept, plain)) {
		t.Fatal("default inference key did not match CacheKey")
	}
	revised := InferenceKey(title, dept, plain, DefaultModelID+"@other+"+PromptVersion()+"+"+TaxonomyVersion())
	prompt := InferenceKey(title, dept, plain, DefaultModelID+"@"+rev+"+p2+"+TaxonomyVersion())
	taxonomy := InferenceKey(title, dept, plain, DefaultModelID+"@"+rev+"+"+PromptVersion()+"+other")
	if bytes.Equal(same, revised) || bytes.Equal(same, prompt) || bytes.Equal(same, taxonomy) {
		t.Fatal("a revision, prompt, or taxonomy change reused the inference key")
	}
}
