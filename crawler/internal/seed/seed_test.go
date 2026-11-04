package seed

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "boards.csv")
	in := []Board{{
		Company: "Razorpay", Domain: "razorpay.com", Platform: "greenhouse",
		Token: "razorpaysoftwareprivatelimited", IndiaBased: true, HowFound: "verified",
	}}
	if err := Write(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Token != in[0].Token || !out[0].IndiaBased {
		t.Fatalf("%+v", out)
	}
	bad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(bad, []byte("company,domain,platform,token,tenant,site,wd,india_based,how_found\nX,x.test,greenhouse,../evil,,,,false,x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil {
		t.Fatal("expected invalid token")
	}
}
