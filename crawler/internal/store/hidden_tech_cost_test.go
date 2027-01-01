package store

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Reuse the 20,000 current vectors from RoleRefresh. Compare with the original
// projections on exactly the same tables in a transaction that always rolls back.
func measureHiddenTech(t *testing.T, s *Store) {
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(q string) {
		t.Helper()
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec("SET LOCAL jit = off")
	var jit string
	if err := tx.QueryRow(ctx, "SHOW jit").Scan(&jit); err != nil || jit != "off" {
		t.Fatalf("expected jit off, got %q: %v", jit, err)
	}
	t.Logf("hidden-tech SHOW jit=%s", jit)
	if err = lockJobWrites(ctx, tx); err != nil {
		t.Fatal(err)
	}
	exec(`
 INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,tech_unsure,description_hash,content_hash)
 SELECT 1,'Engineer '||n,'onsite','full-time','{IN}','{software_it}','{software_general}',true,''::bytea,''::bytea
 FROM generate_series(1,2900) n;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
 SELECT id,1,id::text,content_hash,statement_timestamp() FROM jobs.jobs WHERE tech_unsure;
 INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
 SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),decode(repeat('01',384),'hex'),200
 FROM jobs.jobs WHERE tech_unsure;
 INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead,job_level)
 SELECT id,'{backend}','backend',0.2,'test',CASE WHEN id<=20500 THEN 0.25 ELSE 0.15 END,2
 FROM jobs.jobs WHERE tech_unsure;
 ANALYZE jobs.jobs,jobs.job_sources,jobs.last_checked_backfill,jobs.job_vectors,jobs.job_roles;`)
	// 037 supplies Browse, 039 supplies matching. The two additions below are
	// the original 040 left join and columns before hidden-tech.
	oldBrowse, err := migrations.FS.ReadFile("037_fresher_tiers.sql")
	if err != nil {
		t.Fatal(err)
	}
	browse, _, _ := strings.Cut(string(oldBrowse), "CREATE OR REPLACE VIEW jobs.published_matching_jobs")
	exec(strings.Replace(browse, "VIEW jobs.published_jobs ", "VIEW jobs.baseline_jobs ", 1))
	oldMatch, err := migrations.FS.ReadFile("039_job_vectors.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, match, _ := strings.Cut(string(oldMatch), "CREATE OR REPLACE VIEW jobs.published_matching_jobs")
	match, _, _ = strings.Cut(match, "EXCEPTION WHEN")
	match = strings.Replace(match, "AS text_version", "AS text_version, r.labels AS role_labels, r.job_level", 1)
	match = strings.Replace(match, "FROM jobs.published_jobs AS p", "FROM jobs.baseline_jobs AS p", 1)
	match = strings.Replace(match, "JOIN jobs.jobs AS j ON p.id = j.id", "JOIN jobs.jobs AS j ON p.id = j.id LEFT JOIN jobs.job_roles r ON r.job_id=j.id", 1)
	exec("CREATE VIEW jobs.baseline_matching_jobs" + match)
	type reader struct{ name, query string }
	queries := []reader{
		{"counts", `SELECT count(*),count(DISTINCT company),count(*) FILTER (WHERE job_type='full-time'),
 count(*) FILTER (WHERE job_type='internship') FROM jobs.published_jobs`},
		{"list", `SELECT id,title,company,domains,locations,experience_min,experience_max,job_type,posted_at,listed_at,fresher_friendly
 FROM jobs.published_jobs WHERE domains @> '{software_it}' ORDER BY listed_at DESC,id DESC LIMIT 21`},
		{"search", `SELECT id,locations,experience_min,experience_max,fresher_tier,subdomains,seniority,seniority_confidence,
 published_work_mode,remote_scope,skills_required,skills_preferred,suggested_min,suggested_max,suggested_label,
 suggested_cohort,suggested_method,suggested_evidence_date,suggested_employers,suggested_posts
 FROM jobs.published_matching_jobs ORDER BY listed_at DESC,id DESC LIMIT 20001`},
		{"alerts", `SELECT id,title,company,locations,experience_min,experience_max,subdomains,skills_required,skills_preferred
 FROM jobs.published_matching_jobs WHERE NOT resolved_tech AND id>0 AND id<=22900 AND first_seen_at>'2020-01-01' ORDER BY id LIMIT 200`},
	}
	// Keep the exact projection on main for the admin comparison. Its
	// Published filter only inspected staff hides and board quarantine.
	oldAdmin, err := migrations.FS.ReadFile("033_admin_catalog_views.sql")
	if err != nil {
		t.Fatal(err)
	}
	admin, _, _ := strings.Cut(string(oldAdmin), "CREATE VIEW jobs.catalog_admin_sources")
	exec(strings.Replace(admin, "VIEW jobs.catalog_admin_jobs ", "VIEW jobs.baseline_admin_jobs ", 1))
	queries = append(queries,
		reader{"admin-list", `SELECT id,title,company,board_id,board_platform,hidden,quarantined,
 override_needs_review,publication_reason,publication_roles,publication_lead
 FROM jobs.catalog_admin_jobs WHERE id<9223372036854775807 ORDER BY id DESC LIMIT 51`},
		reader{"admin-count", "SELECT count(*) FROM jobs.catalog_admin_jobs"},
		reader{"admin-published", "SELECT count(*) FROM jobs.catalog_admin_jobs WHERE publication_reason <> 'unpublished'"},
	)
	timing := func(query string) float64 {
		var raw []byte
		if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON) "+query).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var plans []struct {
			Time     float64 `json:"Execution Time"`
			Planning float64 `json:"Planning Time"`
		}
		if err := json.Unmarshal(raw, &plans); err != nil {
			t.Fatal(err)
		}
		return plans[0].Time + plans[0].Planning
	}
	plan := func(name, query string, checkScan bool) {
		rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) "+query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var lines []string
		var scan, gate string
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, line)
			if strings.Contains(line, "Scan ") {
				scan = line
			}
			if strings.Contains(line, "Filter:") && strings.Contains(line, "tech_unsure") && strings.Contains(line, "NOT ") &&
				strings.Contains(scan, " on jobs ") && !strings.Contains(line, "Join Filter:") {
				gate = scan + " " + strings.TrimSpace(line)
			} else if gate != "" && strings.Contains(line, "Rows Removed by Filter: 2900") {
				gate += " " + strings.TrimSpace(line)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if checkScan && gate != "" && (name != "counts" || strings.Contains(gate, "Rows Removed by Filter: 2900")) {
			t.Logf("hidden-tech %s off scan %s", name, strings.TrimSpace(gate))
			return
		}
		t.Logf("hidden-tech plan %s\n%s", name, strings.Join(lines, "\n"))
		if checkScan {
			t.Errorf("%s has no unsure gate on the jobs scan", name)
		}
	}
	for _, q := range queries {
		base := strings.ReplaceAll(q.query, "jobs.published_", "jobs.baseline_")
		base = strings.Replace(base, "NOT resolved_tech AND ", "", 1)
		isAdmin := strings.HasPrefix(q.name, "admin-")
		base = strings.Replace(base, "jobs.catalog_admin_jobs", "jobs.baseline_admin_jobs", 1)
		base = strings.Replace(base, ",publication_reason,publication_roles,publication_lead", "", 1)
		base = strings.Replace(base, "publication_reason <> 'unpublished'", "NOT hidden AND NOT quarantined", 1)
		if !isAdmin {
			plan(q.name, q.query, true)
			var equal bool
			if err := tx.QueryRow(ctx, "SELECT ARRAY(SELECT to_jsonb(a) FROM ("+base+") a) = ARRAY(SELECT to_jsonb(b) FROM ("+q.query+") b)").Scan(&equal); err != nil || !equal {
				t.Fatalf("%s off differs: %v", q.name, err)
			}
		}
		var best [3]float64
		// The best of five still moved by 10 ms on slow runners, half of the
		// allowance. Eleven rounds steady the minimum, the limits stay.
		for round := 0; round <= 11; round++ {
			for i := range 3 {
				mode := (i + round) % 3
				sql := q.query
				switch mode {
				case 0:
					sql = base
				case 1:
					exec("UPDATE jobs.hidden_tech SET enabled=false")
				case 2:
					exec("UPDATE jobs.hidden_tech SET enabled=true")
				}
				elapsed := timing(sql)
				if round == 1 || elapsed < best[mode] {
					best[mode] = elapsed
				}
			}
		}
		exec("UPDATE jobs.hidden_tech SET enabled=true")
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM jobs.published_jobs").Scan(&count); err != nil || count != 20500 {
			t.Fatalf("on count=%d: %v", count, err)
		}
		exec("UPDATE jobs.hidden_tech SET enabled=false")
		t.Logf("hidden-tech %s ms baseline=%.3f off=%.3f on=%.3f", q.name, best[0], best[1], best[2])
		// Off always compares with main. Only the enabled candidate search
		// scores 20,500 instead of 20,000 rows before its result limit.
		offBase, onBase := best[0], best[0]
		if q.name == "search" {
			onBase = best[0] * 20500 / 20000
		}
		ceiling := func(base float64) float64 {
			if isAdmin {
				return base + 300
			}
			return base + max(20, 0.05*base)
		}
		offLimit, onLimit := ceiling(offBase), ceiling(onBase)
		t.Logf("hidden-tech %s limits ms off=%.3f on=%.3f", q.name, offLimit, onLimit)
		if best[1] > offLimit || best[2] > onLimit {
			plan(q.name+" baseline", base, false)
			if best[1] > offLimit {
				plan(q.name+" off", q.query, false)
				t.Errorf("%s off %.3fms exceeds %.3fms", q.name, best[1], offLimit)
			}
			if best[2] > onLimit {
				exec("UPDATE jobs.hidden_tech SET enabled=true")
				plan(q.name+" on", q.query, false)
				exec("UPDATE jobs.hidden_tech SET enabled=false")
				t.Errorf("%s on %.3fms exceeds %.3fms", q.name, best[2], onLimit)
			}
		}
	}
}
