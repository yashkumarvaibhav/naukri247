package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Migrate creates the jobs tables. The crawler login cannot create the schema;
// if CREATE SCHEMA is denied and jobs already exists, migrations continue.
func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS jobs`)
	if err != nil && !isDenied(err) {
		return err
	}
	if isDenied(err) {
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT 1 FROM information_schema.schemata WHERE schema_name = 'jobs'`).Scan(&n); err != nil {
			return fmt.Errorf("schema jobs is not available")
		}
	}
	var applied bool
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM jobs.schema_migrations WHERE version = '001')`).Scan(&applied)
	if err != nil {
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42P01" {
			return err
		}
		applied = false
	}
	if !applied {
		sqlText, err := migrations.FS.ReadFile("001_init.sql")
		if err != nil {
			return err
		}
		conn, err := s.pool.Acquire(ctx)
		if err != nil {
			return err
		}
		err = execSQL(ctx, conn.Conn(), string(sqlText))
		conn.Release()
		if err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
		if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.schema_migrations (version) VALUES ('001') ON CONFLICT DO NOTHING`); err != nil {
			return err
		}
	}
	return s.SyncSkills(ctx)
}

func execSQL(ctx context.Context, conn *pgx.Conn, sql string) error {
	mrr := conn.PgConn().Exec(ctx, sql)
	for mrr.NextResult() {
		if _, err := mrr.ResultReader().Close(); err != nil {
			_ = mrr.Close()
			return err
		}
	}
	return mrr.Close()
}

// SyncSkills loads the v0 dictionary into jobs.skills. Repeat runs do not rewrite rows.
func (s *Store) SyncSkills(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.skillID == nil {
		s.skillID = map[string]int32{}
	}
	for _, sk := range s.dict.Skills() {
		var id int32
		err := s.pool.QueryRow(ctx, `
			INSERT INTO jobs.skills (name, category) VALUES ($1, $2)
			ON CONFLICT (name) DO UPDATE SET category = EXCLUDED.category
			WHERE jobs.skills.category IS DISTINCT FROM EXCLUDED.category
			RETURNING id`, sk.Name, sk.Category).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			err = s.pool.QueryRow(ctx, `SELECT id FROM jobs.skills WHERE name = $1`, sk.Name).Scan(&id)
		}
		if err != nil {
			return err
		}
		s.skillID[sk.Name] = id
		seen := map[string]struct{}{}
		for _, alias := range append([]string{sk.Name}, sk.Aliases...) {
			key := aliasKey(alias)
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO jobs.skill_aliases (alias, skill_id) VALUES ($1, $2)
				ON CONFLICT (alias) DO NOTHING`, key, id); err != nil {
				return err
			}
		}
	}
	return nil
}
