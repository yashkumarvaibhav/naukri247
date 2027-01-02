package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestPublishedJobFacts proves migration 011 publishes employer pay and a
// title suggestion only when the jobs row and details agree. The API role
// can read the typed columns and cannot read jobs.details.
func TestPublishedJobFacts(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN
		IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DROP SCHEMA IF EXISTS jobs CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var companyID int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO jobs.companies (name, domain, india_based) VALUES ('Acme', 'acme.example', true) RETURNING id`).Scan(&companyID); err != nil {
		t.Fatal(err)
	}
	desc, hash := gzipText("Role text.")
	insert := func(title string, expMin, expMax, salMin, salMax any, currency, period string, stipMin, stipMax any, details string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO jobs.jobs (
				company_id, title, locations, country_codes, work_mode, remote_scope, location_unknown,
				job_type, experience_min, experience_max, salary_min, salary_max, salary_currency, salary_period,
				stipend_min, stipend_max, posted_at, apply_url, description, description_hash, content_hash, domains, details)
			VALUES ($1,$2,'{}',ARRAY['IN'],'onsite','',false,'full-time',$3,$4,$5,$6,$7,$8,$9,$10,now(),'https://acme.example/apply',$11,$12,$12,ARRAY['software_it'],$13::jsonb)`,
			companyID, title, expMin, expMax, salMin, salMax, currency, period, stipMin, stipMax, desc, hash, details); err != nil {
			t.Fatal(err)
		}
	}
	insert("annual", nil, nil, 2400000, 3600000, "INR", "year", nil, nil,
		`{"salary_min":{"value":2400000,"source":"rules","confidence":"high"},"salary_max":{"value":3600000,"source":"rules","confidence":"high"},"pay_basis":{"value":"ctc","source":"rules","confidence":"high"}}`)
	insert("open min", nil, nil, 1800000, nil, "INR", "year", nil, nil,
		`{"salary_min":{"value":1800000,"source":"api","confidence":"medium"}}`)
	insert("open max", nil, nil, nil, 900000, "INR", "year", nil, nil,
		`{"salary_max":{"value":900000,"source":"rules","confidence":"high"}}`)
	insert("monthly salary", nil, nil, 80000, 80000, "INR", "month", nil, nil,
		`{"salary_min":{"value":80000,"source":"rules","confidence":"high"},"salary_max":{"value":80000,"source":"rules","confidence":"high"}}`)
	insert("no unit", nil, nil, 9990001, 9990002, "", "", nil, nil, `{}`)
	insert("foreign currency column", nil, nil, 100000, 120000, "USD", "year", nil, nil,
		`{"salary_min":{"value":100000,"source":"rules","confidence":"high"},"salary_max":{"value":120000,"source":"rules","confidence":"high"}}`)
	insert("disagreement", nil, nil, 100000, 200000, "INR", "year", nil, nil,
		`{"salary_min":{"value":100000,"source":"rules","confidence":"high"},"salary_max":{"value":100000,"source":"rules","confidence":"high"}}`)
	insert("low confidence", nil, nil, 100000, 200000, "INR", "year", nil, nil,
		`{"salary_min":{"value":100000,"source":"rules","confidence":"low"},"salary_max":{"value":200000,"source":"rules","confidence":"low"}}`)
	insert("title sourced pay", nil, nil, 5000000, 5000000, "INR", "year", nil, nil,
		`{"salary_min":{"value":5000000,"source":"title","confidence":"high"},"salary_max":{"value":5000000,"source":"title","confidence":"high"}}`)
	insert("inverted", nil, nil, 8, 3, "INR", "year", nil, nil,
		`{"salary_min":{"value":8,"source":"rules","confidence":"high"},"salary_max":{"value":3,"source":"rules","confidence":"high"}}`)
	insert("stipend", nil, nil, nil, nil, "", "", 20000, 25000,
		`{"stipend_min":{"value":20000,"source":"rules","confidence":"high"},"stipend_max":{"value":25000,"source":"rules","confidence":"high"}}`)
	insert("stipend without archive", nil, nil, nil, nil, "", "", 25000, 25000, `{}`)
	insert("foreign", nil, nil, nil, nil, "", "", nil, nil,
		`{"foreign_pay_range":{"value":"USD 100000-120000","source":"rules","confidence":"high"}}`)
	insert("foreign junk", nil, nil, nil, nil, "", "", nil, nil,
		`{"foreign_pay_range":{"value":"see title","source":"rules","confidence":"high"}}`)
	insert("foreign inverted", nil, nil, nil, nil, "", "", nil, nil,
		`{"foreign_pay_range":{"value":"USD 10000-9999","source":"rules","confidence":"high"}}`)
	insert("malformed opposite bound", nil, nil, 1800000, nil, "INR", "year", 25000, nil,
		`{"salary_min":{"value":1800000,"source":"api","confidence":"medium"},"salary_max":{},"stipend_min":{"value":25000,"source":"rules","confidence":"high"},"stipend_max":"abc"}`)
	insert("senior title only", nil, nil, nil, nil, "", "", nil, nil, `{}`)
	insert("suggestion", nil, nil, nil, nil, "", "", nil, nil,
		`{"suggested_experience":{"min_years":5,"max_years":7,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"}}`)
	insert("legacy years", 0, 1, nil, nil, "", "", nil, nil,
		`{"suggested_experience":{"min_years":5,"max_years":7,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"}}`)
	insert("archived years", nil, nil, nil, nil, "", "", nil, nil,
		`{"exp_min":{"value":4,"source":"rules","confidence":"high"},"suggested_experience":{"min_years":5,"max_years":7,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"}}`)
	insert("wrong label", nil, nil, nil, nil, "", "", nil, nil,
		`{"suggested_experience":{"min_years":5,"max_years":7,"label":"suggested","source":"title","confidence":"medium"}}`)
	insert("both pay", 4, 7, 2400000, 3600000, "INR", "year", 25000, 25000,
		`{"salary_min":{"value":2400000,"source":"rules","confidence":"high"},"salary_max":{"value":3600000,"source":"rules","confidence":"high"},"stipend_min":{"value":25000,"source":"api","confidence":"high"},"stipend_max":{"value":25000,"source":"api","confidence":"high"},"foreign_pay_range":{"value":"EUR 40000-50000","source":"rules","confidence":"medium"},"suggested_experience":{"min_years":5,"max_years":7,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"}}`)

	confirmFixtureJobs(t, s, companyID)

	var canReadFacts bool
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.published_jobs_facts', 'SELECT')`).Scan(&canReadFacts); err != nil || canReadFacts {
		t.Fatalf("backing facts view should stay private: access=%t, error=%v", canReadFacts, err)
	}

	var columns []string
	rows, err := s.pool.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema='jobs' AND table_name='published_jobs' ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	rows.Close()
	wantColumns := []string{
		"id", "title", "company", "domains", "locations", "experience_min", "experience_max",
		"job_type", "posted_at", "listed_at", "apply_url", "description",
		"pay_min", "pay_max", "pay_unit", "pay_basis", "stipend_min", "stipend_max", "stipend_unit",
		"foreign_pay", "suggested_min", "suggested_max", "suggested_label",
		"employer_numeric_experience", "experience_months_min", "experience_months_max",
		"published_work_mode", "work_mode_from_description",
		"fresher_friendly", "fresher_reason", "last_checked_at", "fresher_tier", "resolved_tech", "place_line",
	}
	if len(columns) != len(wantColumns) {
		t.Fatalf("columns %v", columns)
	}
	for i := range wantColumns {
		if columns[i] != wantColumns[i] {
			t.Fatalf("column %d = %s, want %s", i, columns[i], wantColumns[i])
		}
	}

	checks := []struct {
		title             string
		expMin, expMax    *int
		payMin, payMax    *int
		unit, basis       string
		stipMin, stipMax  *int
		stipUnit, foreign string
		sugMin, sugMax    *int
		label             string
	}{
		{title: "annual", payMin: n(2400000), payMax: n(3600000), unit: "INR/year", basis: "ctc"},
		{title: "open min", payMin: n(1800000), unit: "INR/year"},
		{title: "open max", payMax: n(900000), unit: "INR/year"},
		{title: "monthly salary", payMin: n(80000), payMax: n(80000), unit: "INR/month"},
		{title: "no unit"},
		{title: "foreign currency column"},
		{title: "disagreement"},
		{title: "low confidence"},
		{title: "title sourced pay"},
		{title: "inverted"},
		{title: "stipend", stipMin: n(20000), stipMax: n(25000), stipUnit: "INR/month"},
		{title: "stipend without archive"},
		{title: "foreign", foreign: "USD 100000-120000"},
		{title: "foreign junk"},
		{title: "foreign inverted"},
		{title: "malformed opposite bound"},
		{title: "senior title only"},
		{title: "suggestion", sugMin: n(5), sugMax: n(7), label: "Naukri24x7 suggested"},
		{title: "legacy years", expMin: n(0), expMax: n(1)},
		{title: "archived years"},
		{title: "wrong label"},
		{title: "both pay", expMin: n(4), expMax: n(7), payMin: n(2400000), payMax: n(3600000), unit: "INR/year", stipMin: n(25000), stipMax: n(25000), stipUnit: "INR/month", foreign: "EUR 40000-50000"},
	}
	for _, tc := range checks {
		got := readFact(t, ctx, s, tc.title)
		if !samePtr(got.expMin, tc.expMin) || !samePtr(got.expMax, tc.expMax) ||
			!samePtr(got.payMin, tc.payMin) || !samePtr(got.payMax, tc.payMax) || got.unit != tc.unit || got.basis != tc.basis ||
			!samePtr(got.stipMin, tc.stipMin) || !samePtr(got.stipMax, tc.stipMax) || got.stipUnit != tc.stipUnit || got.foreign != tc.foreign ||
			!samePtr(got.sugMin, tc.sugMin) || !samePtr(got.sugMax, tc.sugMax) || got.label != tc.label {
			t.Fatalf("%s: got exp %v %v pay %v %v %q %q stipend %v %v %q foreign %q suggested %v %v %q",
				tc.title, got.expMin, got.expMax, got.payMin, got.payMax, got.unit, got.basis, got.stipMin, got.stipMax, got.stipUnit, got.foreign, got.sugMin, got.sugMax, got.label)
		}
	}

	for _, tc := range []struct {
		title, reason, tier string
		years, months       any
	}{
		{"Intern", "internship", "fresher", nil, nil},
		{"Apprentice", "apprenticeship", "fresher", nil, nil},
		{"No experience", "no_experience_required", "fresher", nil, nil},
		{"Welcome", "freshers_can_apply", "fresher", nil, nil},
		{"Graduate", "graduate_eligibility", "fresher", nil, nil},
		{"Entry", "entry_level_eligibility", "fresher", nil, nil},
		{"Batch", "eligible_batch", "fresher", nil, nil},
		{"Graduate Engineer", "early_career_title", "fresher", nil, nil},
		{"Entry-level Analyst", "early_career_title", "fresher", nil, nil},
		{"Junior Developer", "early_career_title", "early_career", nil, nil},
		{"Jr. Analyst", "early_career_title", "early_career", nil, nil},
		{"Zero", "low_experience_minimum", "fresher", 0, nil},
		{"One month", "low_experience_minimum", "early_career", 0, 1},
		{"Thirteen months", "low_experience_minimum", "", 1, 13},
		{"Six months", "low_experience_minimum", "early_career", 0, 6},
		{"One year", "low_experience_minimum", "early_career", 1, nil},
		{"Unsupported", "unknown", "", nil, nil},
	} {
		insert(tc.title, tc.years, nil, nil, nil, "", "", nil, nil, "{}")
		if _, err := s.pool.Exec(ctx, `
			UPDATE jobs.jobs SET fresher_friendly = true, details = jsonb_build_object(
				'fresher_friendly_reason', jsonb_build_object('value', $2::text),
				'exp_months_min', jsonb_build_object('value', $3::int, 'source', 'rules', 'confidence', 'high'))
			WHERE title = $1`, tc.title, tc.reason, tc.months); err != nil {
			t.Fatal(err)
		}
		var tier string
		if err := s.pool.QueryRow(ctx, `
			SELECT coalesce(fresher_tier, '') FROM jobs.published_matching_jobs WHERE title = $1`,
			tc.title).Scan(&tier); err != nil || tier != tc.tier {
			t.Fatalf("%s: tier %q, want %q, err %v", tc.title, tier, tc.tier, err)
		}
	}

	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs
		SET fresher_friendly = title <> 'foreign',
		    details = details || jsonb_build_object('fresher_friendly_reason',
		        jsonb_build_object('value', CASE WHEN title = 'foreign junk' THEN 'private archive text' ELSE 'internship' END))
		WHERE title IN ('annual', 'foreign', 'foreign junk')
	`); err != nil {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var pay *int
	var unit *string
	if err := tx.QueryRow(ctx, `SELECT pay_min, pay_unit FROM jobs.published_jobs WHERE title = 'annual'`).Scan(&pay, &unit); err != nil {
		t.Fatal(err)
	}
	if pay == nil || *pay != 2400000 || unit == nil || *unit != "INR/year" {
		t.Fatalf("api role pay %v %v", pay, unit)
	}
	for _, tc := range []struct {
		title    string
		eligible bool
		reason   string
	}{
		{"annual", true, "internship"},
		{"foreign", false, ""},
		{"foreign junk", true, ""},
		{"open min", false, ""},
	} {
		var eligible bool
		var reason string
		if err := tx.QueryRow(ctx, `
			SELECT fresher_friendly, coalesce(fresher_reason, '')
			FROM jobs.published_jobs WHERE title = $1`, tc.title).Scan(&eligible, &reason); err != nil {
			t.Fatal(err)
		}
		if eligible != tc.eligible || reason != tc.reason {
			t.Fatalf("%s: fresher flag %t and reason %q, want %t and %q", tc.title, eligible, reason, tc.eligible, tc.reason)
		}
	}
	if _, err := tx.Exec(ctx, `SELECT details FROM jobs.published_jobs`); err == nil {
		t.Fatal("details column is visible on the view")
	} else {
		var missing *pgconn.PgError
		if !errors.As(err, &missing) || missing.Code != "42703" {
			t.Fatalf("published_jobs details: want undefined column, got %v", err)
		}
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	denied, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = denied.Rollback(ctx) }()
	if _, err := denied.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	_, err = denied.Exec(ctx, `SELECT details FROM jobs.jobs`)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "42501" {
		t.Fatalf("jobs.jobs details: want permission denied, got %v", err)
	}
	if err := denied.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Fatal(err)
	}
}

func n(v int) *int { return &v }

func samePtr(got, want *int) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return *got == *want
}

type factRow struct {
	expMin, expMax, payMin, payMax, stipMin, stipMax, sugMin, sugMax *int
	unit, basis, stipUnit, foreign, label                            string
}

func readFact(t *testing.T, ctx context.Context, s *Store, title string) factRow {
	t.Helper()
	var row factRow
	var expMin, expMax, payMin, payMax, stipMin, stipMax, sugMin, sugMax *int
	var unit, basis, stipUnit, foreign, label *string
	err := s.pool.QueryRow(ctx, `
		SELECT experience_min, experience_max, pay_min, pay_max, pay_unit, pay_basis,
		       stipend_min, stipend_max, stipend_unit, foreign_pay, suggested_min, suggested_max, suggested_label
		FROM jobs.published_jobs WHERE title = $1`, title).Scan(
		&expMin, &expMax, &payMin, &payMax, &unit, &basis, &stipMin, &stipMax, &stipUnit, &foreign, &sugMin, &sugMax, &label)
	if err != nil {
		t.Fatal(err)
	}
	row.expMin, row.expMax = expMin, expMax
	row.payMin, row.payMax = payMin, payMax
	row.stipMin, row.stipMax = stipMin, stipMax
	row.sugMin, row.sugMax = sugMin, sugMax
	if unit != nil {
		row.unit = *unit
	}
	if basis != nil {
		row.basis = *basis
	}
	if stipUnit != nil {
		row.stipUnit = *stipUnit
	}
	if foreign != nil {
		row.foreign = *foreign
	}
	if label != nil {
		row.label = *label
	}
	return row
}
