package crawl

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestWorkdayWaitingAcrossCrawls(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "2")
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	b := seed.Board{Platform: platform.Workday, Company: "Fable", Domain: "fable.test"}
	for i, want := range [][]string{{"0", "1"}, {"2", "3"}} {
		f := &enterpriseFixture{reverse: i > 0}
		finish(context.Background(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
		if !slices.Equal(f.calls, want) || a.last.Truncated || len(a.last.DetailWaiting) != 700-2*(i+1) || len(a.last.Postings) != 2*(i+1) || len(a.last.PresentSourceIDs) != 700 {
			t.Fatalf("crawl %d calls=%d waiting=%d postings=%d present=%d", i, len(f.calls), len(a.last.DetailWaiting), len(a.last.Postings), len(a.last.PresentSourceIDs))
		}
		h.waiting = a.last.DetailWaiting
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature}
		}
	}
}

type firstReadStore struct {
	fakeApply
	rules string
}

func (a *firstReadStore) BoardETag(context.Context, int64) (string, string, error) {
	return "", a.rules, nil
}
func (a *firstReadStore) DetailWaiting(context.Context, int64) ([]string, error) {
	return a.last.DetailWaiting, nil
}

func TestWorkdayStopAndResume(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "2")
	dir := t.TempDir()
	path := filepath.Join(dir, "curl-stub")
	script := `#!/bin/sh
if [ "$2" = "--version" ]; then echo 'curl 8.test'; exit 0; fi
for url do :; done
dir=${0%/*}
echo "$url" >> "$dir/sends"
printf 'HTTP/1.1 200 OK\r\n\r\n'
case "$url" in
 */robots.txt) printf 'User-agent: *\nAllow: /' ;;
 */jobs) printf '%s' '{"total":3,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/new","locationsText":"Pune, India"},{"title":"Software Engineer","externalPath":"/job/a","locationsText":"Pune, India"},{"title":"Software Engineer","externalPath":"/job/b","locationsText":"Pune, India"}]}' ;;
 */job/b) if [ ! -f "$dir/recover" ]; then printf '<title>Just a moment...</title>';exit;fi ;;
esac
case "$url" in */job/*) printf '%s' '{"jobPostingInfo":{"jobDescription":"Build Go APIs and databases."}}';; esac
`
	if err := os.WriteFile(path, []byte(script), 0700); err != nil { // #nosec G306 -- executable fake curl.
		t.Fatal(err)
	}
	a := &firstReadStore{rules: filter.RulesVersion}
	a.excluded = []string{unfinishedPrefix + "1"}
	a.last.DetailWaiting = []string{"/job/a", "/job/b", "/job/gone"}
	a.known = map[string]store.SourceInfo{"/job/gone": {Stored: true}}
	for i := range 2 {
		seeds := []seed.Board{lateSeed("alpha")}
		if i == 0 {
			seeds = append(seeds, lateSeed("beta"))
			t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "4")
		} else if err := os.WriteFile(filepath.Join(dir, "recover"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "2")
		}
		opt := Options{Client: httpclient.New(httpclient.Options{CurlPath: path, HostRPS: 1000, WorkdayGap: time.Millisecond, MaxRetries: 3}), Applier: a, Seeds: seeds, Out: io.Discard}
		sum, err := Run(context.Background(), opt)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "sends")) // #nosec G304 -- test fixture.
		if err != nil {
			t.Fatal(err)
		}
		sends := strings.Fields(string(data))
		if len(sends) != 4*(i+1) || !strings.HasSuffix(sends[len(sends)-2], "/job/a") || !strings.HasSuffix(sends[len(sends)-1], "/job/b") {
			t.Fatalf("unexpected sends %v", sends)
		}
		if i == 0 {
			if sum.BoardsFailed != 2 || a.applied != 0 || len(a.last.DetailWaiting) != 3 {
				t.Fatal(sum, a.last)
			}
		} else if sum.BoardsOK != 1 || a.last.Truncated || !slices.Equal(a.last.DetailWaiting, []string{"/job/new"}) || len(a.last.Postings) != 2 || !slices.Equal(a.last.PresentSourceIDs, []string{"/job/a", "/job/b", "/job/new"}) {
			t.Fatal(sum, a.last)
		}
	}
}

func TestWorkdayShareBounds(t *testing.T) {
	for input, want := range map[string]int{"": 500, "oops": 500, "-1": 500, "0": 0, "10000": 10000, "10001": 500} {
		t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", input)
		if workdayLimit() != want {
			t.Fatal(input)
		}
	}
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "4")
	a, b := lateSeed("a"), lateSeed("b")
	other := a
	other.Site = "Other"
	boards := []seed.Board{a, b, other}
	shares := workdayShares(context.Background(), nil, boards)
	if shares[a].slots != 1 || shares[other].slots != 1 || shares[b].slots != 2 {
		t.Fatal("unequal employer shares")
	}
	for _, w := range shares {
		for w.slots > 0 {
			if !w.take() {
				t.Fatal("lost slot")
			}
		}
		if w.take() {
			t.Fatal("late pass replenished share")
		}
	}
	completed := workdayShares(context.Background(), &fakeApply{}, boards)
	for range 10 {
		if !completed[a].take() {
			t.Fatal("complete board charged")
		}
	}
}

type rotatedStore struct{ fakeApply }

func (*rotatedStore) EnsureBoard(_ context.Context, _, _, _, _, tenant, _, _ string, _ bool) (int64, int64, error) {
	if tenant == "a" {
		return 1, 1, nil
	}
	return 2, 2, nil
}
func (*rotatedStore) ListExclusions(_ context.Context, id int64) ([]string, error) {
	if id == 1 {
		return []string{unfinishedPrefix + "100"}, nil
	}
	return []string{unfinishedPrefix + "0"}, nil
}

func TestWorkdayFewerPagesThanEmployers(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "1")
	a, b := lateSeed("a"), lateSeed("b")
	shares := workdayShares(context.Background(), &rotatedStore{}, []seed.Board{a, b})
	if shares[a].take() || !shares[b].take() || shares[b].take() {
		t.Fatal("oldest unserved employer must win")
	}
}
