package crawl

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type sweepApplier struct {
	fakeApply
	modes []string
	err   error
}

func (s *sweepApplier) SyncOldJobs(_ context.Context, mode string) (int64, error) {
	s.modes = append(s.modes, mode)
	return 3, s.err
}

func TestAgeSweepPreservesCrawlAndRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}}]}`))
	}))
	defer srv.Close()
	st := &sweepApplier{err: errors.New("function jobs.sync_posting_age(bigint) does not exist")}
	for i := range 2 {
		var log bytes.Buffer
		sum, err := Run(t.Context(), Options{
			Client: testClient(), Applier: st, BaseURL: srv.URL, Out: &log,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
		})
		if len(st.modes) != i+1 || st.modes[i] != "sync" || st.runs != i+1 || st.applied != i+1 {
			t.Fatalf("modes=%v runs=%d applied=%d", st.modes, st.runs, st.applied)
		}
		if sum.Duration <= 0 || sum.Bytes == 0 || len(sum.HTTP) == 0 || len(sum.Robots) == 0 ||
			sum.BoardsOK != 1 || sum.BoardsFailed != 0 || len(sum.BoardEffort) != 1 ||
			st.run.Duration != sum.Duration || st.run.Bytes != sum.Bytes || !st.run.CatalogRefresh ||
			st.run.BoardsOK != 1 || len(st.run.Boards) != 1 || st.run.Boards[0].Outcome != "ok" {
			t.Fatalf("incomplete crawl %s record=%+v", sum, st.run)
		}
		if i == 0 {
			if !errors.Is(err, ErrAgeSweep) || !strings.Contains(log.String(), "posting age sweep failed") ||
				strings.Contains(log.String(), "old-jobs changed=") || strings.Contains(log.String(), st.err.Error()) {
				t.Fatalf("failure err=%v log=%s", err, log.String())
			}
			st.err = nil
		} else if err != nil || !strings.Contains(log.String(), "old-jobs changed=3") {
			t.Fatalf("retry err=%v log=%s", err, log.String())
		}
	}
}
