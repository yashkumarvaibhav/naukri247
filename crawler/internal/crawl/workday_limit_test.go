package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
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
	shares := new(workdayIntake).shares(context.Background(), nil, boards)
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
	completed := new(workdayIntake).shares(context.Background(), &fakeApply{}, boards)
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
	shares := new(workdayIntake).shares(context.Background(), &rotatedStore{}, []seed.Board{a, b})
	if shares[a].take() || !shares[b].take() || shares[b].take() {
		t.Fatal("oldest unserved employer must win")
	}
}

// fakeApply persists ListExcluded and last.DetailWaiting. Carry the other
// board state across Run calls using only what ApplyBoard actually received.
type queueStore struct{ firstReadStore }

func (a *queueStore) ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	result, err := a.fakeApply.ApplyBoard(ctx, in)
	if err != nil {
		return result, err
	}
	if !in.Truncated {
		a.rules = filter.RulesVersion
		for id := range a.known {
			if !slices.Contains(in.PresentSourceIDs, id) {
				delete(a.known, id)
			}
		}
	}
	for _, p := range in.Postings {
		if p.HasPlain {
			a.known[p.SourceJobID] = store.SourceInfo{Stored: true, DescriptionEmpty: p.Plain == "", ListSignature: p.ListSignature}
		}
	}
	return result, nil
}

func TestWorkdayFailedDetailRotation(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "1")
	for _, failure := range []string{`{"jobPostingInfo":{"jobDescription":""}}`, `invalid JSON`} {
		for _, second := range []string{"ab", "ba"} {
			a := &queueStore{}
			a.known = map[string]store.SourceInfo{}
			for i, step := range []struct {
				list, calls, waits, stored string
				hole, broken, truncated    bool
			}{
				{"ab", "a", "ba", "", false, true, true},
				{second, "b", "a", "b", false, true, false},
				{"cab", "a", "ca", "b", false, true, true},
				{"a", "a", "ca", "b", true, true, true},     // unseen c and stored b survive
				{"dac", "c", "ad", "c", false, true, false}, // b really disappeared
				{"da", "a", "d", "a", false, false, false},
				{"ad", "d", "", "ad", false, false, false},
				{"adef", "ef", "", "adef", false, false, false},
			} {
				var rows []string
				for _, id := range step.list {
					rows = append(rows, fmt.Sprintf(`{"title":"Software Engineer","externalPath":"/job/%c","locationsText":"Pune, India"}`, id))
				}
				total := len(rows)
				if step.hole {
					total++
				}
				dir := t.TempDir()
				path := filepath.Join(dir, "curl-stub")
				script := `#!/bin/sh
if [ "$2" = "--version" ]; then echo 'curl 8.test'; exit 0; fi
for url do :; done
printf 'HTTP/1.1 200 OK\r\n\r\n'
case "$url" in
 */robots.txt) printf 'User-agent: *\nAllow: /' ;;
 */jobs) printf '%s' '{"total":` + fmt.Sprint(total) + `,"jobPostings":[` + strings.Join(rows, ",") + `]}' ;;
 */job/*)
   printf '%s' "${url##*/}" >> "${0%/*}/calls"
   if [ "${url##*/}" = a ] && [ "` + fmt.Sprint(step.broken) + `" = true ]; then
     printf '%s' '` + failure + `'
   else
     printf '%s' '{"jobPostingInfo":{"jobDescription":"Build Go APIs and databases."}}'
   fi ;;
esac
`
				if err := os.WriteFile(path, []byte(script), 0700); err != nil { // #nosec G306 -- executable fake curl.
					t.Fatal(err)
				}
				opt := Options{Client: httpclient.New(httpclient.Options{CurlPath: path, HostRPS: 1000, WorkdayGap: time.Millisecond}), Applier: a, Seeds: []seed.Board{lateSeed("alpha")}, Out: io.Discard}
				sum, err := Run(context.Background(), opt)
				if err != nil || sum.BoardsFailed != 0 || a.applied != i+1 {
					t.Fatal(i, sum, err)
				}
				calls, err := os.ReadFile(filepath.Join(dir, "calls")) // #nosec G304 -- fixture only.
				var waits []string
				for _, id := range step.waits {
					waits = append(waits, "/job/"+string(id))
				}
				marked := slices.ContainsFunc(a.excluded, func(s string) bool { return strings.HasPrefix(s, unfinishedPrefix) })
				if err != nil || string(calls) != step.calls || !slices.Equal(a.last.DetailWaiting, waits) || a.last.Truncated != step.truncated ||
					marked != (step.waits != "") || (a.rules == "") != (i == 0) || len(a.known) != len(step.stored) {
					t.Fatalf("step %d %+v calls=%s waits=%v truncated=%v marked=%v rules=%q stored=%v err=%v", i, step, calls, a.last.DetailWaiting, a.last.Truncated, marked, a.rules, a.known, err)
				}
				for _, id := range step.stored {
					if info := a.known["/job/"+string(id)]; !info.Stored || info.DescriptionEmpty {
						t.Fatal(i, id, info)
					}
				}
				for _, p := range a.last.Postings {
					if !a.known[p.SourceJobID].Stored || p.HasPlain && p.Plain == "" {
						t.Fatal(i, p.SourceJobID)
					}
				}
			}
		}
	}
}

func TestWorkdayDuplicateListState(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "1")
	const a = `{"title":"Software Engineer","externalPath":"/job/a","locationsText":"Pune, India"}`
	const b = `{"title":"Software Engineer","externalPath":"/job/b","locationsText":"Pune, India"}`
	for _, existing := range []bool{false, true} {
		t.Run(fmt.Sprintf("existing=%t", existing), func(t *testing.T) {
			s := &queueStore{}
			s.known = map[string]store.SourceInfo{}
			if existing {
				s.rules = filter.RulesVersion
				s.known["/job/gone"] = store.SourceInfo{Stored: true}
			}
			// The first two lists lack one row. Even after all visible
			// details drain, only the third list can prove absence or completion.
			for i, total := range []int{4, 4, 3} {
				opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
					switch {
					case strings.HasSuffix(r.URL.Path, "/robots.txt"):
						_, _ = io.WriteString(w, lateAllow)
					case strings.HasSuffix(r.URL.Path, "/jobs"):
						_, _ = fmt.Fprintf(w, "HTTP/1.1 200 OK\r\n\r\n"+`{"total":%d,"jobPostings":[%s,%s,%s]}`, total, a, a, b)
					default:
						_, _ = io.WriteString(w, "HTTP/1.1 200 OK\r\n\r\n"+`{"jobPostingInfo":{"jobDescription":"Build Go APIs and databases."}}`)
					}
				})
				opt.Applier = s
				sum, err := Run(context.Background(), opt)
				if err != nil || sum.BoardsFailed != 0 || s.applied != i+1 {
					t.Fatal(i, sum, err)
				}
				var waits []string
				if !existing && i == 0 {
					waits = []string{"/job/b"}
				}
				hole := total > 3
				marked := slices.ContainsFunc(s.excluded, func(k string) bool { return strings.HasPrefix(k, unfinishedPrefix) })
				if s.last.Truncated != hole || !slices.Equal(s.last.DetailWaiting, waits) ||
					len(s.last.PresentSourceIDs) != 2 || !slices.Contains(s.last.PresentSourceIDs, "/job/a") || !slices.Contains(s.last.PresentSourceIDs, "/job/b") ||
					s.known["/job/gone"].Stored != (existing && hole) || !s.known["/job/a"].Stored || s.known["/job/b"].Stored != (len(waits) == 0) ||
					marked != (!existing && hole) || (s.rules == "") != (!existing && hole) {
					t.Fatalf("pass=%d truncated=%v waits=%v present=%v known=%v marked=%v rules=%q", i, s.last.Truncated, s.last.DetailWaiting, s.last.PresentSourceIDs, s.known, marked, s.rules)
				}
			}
		})
	}
}
