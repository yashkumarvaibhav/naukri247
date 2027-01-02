package store

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Use the final stored body after the common introduction, form and footer cuts.
func careerCharacters(body []byte) (int, error) {
	text, err := readDescription(body)
	if err != nil {
		return 0, err
	}
	return utf8.RuneCountInString(strings.Join(strings.Fields(text), " ")), nil
}

const careerOnly = `NOT EXISTS (SELECT FROM jobs.job_sources other JOIN jobs.boards b ON b.id=other.board_id
 WHERE other.job_id=j.id AND b.platform<>'careerpage')`

func syncCareerText(ctx context.Context, tx pgx.Tx, board int64, career bool) error {
	// A second platform can independently support a formerly career-only job.
	if !career {
		tag, err := tx.Exec(ctx, `UPDATE jobs.publication_holds h SET active=false,released_at=now()
 WHERE h.active AND h.batch_id='automatic-career-text'
 AND EXISTS (SELECT FROM jobs.job_sources s WHERE s.job_id=h.job_id AND s.board_id=$1)`, board)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		_, err = bumpHoldRevision(ctx, tx)
		return err
	}
	rows, err := tx.Query(ctx, `SELECT j.id,j.description,`+careerOnly+`,
 EXISTS(SELECT FROM jobs.publication_holds h WHERE h.job_id=j.id AND h.active AND h.batch_id='automatic-career-text')
 FROM jobs.jobs j WHERE j.id IN (SELECT job_id FROM jobs.job_sources WHERE board_id=$1)`, board)
	if err != nil {
		return err
	}
	defer rows.Close()
	var hide, show []int64
	for rows.Next() {
		var id int64
		var body []byte
		var only, held bool
		if err := rows.Scan(&id, &body, &only, &held); err != nil {
			return err
		}
		n, err := careerCharacters(body)
		if err != nil {
			return err
		}
		short := only && n < 100
		if short && !held {
			hide = append(hide, id)
		} else if !short && held {
			show = append(show, id)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(hide)+len(show) == 0 {
		return nil
	}
	if len(hide) > 0 {
		if _, err = tx.Exec(ctx, `INSERT INTO jobs.publication_holds(job_id,batch_id,reason)
 SELECT unnest($1::bigint[]),'automatic-career-text','Fewer than 100 characters of career page text'`, hide); err != nil {
			return err
		}
	}
	if len(show) > 0 {
		if _, err = tx.Exec(ctx, `UPDATE jobs.publication_holds SET active=false,released_at=now()
 WHERE active AND batch_id='automatic-career-text' AND job_id=ANY($1)`, show); err != nil {
			return err
		}
	}
	_, err = bumpHoldRevision(ctx, tx)
	return err
}

// PreviewCareerText works before migration 060 and reports only visible jobs.
func (s *Store) PreviewCareerText(ctx context.Context, out io.Writer) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT j.company,j.id,j.title,j.description FROM jobs.published_jobs j
 WHERE EXISTS(SELECT FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id WHERE s.job_id=j.id AND b.platform='careerpage')
 AND `+careerOnly+` ORDER BY j.company,j.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	w := csv.NewWriter(out)
	if err := w.Write([]string{"employer", "job_id", "title", "characters"}); err != nil {
		return err
	}
	for rows.Next() {
		var company, title string
		var id int64
		var body []byte
		if err := rows.Scan(&company, &id, &title, &body); err != nil {
			return err
		}
		n, err := careerCharacters(body)
		if err != nil {
			return err
		}
		if n < 100 {
			if err := w.Write([]string{company, strconv.FormatInt(id, 10), title, strconv.Itoa(n)}); err != nil {
				return err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}
