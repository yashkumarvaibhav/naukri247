package store

import (
	"slices"
	"testing"
)

// Read through the actual API login. Neither the ID used for a group nor
// its members may reveal a sibling removed by a publication gate.
func TestPublicOpeningMembership(t *testing.T) {
	s, admin := cutover047(t)
	ctx := t.Context()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `
		GRANT EXECUTE ON FUNCTION jobs.creation_day_threshold() TO naukri247_api;
		GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
			first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
			posted_within_eligible,freshness_eligible,newness_eligible,date_period)
			ON jobs.published_job_dates TO naukri247_api`)
	check := func(want ...int64) {
		t.Helper()
		tx := cutoverReader(t, admin)
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, "SET LOCAL jit = off"); err != nil {
			t.Fatal(err)
		}
		var members []int64
		var safe bool
		err := tx.QueryRow(ctx, `
			SELECT ARRAY(SELECT unnest(members) FROM jobs.published_openings ORDER BY 1),
				ARRAY(SELECT unnest(members) FROM jobs.published_browse_openings ORDER BY 1)
					= ARRAY(SELECT unnest(members) FROM jobs.published_openings ORDER BY 1)
				AND NOT EXISTS (SELECT FROM jobs.published_openings
					WHERE group_id<>(SELECT min(i) FROM unnest(members) i))
				AND NOT has_table_privilege(current_user,'jobs.published_openings','SELECT')
				AND NOT has_any_column_privilege(current_user,'jobs.published_openings','UPDATE,INSERT,REFERENCES')`).
			Scan(&members, &safe)
		if err != nil || !safe || !slices.Equal(members, want) {
			t.Fatalf("safe=%v members=%v want=%v: %v", safe, members, want, err)
		}
	}
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET title=CASE WHEN id=2 THEN '  engineer--II ' ELSE 'Engineer II' END,
			locations=CASE WHEN id=3 THEN '{Delhi}'::text[] WHEN id=2 THEN '{Mumbai,Pune,Mumbai}'::text[]
				ELSE '{Pune,Mumbai}'::text[] END,description_hash=sha256('same'::bytea)`)
	check()
	cutoverExec(t, s, "UPDATE jobs.jobs SET description='body'")
	check(1, 2, 4)
	cutoverExec(t, s, `UPDATE jobs.jobs SET title=CASE id WHEN 1 THEN 'C Developer'
		WHEN 2 THEN 'C++ Developer' ELSE 'C# Developer' END`)
	check()
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='c++   developer' WHERE id=4")
	check(2, 4)
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='C# Developer' WHERE id=1 OR id=4")
	check(1, 4)
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='C+ Developer' WHERE id=1")
	check()
	cutoverExec(t, s, `UPDATE jobs.jobs SET title=CASE id WHEN 1 THEN 'Senior Engineer - X'
		ELSE 'Senior Engineer, X' END`)
	check(1, 2, 4)
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='Engineer II'")
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='Engineer III' WHERE id=4")
	check(1, 2)
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='Engineer II' WHERE id=4")
	check(1, 2, 4)
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	check(1, 2, 4)
	cutoverExec(t, s, "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'moderation')")
	check(2, 4)
	cutoverExec(t, s, "UPDATE jobs.jobs SET description_hash=sha256('changed'::bytea) WHERE id=4")
	check()
	cutoverExec(t, s, `
		DELETE FROM jobs.job_moderation;
		INSERT INTO jobs.companies(name,domain) VALUES('Other employer','other.test');
		UPDATE jobs.jobs SET company_id=(SELECT id FROM jobs.companies WHERE domain='other.test') WHERE id=2`)
	check()
}
