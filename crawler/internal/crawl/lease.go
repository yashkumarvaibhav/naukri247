package crawl

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

const (
	// CatalogLeaseTTL is how long a heartbeat keeps the homepage badge on.
	// A crash or a stalled process stops renewing it, so the badge ends with
	// the timestamp rather than with a cache entry.
	CatalogLeaseTTL = 75 * time.Second
	// CatalogLeaseBeat is the production gap between lease writes.
	CatalogLeaseBeat = 25 * time.Second
)

// CatalogLeaser is the optional database side of a catalog-writing crawl.
// File-only verification and JSONL runs do not implement it.
type CatalogLeaser interface {
	StartCatalogLease(ctx context.Context, runID string, ttl time.Duration) error
	BeatCatalogLease(ctx context.Context, runID string, ttl time.Duration) error
	FinishCatalogLease(ctx context.Context, runID string) error
}

func leaseEvery(opt Options) time.Duration {
	if opt.LeaseInterval > 0 && opt.LeaseInterval < CatalogLeaseTTL {
		return opt.LeaseInterval
	}
	return CatalogLeaseBeat
}

func newLeaseID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// beginCatalogLease starts a run-scoped lease when the applier can write one.
// The returned function is safe to call once. It stops heartbeats and deletes
// only this run, including after cancellation. A failed start leaves no row.
func beginCatalogLease(ctx context.Context, opt Options) func() {
	leaser, ok := opt.Applier.(CatalogLeaser)
	if !ok {
		return func() {}
	}
	runID, err := newLeaseID()
	if err != nil {
		fmt.Fprintln(opt.Out, "catalog lease not started")
		return func() {}
	}
	startCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = leaser.StartCatalogLease(startCtx, runID, CatalogLeaseTTL)
	cancel()
	if err != nil {
		fmt.Fprintln(opt.Out, "catalog lease not started")
		return func() {}
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(leaseEvery(opt))
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				beatCtx, beatCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				_ = leaser.BeatCatalogLease(beatCtx, runID, CatalogLeaseTTL)
				beatCancel()
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(stop)
			wg.Wait()
			finCtx, finCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer finCancel()
			_ = leaser.FinishCatalogLease(finCtx, runID)
		})
	}
}
