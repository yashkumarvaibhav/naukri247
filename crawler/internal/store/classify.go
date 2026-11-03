package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// ClassifyItem is one posting the model still has to label.
// Rescue is set when the rules would drop it and it is not stored yet.
type ClassifyItem struct {
	SourceJobID      string
	JobID            int64
	Title            string
	Department       string
	Plain            string
	Requirements     string
	Responsibilities string
	Purpose          string
	RulesKeep        bool
	RulesDomains     []string
	RulesSubdomains  []string
	RulesUnsure      bool
	RulesStage       string
	RulesReason      string
	Rescue           *Posting
}

// ClassifyBatch is the queue write for one board.
type ClassifyBatch struct {
	BoardID      int64
	CompanyID    int64
	Company      string
	Platform     string
	ModelVersion string
	Items        []ClassifyItem
}

// ExportRow is one distinct description the GPU should label.
type ExportRow struct {
	DescriptionHash  string
	Purpose          string
	System           string
	User             string
	Requirements     string
	Responsibilities string
	Title            string
	Department       string
}

// RawAnswer is one model completion, keyed by the inference key.
// ModelVersion and RunID are checked when the result file carries them.
// An empty value is an old file; a different value is rejected.
type RawAnswer struct {
	DescriptionHash string
	Text            string
	ModelVersion    string
	RunID           string
}

// ApplyStats counts how a result file was used.
type ApplyStats struct {
	Cached    int
	Invalid   int
	Fallback  int
	Kept      int
	Dropped   int
	Relabeled int
	Stale     int
}

// BurstRecord is one GPU burst, including a skip when the GPU was busy.
type BurstRecord struct {
	Started        time.Time
	Finished       time.Time
	ModelVersion   string
	Skipped        bool
	SkipReason     string
	Items          int
	GPUSeconds     float64
	ItemsPerMinute float64
	HostCPUPct     float64
	HostRSSKB      int
	Notes          string
}

// BackfillStats is the queue pass over jobs already stored.
type BackfillStats struct {
	Jobs    int
	Queued  int
	Cached  int
	Skipped int
}

// EnqueueClassify stores postings the model should see.
// A cached answer is applied immediately. Otherwise the rules decision stands
// and a pending row waits for the next burst.
func (s *Store) EnqueueClassify(ctx context.Context, in ClassifyBatch) error {
	if len(in.Items) == 0 {
		return nil
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	model := in.ModelVersion
	if model == "" {
		model = filter.ModelVersion("")
	}
	tx, err := s.beginWriter(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, item := range in.Items {
		if err := s.enqueueOne(ctx, tx, in, model, item); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) barrier(phase string) {
	if s.classifyBarrier != nil {
		s.classifyBarrier(phase)
	}
}

func (s *Store) enqueueOne(ctx context.Context, tx pgx.Tx, in ClassifyBatch, model string, item ClassifyItem) error {
	s.barrier("enqueue-before-write")
	if item.SourceJobID == "" || in.BoardID == 0 {
		return nil
	}
	if item.Purpose != filter.RouteDecide && item.Purpose != filter.RouteSubdomains {
		return nil
	}
	hash := filter.InferenceKey(item.Title, item.Department, item.Plain, model)
	jobID := item.JobID
	if jobID == 0 {
		_ = tx.QueryRow(ctx, `
			SELECT job_id FROM jobs.job_sources
			WHERE board_id = $1 AND source_job_id = $2`, in.BoardID, item.SourceJobID).Scan(&jobID)
	}
	if jobID != 0 {
		var locked int64
		err := tx.QueryRow(ctx, `SELECT id FROM jobs.jobs WHERE id = $1 FOR UPDATE`, jobID).Scan(&locked)
		if isNoRows(err) {
			jobID = 0
		} else if err != nil {
			return err
		}
	}
	var payload []byte
	if item.Rescue != nil {
		body := *item.Rescue
		body.Plain = filter.ClipPlain(body.Plain)
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	ans, cached, err := s.cachedAnswer(ctx, tx, hash, model)
	if err != nil {
		return err
	}
	status := "pending"
	var answered any
	if cached {
		status = "done"
		answered = time.Now()
	}
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO jobs.classify_queue (
			board_id, source_job_id, job_id, inference_key, title, department,
			requirements, responsibilities, purpose, rules_keep, rules_domains, rules_subdomains,
			rules_unsure, rules_stage, rules_reason, payload, status, attempts, model_version, answered_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16::jsonb,$17,0,$18,$19)
		ON CONFLICT (board_id, source_job_id) DO UPDATE SET
			job_id = COALESCE(EXCLUDED.job_id, jobs.classify_queue.job_id),
			inference_key = EXCLUDED.inference_key,
			title = EXCLUDED.title,
			department = EXCLUDED.department,
			requirements = EXCLUDED.requirements,
			responsibilities = EXCLUDED.responsibilities,
			purpose = EXCLUDED.purpose,
			rules_keep = EXCLUDED.rules_keep,
			rules_domains = EXCLUDED.rules_domains,
			rules_subdomains = EXCLUDED.rules_subdomains,
			rules_unsure = EXCLUDED.rules_unsure,
			rules_stage = EXCLUDED.rules_stage,
			rules_reason = EXCLUDED.rules_reason,
			payload = COALESCE(EXCLUDED.payload, jobs.classify_queue.payload),
			status = EXCLUDED.status,
			attempts = 0,
			absent_runs = 0,
			model_version = EXCLUDED.model_version,
			answered_at = EXCLUDED.answered_at,
			enqueued_at = CASE
				WHEN jobs.classify_queue.status = 'done'
				 AND jobs.classify_queue.inference_key = EXCLUDED.inference_key
				 AND jobs.classify_queue.model_version = EXCLUDED.model_version
				THEN jobs.classify_queue.enqueued_at ELSE now() END
		WHERE jobs.classify_queue.status <> 'done'
		   OR jobs.classify_queue.inference_key IS DISTINCT FROM EXCLUDED.inference_key
		   OR jobs.classify_queue.model_version IS DISTINCT FROM EXCLUDED.model_version
		RETURNING id`,
		in.BoardID, item.SourceJobID, nullID(jobID), hash, clipText(item.Title, 400), clipText(item.Department, 400),
		clipText(item.Requirements, 4000), clipText(item.Responsibilities, 4000), item.Purpose,
		item.RulesKeep, textSlice(item.RulesDomains), textSlice(item.RulesSubdomains),
		item.RulesUnsure || (item.Purpose == filter.RouteDecide && !cached),
		item.RulesStage, clipText(item.RulesReason, 80), nullableJSON(payload), status, model, answered).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return nil
		}
		return err
	}
	if !cached {
		if item.Purpose == filter.RouteDecide && jobID != 0 {
			return s.markUnsure(ctx, tx, jobID)
		}
		return nil
	}
	row, err := s.queueRow(ctx, tx, in.BoardID, item.SourceJobID)
	if err != nil {
		return err
	}
	_, err = s.applyRow(ctx, tx, in, row, ans, model)
	return err
}

// CachedClassify returns a stored answer for these decision inputs.
// A miss is not an error. The crawl uses a hit before it writes the job.
func (s *Store) CachedClassify(ctx context.Context, model, title, department, plain string) (filter.Answer, bool, error) {
	if model == "" {
		model = filter.ModelVersion("")
	}
	hash := filter.InferenceKey(title, department, plain, model)
	var ans filter.Answer
	err := s.pool.QueryRow(ctx, `
		SELECT keep, domains, subdomains, confidence, reason
		FROM jobs.classify_cache
		WHERE inference_key = $1 AND model_version = $2`, hash, model).Scan(
		&ans.Keep, &ans.Domains, &ans.Subdomains, &ans.Confidence, &ans.Reason)
	if isNoRows(err) {
		return filter.Answer{}, false, nil
	}
	if err != nil {
		return filter.Answer{}, false, err
	}
	return ans, true, nil
}

// ExportClassify returns pending descriptions, one prompt per hash.
func (s *Store) ExportClassify(ctx context.Context, model string, limit int) ([]ExportRow, error) {
	if model == "" {
		model = filter.ModelVersion("")
	}
	if limit <= 0 {
		limit = 5000
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (inference_key)
			inference_key, purpose, title, department, requirements, responsibilities
		FROM jobs.classify_queue
		WHERE status = 'pending' AND model_version = $1
		ORDER BY inference_key, id
		LIMIT $2`, model, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExportRow
	for rows.Next() {
		var hash []byte
		var row ExportRow
		if err := rows.Scan(&hash, &row.Purpose, &row.Title, &row.Department, &row.Requirements, &row.Responsibilities); err != nil {
			return nil, err
		}
		row.DescriptionHash = fmt.Sprintf("%x", hash)
		row.System, row.User = filter.BuildPrompt(row.Title, row.Department, row.Requirements, row.Responsibilities)
		out = append(out, row)
	}
	return out, rows.Err()
}

// ApplyClassify validates model text, caches it, and updates every pending row with that hash.
// Invalid JSON is retried once, then the rules decision is kept and the row is marked fallback.
func (s *Store) ApplyClassify(ctx context.Context, model string, answers []RawAnswer) (ApplyStats, error) {
	if model == "" {
		model = filter.ModelVersion("")
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	tx, err := s.beginWriter(ctx)
	if err != nil {
		return ApplyStats{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var stats ApplyStats
	for _, ans := range answers {
		if ans.ModelVersion != "" && ans.ModelVersion != model {
			stats.Invalid++
			continue
		}
		hash, err := parseHash(ans.DescriptionHash)
		if err != nil {
			stats.Invalid++
			continue
		}
		parsed, perr := filter.ParseAnswer(ans.Text)
		rows, err := s.pendingByHash(ctx, tx, hash, model)
		if err != nil {
			return ApplyStats{}, err
		}
		if perr != nil {
			stats.Invalid += len(rows)
			for _, row := range rows {
				fb, err := s.noteInvalid(ctx, tx, row)
				if err != nil {
					return ApplyStats{}, err
				}
				if fb {
					stats.Fallback++
				}
			}
			continue
		}
		if err := s.writeCache(ctx, tx, hash, model, parsed); err != nil {
			return ApplyStats{}, err
		}
		stats.Cached++
		for _, row := range rows {
			kind, err := s.applyRow(ctx, tx, row.batch, row, parsed, model)
			if err != nil {
				return ApplyStats{}, err
			}
			switch kind {
			case "kept":
				stats.Kept++
			case "dropped":
				stats.Dropped++
			case "cancelled", "skipped":
				stats.Stale++
			default:
				stats.Relabeled++
			}
		}
	}
	return stats, tx.Commit(ctx)
}

// RecordBurst stores the GPU log line for one burst.
func (s *Store) RecordBurst(ctx context.Context, b BurstRecord) error {
	if b.Started.IsZero() {
		b.Started = time.Now()
	}
	if b.Finished.IsZero() {
		b.Finished = time.Now()
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.classify_bursts (
			started_at, finished_at, model_version, skipped, skip_reason, items,
			gpu_seconds, items_per_minute, host_cpu_pct, host_rss_kb, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		b.Started, b.Finished, b.ModelVersion, b.Skipped, clipText(b.SkipReason, 200), b.Items,
		b.GPUSeconds, b.ItemsPerMinute, b.HostCPUPct, nullInt(b.HostRSSKB), clipText(b.Notes, 500))
	return err
}

// BackfillClassify queues stored jobs whose labels the model should confirm.
func (s *Store) BackfillClassify(ctx context.Context, model string) (BackfillStats, error) {
	if model == "" {
		model = filter.ModelVersion("")
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (j.id)
			j.id, j.title, j.department, j.team, j.description,
			b.id, b.company_id, c.name, b.platform, s.source_job_id
		FROM jobs.jobs j
		JOIN jobs.job_sources s ON s.job_id = j.id
		JOIN jobs.boards b ON b.id = s.board_id
		JOIN jobs.companies c ON c.id = b.company_id
		ORDER BY j.id, s.id`)
	if err != nil {
		return BackfillStats{}, err
	}
	type one struct {
		batch ClassifyBatch
		item  ClassifyItem
	}
	var work []one
	for rows.Next() {
		var jobID, boardID, companyID int64
		var title, dept, team, company, platformName, source string
		var desc []byte
		if err := rows.Scan(&jobID, &title, &dept, &team, &desc, &boardID, &companyID, &company, &platformName, &source); err != nil {
			rows.Close()
			return BackfillStats{}, err
		}
		plain := gunzipText(desc)
		joined := platform.JoinFields(dept, team)
		d := filter.Classify(title, joined, plain)
		route := filter.Route(d)
		if route == filter.RouteClearDrop {
			continue
		}
		req, resp := filter.SectionText(plain)
		work = append(work, one{
			batch: ClassifyBatch{
				BoardID: boardID, CompanyID: companyID, Company: company,
				Platform: platformName, ModelVersion: model,
			},
			item: ClassifyItem{
				SourceJobID: source, JobID: jobID, Title: title, Department: joined, Plain: plain,
				Requirements: req, Responsibilities: resp, Purpose: route,
				RulesKeep: d.Keep, RulesDomains: d.Domains, RulesSubdomains: d.Subdomains,
				RulesUnsure: d.Unsure, RulesStage: d.Stage, RulesReason: d.DropReason,
			},
		})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return BackfillStats{}, err
	}
	rows.Close()
	var stats BackfillStats
	stats.Jobs = len(work)
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	const batch = 200
	for start := 0; start < len(work); start += batch {
		end := start + batch
		if end > len(work) {
			end = len(work)
		}
		tx, err := s.beginWriter(ctx)
		if err != nil {
			return stats, err
		}
		for _, w := range work[start:end] {
			before, err := queueStatus(ctx, tx, w.batch.BoardID, w.item.SourceJobID)
			if err != nil {
				_ = tx.Rollback(ctx)
				return stats, err
			}
			if err := s.enqueueOne(ctx, tx, w.batch, model, w.item); err != nil {
				_ = tx.Rollback(ctx)
				return stats, err
			}
			after, err := queueStatus(ctx, tx, w.batch.BoardID, w.item.SourceJobID)
			if err != nil {
				_ = tx.Rollback(ctx)
				return stats, err
			}
			switch {
			case after == "done" && before != "done":
				stats.Cached++
			case after == "pending":
				stats.Queued++
			default:
				stats.Skipped++
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return stats, err
		}
	}
	return stats, nil
}

// ClassifyCounts is the queue and the open-job labels.
type ClassifyCounts struct {
	OpenJobs int
	Pending  int
	Done     int
	Fallback int
	Cache    int
	Domains  []Count
	Subs     []Count
}

func (c ClassifyCounts) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "open_jobs=%d pending=%d done=%d fallback=%d cache=%d\n",
		c.OpenJobs, c.Pending, c.Done, c.Fallback, c.Cache)
	writeCounts(&b, "domain", c.Domains)
	writeCounts(&b, "subdomain", c.Subs)
	return b.String()
}

// ClassifyStatus reads queue and label counts.
func (s *Store) ClassifyStatus(ctx context.Context) (ClassifyCounts, error) {
	var c ClassifyCounts
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM jobs.jobs),
			(SELECT count(*) FROM jobs.classify_queue WHERE status = 'pending'),
			(SELECT count(*) FROM jobs.classify_queue WHERE status = 'done'),
			(SELECT count(*) FROM jobs.classify_queue WHERE status = 'fallback'),
			(SELECT count(*) FROM jobs.classify_cache)`).Scan(&c.OpenJobs, &c.Pending, &c.Done, &c.Fallback, &c.Cache)
	if err != nil {
		return c, err
	}
	c.Domains, err = s.counts(ctx, `
		SELECT domain, count(*) FROM jobs.jobs
		CROSS JOIN LATERAL unnest(CASE WHEN cardinality(domains) = 0 THEN ARRAY['(none)']::text[] ELSE domains END) AS domain
		GROUP BY 1 ORDER BY 2 DESC, 1`)
	if err != nil {
		return c, err
	}
	c.Subs, err = s.counts(ctx, subdomainCounts)
	return c, err
}

type queueRow struct {
	ID              int64
	BoardID         int64
	SourceJobID     string
	JobID           int64
	Purpose         string
	RulesKeep       bool
	RulesDomains    []string
	RulesSubdomains []string
	RulesUnsure     bool
	RulesStage      string
	RulesReason     string
	Payload         []byte
	Attempts        int
	Absent          int
	Hash            []byte
	batch           ClassifyBatch
}

func (s *Store) pendingByHash(ctx context.Context, tx pgx.Tx, hash []byte, model string) ([]queueRow, error) {
	rows, err := tx.Query(ctx, `
		SELECT q.id, q.board_id, q.source_job_id, COALESCE(q.job_id, 0), q.purpose,
			q.rules_keep, q.rules_domains, q.rules_subdomains, q.rules_unsure, q.rules_stage, q.rules_reason,
			q.payload, q.attempts, q.absent_runs, q.inference_key, b.company_id, c.name, b.platform
		FROM jobs.classify_queue q
		JOIN jobs.boards b ON b.id = q.board_id
		JOIN jobs.companies c ON c.id = b.company_id
		WHERE q.status = 'pending' AND q.inference_key = $1 AND q.model_version = $2
		ORDER BY q.id`, hash, model)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []queueRow
	for rows.Next() {
		var row queueRow
		var companyID int64
		var company, platformName string
		if err := rows.Scan(&row.ID, &row.BoardID, &row.SourceJobID, &row.JobID, &row.Purpose,
			&row.RulesKeep, &row.RulesDomains, &row.RulesSubdomains, &row.RulesUnsure, &row.RulesStage, &row.RulesReason,
			&row.Payload, &row.Attempts, &row.Absent, &row.Hash, &companyID, &company, &platformName); err != nil {
			return nil, err
		}
		row.batch = ClassifyBatch{BoardID: row.BoardID, CompanyID: companyID, Company: company, Platform: platformName, ModelVersion: model}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) noteInvalid(ctx context.Context, tx pgx.Tx, row queueRow) (bool, error) {
	s.barrier("invalid-checked")
	same, err := s.queueSame(ctx, tx, row)
	if err != nil || !same {
		return false, err
	}
	var snap *jobSnap
	if row.JobID != 0 {
		matched, got, err := s.liveDecision(ctx, tx, row.JobID, row.Hash, row.batch.ModelVersion)
		if err != nil {
			return false, err
		}
		if !matched {
			_, err = s.cancelSame(ctx, tx, row)
			return false, err
		}
		snap = &got
	}
	fallback := row.Attempts+1 >= 2
	status := "pending"
	if fallback {
		status = "fallback"
	}
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.classify_queue
		SET attempts = attempts + 1,
			status = $2,
			answered_at = CASE WHEN $2 = 'fallback' THEN now() ELSE NULL END,
			payload = CASE WHEN $2 = 'fallback' THEN NULL ELSE payload END
		WHERE id = $1 AND inference_key = $3 AND model_version = $4 AND status = 'pending'`,
		row.ID, status, row.Hash, row.batch.ModelVersion)
	if err != nil || tag.RowsAffected() == 0 || !fallback || row.JobID == 0 {
		return fallback && tag.RowsAffected() > 0, err
	}
	if row.Purpose != filter.RouteDecide {
		return true, nil
	}
	applied, err := s.relabelMatched(ctx, tx, row.JobID, row.RulesDomains, row.RulesSubdomains, true, snap)
	if err != nil || !applied {
		if err == nil {
			_, err = s.cancelSame(ctx, tx, row)
		}
		return false, err
	}
	return true, nil
}

func (s *Store) applyRow(ctx context.Context, tx pgx.Tx, batch ClassifyBatch, row queueRow, ans filter.Answer, model string) (string, error) {
	if row.batch.ModelVersion == "" {
		row.batch.ModelVersion = model
	}
	s.barrier("apply-before-check")
	matched, snap, err := s.liveDecision(ctx, tx, row.JobID, row.Hash, model)
	if err != nil {
		return "", err
	}
	s.barrier("apply-before-write")
	same, err := s.queueSame(ctx, tx, row)
	if err != nil {
		return "", err
	}
	if !same {
		return "skipped", nil
	}
	if row.JobID != 0 && !matched {
		return s.cancelSame(ctx, tx, row)
	}
	// The queue check and the job write are one transaction. If the queue row
	// changes after the job write, roll the job write back and leave the new row.
	if _, err := tx.Exec(ctx, "SAVEPOINT classify_apply"); err != nil {
		return "", err
	}
	rules := filter.Decision{
		Keep: row.RulesKeep, Unsure: row.RulesUnsure, Stage: row.RulesStage, DropReason: row.RulesReason,
		Domains: row.RulesDomains, Subdomains: row.RulesSubdomains,
	}
	got := filter.Combine(rules, &ans, true)
	kind := "relabeled"
	jobID := row.JobID
	switch {
	case got.Keep && jobID == 0:
		if len(row.Payload) == 0 || row.Absent > 0 {
			return s.cancelSame(ctx, tx, row)
		}
		var body Posting
		if err := json.Unmarshal(row.Payload, &body); err != nil {
			return "", err
		}
		body.Domains = got.Domains
		body.Subdomains = got.Subdomains
		body.TechUnsure = false
		if strings.TrimSpace(body.Plain) != "" {
			body.HasPlain = true
		}
		id, err := s.insertRescue(ctx, tx, batch, body)
		if err != nil {
			return "", err
		}
		if id == 0 {
			return s.cancelSame(ctx, tx, row)
		}
		jobID = id
		kind = "kept"
	case got.Keep && jobID != 0:
		applied, err := s.relabelMatched(ctx, tx, jobID, got.Domains, got.Subdomains, got.Unsure, &snap)
		if err != nil {
			return "", err
		}
		if !applied {
			return s.cancelSame(ctx, tx, row)
		}
		if row.Purpose == filter.RouteDecide && !row.RulesKeep {
			kind = "kept"
		}
	case !got.Keep && jobID != 0 && row.Purpose == filter.RouteDecide:
		deleted, err := s.deleteIfSame(ctx, tx, jobID, snap)
		if err != nil {
			return "", err
		}
		if !deleted {
			return s.cancelSame(ctx, tx, row)
		}
		jobID = 0
		kind = "dropped"
	default:
		if jobID == 0 {
			return s.cancelSame(ctx, tx, row)
		}
		kind = "dropped"
	}
	ok, err := s.finishSame(ctx, tx, row, jobID)
	if err != nil || !ok {
		if _, rbErr := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT classify_apply"); rbErr != nil {
			if err != nil {
				return "", err
			}
			return "", rbErr
		}
		if err != nil {
			return "", err
		}
		return "skipped", nil
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT classify_apply"); err != nil {
		return "", err
	}
	return kind, nil
}

func (s *Store) cancelSame(ctx context.Context, tx pgx.Tx, row queueRow) (string, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.classify_queue
		SET status = 'cancelled', job_id = NULL, answered_at = now(), payload = NULL
		WHERE id = $1 AND inference_key = $2 AND model_version = $3
		  AND status IN ('pending', 'done', 'fallback')`,
		row.ID, row.Hash, row.batch.ModelVersion)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "skipped", nil
	}
	return "cancelled", nil
}

func (s *Store) finishSame(ctx context.Context, tx pgx.Tx, row queueRow, jobID int64) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.classify_queue
		SET status = 'done', job_id = $2, answered_at = now(), payload = NULL
		WHERE id = $1 AND inference_key = $3 AND model_version = $4
		  AND status IN ('pending', 'done')`,
		row.ID, nullID(jobID), row.Hash, row.batch.ModelVersion)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) queueSame(ctx context.Context, tx pgx.Tx, row queueRow) (bool, error) {
	var status, model string
	var key []byte
	err := tx.QueryRow(ctx, `
		SELECT status, inference_key, model_version FROM jobs.classify_queue WHERE id = $1`, row.ID).Scan(&status, &key, &model)
	if isNoRows(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if status != "pending" && status != "done" {
		return false, nil
	}
	return bytes.Equal(key, row.Hash) && model == row.batch.ModelVersion, nil
}

type jobSnap struct {
	title string
	dept  string
	team  string
	desc  []byte
}

func (s *Store) liveDecision(ctx context.Context, tx pgx.Tx, jobID int64, queued []byte, model string) (bool, jobSnap, error) {
	if jobID == 0 {
		return false, jobSnap{}, nil
	}
	snap, err := s.readSnap(ctx, tx, jobID)
	if isNoRows(err) {
		return false, jobSnap{}, nil
	}
	if err != nil {
		return false, jobSnap{}, err
	}
	return bytes.Equal(snap.inferenceKey(model), queued), snap, nil
}

func (s *Store) readSnap(ctx context.Context, tx pgx.Tx, jobID int64) (jobSnap, error) {
	var snap jobSnap
	err := tx.QueryRow(ctx, `SELECT title, department, team, description FROM jobs.jobs WHERE id = $1`, jobID).Scan(&snap.title, &snap.dept, &snap.team, &snap.desc)
	if snap.desc == nil {
		snap.desc = []byte{}
	}
	return snap, err
}

func (snap jobSnap) inferenceKey(model string) []byte {
	return filter.InferenceKey(snap.title, platform.JoinFields(snap.dept, snap.team), gunzipText(snap.desc), model)
}

func (s *Store) deleteIfSame(ctx context.Context, tx pgx.Tx, jobID int64, snap jobSnap) (bool, error) {
	if snap.desc == nil {
		snap.desc = []byte{}
	}
	tag, err := tx.Exec(ctx, `
		DELETE FROM jobs.jobs
		WHERE id = $1 AND title = $2 AND department = $3 AND team = $4 AND description = $5`,
		jobID, snap.title, snap.dept, snap.team, snap.desc)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// TerminalQueueRetention is how long a done, fallback, or cancelled queue row is kept.
// Pending rows and jobs.expired_jobs are not part of this cleanup.
const TerminalQueueRetention = 14 * 24 * time.Hour

// PruneClassifyQueue deletes terminal queue rows older than olderThan.
// A non-positive duration uses TerminalQueueRetention. Live pending work stays.
func (s *Store) PruneClassifyQueue(ctx context.Context, olderThan time.Duration) (int64, error) {
	if olderThan <= 0 {
		olderThan = TerminalQueueRetention
	}
	secs := int64(olderThan / time.Second)
	if secs < 1 {
		secs = 1
	}
	tx, err := s.beginWriter(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		DELETE FROM jobs.classify_queue
		WHERE status IN ('done', 'fallback', 'cancelled')
		  AND answered_at IS NOT NULL
		  AND answered_at < now() - ($1::bigint * interval '1 second')`, secs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Store) insertRescue(ctx context.Context, tx pgx.Tx, batch ClassifyBatch, p Posting) (int64, error) {
	p = cleanPosting(p)
	blocked, err := s.fingerprinted(ctx, tx, batch.Company, batch.Platform, p)
	if err != nil || blocked {
		return 0, err
	}
	dupID, ok, err := findDup(ctx, tx, batch.CompanyID, p)
	if err != nil {
		return 0, err
	}
	if ok {
		if err := s.attach(ctx, tx, batch.BoardID, dupID, p, map[string]int16{}); err != nil {
			return 0, err
		}
		if err := s.relabelJob(ctx, tx, dupID, p.Domains, p.Subdomains, p.TechUnsure); err != nil {
			return 0, err
		}
		return dupID, nil
	}
	return s.insertJob(ctx, tx, ApplyInput{
		BoardID: batch.BoardID, CompanyID: batch.CompanyID, Company: batch.Company, Platform: batch.Platform,
	}, p, map[string]int16{})
}

func (s *Store) writeCache(ctx context.Context, tx pgx.Tx, hash []byte, model string, ans filter.Answer) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO jobs.classify_cache (inference_key, model_version, keep, domains, subdomains, confidence, reason)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (inference_key, model_version) DO NOTHING`,
		hash, model, ans.Keep, textSlice(ans.Domains), textSlice(ans.Subdomains), ans.Confidence, clipText(ans.Reason, 240))
	return err
}

func (s *Store) cachedAnswer(ctx context.Context, tx pgx.Tx, hash []byte, model string) (filter.Answer, bool, error) {
	var ans filter.Answer
	err := tx.QueryRow(ctx, `
		SELECT keep, domains, subdomains, confidence, reason
		FROM jobs.classify_cache
		WHERE inference_key = $1 AND model_version = $2`, hash, model).Scan(
		&ans.Keep, &ans.Domains, &ans.Subdomains, &ans.Confidence, &ans.Reason)
	if isNoRows(err) {
		return filter.Answer{}, false, nil
	}
	if err != nil {
		return filter.Answer{}, false, err
	}
	return ans, true, nil
}

func (s *Store) queueRow(ctx context.Context, tx pgx.Tx, boardID int64, source string) (queueRow, error) {
	rows, err := tx.Query(ctx, `
		SELECT q.id, q.board_id, q.source_job_id, COALESCE(q.job_id, 0), q.purpose,
			q.rules_keep, q.rules_domains, q.rules_subdomains, q.rules_unsure, q.rules_stage, q.rules_reason,
			q.payload, q.attempts, q.absent_runs, q.inference_key, b.company_id, c.name, b.platform
		FROM jobs.classify_queue q
		JOIN jobs.boards b ON b.id = q.board_id
		JOIN jobs.companies c ON c.id = b.company_id
		WHERE q.board_id = $1 AND q.source_job_id = $2`, boardID, source)
	if err != nil {
		return queueRow{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return queueRow{}, err
		}
		return queueRow{}, fmt.Errorf("queue row missing")
	}
	var row queueRow
	var companyID int64
	var company, platformName string
	if err := rows.Scan(&row.ID, &row.BoardID, &row.SourceJobID, &row.JobID, &row.Purpose,
		&row.RulesKeep, &row.RulesDomains, &row.RulesSubdomains, &row.RulesUnsure, &row.RulesStage, &row.RulesReason,
		&row.Payload, &row.Attempts, &row.Absent, &row.Hash, &companyID, &company, &platformName); err != nil {
		return queueRow{}, err
	}
	row.batch = ClassifyBatch{BoardID: row.BoardID, CompanyID: companyID, Company: company, Platform: platformName}
	return row, nil
}

func (s *Store) markUnsure(ctx context.Context, tx pgx.Tx, jobID int64) error {
	var domains, subs []string
	var unsure bool
	err := tx.QueryRow(ctx, `SELECT domains, subdomains, tech_unsure FROM jobs.jobs WHERE id = $1`, jobID).Scan(&domains, &subs, &unsure)
	if err != nil || unsure {
		return err
	}
	return s.relabelJob(ctx, tx, jobID, domains, subs, true)
}

func (s *Store) relabelJob(ctx context.Context, tx pgx.Tx, jobID int64, domains, subs []string, unsure bool) error {
	ok, err := s.relabelMatched(ctx, tx, jobID, domains, subs, unsure, nil)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("job %d missing", jobID)
	}
	return nil
}

// relabelMatched writes labels only while the job's decision inputs still match snap.
// A nil snap skips that check. Source hashes are written only after the job row matches,
// and an unchanged label does not bump updated_at.
func (s *Store) relabelMatched(ctx context.Context, tx pgx.Tx, jobID int64, domains, subs []string, unsure bool, snap *jobSnap) (bool, error) {
	var p Posting
	var descHash, desc []byte
	var skillIDs []int32
	err := tx.QueryRow(ctx, `
		SELECT title, locations, country_codes, work_mode, remote_scope, location_unknown,
			job_type, experience_min, experience_max, salary_min, salary_max, salary_currency, salary_period,
			department, team, fresher_friendly, description, description_hash,
			COALESCE((SELECT array_agg(skill_id ORDER BY skill_id) FROM jobs.job_skills WHERE job_id = $1), '{}')
		FROM jobs.jobs WHERE id = $1`, jobID).Scan(
		&p.Title, &p.Locations, &p.CountryCodes, &p.WorkMode, &p.RemoteScope, &p.LocationUnknown,
		&p.JobType, &p.ExpMin, &p.ExpMax, &p.SalaryMin, &p.SalaryMax, &p.SalaryCurrency, &p.SalaryPeriod,
		&p.Department, &p.Team, &p.Fresher, &desc, &descHash, &skillIDs)
	if isNoRows(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if desc == nil {
		desc = []byte{}
	}
	p.Domains = domains
	p.Subdomains = subs
	p.TechUnsure = unsure
	src, err := tx.Query(ctx, `SELECT id, requisition_id, apply_url_norm FROM jobs.job_sources WHERE job_id = $1 ORDER BY id`, jobID)
	if err != nil {
		return false, err
	}
	type sourceHash struct {
		id    int64
		req   string
		apply string
		sum   []byte
	}
	var sources []sourceHash
	for src.Next() {
		var row sourceHash
		if err := src.Scan(&row.id, &row.req, &row.apply); err != nil {
			src.Close()
			return false, err
		}
		p.RequisitionID = row.req
		p.ApplyNorm = row.apply
		row.sum = hashPosting(p, descHash, skillIDs)
		sources = append(sources, row)
	}
	err = src.Err()
	src.Close()
	if err != nil {
		return false, err
	}
	var first []byte
	for _, row := range sources {
		if first == nil {
			first = row.sum
		}
	}
	if first == nil {
		first = hashPosting(p, descHash, skillIDs)
	}
	check := snap != nil
	title, dept, team, body := p.Title, p.Department, p.Team, desc
	if snap != nil {
		title, dept, team = snap.title, snap.dept, snap.team
		body = snap.desc
		if body == nil {
			body = []byte{}
		}
	}
	var kept int64
	err = tx.QueryRow(ctx, `
		UPDATE jobs.jobs
		SET domains = $2, subdomains = $3, tech_unsure = $4, content_hash = $5, updated_at = now()
		WHERE id = $1
		  AND ($6::bool = false OR (title = $7 AND department = $8 AND team = $9 AND description = $10))
		  AND (domains IS DISTINCT FROM $2 OR subdomains IS DISTINCT FROM $3
		       OR tech_unsure IS DISTINCT FROM $4 OR content_hash IS DISTINCT FROM $5)
		RETURNING id`,
		jobID, textSlice(domains), textSlice(subs), unsure, first,
		check, title, dept, team, body).Scan(&kept)
	if isNoRows(err) {
		err = tx.QueryRow(ctx, `
			SELECT id FROM jobs.jobs
			WHERE id = $1
			  AND ($2::bool = false OR (title = $3 AND department = $4 AND team = $5 AND description = $6))
			FOR UPDATE`,
			jobID, check, title, dept, team, body).Scan(&kept)
		if isNoRows(err) {
			return false, nil
		}
	}
	if err != nil {
		return false, err
	}
	for _, row := range sources {
		if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET content_hash = $2 WHERE id = $1 AND content_hash IS DISTINCT FROM $2`, row.id, row.sum); err != nil {
			return false, err
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE jobs.job_search SET subdomains = $2
		WHERE job_id = $1 AND subdomains IS DISTINCT FROM $2`, jobID, textSlice(subs))
	return err == nil, err
}

func queueStatus(ctx context.Context, tx pgx.Tx, boardID int64, source string) (string, error) {
	var status string
	err := tx.QueryRow(ctx, `SELECT status FROM jobs.classify_queue WHERE board_id = $1 AND source_job_id = $2`, boardID, source).Scan(&status)
	if isNoRows(err) {
		return "", nil
	}
	return status, err
}

func parseHash(hexHash string) ([]byte, error) {
	hexHash = strings.TrimSpace(hexHash)
	if len(hexHash) != 64 {
		return nil, fmt.Errorf("bad hash")
	}
	out := make([]byte, 32)
	for i := 0; i < 32; i++ {
		var v byte
		if _, err := fmt.Sscanf(hexHash[i*2:i*2+2], "%02x", &v); err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

func nullInt(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

func clipText(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
