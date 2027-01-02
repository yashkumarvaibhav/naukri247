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

// PreviewCareerText reports short published career-only jobs without changing visibility.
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
