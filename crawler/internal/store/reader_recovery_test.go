package store_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type recoveryReader struct {
	board                 seed.Board
	key, list, detail     string
	cold, recovery, batch int32 // expected detail requests
	pages                 func(string) (string, string)
}

func recoveryReaders(t *testing.T) []recoveryReader {
	const zohoID = "7826000000090105"
	return []recoveryReader{
		{
			board: seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"},
			key:   "7", list: "/search/", detail: "/job/Software-Engineer/7/", cold: 1, batch: 1,
			pages: func(date string) (string, string) {
				const list = `Results 1 - 1 of 1<table id="searchresults"><tr><td>
<a href="/job/Software-Engineer/7/">Software Engineer</a><span class="jobLocation">Pune, IN, 411001</span></td></tr></table>`
				// Same-title job 99 owns the earlier day even beside unrelated metadata.
				return list, `<h1>Software Engineer</h1><span data-careersite-propertyid="postingStartDate">` + date + `</span>
<div><div><a href="/job/Software-Engineer/99/">Software Engineer</a><span>Pune</span><meta itemprop="employmentType" content="FULL_TIME"></div>
<span data-careersite-propertyid="postingStartDate">2020-01-02</span></div>
<p itemprop="description">Build Go services and PostgreSQL APIs.</p>`
			},
		},
		{
			board: seed.Board{Company: "Acme", Domain: "acme.example", Platform: platform.Freshteam, Token: "acme.freshteam.com"},
			key:   "FS123", list: "/jobs", detail: "/jobs/FS123/software-engineer", cold: 1, recovery: 1, batch: 1,
			pages: func(date string) (string, string) {
				other := strings.ReplaceAll(freshteamDetail("2020-01-02"), "FS123", "OTHER")
				return freshteamList("Build Go APIs."), freshteamDetail(date) + other
			},
		},
		{
			board: seed.Board{Company: "Harbor Studio", Domain: "harbor.example", Platform: platform.ZohoRecruit, Token: "harbor.zohorecruit.in", Site: "Careers"},
			key:   zohoID, list: "/jobs/Careers", detail: "/jobs/Careers/" + zohoID + "/Senior-Software-Engineer", recovery: 1, batch: 1,
			pages: func(date string) (string, string) {
				return string(zohoDateList("Senior Software Engineer")), string(zohoDetailPage(t,
					`[{"id":"99","Date_Opened":"2020-01-02"},{"id":"`+zohoID+`","Date_Opened":"`+date+`","Job_Description":"Different detail text."}]`))
			},
		},
		{
			board: seed.Board{Company: "Asteria", Domain: "asteria.example", Platform: platform.Keka, Token: "asteria"},
			key:   "145710", list: "/careers/api/jobs/default/active",
			pages: func(date string) (string, string) {
				return `[{"id":145710,"title":"Senior Software Engineer","description":"Build Go services and REST APIs.",
"jobNumber":"AST-1","jobType":2,"jobLocations":[{"city":"Pune","countryCode":"IN"}],"publishedOn":"` + date + `"}]`, ""
			},
		},
	}
}

type readerEvidence struct {
	raw, source, value, precision, stamp string
}

func (e readerEvidence) matches(f *platform.DateFact, at *time.Time) bool {
	if e.source == "" {
		return f == nil && at == nil
	}
	want := platform.DateFact{Kind: "posted", Source: e.source, Date: e.value, Precision: e.precision}
	return f != nil && *f == want && readerStamp(at) == e.stamp
}

func readerStamp(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339Nano)
}

func TestReaderRecovery(t *testing.T) {
	absolute := map[string]readerEvidence{
		platform.SuccessFactors: {"2024-05-16", "sf.postingstartdate", "2024-05-16", "day", "2024-05-16T00:00:00Z"},
		platform.Freshteam:      {"2024-04-01 18:30:00 UTC", "jsonld.datePosted", "2024-04-02", "instant", "2024-04-01T18:30:00Z"},
		platform.ZohoRecruit:    {"2024-05-16", "Date_Opened", "2024-05-16", "day", "2024-05-16T00:00:00Z"},
		platform.Keka:           {"2024-04-01T18:30:00.353Z", "publishedOn", "2024-04-02", "instant", "2024-04-01T18:30:00.353Z"},
	}
	for _, r := range recoveryReaders(t) {
		t.Run(r.board.Platform, func(t *testing.T) {
			full := absolute[r.board.Platform]
			t.Run("absolute", func(t *testing.T) { r.exercise(t, full, "fill") })
			t.Run("period", func(t *testing.T) {
				period, precision := "2024-04", "month"
				if r.board.Platform == platform.Freshteam || r.board.Platform == platform.ZohoRecruit {
					period, precision = "2024", "year"
				}
				r.exercise(t, readerEvidence{period, full.source, period, precision, ""}, "fill")
			})
			t.Run("after discovery", func(t *testing.T) {
				late := readerEvidence{"2024-05-17", full.source, "2024-05-17", "day", "2024-05-17T00:00:00Z"}
				if full.precision == "instant" {
					late = readerEvidence{"2024-05-15T18:30:01Z", full.source, "2024-05-16", "instant", "2024-05-15T18:30:01Z"}
				}
				r.exercise(t, late, "after_first_seen")
			})
			t.Run("no matching evidence", func(t *testing.T) {
				switch r.board.Platform {
				case platform.Freshteam, platform.ZohoRecruit:
					// Seed the correct job, then supply only other IDs on the
					// optional detail. Presence still comes from the full list.
					mismatch := r
					mismatch.pages = func(date string) (string, string) {
						list, detail := r.pages(date)
						if date != "" {
							detail = strings.ReplaceAll(detail, r.key, "987654321")
						}
						return list, detail
					}
					mismatch.exercise(t, readerEvidence{raw: "2024-03-01"}, "detail_failed")
				case platform.SuccessFactors:
					r.exercise(t, readerEvidence{}, "unsupported") // only job 99 has a day
				case platform.Keka:
					r.exercise(t, readerEvidence{raw: "0001-01-01T00:00:00"}, "unsupported")
				}
			})
		})
	}
}

func TestKekaRecoveryDisagreement(t *testing.T) {
	for _, r := range recoveryReaders(t) {
		if r.board.Platform != platform.Keka {
			continue
		}
		pages := r.pages
		r.pages = func(date string) (string, string) {
			list, detail := pages(date)
			if date != "" {
				list = strings.Replace(list, `"publishedOn":`, `"datePosted":"2024-04-10","publishedOn":`, 1)
			}
			return list, detail
		}
		r.exercise(t, readerEvidence{"2024-04-15", "datePosted+reposted", "2024-04-10", "day", "2024-04-10T00:00:00Z"}, "fill")
		return
	}
	t.Fatal("missing Keka fixture")
}

func (r recoveryReader) exercise(t *testing.T, candidate readerEvidence, status string) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	b := r.board
	var board, source, batch int64
	var before publicationRow
	var applyNorm string
	// Pin both discovery clocks to midnight in India. The literal May 16
	// encodes later than discovery in UTC but belongs to the same India day.
	first := time.Date(2024, 5, 15, 18, 30, 0, 0, time.UTC)
	empty := readerEvidence{}
	check := func(phase string, want readerEvidence) {
		t.Helper()
		rows, err := st.StoredPublication(ctx, b, board, 0, 2, false)
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s stored preview: %d rows, %v", phase, len(rows), err)
		}
		row := rows[0]
		if row.SourceJobID != r.key || row.SourceID != source || row.JobID != before.id || !row.FirstSeen.Equal(first) ||
			row.ApplyNorm == "" || row.ApplyNorm != applyNorm ||
			row.Status != "unsupported" || row.Eligible() || row.Proposed != nil || row.Fact != nil ||
			!want.matches(row.StoredFact, row.Stored) || !want.matches(row.SourceFact, row.SourceDate) {
			t.Errorf("%s stored preview: %+v job=%+v source=%+v want %+v", phase, row, row.StoredFact, row.SourceFact, want)
		}
		known, err := st.KnownSources(ctx, board)
		if err != nil || !known[r.key].Stored || known[r.key].PostedMissing != (want.stamp == "") {
			t.Errorf("%s known source: stored=%t missing=%t err=%v", phase, known[r.key].Stored, known[r.key].PostedMissing, err)
		}
		got := readDateRow(t, db, ctx, r.key)
		if got.id != before.id || !got.firstSeen.Equal(first) || got.title != before.title ||
			!bytes.Equal(got.content, before.content) || !bytes.Equal(got.description, before.description) {
			t.Errorf("%s identity, discovery or content changed: job=%d first=%v title=%q", phase, got.id, got.firstSeen, got.title)
		}
		checkReaderProjection(t, db, phase, got, source, first, want)
	}
	pass := func(phase, raw string, details int32, want readerEvidence) {
		t.Helper()
		list, detail := r.pages(raw)
		var lists, reads atomic.Int32
		cached := b.Platform == platform.Keka && phase == "ordinary"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/robots.txt":
				_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			case r.list:
				lists.Add(1)
				if b.Platform == platform.Keka {
					const tag = `"undated"`
					if cached {
						if req.Header.Get("If-None-Match") != tag {
							t.Error("ordinary Keka read lost its validator")
						}
						w.WriteHeader(http.StatusNotModified)
						return
					}
					if phase == "seed" {
						w.Header().Set("ETag", tag)
					} else if phase != "repeat" && req.Header.Get("If-None-Match") != "" {
						t.Errorf("%s unexpectedly conditional", phase)
					}
				}
				_, _ = io.WriteString(w, list)
			case r.detail:
				reads.Add(1)
				_, _ = io.WriteString(w, detail)
			default:
				t.Errorf("%s unexpected path %s", phase, req.URL.Path)
				http.NotFound(w, req)
			}
		}))
		defer srv.Close()
		opt := dateCrawlOptions(st, srv.URL, b.Platform, b)
		if phase == "preview" || phase == "apply" || phase == "later" {
			rows, err := crawl.PublicationBatch(ctx, st, opt, b, board, 0, 2, phase != "preview")
			if err != nil || len(rows) != 1 {
				t.Fatalf("%s batch: %d rows, %v", phase, len(rows), err)
			}
			row := rows[0]
			if phase == "apply" {
				batch = row.BatchID
			}
			if row.SourceID != source || row.SourceJobID != r.key || row.JobID != before.id || !row.FirstSeen.Equal(first) ||
				row.ApplyNorm != applyNorm || row.PartialList || (row.BatchID != 0) != (phase == "apply" && status == "fill") ||
				row.Status != status || row.Eligible() != (status == "fill") || !candidate.matches(row.Fact, row.Proposed) {
				t.Errorf("%s batch: %+v fact=%+v want %s %+v", phase, row, row.Fact, status, candidate)
			}
		} else {
			opt.RecoverPublicationDates = phase == "recovery"
			sum, err := crawl.Run(ctx, opt)
			newJobs := 0
			if phase == "seed" {
				newJobs = 1
			}
			if err != nil || sum.BoardsFailed != 0 || sum.BoardsTruncated != 0 || sum.Expired != 0 || sum.Merged != 0 ||
				sum.BoardsOK+sum.BoardsNotModified != 1 || (sum.BoardsNotModified == 1) != cached || sum.New != newJobs {
				t.Fatalf("%s crawl: %s err=%v", phase, sum.String(), err)
			}
		}
		if lists.Load() != 1 || reads.Load() != details {
			t.Errorf("%s lists=%d details=%d, want 1/%d", phase, lists.Load(), reads.Load(), details)
		}
		if phase == "seed" {
			before = readDateRow(t, db, ctx, r.key)
			if err := db.QueryRow(ctx, "SELECT board_id,id,apply_url_norm FROM jobs.job_sources WHERE source_job_id=$1", r.key).Scan(&board, &source, &applyNorm); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, "UPDATE jobs.jobs SET first_seen_at=$1 WHERE id=$2", first, before.id); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, "UPDATE jobs.job_sources SET first_seen_at=$1 WHERE id=$2", first, source); err != nil {
				t.Fatal(err)
			}
		}
		check(phase, want)
	}

	pass("seed", "", r.cold, empty)
	pass("ordinary", candidate.raw, 0, empty)
	pass("preview", candidate.raw, r.batch, empty)
	saved := empty
	if status == "fill" {
		saved = candidate
	}
	// Exercise the batch writer while both stored dates are still NULL.
	// Recovery below must still work on the restored row.
	if status == "fill" && candidate.stamp != "" && (b.Platform == platform.Freshteam || b.Platform == platform.ZohoRecruit) {
		pass("apply", candidate.raw, r.batch, saved)
		if batch <= 0 {
			t.Fatal("missing publication batch ID")
		}
		if n, err := st.UndoPublication(ctx, board, batch); err != nil || n != 1 {
			t.Fatalf("undo batch %d: restored %d, err=%v", batch, n, err)
		}
		check("undo", empty)
		pass("preview", candidate.raw, r.batch, empty)
	}
	if b.Platform == platform.SuccessFactors {
		// An unchanged classic signature short-circuits even the recovery crawl.
		pass("recovery", candidate.raw, 0, empty)
		pass("apply", candidate.raw, r.batch, saved)
	} else {
		pass("recovery", candidate.raw, r.recovery, saved)
	}
	pass("repeat", "", 0, saved)
	// A later, otherwise valid instant predating discovery cannot advance
	// the established instant. Exercise the batch writer's refusal as well.
	if saved.precision == "instant" {
		status = "conflict"
		candidate = readerEvidence{"2024-05-01T12:00:00Z", saved.source, "2024-05-01", "instant", "2024-05-01T12:00:00Z"}
		pass("later", candidate.raw, r.batch, saved)
	}
}

func checkReaderProjection(t *testing.T, db *pgxpool.Pool, phase string, job publicationRow, source int64, first time.Time, want readerEvidence) {
	t.Helper()
	type display struct {
		kind, field, precision, day, period string
		within, freshness, newness          bool
	}
	var got display
	var raw, effective, instant *time.Time
	var consistent bool
	err := db.QueryRow(t.Context(), `
 SELECT d.date_kind,d.date_source,d.date_precision,coalesce(d.date_value::text,''),coalesce(d.date_period,''),
        d.posted_within_eligible,d.freshness_eligible,d.newness_eligible,
        d.raw_posted_at,d.effective_posted_at,d.publication_instant,
        d.first_seen_at=$3 AND s.first_seen_at=$3 AND NOT d.approximate AND d.observed_at IS NULL
        AND NOT d.after_first_seen AND NOT d.creation_cluster
        AND (SELECT count(*) FROM jobs.job_sources)=1 AND (SELECT count(*) FROM jobs.jobs)=1
 FROM jobs.published_job_dates d JOIN jobs.job_sources s ON s.job_id=d.id
 WHERE d.id=$1 AND s.id=$2`, job.id, source, first).Scan(&got.kind, &got.field, &got.precision, &got.day, &got.period,
		&got.within, &got.freshness, &got.newness, &raw, &effective, &instant, &consistent)
	if err != nil {
		t.Fatalf("%s public projection: %v", phase, err)
	}
	expected := display{kind: "first_seen", field: "first_seen_at", precision: "instant", day: "2024-05-16"}
	listed, search, clock := readerStamp(&first), "", ""
	if want.source != "" {
		expected = display{kind: "posted", field: want.source, precision: want.precision}
		if want.stamp == "" {
			expected.period = want.value
		} else {
			expected.day = want.value
			expected.within, expected.freshness, expected.newness = true, true, true
			listed, search = want.stamp, want.stamp[:10]
			if want.precision == "instant" {
				clock = want.stamp
			}
		}
	}
	gotSearch := ""
	if job.searchDate != nil {
		gotSearch = *job.searchDate
	}
	if !consistent || got != expected || readerStamp(raw) != want.stamp || readerStamp(effective) != want.stamp ||
		readerStamp(instant) != clock || readerStamp(job.posted) != want.stamp || readerStamp(job.listed) != listed ||
		gotSearch != search {
		t.Errorf("%s consistent=%t public=%+v raw=%v effective=%v instant=%v posted=%v listed=%v search=%q want %+v %+v",
			phase, consistent, got, raw, effective, instant, job.posted, job.listed, gotSearch, expected, want)
	}
}
