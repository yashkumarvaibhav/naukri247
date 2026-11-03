package extract

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

func skillYears(dict *skills.Dictionary, text string) []skillYear {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	seen := map[string]int{}
	for _, m := range skillYearRe.FindAllStringSubmatch(text, -1) {
		n, _ := strconv.Atoi(m[1])
		if n <= 0 || n > 40 {
			continue
		}
		for _, name := range dict.Extract(m[2]) {
			if _, ok := seen[name]; !ok {
				seen[name] = n
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]skillYear, 0, len(seen))
	for name, n := range seen {
		out = append(out, skillYear{Skill: name, Years: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Skill < out[j].Skill })
	return out
}

var skillYearRe = regexp.MustCompile(`(?i)(\d+)\s*\+?\s*(?:years|yrs)\s+(?:of\s+)?(?:experience\s+)?(?:in|with|using)\s+([^\n.]{2,80})`)

func certifications(text string) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, c := range certPatterns {
		if c.re.MatchString(text) {
			if _, ok := seen[c.name]; ok {
				continue
			}
			seen[c.name] = struct{}{}
			out = append(out, c.name)
		}
	}
	sort.Strings(out)
	return out
}

type certPat struct {
	name string
	re   *regexp.Regexp
}

func cert(name, expr string) certPat {
	return certPat{name: name, re: regexp.MustCompile(expr)}
}

var certPatterns = []certPat{
	cert("AWS Certified Solutions Architect", `(?i)\baws certified solutions architect\b`),
	cert("AWS Certified Developer", `(?i)\baws certified developer\b`),
	cert("AWS Certified Cloud Practitioner", `(?i)\baws certified cloud practitioner\b`),
	cert("Azure Administrator", `(?i)\baz-104\b|\bazure administrator\b`),
	cert("Azure Solutions Architect", `(?i)\baz-305\b|\bazure solutions architect\b`),
	cert("Google Cloud Professional Cloud Architect", `(?i)\bprofessional cloud architect\b`),
	cert("CKA", `(?i)\bcertified kubernetes administrator\b|\bcka\b`),
	cert("CKAD", `(?i)\bckad\b`),
	cert("CCNA", `(?i)\bccna\b`),
	cert("CISSP", `(?i)\bcissp\b`),
	cert("PMP", `(?i)\bpmp\b`),
	cert("OSCP", `(?i)\boscp\b`),
	cert("Snowflake SnowPro", `(?i)\bsnowpro\b`),
	cert("Databricks Certified", `(?i)\bdatabricks certified\b`),
}

func spokenLanguages(text string) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, name := range spokenNames {
		re := regexp.MustCompile(`(?i)(?:fluent|fluency|proficient|proficiency|speak(?:ing)?|spoken)[^.]{0,50}\b` + name + `\b|\b` + name + `\s+language\b`)
		if re.MatchString(text) {
			canon := canonicalLang[name]
			if _, ok := seen[canon]; ok {
				continue
			}
			seen[canon] = struct{}{}
			out = append(out, canon)
		}
	}
	sort.Strings(out)
	return out
}

var spokenNames = []string{
	"english", "hindi", "tamil", "telugu", "kannada", "malayalam", "marathi",
	"bengali", "gujarati", "punjabi", "japanese", "german", "french", "spanish",
	"mandarin", "chinese", "korean", "arabic",
}

var canonicalLang = map[string]string{
	"english": "English", "hindi": "Hindi", "tamil": "Tamil", "telugu": "Telugu",
	"kannada": "Kannada", "malayalam": "Malayalam", "marathi": "Marathi",
	"bengali": "Bengali", "gujarati": "Gujarati", "punjabi": "Punjabi",
	"japanese": "Japanese", "german": "German", "french": "French", "spanish": "Spanish",
	"mandarin": "Mandarin", "chinese": "Chinese", "korean": "Korean", "arabic": "Arabic",
}
