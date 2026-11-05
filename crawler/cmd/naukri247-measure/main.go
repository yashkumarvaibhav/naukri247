// naukri247-measure takes a read-only, consistent jobs-schema snapshot for the
// 02a live acceptance report. It never reads app or changes database state.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func main() {
	before := flag.String("before", "", "earlier snapshot for new-job attribution")
	promoted := flag.String("promoted", "data/research/02a/promoted-boards.csv", "new board identities")
	flag.Parse()
	if err := run(*before, *promoted); err != nil {
		fmt.Fprintln(os.Stderr, "measurement failed:", err)
		os.Exit(1)
	}
}
func run(before, promoted string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config")
	}
	if err := cfg.RequireDatabase(); err != nil {
		return err
	}
	pc, err := pgx.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("parse database config")
	}
	// This is an operational Azure acceptance tool, never a migration command.
	if pc.Host != "naukri247-db2.postgres.database.azure.com" {
		return fmt.Errorf("expected approved naukri247-db2 host")
	}
	boards, err := seed.Load(promoted)
	if err != nil {
		return fmt.Errorf("promoted seeds: %w", err)
	}
	identities := make([]map[string]string, 0, len(boards))
	for _, b := range boards {
		identities = append(identities, map[string]string{"platform": b.Platform, "token": b.Token, "tenant": b.Tenant, "site": b.Site})
	}
	payload, err := json.Marshal(identities)
	if err != nil {
		return err
	}
	var oldIDs []int64
	if before != "" {
		root, err := os.OpenRoot(filepath.Dir(before))
		if err != nil {
			return fmt.Errorf("open baseline directory")
		}
		defer root.Close()
		data, err := root.ReadFile(filepath.Base(before))
		if err != nil {
			return fmt.Errorf("read baseline")
		}
		var old struct {
			IDs []int64 `json:"job_ids"`
		}
		if err := json.Unmarshal(data, &old); err != nil {
			return fmt.Errorf("decode baseline")
		}
		if old.IDs == nil {
			return fmt.Errorf("baseline missing job_ids")
		}
		oldIDs = old.IDs
	}
	if oldIDs == nil {
		oldIDs = []int64{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, pc)
	if err != nil {
		return fmt.Errorf("connect")
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("begin read-only snapshot")
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var role, db string
	if err := tx.QueryRow(ctx, `SELECT current_user,current_database()`).Scan(&role, &db); err != nil {
		return err
	}
	if role != "naukri247_crawler" {
		return fmt.Errorf("expected limited crawler role")
	}
	out := map[string]any{"captured_at": time.Now().UTC().Format(time.RFC3339), "server": pc.Host, "database": db, "role": role, "read_only": true}
	query := func(name, sql string, args ...any) error {
		var raw []byte
		if err := tx.QueryRow(ctx, sql, args...).Scan(&raw); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		out[name] = json.RawMessage(raw)
		return nil
	}
	queries := []struct{ name, sql string }{
		{"schema_versions", `SELECT COALESCE(jsonb_agg(version ORDER BY version),'[]') FROM jobs.schema_migrations`},
		{"job_ids", `SELECT COALESCE(jsonb_agg(id ORDER BY id),'[]') FROM jobs.jobs`},
		{"counts", `SELECT jsonb_build_object('skills',(SELECT count(*) FROM jobs.skills),'skill_aliases',(SELECT count(*) FROM jobs.skill_aliases),'jobs',(SELECT count(*) FROM jobs.jobs),'sources',(SELECT count(*) FROM jobs.job_sources),'search_rows',(SELECT count(*) FROM jobs.job_search),'missing_search',(SELECT count(*) FROM jobs.jobs j LEFT JOIN jobs.job_search s ON s.job_id=j.id WHERE s.job_id IS NULL),'orphan_search',(SELECT count(*) FROM jobs.job_search s LEFT JOIN jobs.jobs j ON j.id=s.job_id WHERE j.id IS NULL),'jobs_without_sources',(SELECT count(*) FROM jobs.jobs j WHERE NOT EXISTS (SELECT 1 FROM jobs.job_sources s WHERE s.job_id=j.id)),'expired_fingerprints',(SELECT count(*) FROM jobs.expired_jobs))`},
		{"platforms", `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.platform),'[]') FROM (SELECT b.platform,count(DISTINCT b.id) AS boards,count(s.id) AS sources,count(DISTINCT s.job_id) AS jobs FROM jobs.boards b LEFT JOIN jobs.job_sources s ON s.board_id=b.id GROUP BY b.platform) t`},
		{"job_type_split", `SELECT jsonb_build_object('full_time',count(*) FILTER(WHERE job_type='full-time'),'internship',count(*) FILTER(WHERE job_type='internship'),'not_stated',count(*) FILTER(WHERE job_type IN ('unknown','')),'other',count(*) FILTER(WHERE job_type NOT IN ('full-time','internship','unknown',''))) FROM jobs.jobs`},
		{"crawler_activity", `SELECT COALESCE(jsonb_agg(to_jsonb(t)),'[]') FROM (SELECT pid,state,wait_event_type,wait_event,query_start,xact_start,pg_blocking_pids(pid) AS blocked_by,left(query,120) AS query_prefix FROM pg_stat_activity WHERE usename=current_user AND pid<>pg_backend_pid())t`},
		{"workable_city_coverage", `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.token),'[]') FROM (SELECT b.token,count(DISTINCT j.id) AS jobs,count(DISTINCT j.id) FILTER(WHERE cardinality(j.locations)>1) AS jobs_with_multiple_cities,COALESCE(max(cardinality(j.locations)),0) AS maximum_cities FROM jobs.boards b LEFT JOIN jobs.job_sources s ON s.board_id=b.id LEFT JOIN jobs.jobs j ON j.id=s.job_id WHERE b.platform='workable' GROUP BY b.token)t`},
		{"duplicate_groups", `SELECT jsonb_build_object('url',(SELECT count(*) FROM (SELECT j.company_id,s.apply_url_norm FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id WHERE s.apply_url_norm<>'' GROUP BY 1,2 HAVING count(DISTINCT s.job_id)>1)d),'requisition',(SELECT count(*) FROM (SELECT j.company_id,s.requisition_id FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id WHERE s.requisition_id<>'' GROUP BY 1,2 HAVING count(DISTINCT s.job_id)>1)d))`},
		{"freshness", `SELECT jsonb_build_object('jobs_with_complete_successful_source',count(*) FILTER(WHERE EXISTS(SELECT 1 FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id WHERE s.job_id=j.id AND s.missed_runs=0 AND b.last_status IN ('ok','not_modified'))),'jobs_without_complete_successful_source',count(*) FILTER(WHERE NOT EXISTS(SELECT 1 FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id WHERE s.job_id=j.id AND s.missed_runs=0 AND b.last_status IN ('ok','not_modified'))),'sources_missing_once',(SELECT count(*) FROM jobs.job_sources WHERE missed_runs=1)) FROM jobs.jobs j`},
		{"failed_boards", `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.platform,t.token,t.tenant),'[]') FROM (SELECT platform,token,tenant,site,wd,last_status,last_error,consecutive_failures FROM jobs.boards WHERE last_status NOT IN ('','ok','not_modified','truncated'))t`},
		{"truncated_boards", `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.platform,t.token,t.tenant),'[]') FROM (SELECT platform,token,tenant,site FROM jobs.boards WHERE last_status='truncated')t`},
	}
	for _, q := range queries {
		if err := query(q.name, q.sql); err != nil {
			return err
		}
	}
	var extraction bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM jobs.schema_migrations WHERE version='006')`).Scan(&extraction); err != nil {
		return err
	}
	if extraction {
		if err := query("extraction", `SELECT jsonb_build_object('details_nonempty',count(*) FILTER(WHERE details<>'{}'::jsonb),'seniority_known',count(*) FILTER(WHERE seniority<>''),'education_known',count(*) FILTER(WHERE education_level<>''),'office_days_known',count(*) FILTER(WHERE office_days IS NOT NULL),'experience_known',count(*) FILTER(WHERE experience_min IS NOT NULL OR experience_max IS NOT NULL),'apply_by_known',count(*) FILTER(WHERE apply_by IS NOT NULL)) FROM jobs.jobs`); err != nil {
			return err
		}
		if err := query("extraction_search_mismatches", `SELECT to_jsonb(count(*)) FROM jobs.jobs j JOIN jobs.job_search s ON s.job_id=j.id WHERE ROW(j.seniority,j.office_days,j.shift,j.education_level,j.min_cgpa,j.batch_years,j.notice_period_max_days,j.stipend_min,j.stipend_max,j.bond_months,j.via_agency,j.apply_by) IS DISTINCT FROM ROW(s.seniority,s.office_days,s.shift,s.education_level,s.min_cgpa,s.batch_years,s.notice_period_max_days,s.stipend_min,s.stipend_max,s.bond_months,s.via_agency,s.apply_by)`); err != nil {
			return err
		}
	}
	if err := query("new_board_attribution", `WITH wanted AS (SELECT * FROM jsonb_to_recordset($1::jsonb) AS x(platform text,token text,tenant text,site text)), nb AS (SELECT b.id FROM jobs.boards b JOIN wanted w USING(platform,token,tenant,site)), attributed AS (SELECT j.id,bool_or(s.board_id IN (SELECT id FROM nb)) AS has_new,bool_or(s.board_id NOT IN (SELECT id FROM nb)) AS has_existing FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id GROUP BY j.id) SELECT jsonb_build_object('matched_new_boards',(SELECT count(*) FROM nb),'jobs_with_new_board',count(*) FILTER(WHERE has_new),'jobs_exclusive_to_new_boards',count(*) FILTER(WHERE has_new AND NOT has_existing),'new_ids_with_new_board',count(*) FILTER(WHERE has_new AND NOT(id=ANY($2::bigint[]))),'new_ids_exclusive_to_new_boards',count(*) FILTER(WHERE has_new AND NOT has_existing AND NOT(id=ANY($2::bigint[]))),'jobs_shared_existing_new',count(*) FILTER(WHERE has_new AND has_existing),'baseline_jobs_surviving',count(*) FILTER(WHERE id=ANY($2::bigint[]))) FROM attributed`, string(payload), oldIDs); err != nil {
		return err
	}
	if err := query("new_boards", `WITH wanted AS (SELECT * FROM jsonb_to_recordset($1::jsonb) AS x(platform text,token text,tenant text,site text)) SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.platform,t.token,t.tenant),'[]') FROM (SELECT b.platform,b.token,b.tenant,b.site,b.last_status,count(DISTINCT s.job_id) AS jobs FROM jobs.boards b JOIN wanted w USING(platform,token,tenant,site) LEFT JOIN jobs.job_sources s ON s.board_id=b.id GROUP BY b.id)t`, string(payload)); err != nil {
		return err
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
