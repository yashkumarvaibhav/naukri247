package filter

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Model and prompt versions. A change to the prompt text bumps PromptVersion
// so cached answers from the previous wording are not reused.
const (
	DefaultModelID = "Qwen/Qwen2.5-14B-Instruct-AWQ"
	PromptVersion  = "p1"
)

// ModelVersion is the cache key's model half: weights id plus prompt version.
func ModelVersion(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		id = DefaultModelID
	}
	return id + "@" + PromptVersion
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

// CacheKey is the classify cache key. A non-empty description is hashed on its
// own, so each JD is labelled once. An empty description also includes the
// title and department, so blank pages do not share one answer.
func CacheKey(title, department, plain string) []byte {
	if strings.TrimSpace(plain) == "" {
		sum := sha256.Sum256([]byte(strings.TrimSpace(title) + "\n" + strings.TrimSpace(department)))
		return sum[:]
	}
	return DescriptionHash(plain)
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
