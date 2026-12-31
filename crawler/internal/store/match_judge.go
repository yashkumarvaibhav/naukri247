package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/judge"
)

const JudgeDaily = 10000
const JudgeRunLimit = 10 * time.Minute

var ErrGPUBusy = errors.New("judge waits: GPU busy")

type JudgeModel interface {
	GPUReady(context.Context) bool
	Grade(context.Context, []judge.Input) ([]float64, error)
	Close()
}

type judgeKey struct {
	token     string
	job, text int64
}

// RunJudge holds the advisory lock on the connection that does all the work.
// No open transaction or row locks while waiting for inference.
func (s *Store) RunJudge(ctx context.Context, model JudgeModel, daily int) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, JudgeRunLimit)
	defer cancel()
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return 0, err
	}
	// Closing the dedicated session releases the lock even after cancellation.
	db := conn.Hijack()
	defer func() {
		stop, c := context.WithTimeout(context.Background(), 3*time.Second)
		defer c()
		_ = db.Close(stop)
	}()
	var locked bool
	if err = db.QueryRow(ctx, "SELECT pg_try_advisory_lock(247,41)").Scan(&locked); err != nil || !locked {
		return 0, err
	}
	defer model.Close()
	if daily <= 0 || daily > JudgeDaily {
		return 0, errors.New("invalid daily limit")
	}
	checked := false
	saved := 0
	for {
		var limit int
		var day time.Time
		if err = db.QueryRow(ctx, `SELECT (now() AT TIME ZONE 'UTC')::date,
 $1::integer - CASE WHEN utc_day=(now() AT TIME ZONE 'UTC')::date THEN answered ELSE 0 END FROM jobs.judge_state`, daily).Scan(&day, &limit); err != nil {
			return saved, err
		}
		if limit <= 0 {
			return saved, nil
		}
		if !checked {
			var pending bool
			if err = db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM jobs.judge_requests WHERE judge_version=$1)`, judge.Version).Scan(&pending); err != nil {
				return 0, err
			}
			if !pending {
				_, err = db.Exec(ctx, `UPDATE jobs.judge_state SET last_run=now()`)
				return 0, err
			}
			// Check before even removing obsolete work. A busy GPU leaves no trace.
			if !model.GPUReady(ctx) {
				return 0, ErrGPUBusy
			}
			checked = true
			if _, err = db.Exec(ctx, `DELETE FROM jobs.judge_requests r WHERE judge_version=$1 AND NOT EXISTS (
 SELECT FROM jobs.published_matching_jobs p WHERE p.id=r.job_id AND p.text_version=r.text_version)`, judge.Version); err != nil {
				return 0, err
			}
		}
		keys, inputs, err := judgeInputs(ctx, db, min(limit, judge.BatchSize))
		if err != nil {
			return saved, err
		}
		if len(keys) == 0 {
			_, err = db.Exec(ctx, `UPDATE jobs.judge_state SET last_run=now()`)
			return saved, err
		}
		grades, err := model.Grade(ctx, inputs)
		if err != nil {
			return saved, err
		}
		if len(grades) != len(keys) {
			return saved, errors.New("judge failed")
		}
		n, err := publishGrades(ctx, db, day, keys, grades)
		if err != nil {
			return saved, err
		}
		saved += n
	}
}

func judgeInputs(ctx context.Context, db *pgx.Conn, limit int) ([]judgeKey, []judge.Input, error) {
	rows, err := db.Query(ctx, `SELECT r.token::text,r.job_id,r.text_version,r.facts,p.title,p.experience_min,
 p.experience_max,p.locations,p.published_work_mode,j.description
 FROM jobs.judge_requests r JOIN jobs.published_matching_jobs p ON p.id=r.job_id AND p.text_version=r.text_version
 JOIN jobs.jobs j ON j.id=r.job_id WHERE r.judge_version=$1 ORDER BY r.queued_at,r.job_id LIMIT $2`, judge.Version, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var keys []judgeKey
	var inputs []judge.Input
	for rows.Next() {
		var k judgeKey
		var in judge.Input
		var packed []byte
		if err = rows.Scan(&k.token, &k.job, &k.text, &in.Facts, &in.Title, &in.Min, &in.Max, &in.Locations, &in.Mode, &packed); err != nil {
			return nil, nil, err
		}
		in.Text, err = readDescription(packed)
		if err != nil {
			return nil, nil, err
		}
		keys = append(keys, k)
		inputs = append(inputs, in)
	}
	return keys, inputs, rows.Err()
}

func publishGrades(ctx context.Context, db *pgx.Conn, day time.Time, keys []judgeKey, grades []float64) (int, error) {
	count := 0
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// Re-evaluate the budget if inference crossed midnight.
		var same bool
		if err := tx.QueryRow(ctx, `SELECT (now() AT TIME ZONE 'UTC')::date=$1`, day).Scan(&same); err != nil || !same {
			return err
		}
		// Consume exactly this batch. Never publish after the corresponding
		// request disappeared, even if inference started before account deletion.
		tokens := make([]string, len(keys))
		ids := make([]int64, len(keys))
		texts := make([]int64, len(keys))
		for i, k := range keys {
			tokens[i], ids[i], texts[i] = k.token, k.job, k.text
		}
		tag, err := tx.Exec(ctx, `
            WITH batch AS (
                SELECT token::uuid, job_id, text_version, grade
                FROM unnest($1::text[], $2::bigint[], $3::bigint[], $4::float8[])
                    b(token,job_id,text_version,grade)
            ), taken AS (
                DELETE FROM jobs.judge_requests r USING batch b
                WHERE r.token=b.token AND r.job_id=b.job_id AND r.text_version=b.text_version
                  AND r.judge_version=$5
                RETURNING r.token,r.job_id,r.text_version,r.judge_version,b.grade
            )
            INSERT INTO jobs.judge_answers(token,job_id,text_version,judge_version,grade)
            SELECT t.token,t.job_id,t.text_version,t.judge_version,t.grade FROM taken t
            JOIN jobs.published_matching_jobs p ON p.id=t.job_id AND p.text_version=t.text_version
            ON CONFLICT DO NOTHING`, tokens, ids, texts, grades, judge.Version)
		if err != nil {
			return err
		}
		count = int(tag.RowsAffected())
		_, err = tx.Exec(ctx, `UPDATE jobs.judge_state SET last_run=now(),utc_day=$1,answered=
 CASE WHEN utc_day=$1 THEN answered ELSE 0 END + $2`, day, count)
		return err
	})
	return count, err
}
