package filter

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// aboutCue is company history, a mission statement, or an equal-opportunity block.
// dutyCue is a requirement or a responsibility. Neither pattern names a company or a benchmark title.
var aboutCue = regexp.MustCompile(`(?i)\b(equal opportunity|without regard to|our mission|we are passionate|about (?:the|our) company|our purpose|affirmative action|reasonable accommodation|who we are)\b`)
var dutyCue = regexp.MustCompile(`(?i)\b(responsib\w*|years?.{0,16}experience|experience (?:in|with)|design(?:ing|ed)?|develop(?:ing|ed|ment)?|build(?:ing)?|implement(?:ing|ed|ation)?|test(?:ing|ed)?|debug(?:ging)?|troubleshoot\w*|configur\w*|maintain(?:ing|ed)?|architect\w*|hands-on|on-?call|verif\w*|validat\w*|support\w*|lead(?:ing|s)?|writ(?:e|ing|es)|analy[sz]\w*|deploy\w*|monitor\w*|integrat\w*|consult\w*|cod(?:e|ing))\b`)

// EvidenceClass separates a captured excerpt that cannot support a tag
// from one that states the work. It does not judge whether a label is right.
const (
	EvidenceMissing     = "missing"
	EvidenceBoilerplate = "boilerplate"
	EvidenceRole        = "role"
)

// EvidenceKind classifies the text the prompt can actually read.
// Missing is empty or under 200 runes. Boilerplate is a longer excerpt that
// has an about-the-company or equal-opportunity cue and no duty cue.
// A duty cue is role text, including when the excerpt is cut at 800 characters.
func EvidenceKind(plain string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" || utf8.RuneCountInString(plain) < 200 {
		return EvidenceMissing
	}
	if aboutCue.MatchString(plain) && !dutyCue.MatchString(plain) {
		return EvidenceBoilerplate
	}
	if !dutyCue.MatchString(plain) {
		return EvidenceBoilerplate
	}
	return EvidenceRole
}

// ThinEvidence is missing text or text with no duty cue.
// A long excerpt that states the work is not thin, even when it is cut off.
func ThinEvidence(plain string) bool {
	kind := EvidenceKind(plain)
	return kind == EvidenceMissing || kind == EvidenceBoilerplate
}

// TagsFromModel keeps a model keep/drop and replaces sub-domain tags.
// A drop is unchanged. Domains are recomputed from the new tags.
// An empty tag list on a keep is an abstention: those gold tags count as misses.
func TagsFromModel(model Decision, subs []string) Decision {
	if !model.Keep {
		return model
	}
	out := model
	out.Subdomains = unique(subs)
	out.Domains = domainsOf(out.Subdomains)
	out.Unsure = false
	out.DropReason = ""
	return out
}

// titleRoleHits is the title-stage specialties, excluding general tags.
// It uses the existing title rules and does not add patterns.
func titleRoleHits(title string) []string {
	var roles []string
	for _, r := range titleRules {
		if r.role && r.re.MatchString(title) {
			roles = append(roles, r.sub)
		}
	}
	var spec []string
	for _, s := range adjustRoles(title, roles) {
		if s != "software_general" && s != "hardware_general" {
			spec = append(spec, s)
		}
	}
	return unique(spec)
}

func roleRuleMatches(sub, text string) bool {
	for _, r := range titleRules {
		if r.role && r.sub == sub && r.re.MatchString(text) {
			return true
		}
	}
	return false
}

// EditSavedTags rewrites a kept model's sub-domains from the title rules and
// the skill counts. A drop is unchanged. A stack tag stays only when the title
// names it, or the model already emitted it and that family has two hits.
// Full stack replaces a frontend and backend split when the full-stack rule matches.
func EditSavedTags(title, plain string, model Decision) Decision {
	if !model.Keep {
		return model
	}
	spec := map[string]struct{}{}
	for _, s := range titleRoleHits(title) {
		spec[s] = struct{}{}
	}
	_, counts, _ := signals(skillText(plain))
	tags := map[string]struct{}{}
	modelSet := map[string]struct{}{}
	for _, s := range model.Subdomains {
		tags[s] = struct{}{}
		modelSet[s] = struct{}{}
	}
	if roleRuleMatches("full_stack", title) || roleRuleMatches("full_stack", plain) {
		delete(tags, "backend")
		delete(tags, "frontend")
		tags["full_stack"] = struct{}{}
	}
	for _, t := range []string{"backend", "frontend", "devops_cloud", "data_engineering", "ai_ml", "asic_digital_design", "design_verification"} {
		_, inSpec := spec[t]
		_, emitted := modelSet[t]
		if inSpec || (counts[t] >= 2 && emitted) {
			if inSpec {
				tags[t] = struct{}{}
			}
		} else {
			delete(tags, t)
		}
	}
	if _, ok := spec["engineering_management"]; ok {
		tags["engineering_management"] = struct{}{}
	} else {
		delete(tags, "engineering_management")
	}
	if _, has := tags["qa_test"]; has {
		if _, titleQA := spec["qa_test"]; !titleQA && counts["qa_test"] == 0 {
			delete(tags, "qa_test")
		}
	}
	fill := map[string]struct{}{
		"cad_eda": {}, "semiconductor_process": {}, "analog_mixed_signal": {}, "physical_design": {},
		"dft": {}, "fpga": {}, "post_silicon_validation": {}, "board_hardware": {}, "embedded_firmware": {},
		"data_analytics": {}, "solutions_architecture": {}, "security": {}, "mobile": {}, "ui_ux": {},
	}
	for s := range spec {
		if _, ok := fill[s]; ok {
			tags[s] = struct{}{}
		}
	}
	if _, ok := spec["data_science"]; ok {
		_, hasAI := tags["ai_ml"]
		if !hasAI || roleRuleMatches("data_science", plain) || counts["data_science"] >= 2 {
			tags["data_science"] = struct{}{}
		}
	}
	if _, ok := spec["it_systems"]; ok {
		build := map[string]struct{}{"full_stack": {}, "backend": {}, "frontend": {}, "ai_ml": {}, "mobile": {}}
		overlap := false
		for s := range tags {
			if _, b := build[s]; b {
				overlap = true
				break
			}
		}
		if counts["it_systems"] >= 2 || !overlap {
			tags["it_systems"] = struct{}{}
		}
	}
	var list []string
	for s := range tags {
		list = append(list, s)
	}
	if !specific(list) {
		list = []string{fallbackFrom(counts)}
	} else {
		list = dropBareHardware(collapseRoles(list))
	}
	if len(list) == 0 {
		list = append([]string(nil), model.Subdomains...)
	}
	return TagsFromModel(model, list)
}

// RestoreThinTitle keeps a model keep/drop and, only when the excerpt has no
// role evidence, uses the title-stage tags. It does not apply JD refinement
// and it does not add a title tag on top of a model answer that had text to read.
// No new title pattern is introduced here.
func RestoreThinTitle(title, plain string, model Decision) Decision {
	if !model.Keep || !ThinEvidence(plain) {
		return model
	}
	titled, ok := fromTitle(title)
	if !ok || !titled.Keep || len(titled.Subdomains) == 0 {
		return model
	}
	if sameSet(model.Subdomains, titled.Subdomains) && sameSet(model.Domains, titled.Domains) {
		return model
	}
	out := model
	out.Subdomains = append([]string(nil), titled.Subdomains...)
	out.Domains = append([]string(nil), titled.Domains...)
	out.Unsure = false
	out.DropReason = ""
	return out
}
