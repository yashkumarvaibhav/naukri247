package crawl

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestPublicationDateNeedsDetail(t *testing.T) {
	dated := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)
	if !publicationDateNeedsDetail(platform.Freshteam, platform.Posting{}) {
		t.Fatal("freshteam list has no publication date")
	}
	if !publicationDateNeedsDetail(platform.ZohoRecruit, platform.Posting{}) {
		t.Fatal("zoho list without Date_Opened needs the detail record")
	}
	if publicationDateNeedsDetail(platform.ZohoRecruit, platform.Posting{PostedAt: &dated}) {
		t.Fatal("zoho list date does not need a detail read")
	}
	if publicationDateNeedsDetail(platform.Keka, platform.Posting{}) {
		t.Fatal("keka date is on the list")
	}
}
