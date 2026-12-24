package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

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
	if err := s.applyMigrations(ctx); err != nil {
		return err
	}
	return s.SyncSkills(ctx)
}

func (s *Store) applyMigrations(ctx context.Context) error {
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		ver := strings.SplitN(strings.TrimSuffix(name, ".sql"), "_", 2)[0]
		var applied bool
		err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM jobs.schema_migrations WHERE version = $1)`, ver).Scan(&applied)
		if err != nil {
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != "42P01" {
				return err
			}
			applied = false
		}
		if applied {
			continue
		}
		sqlText, err := migrations.FS.ReadFile(name)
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
			return fmt.Errorf("apply migration %s: %w", ver, err)
		}
		if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING`, ver); err != nil {
			return err
		}
	}
	return nil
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

// SyncSkills synchronizes registry names and alias owners into jobs.skills. Repeat runs do not rewrite rows.
func (s *Store) SyncSkills(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.skillID == nil {
		s.skillID = map[string]int32{}
	}
	// Warm crawls should not make thousands of no-op cloud round trips.
	// Read the existing catalog once; retain the original guarded upserts for
	// missing/changed entries and for races with another catalog initializer.
	type storedSkill struct {
		id       int32
		category string
	}
	existing := map[string]storedSkill{}
	rows, err := s.pool.Query(ctx, `SELECT id, name, category FROM jobs.skills`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int32
		var name, category string
		if err := rows.Scan(&id, &name, &category); err != nil {
			rows.Close()
			return err
		}
		existing[name] = storedSkill{id, category}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	aliases := map[string]int32{}
	rows, err = s.pool.Query(ctx, `SELECT alias, skill_id FROM jobs.skill_aliases`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var alias string
		var owner int32
		if err := rows.Scan(&alias, &owner); err != nil {
			rows.Close()
			return err
		}
		aliases[alias] = owner
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, sk := range s.dict.Skills() {
		var id int32
		if old, ok := existing[sk.Name]; ok && old.category == sk.Category {
			id = old.id
		} else {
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
			if aliases[key] == id {
				continue
			}
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO jobs.skill_aliases (alias, skill_id) VALUES ($1, $2)
				ON CONFLICT (alias) DO UPDATE SET skill_id = EXCLUDED.skill_id
				WHERE jobs.skill_aliases.skill_id IS DISTINCT FROM EXCLUDED.skill_id`, key, id); err != nil {
				return err
			}
			aliases[key] = id
		}
	}
	return nil
}
