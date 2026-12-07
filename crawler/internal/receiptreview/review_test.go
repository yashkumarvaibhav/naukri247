package receiptreview

import "testing"

func TestCanonicalKey(t *testing.T) {
	cases := []struct {
		platform, token, tenant, site, wd, want string
	}{
		{"greenhouse", "Sprinto", "", "", "", "greenhouse:sprinto"},
		{"Workday", "", "Adobe", "External_Experienced", "WD5", "workday:adobe|external_experienced|wd5"},
		{"teamtailor", "https://73strings.teamtailor.com/jobs.rss", "", "", "", "teamtailor:73strings"},
		{"teamtailor", "https://careers.exasol.com/jobs.rss", "", "", "", "teamtailor:careers.exasol.com"},
		{"recruitee", "framestore.recruitee.com", "", "", "", "recruitee:framestore"},
		{"zohorecruit", "incoresemi.zohorecruit.com", "", "Careers", "", "zohorecruit:incoresemi.zohorecruit.com/careers"},
		{"keka", "automios", "", "", "", "keka:automios"},
		{"lever", "", "", "", "", ""},
	}
	for _, tc := range cases {
		got := CanonicalKey(tc.platform, tc.token, tc.tenant, tc.site, tc.wd)
		if got != tc.want {
			t.Errorf("CanonicalKey(%s,%s) = %q, want %q", tc.platform, tc.token, got, tc.want)
		}
	}
}

func TestLocationRule(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"Chattanooga, TN", LocationAmbiguous},
		{"Remote - Chattanooga, TN", LocationAmbiguous},
		{"Hartford, CT", LocationAmbiguous},
		{"Salt Lake City, UT", LocationAmbiguous},
		{"Chennai, TN", LocationClear},
		{"Dehradun, UT", LocationClear},
		{"Raipur, CT", LocationClear},
		{"Tamil Nadu", LocationClear},
		{"Uttarakhand", LocationClear},
		{"Chhattisgarh", LocationClear},
		{"Remote - Chennai, TN", LocationClear},
		{"Remote - India - Chattanooga, TN", LocationClear},
		{"Pune, MH", LocationClear},
		{"Fort Wayne, IN", LocationNotIndia},
		{"Tamil Nādu", LocationClear},
	}
	for _, tc := range cases {
		got := ClassifyLocations([]string{tc.text}).Review
		if got != tc.want {
			t.Errorf("%q -> %s, want %s", tc.text, got, tc.want)
		}
	}
	mixed := ClassifyLocations([]string{"Chattanooga, TN", "Bengaluru"})
	if mixed.Review != LocationAmbiguous || mixed.India != 1 || mixed.Ambiguous != 1 {
		t.Fatalf("mixed listing = %+v", mixed)
	}
	if got := ClassifyLocations(nil).Review; got != LocationUnresolved {
		t.Fatalf("counts only = %s", got)
	}
	blob := "308629\n  IN\n  TN\n  India\n  Tamil Nādu\n  Chennai"
	if got := ClassifyLocations([]string{blob}).Review; got != LocationClear {
		t.Fatalf("India blob with TN = %s", got)
	}
}

func TestClassify(t *testing.T) {
	live := Classify(Input{OnLive: true, Location: LocationUnresolved, Identity: IdentityAbsent})
	if live.Status != StatusLive || live.LocationReview != LocationUnresolved {
		t.Fatalf("live counts = %+v", live)
	}
	staged := Classify(Input{OnStaged: true, Location: LocationAmbiguous, Identity: IdentityVerified})
	if staged.Status != StatusStaged || staged.LocationReview != LocationAmbiguous {
		t.Fatalf("staged = %+v", staged)
	}
	counts := Classify(Input{Identity: IdentityVerified, Location: LocationUnresolved})
	if counts.Status != StatusHeld || counts.LocationReview != LocationUnresolved {
		t.Fatalf("counts only = %+v", counts)
	}
	alias := Classify(Input{
		Identity: IdentityVerified, Location: LocationClear,
		AliasKey: "greenhouse:other", AliasWhere: "installed roster",
	})
	if alias.Status != StatusHeld {
		t.Fatalf("alias = %+v", alias)
	}
	ready := Classify(Input{Identity: IdentityVerified, Location: LocationClear})
	if ready.Status != StatusEligible {
		t.Fatalf("eligible = %+v", ready)
	}
	pending := Classify(Input{Identity: IdentityPending, Location: LocationClear})
	if pending.Status != StatusHeld {
		t.Fatalf("pending = %+v", pending)
	}
}

func TestFindAlias(t *testing.T) {
	boards := []NamedBoard{
		{Key: "greenhouse:acme", Name: "Acme", Domain: "acme.com", Where: "installed roster"},
		{Key: "ashby:acme-jobs", Name: "Acme", Domain: "jobs.ashbyhq.com", Where: "staged seed candidates"},
	}
	hit, ok := FindAlias("workday:acme|ext|wd1", "Acme India", "www.acme.com", boards)
	if !ok || hit.Key != "greenhouse:acme" || hit.Where != "installed roster" {
		t.Fatalf("domain alias = %+v %v", hit, ok)
	}
	same := []NamedBoard{{Key: "greenhouse:acme", Name: "Acme", Domain: "acme.com", Where: "installed roster"}}
	if _, ok := FindAlias("greenhouse:acme", "Acme", "acme.com", same); ok {
		t.Fatal("same key is not an alias")
	}
	if _, ok := FindAlias("keka:board", "Board", "board.keka.com", boards); ok {
		t.Fatal("platform host is not an employer alias")
	}
}
