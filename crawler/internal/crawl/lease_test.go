package crawl

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type leaseFake struct {
	fakeApply
	mu                  sync.Mutex
	starts, beats, ends int
	runID               string
	startErr            error
}

func (f *leaseFake) StartCatalogLease(_ context.Context, runID string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	f.runID = runID
	return f.startErr
}

func (f *leaseFake) BeatCatalogLease(context.Context, string, time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.beats++
	return nil
}

func (f *leaseFake) FinishCatalogLease(_ context.Context, runID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if runID != f.runID {
		return errors.New("finish cleared a different run")
	}
	f.ends++
	return nil
}

func (f *leaseFake) counts() (starts, beats, ends int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts, f.beats, f.ends
}

func forbidServer(t *testing.T, hold <-chan struct{}) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if hold != nil {
			select {
			case <-hold:
			case <-r.Context().Done():
			}
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func oneBoard() []seed.Board {
	return []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}}
}

func TestCatalogLeaseFollowsTheWritingCrawl(t *testing.T) {
	hold := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(hold) }) }
	defer release()
	srv := forbidServer(t, hold)
	fake := &leaseFake{}
	errCh := make(chan error, 1)
	go func() {
		_, err := Run(context.Background(), Options{
			Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: oneBoard(), LeaseInterval: 15 * time.Millisecond,
		})
		errCh <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		_, beats, _ := fake.counts()
		if beats >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("heartbeat did not run")
		}
		time.Sleep(5 * time.Millisecond)
	}
	release()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	starts, beats, ends := fake.counts()
	if starts != 1 || beats < 1 || ends != 1 {
		t.Fatalf("start=%d beat=%d finish=%d", starts, beats, ends)
	}
}

func TestCanceledCrawlClearsOnlyItsLease(t *testing.T) {
	hold := make(chan struct{})
	srv := forbidServer(t, hold)
	t.Cleanup(func() { close(hold) })
	fake := &leaseFake{}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := Run(ctx, Options{
			Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: oneBoard(),
		})
		errCh <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		starts, _, _ := fake.counts()
		if starts == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("lease did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	starts, _, ends := fake.counts()
	if starts != 1 || ends != 1 {
		t.Fatalf("start=%d finish=%d", starts, ends)
	}
}

func TestLeaseStartFailureStillFinishesTheCrawl(t *testing.T) {
	srv := forbidServer(t, nil)
	fake := &leaseFake{startErr: errors.New("relation jobs.catalog_leases does not exist")}
	var out bytes.Buffer
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: &out, Seeds: oneBoard(),
	})
	if err != nil {
		t.Fatal(err)
	}
	starts, _, ends := fake.counts()
	if starts != 1 || ends != 0 || fake.runs != 1 {
		t.Fatalf("start=%d finish=%d runs=%d", starts, ends, fake.runs)
	}
	if !bytes.Contains(out.Bytes(), []byte("catalog lease not started")) {
		t.Fatalf("output %q", out.String())
	}
}

func TestScopedCrawlHoldsALeaseAndVerifyDoesNot(t *testing.T) {
	srv := forbidServer(t, nil)
	fake := &leaseFake{}
	seeds := []seed.Board{
		{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"},
		{Company: "Beta", Domain: "beta.test", Platform: "greenhouse", Token: "beta"},
	}
	if _, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: seeds, Limit: 1,
	}); err != nil {
		t.Fatal(err)
	}
	starts, _, ends := fake.counts()
	if starts != 1 || ends != 1 {
		t.Fatalf("scoped start=%d finish=%d", starts, ends)
	}
	if _, err := Verify(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: oneBoard(),
	}); err != nil {
		t.Fatal(err)
	}
	starts, _, ends = fake.counts()
	if starts != 1 || ends != 1 {
		t.Fatalf("verify changed the lease counts to start=%d finish=%d", starts, ends)
	}
}

func TestScheduleSlotWithoutBoardsDoesNotLease(t *testing.T) {
	fake := &leaseFake{}
	if _, err := Run(context.Background(), Options{
		Applier: fake, Out: io.Discard, ScheduledCohorts: true,
	}); err != nil {
		t.Fatal(err)
	}
	starts, _, ends := fake.counts()
	if starts != 0 || ends != 0 {
		t.Fatalf("empty schedule start=%d finish=%d", starts, ends)
	}
}
