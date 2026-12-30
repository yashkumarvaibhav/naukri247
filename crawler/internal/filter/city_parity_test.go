package filter

import (
	"maps"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestJudgeCityAliases(t *testing.T) {
	src, err := os.ReadFile("../../../api/src/main/java/tech/naukri247/accounts/JudgeFacts.java")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(src), " CITIES =")
	if !ok {
		t.Fatal("JudgeFacts CITIES declaration missing")
	}
	body, _, _ = strings.Cut(body, ";")
	entry := regexp.MustCompile(`Map\.entry\(\s*"([^"]+)",\s*"([^"]+)"\s*\)`)
	api := map[string]string{}
	for _, m := range entry.FindAllStringSubmatch(body, -1) {
		api[m[1]] = m[2]
	}
	want := map[string]string{}
	for _, a := range cityAliases {
		want[a.from] = a.canon
	}
	for _, a := range displayCities {
		want[a.name] = a.city
	}
	if !maps.Equal(api, want) || len(api) != strings.Count(body, "Map.entry") {
		for k, v := range want {
			if api[k] != v {
				t.Errorf("%s: API %q crawler %q", k, api[k], v)
			}
		}
		t.Fatalf("JudgeFacts has %d distinct aliases, crawler has %d", len(api), len(want))
	}
}
