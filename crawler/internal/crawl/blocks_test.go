package crawl

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type singleBlockReader struct {
	Applier
	calls int
}

func (s *singleBlockReader) BoardCrawlBlock(_ context.Context, _, token, _, _ string) (string, error) {
	s.calls++
	switch token {
	case "error":
		return "", errors.New("single lookup failed")
	case "a":
		return "staged", nil
	case "b":
		return "quarantine", nil
	}
	return "", nil
}

type bulkBlockReader struct {
	singleBlockReader
	queries int
	err     error
}

func (s *bulkBlockReader) BoardCrawlBlocks(ctx context.Context, boards []seed.Board) ([]string, error) {
	s.queries++
	if s.err != nil {
		return nil, s.err
	}
	var reader singleBlockReader
	reasons := make([]string, len(boards))
	for i, b := range boards {
		reasons[i], _ = reader.BoardCrawlBlock(ctx, b.Platform, b.Token, b.Tenant, b.Site)
	}
	return reasons, nil
}

func TestOmitBlocked(t *testing.T) {
	boards := []seed.Board{{Platform: "ashby", Token: "b"}, {Token: "free"}, {Platform: "lever", Token: "a"}, {Token: "unknown"}}
	boards = append(boards, boards[0])
	single := new(singleBlockReader)
	bulk := new(bulkBlockReader)
	for _, reader := range []Applier{single, bulk} {
		var out strings.Builder
		got, err := omitBlocked(context.Background(), Options{Applier: reader, Out: &out}, boards)
		if err != nil || !slices.Equal(got, []seed.Board{boards[1], boards[3]}) {
			t.Fatalf("kept %v, err=%v", got, err)
		}
		if out.String() != "ashby/b status=skipped reason=quarantine\nlever/a status=skipped reason=staged\nashby/b status=skipped reason=quarantine\n" {
			t.Fatal(out.String())
		}
	}
	if single.calls != len(boards) || bulk.queries != 1 || bulk.calls != 0 {
		t.Fatalf("single=%d bulk=%d fallback=%d", single.calls, bulk.queries, bulk.calls)
	}
	bulk.err = errors.New("lookup failed")
	if _, err := Run(context.Background(), Options{Applier: bulk, Seeds: boards}); !errors.Is(err, bulk.err) || bulk.calls != 0 {
		t.Fatalf("err=%v fallback=%d", err, bulk.calls)
	}
}

func TestOmitBlockedSingleErrorKeepsEarlierOutput(t *testing.T) {
	var out strings.Builder
	opt := Options{Applier: new(singleBlockReader), Out: &out}
	boards := []seed.Board{{Platform: "lever", Token: "a"}, {Token: "error"}}
	got, err := omitBlocked(context.Background(), opt, boards)
	if err == nil || got != nil || out.String() != "lever/a status=skipped reason=staged\n" {
		t.Fatalf("got=%v err=%v output=%q", got, err, out.String())
	}
}
