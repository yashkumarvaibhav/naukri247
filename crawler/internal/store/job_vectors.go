package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// VectorSize is the length of a stored job vector: one signed byte per number.
const VectorSize = 384

// VectorText is the public text of one job and the hash its vector is stored under.
type VectorText struct {
	ID          int64
	Title, Text string
	Hash        []byte
}

// JobVector is one answer of the model for the text with Hash.
type JobVector struct {
	ID           int64
	Hash, Vector []byte
	TextChars    int
}

// VectorCounts compares published jobs with usable vectors.
type VectorCounts struct {
	Published, WithVector, WithLevel int
}

const currentVector = `EXISTS (
	SELECT 1 FROM jobs.job_vectors AS v JOIN jobs.jobs AS j ON j.id = v.job_id
	WHERE v.job_id = p.id AND v.vector IS NOT NULL AND v.model = $1 AND v.recipe = $2
	  AND v.text_hash = jobs.job_text_hash(j.title, j.description_hash))`

// LockVectorRun keeps a second job-vectors command away. ok is false when one is running.
func (s *Store) LockVectorRun(ctx context.Context) (release func(), ok bool, err error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, false, err
	}
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(247, 39)`).Scan(&ok); err != nil || !ok {
		conn.Release()
		return nil, false, err
	}
	return func() {
		// Also after a cancelled run, but never for long. A connection that cannot answer is closed,
		// and that frees the lock as well.
		limited, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if _, err := conn.Exec(limited, `SELECT pg_advisory_unlock(247, 39)`); err != nil {
			_ = conn.Conn().Close(limited)
		}
		conn.Release()
	}, true, nil
}

// PendingVectors lists shown jobs first, then unresolved jobs. Within each group newest IDs win.
func (s *Store) PendingVectors(ctx context.Context, model, recipe string) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id FROM jobs.publication_candidates AS p
		WHERE (p.apply_by IS NULL OR p.apply_by >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date)
		  AND NOT `+currentVector+` ORDER BY p.tech_unsure, p.id DESC`, model, recipe)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// VectorTexts reads text in pending order, including at a batch boundary. Jobs that are gone or whose stored
// text cannot be unpacked are left out, so one bad row cannot stop the others.
func (s *Store) VectorTexts(ctx context.Context, ids []int64) ([]VectorText, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, description, jobs.job_text_hash(title, description_hash)
		FROM jobs.jobs WHERE id = ANY($1) ORDER BY tech_unsure, id DESC`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var texts []VectorText
	for rows.Next() {
		var text VectorText
		var packed []byte
		if err := rows.Scan(&text.ID, &text.Title, &packed, &text.Hash); err != nil {
			return nil, err
		}
		if text.Text, err = readDescription(packed); err == nil {
			texts = append(texts, text)
		}
	}
	return texts, rows.Err()
}

// SaveVectors stores answers in one transaction. An answer for a text that has changed since is
// skipped, so its job stays pending.
func (s *Store) SaveVectors(ctx context.Context, model, recipe string, vectors []JobVector) (int, error) {
	if len(vectors) == 0 {
		return 0, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	saved, err := writeVectors(ctx, tx, model, recipe, vectors)
	if err != nil {
		return 0, err
	}
	return saved, tx.Commit(ctx)
}

// writeVectors takes its revision numbers under the job-write lock, like the trigger does.
func writeVectors(ctx context.Context, tx pgx.Tx, model, recipe string, vectors []JobVector) (int, error) {
	ids := make([]int64, len(vectors))
	chars := make([]int, len(vectors))
	hashes, values := make([][]byte, len(vectors)), make([][]byte, len(vectors))
	for i, v := range vectors {
		if len(v.Vector) != VectorSize {
			return 0, fmt.Errorf("vector of job %d has %d numbers, want %d", v.ID, len(v.Vector), VectorSize)
		}
		chars[i] = v.TextChars
		ids[i], hashes[i], values[i] = v.ID, v.Hash, v.Vector
	}
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '60s'`); err != nil {
		return 0, err
	}
	if err := lockJobWrites(ctx, tx); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO jobs.job_vectors (job_id, model, recipe, text_hash, vector, text_chars)
		SELECT j.id, $1, $2, n.text_hash, n.vector, n.chars
		FROM unnest($3::bigint[], $4::bytea[], $5::bytea[], $6::int[]) AS n(job_id, text_hash, vector, chars)
		JOIN jobs.jobs AS j ON j.id = n.job_id
		WHERE n.text_hash = jobs.job_text_hash(j.title, j.description_hash)
		ON CONFLICT (job_id) DO UPDATE
		SET model = EXCLUDED.model, recipe = EXCLUDED.recipe, text_hash = EXCLUDED.text_hash,
		    vector = EXCLUDED.vector, text_chars = EXCLUDED.text_chars, revision = nextval('jobs.job_vector_revision')`,
		model, recipe, ids, hashes, values, chars)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// CountVectors counts published jobs and how many of them have a vector for their current text.
func (s *Store) CountVectors(ctx context.Context, model, recipe string) (VectorCounts, error) {
	var c VectorCounts
	err := s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE `+currentVector+`)
		FROM jobs.published_matching_jobs AS p`, model, recipe).Scan(&c.Published, &c.WithVector)
	return c, err
}

// FinishVectorRun records a completed run. The API pauses the feature when this record is old
// or covers too few jobs.
//
// The first run fills an empty table within minutes. Without fresh statistics PostgreSQL would go
// on planning for an empty one, so the run refreshes them itself.
func (s *Store) FinishVectorRun(ctx context.Context, model, recipe string) (VectorCounts, error) {
	if _, err := s.pool.Exec(ctx, `ANALYZE jobs.job_vectors`); err != nil {
		return VectorCounts{}, err
	}
	c, err := s.CountVectors(ctx, model, recipe)
	if err != nil {
		return c, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO jobs.job_vector_state AS old (model, recipe, finished_at, published_jobs, jobs_with_vector)
		VALUES ($1, $2, clock_timestamp(), $3, $4)
		ON CONFLICT (singleton) DO UPDATE
		SET levels_finished_at = CASE WHEN (old.model, old.recipe) = ($1, $2) THEN old.levels_finished_at END,
		    model = EXCLUDED.model, recipe = EXCLUDED.recipe, finished_at = EXCLUDED.finished_at,
		    published_jobs = EXCLUDED.published_jobs, jobs_with_vector = EXCLUDED.jobs_with_vector`,
		model, recipe, c.Published, c.WithVector)
	return c, err
}
