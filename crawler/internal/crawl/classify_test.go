package crawl

import (
	"fmt"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

func TestMissingCurlIsReportedAndBlocksTheBoard(t *testing.T) {
	err := fmt.Errorf("%w: %w", httpclient.ErrRobotsUnavailable, httpclient.ErrCurlUnavailable)
	if status, _ := classify(err); status != "curl_unavailable" || !blocksBoard(err) {
		t.Fatalf("status %q, blocks %v", status, blocksBoard(err))
	}
	if status, _ := classify(httpclient.ErrRobotsUnavailable); status != "robots_unavailable" {
		t.Fatalf("plain robots failure became %q", status)
	}
}
