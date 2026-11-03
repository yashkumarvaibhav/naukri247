package filter

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

//go:embed model_identity.json
var modelIdentityJSON []byte

// Model, prompt, and taxonomy versions. Cached answers are reused only when
// all three still match. The revision is the Hugging Face snapshot commit of
// the cached weights, not a calendar date. PromptVersion changes with the
// prompt wording, and TaxonomyVersion with the taxonomy or the labelling principles.
const (
	DefaultModelID = "Qwen/Qwen2.5-14B-Instruct-AWQ"
)

type modelIdentity struct {
	DefaultModel    string            `json:"default_model"`
	PromptVersion   string            `json:"prompt_version"`
	TaxonomyVersion string            `json:"taxonomy_version"`
	Revisions       map[string]string `json:"revisions"`
}

func approvedIdentity() modelIdentity {
	var ident modelIdentity
	if err := json.Unmarshal(modelIdentityJSON, &ident); err != nil {
		panic("model identity: " + err.Error())
	}
	return ident
}

// PromptVersion is the prompt wording pinned into every inference key.
func PromptVersion() string { return approvedIdentity().PromptVersion }

// TaxonomyVersion is the taxonomy pinned into every inference key.
func TaxonomyVersion() string { return approvedIdentity().TaxonomyVersion }

// ApprovedRevision is the cached snapshot commit for a known model id.
func ApprovedRevision(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		id = DefaultModelID
	}
	rev := approvedIdentity().Revisions[id]
	if len(rev) != 40 {
		return "", fmt.Errorf("no approved snapshot for %s", id)
	}
	return rev, nil
}

// ApprovedModelVersion is the cache identity: model id, snapshot, prompt, taxonomy.
func ApprovedModelVersion(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		id = DefaultModelID
	}
	rev, err := ApprovedRevision(id)
	if err != nil {
		return "", err
	}
	ident := approvedIdentity()
	return id + "@" + rev + "+" + ident.PromptVersion + "+" + ident.TaxonomyVersion, nil
}

// ModelVersion is ApprovedModelVersion for a known model, or empty when the id is not approved.
func ModelVersion(id string) string {
	v, err := ApprovedModelVersion(id)
	if err != nil {
		return ""
	}
	return v
}

// RunID is the short identity of one prompt file for a model version.
// A caller may store a custom run id instead. DatasetSHA still binds the file.
func RunID(model string, body []byte) string {
	sum := sha256.Sum256(append([]byte(model+"\n"), body...))
	return fmt.Sprintf("%x", sum[:8])
}

// DatasetSHA is the identity of the benchmark bytes a prompt file was built from.
func DatasetSHA(body []byte) string {
	sum := sha256.Sum256(body)
	return fmt.Sprintf("%x", sum[:])
}

// What the model is asked to do. Clear drops never leave the rules.
const (
	RouteClearDrop  = "clear_drop"
	RouteSubdomains = "subdomains"
	RouteDecide     = "decide"
)

// Route sends clear title and department decisions to the rules.
// Anything else, including a JD-stage keep or drop, is decided by the model.
// A clear keep still goes to the model for sub-domain tags.
func Route(d Decision) string {
	if !d.NeedsJD && (d.Stage == StageTitle || d.Stage == StageDepartment) {
		if d.Keep {
			return RouteSubdomains
		}
		return RouteClearDrop
	}
	return RouteDecide
}

// Answer is the schema-checked model output.
type Answer struct {
	Keep       bool
	Domains    []string
	Subdomains []string
	Confidence float64
	Reason     string
}

type answerJSON struct {
	Keep       *bool    `json:"keep"`
	Domains    []string `json:"domains"`
	Subdomains []string `json:"subdomains"`
	Confidence *float64 `json:"confidence"`
	Reason     string   `json:"reason"`
}

// ParseAnswer reads one JSON object. Markdown fences and leading prose are ignored.
// Sub-domains must be taxonomy ids. Domains are derived from those ids.
func ParseAnswer(raw string) (Answer, error) {
	obj, err := firstJSONObject(raw)
	if err != nil {
		return Answer{}, err
	}
	var in answerJSON
	dec := json.NewDecoder(strings.NewReader(obj))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return Answer{}, fmt.Errorf("json: %w", err)
	}
	if dec.More() {
		return Answer{}, fmt.Errorf("extra json")
	}
	if in.Keep == nil || in.Confidence == nil {
		return Answer{}, fmt.Errorf("missing keep or confidence")
	}
	if *in.Confidence < 0 || *in.Confidence > 1 {
		return Answer{}, fmt.Errorf("confidence out of range")
	}
	reason := strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(reason) > 240 {
		reason = string([]rune(reason)[:240])
	}
	subs, err := cleanIDs(in.Subdomains, subdomainSet())
	if err != nil {
		return Answer{}, err
	}
	if _, err := cleanIDs(in.Domains, domainSet()); err != nil {
		return Answer{}, err
	}
	if *in.Keep && len(subs) == 0 {
		return Answer{}, fmt.Errorf("keep with no sub-domain")
	}
	if !*in.Keep {
		return Answer{Keep: false, Confidence: *in.Confidence, Reason: reason}, nil
	}
	subs = collapseRoles(dropBareHardware(subs))
	return Answer{
		Keep: true, Domains: domainsOf(subs), Subdomains: subs,
		Confidence: *in.Confidence, Reason: reason,
	}, nil
}

// Combine applies a model answer on top of the rules.
// An invalid or missing answer leaves the rules decision and marks a
// still-undecided posting with Unsure. A clear keep never flips to a drop.
func Combine(rules Decision, ans *Answer, valid bool) Decision {
	switch Route(rules) {
	case RouteClearDrop:
		return rules
	case RouteSubdomains:
		if !valid || ans == nil || !ans.Keep || len(ans.Subdomains) == 0 {
			return rules
		}
		out := rules
		out.Keep = true
		out.Subdomains = append([]string(nil), ans.Subdomains...)
		out.Domains = domainsOf(out.Subdomains)
		out.Unsure = false
		out.DropReason = ""
		return out
	default:
		if !valid || ans == nil {
			out := rules
			out.Unsure = true
			if out.Stage == "" {
				out.Stage = StageJD
			}
			return out
		}
		if ans.Keep {
			return Decision{
				Keep: true, Unsure: false, Stage: "model",
				Domains:    append([]string(nil), ans.Domains...),
				Subdomains: append([]string(nil), ans.Subdomains...),
			}
		}
		return Decision{Stage: "model", DropReason: "model"}
	}
}

// ClipPlain is the same 80 KB cut the job row hashes.
func ClipPlain(s string) string {
	if len(s) > 80000 {
		return s[:80000]
	}
	return s
}

// DescriptionHash is sha256 of the clipped plain text, matching jobs.description_hash.
func DescriptionHash(plain string) []byte {
	sum := sha256.Sum256([]byte(ClipPlain(plain)))
	return sum[:]
}

// CacheKey is the inference key for the default model version.
// It is not jobs.description_hash: the same JD text with a different title or
// department is a different decision, because the prompt reads both.
func CacheKey(title, department, plain string) []byte {
	return InferenceKey(title, department, plain, ModelVersion(""))
}

// InferenceKey hashes every input the prompt uses, plus the pinned model
// revision and the prompt and taxonomy versions. description_hash stays the
// plain-text hash used for storage.
func InferenceKey(title, department, plain, modelVersion string) []byte {
	if strings.TrimSpace(modelVersion) == "" {
		modelVersion = ModelVersion("")
	}
	requirements, responsibilities := SectionText(plain)
	h := sha256.New()
	write := func(s string) {
		_, _ = io.WriteString(h, s)
		_, _ = h.Write([]byte{0})
	}
	write("naukri247-inference")
	write(modelVersion)
	write(strings.TrimSpace(title))
	write(strings.TrimSpace(department))
	write(requirements)
	write(responsibilities)
	return h.Sum(nil)
}

func subdomainSet() map[string]struct{} {
	out := map[string]struct{}{}
	for _, s := range AllSubdomains {
		out[s.ID] = struct{}{}
	}
	return out
}

func domainSet() map[string]struct{} {
	return map[string]struct{}{DomainSoftware: {}, DomainHardware: {}}
}

func cleanIDs(in []string, allow map[string]struct{}) ([]string, error) {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := allow[s]; !ok {
			return nil, fmt.Errorf("unknown id %q", s)
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return unique(out), nil
}

func firstJSONObject(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(strings.TrimSpace(raw), "```")
	start := strings.IndexByte(raw, '{')
	end := strings.LastIndexByte(raw, '}')
	if start < 0 || end < start {
		return "", fmt.Errorf("no json object")
	}
	return raw[start : end+1], nil
}
