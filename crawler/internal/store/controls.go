package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// ControlBoard is the enrolled board a retry request names.
type ControlBoard struct {
	Company, Domain, Platform, Token, Tenant, Site, WD string
	India                                              bool
}

// ControlClaim is one queued request this process owns.
type ControlClaim struct {
	ID      int64
	Type    string
	BoardID int64
	Board   ControlBoard
}

// ControlPlan is the result of one controls pass. At most one request is claimed.
type ControlPlan struct {
	Expired  int
	Trimmed  int
	Paused   bool
	Deferred bool
	Rejected int
	Claim    *ControlClaim
}

// CrawlScheduledPaused reports the AS-4 crawl_scheduled switch.
// A missing admin_controls table is not a pause: migration 031 may not be applied yet.
func (s *Store) CrawlScheduledPaused(ctx context.Context) (bool, error) {
	var paused bool
	err := s.pool.QueryRow(ctx, `
		SELECT paused FROM jobs.admin_controls WHERE key = 'crawl_scheduled'`).Scan(&paused)
	if err == nil {
		return paused, nil
	}
	if errors.Is(err, pgx.ErrNoRows) || isMissingRelation(err) {
		return false, nil
	}
	return false, err
}

// CatalogLeaseLive reports whether a catalog-writing crawl still holds an unexpired lease.
func (s *Store) CatalogLeaseLive(ctx context.Context) (bool, error) {
	var live bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM jobs.catalog_leases WHERE expires_at > clock_timestamp()
		)`).Scan(&live)
	return live, err
}

// BoardCrawlBlock tells a crawl to skip a staged source or a quarantined board
// before any request and before the board row is created.
func (s *Store) BoardCrawlBlock(ctx context.Context, platformName, token, tenant, site string) (string, error) {
	var reason string
	err := s.pool.QueryRow(ctx, `
		SELECT CASE
			WHEN EXISTS (
				SELECT 1 FROM jobs.staged_sources
				WHERE platform = $1 AND token = $2 AND tenant = $3 AND site = $4
				  AND status <> 'enrolled'
			) THEN 'staged'
			WHEN EXISTS (
				SELECT 1 FROM jobs.boards AS b
				JOIN jobs.board_quarantine AS q ON q.board_id = b.id AND q.active
				WHERE b.platform = $1 AND b.token = $2 AND b.tenant = $3 AND b.site = $4
			) THEN 'quarantine'
			ELSE ''
		END`, platformName, token, tenant, site).Scan(&reason)
	return reason, err
}

// BoardCrawlBlocks returns one startup reason per input, including duplicates.
// Keep the snapshot local to startup. Later single-board checks must read live state.
func (s *Store) BoardCrawlBlocks(ctx context.Context, boards []seed.Board) ([]string, error) {
	if len(boards) == 0 {
		return nil, nil
	}
	platforms, tokens := make([]string, len(boards)), make([]string, len(boards))
	tenants, sites := make([]string, len(boards)), make([]string, len(boards))
	for i, b := range boards {
		platforms[i], tokens[i], tenants[i], sites[i] = b.Platform, b.Token, b.Tenant, b.Site
	}
	rows, err := s.pool.Query(ctx, `
		SELECT CASE
			WHEN EXISTS (
				SELECT 1 FROM jobs.staged_sources s
				WHERE (s.platform, s.token, s.tenant, s.site) = (r.platform, r.token, r.tenant, r.site)
				  AND s.status <> 'enrolled'
			) THEN 'staged'
			WHEN EXISTS (
				SELECT 1 FROM jobs.boards b
				JOIN jobs.board_quarantine q ON q.board_id = b.id AND q.active
				WHERE (b.platform, b.token, b.tenant, b.site) = (r.platform, r.token, r.tenant, r.site)
			) THEN 'quarantine'
			ELSE ''
		END
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[])
			WITH ORDINALITY AS r(platform, token, tenant, site, ord)
		ORDER BY r.ord`, platforms, tokens, tenants, sites)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// PrepareControls expires stale queued requests, enforces the AS-7 caps, and
// claims at most one remaining request. A pause or a live catalog lease commits
// the expiry and does not claim. A missing admin_controls table is not a pause.
func (s *Store) PrepareControls(ctx context.Context) (ControlPlan, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ControlPlan{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var plan ControlPlan
	if plan.Expired, err = execCount(ctx, tx, `
		WITH changed AS (
			UPDATE jobs.crawl_control_requests
			SET status = 'expired', finished_at = clock_timestamp(), detail = 'unclaimed'
			WHERE status = 'queued'
			  AND queued_at < clock_timestamp() - interval '2 hours'
			RETURNING 1
		)
		SELECT count(*)::integer FROM changed`); err != nil {
		return ControlPlan{}, err
	}
	// Keep the ten oldest queued requests. Newer rows past that cap do not run.
	if plan.Trimmed, err = execCount(ctx, tx, `
		WITH changed AS (
			UPDATE jobs.crawl_control_requests
			SET status = 'failed', finished_at = clock_timestamp(), detail = 'queue_limit'
			WHERE id IN (
				SELECT id FROM jobs.crawl_control_requests
				WHERE status = 'queued'
				ORDER BY id
				OFFSET 10
			)
			RETURNING 1
		)
		SELECT count(*)::integer FROM changed`); err != nil {
		return ControlPlan{}, err
	}
	paused, err := pausedInTx(ctx, tx)
	if err != nil {
		return ControlPlan{}, err
	}
	if paused {
		plan.Paused = true
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	var live bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM jobs.catalog_leases WHERE expires_at > clock_timestamp()
		)`).Scan(&live); err != nil {
		return ControlPlan{}, err
	}
	if live {
		plan.Deferred = true
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	var (
		id      int64
		kind    string
		boardID *int64
	)
	err = tx.QueryRow(ctx, `
		SELECT id, request_type, board_id
		FROM jobs.crawl_control_requests
		WHERE status = 'queued'
		ORDER BY id
		FOR UPDATE SKIP LOCKED
		LIMIT 1`).Scan(&id, &kind, &boardID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	if err != nil {
		return ControlPlan{}, err
	}
	if kind == "graceful_stop" {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.crawl_control_requests
			SET status = 'claimed', claimed_at = clock_timestamp()
			WHERE id = $1`, id); err != nil {
			return ControlPlan{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		plan.Claim = &ControlClaim{ID: id, Type: kind}
		return plan, nil
	}
	if boardID == nil {
		if err := failControl(ctx, tx, id, "not_eligible"); err != nil {
			return ControlPlan{}, err
		}
		plan.Rejected = 1
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	if over, err := retryLimit(ctx, tx, *boardID, id); err != nil {
		return ControlPlan{}, err
	} else if over {
		if err := failControl(ctx, tx, id, "retry_limit"); err != nil {
			return ControlPlan{}, err
		}
		plan.Rejected = 1
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	board, ok, err := loadRetryBoard(ctx, tx, *boardID)
	if err != nil {
		return ControlPlan{}, err
	}
	if !ok {
		if err := failControl(ctx, tx, id, "not_eligible"); err != nil {
			return ControlPlan{}, err
		}
		plan.Rejected = 1
		if err := tx.Commit(ctx); err != nil {
			return ControlPlan{}, err
		}
		return plan, nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE jobs.crawl_control_requests
		SET status = 'claimed', claimed_at = clock_timestamp()
		WHERE id = $1`, id); err != nil {
		return ControlPlan{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ControlPlan{}, err
	}
	plan.Claim = &ControlClaim{ID: id, Type: kind, BoardID: *boardID, Board: board}
	return plan, nil
}

// ClaimGracefulStop claims one queued graceful_stop. The running crawl calls
// this between boards. A missing table means there is nothing to stop.
func (s *Store) ClaimGracefulStop(ctx context.Context) (int64, bool, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		WITH picked AS (
			SELECT id
			FROM jobs.crawl_control_requests
			WHERE status = 'queued' AND request_type = 'graceful_stop'
			ORDER BY id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE jobs.crawl_control_requests AS r
		SET status = 'claimed', claimed_at = clock_timestamp()
		FROM picked
		WHERE r.id = picked.id
		RETURNING r.id`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) || isMissingRelation(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// FinishControl moves a claimed request to done or failed.
func (s *Store) FinishControl(ctx context.Context, id int64, status, detail string) error {
	if status != "done" && status != "failed" {
		return errors.New("control status must be done or failed")
	}
	if len(detail) > 200 {
		detail = detail[:200]
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs.crawl_control_requests
		SET status = $2, finished_at = clock_timestamp(), detail = $3
		WHERE id = $1 AND status = 'claimed'`, id, status, detail)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("control request was not claimed")
	}
	return nil
}

// RequeueControl returns a claimed request to the queue when a lease appeared
// after the claim and the retry must not start.
func (s *Store) RequeueControl(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs.crawl_control_requests
		SET status = 'queued', claimed_at = NULL
		WHERE id = $1 AND status = 'claimed'`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("control request was not claimed")
	}
	return nil
}

func pausedInTx(ctx context.Context, tx pgx.Tx) (bool, error) {
	if _, err := tx.Exec(ctx, `SAVEPOINT admin_controls_probe`); err != nil {
		return false, err
	}
	var paused bool
	err := tx.QueryRow(ctx, `
		SELECT paused FROM jobs.admin_controls WHERE key = 'crawl_scheduled'`).Scan(&paused)
	if err == nil || errors.Is(err, pgx.ErrNoRows) {
		if _, relErr := tx.Exec(ctx, `RELEASE SAVEPOINT admin_controls_probe`); relErr != nil {
			return false, relErr
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return paused, nil
	}
	if isMissingRelation(err) {
		if _, rbErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT admin_controls_probe`); rbErr != nil {
			return false, rbErr
		}
		return false, nil
	}
	return false, err
}

func retryLimit(ctx context.Context, tx pgx.Tx, boardID, requestID int64) (bool, error) {
	var n int
	err := tx.QueryRow(ctx, `
		SELECT count(*)
		FROM jobs.crawl_control_requests
		WHERE request_type = 'retry_board'
		  AND board_id = $1
		  AND id <> $2
		  AND (
		      status IN ('claimed', 'done')
		      OR (status = 'failed' AND detail NOT IN ('retry_limit', 'queue_limit', 'not_eligible'))
		  )
		  AND (COALESCE(claimed_at, finished_at, queued_at) AT TIME ZONE 'Asia/Kolkata')::date
		      = (clock_timestamp() AT TIME ZONE 'Asia/Kolkata')::date`,
		boardID, requestID).Scan(&n)
	return n >= 3, err
}

func loadRetryBoard(ctx context.Context, tx pgx.Tx, boardID int64) (ControlBoard, bool, error) {
	var board ControlBoard
	var enabled, quarantined, staged bool
	err := tx.QueryRow(ctx, `
		SELECT b.enabled, c.name, c.domain, c.india_based, b.platform, b.token, b.tenant, b.site, b.wd,
		       EXISTS (
		           SELECT 1 FROM jobs.board_quarantine AS q
		           WHERE q.board_id = b.id AND q.active
		       ),
		       EXISTS (
		           SELECT 1 FROM jobs.staged_sources AS s
		           WHERE s.platform = b.platform AND s.token = b.token
		             AND s.tenant = b.tenant AND s.site = b.site
		             AND s.status <> 'enrolled'
		       )
		FROM jobs.boards AS b
		JOIN jobs.companies AS c ON c.id = b.company_id
		WHERE b.id = $1`, boardID).Scan(
		&enabled, &board.Company, &board.Domain, &board.India, &board.Platform,
		&board.Token, &board.Tenant, &board.Site, &board.WD, &quarantined, &staged)
	if errors.Is(err, pgx.ErrNoRows) {
		return ControlBoard{}, false, nil
	}
	if err != nil {
		return ControlBoard{}, false, err
	}
	if !enabled || quarantined || staged || board.Platform == "" {
		return ControlBoard{}, false, nil
	}
	return board, true, nil
}

func failControl(ctx context.Context, tx pgx.Tx, id int64, detail string) error {
	_, err := tx.Exec(ctx, `
		UPDATE jobs.crawl_control_requests
		SET status = 'failed', finished_at = clock_timestamp(), detail = $2
		WHERE id = $1 AND status = 'queued'`, id, detail)
	return err
}

func execCount(ctx context.Context, tx pgx.Tx, query string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, query).Scan(&n)
	return n, err
}

func isMissingRelation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "42P01"
}
