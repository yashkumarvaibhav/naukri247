#!/usr/bin/env bash
# CI only: real backup -> restore drill round trip on the CI Postgres service (prepared by ops.yml with the
# repo's role SQL, migrations V001-V003 and ops/tests/synthetic-app-rows.sql). Ephemeral CI values only.
set -Eeuo pipefail
# shellcheck source=ops/tests/common.sh
. "$(dirname "$0")/common.sh"

pgbin=/usr/lib/postgresql/18/bin
api_password=ephemeral-ci-api-only
admin_password=ephemeral-ci-admin-only
marker=naukri247-ci-plaintext-marker

t=$(n247t_tmp roundtrip)
cfg=$t/config
archive=$t/archive
install -d -m 700 "$cfg" "$archive" "$t/tmp"
key=ci-gateway-$(n247t_rand)
topic=ci-topic-$(n247t_rand)
hcid=ci-hc-$(n247t_rand)
sha=$(printf '%040x' 7)

n247t_start api 18801 "$t/api.mode" "$t/api.log" --key "$key" --sha "$sha"
n247t_start sink 18802 "$t/sink.mode" "$t/sink.log"

age-keygen -o "$t/identity.txt" 2>/dev/null
age-keygen -o "$t/other-identity.txt" 2>/dev/null
cat > "$cfg/api.env" <<EOF
SPRING_PROFILES_ACTIVE=test
NAUKRI247_DATABASE_URL=jdbc:postgresql://127.0.0.1:5432/naukri247_test
NAUKRI247_DATABASE_USER=naukri247_api
NAUKRI247_DATABASE_PASSWORD="$api_password"
NAUKRI247_GATEWAY_KEY=$key
EOF
write_backup_env() { # DIR ARCHIVE
  cat > "$1/backup.env" <<EOF
NAUKRI247_BACKUP_REMOTE=n247local:$2
NAUKRI247_BACKUP_HC_URL=http://127.0.0.1:18802/ping/$hcid
NAUKRI247_BACKUP_SSLMODE=disable
NAUKRI247_BACKUP_HEALTH_URL=http://127.0.0.1:18801/api/health
NAUKRI247_PG_BINDIR=$t/pgshim
EOF
}
write_backup_env "$cfg" "$archive"
printf '[n247local]\ntype = local\n' > "$cfg/rclone.conf"
printf 'NAUKRI247_NTFY_URL=http://127.0.0.1:18802/%s\n' "$topic" > "$cfg/alerts.env"
printf 'header = "X-Naukri247-Gateway: %s"\n' "$key" > "$cfg/health.curl"
age-keygen -y "$t/identity.txt" > "$cfg/backup-recipients.txt"
chmod 600 "$cfg"/* "$t"/*identity.txt

# Shims record every argv the tools receive; awk is mawk, as on Ubuntu servers.
shim=$t/shim
argv=$t/argv.log
for tool in curl rclone age gzip; do n247t_shim "$shim" "$tool" "$(command -v "$tool")" "$argv"; done
n247t_shim "$shim" awk "$(command -v mawk)" "$argv"
for tool in pg_dump psql; do n247t_shim "$t/pgshim" "$tool" "$pgbin/$tool" "$argv"; done

api_q() { PGPASSWORD=$api_password "$pgbin/psql" -X -At -v ON_ERROR_STOP=1 -h 127.0.0.1 -U naukri247_api -d naukri247_test "$@"; }
admin_q() { PGPASSWORD=$admin_password "$pgbin/psql" -X -At -v ON_ERROR_STOP=1 -h 127.0.0.1 -U naukri247admin -d naukri247_test "$@"; }
counts_sql="SELECT format('SELECT %L, count(*) FROM ONLY %I.%I', n.nspname || '.' || c.relname, n.nspname, c.relname)
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'app' AND c.relkind = 'r' ORDER BY 1
\\gexec"
backup() { # backup CONFIG_DIR LOG
  PATH="$shim:$PATH" TMPDIR=$t/tmp NAUKRI247_OPS_CONFIG_DIR=$1 "$n247t_root/ops/bin/naukri247-backup" > "$2" 2>&1
}
drill() { # drill CONFIG_DIR LOG [args]
  local c=$1 log=$2
  shift 2
  PATH="$shim:$PATH" TMPDIR=$t/tmp NAUKRI247_OPS_CONFIG_DIR=$c PGHOST=127.0.0.1 PGPORT=5432 PGUSER=naukri247admin \
    PGPASSWORD=$admin_password PGDATABASE=naukri247_test PGSSLMODE=disable \
    "$n247t_root/ops/bin/naukri247-restore-drill" "$@" > "$log" 2>&1
}
no_scratch() {
  [[ $(admin_q -c "SELECT count(*) FROM pg_database WHERE datname LIKE 'naukri247_drill_%'") == 0 ]] || n247t_fail "$1: a scratch database was left behind"
}
objects() { find "$archive" -type f -name "naukri247-app-*$1" | wc -l; }

# 1. Backup as the API login.
backup "$cfg" "$t/backup1.log" || { tail -n 30 "$t/backup1.log"; n247t_fail "backup failed"; }
for table in usage_activity_days usage_observed_days usage_collection_beats usage_intake_gaps usage_recording_generation; do
  grep -F -q -- "--exclude-table-data=app.${table}" "$argv" || n247t_fail "dump did not exclude app.${table}"
done
[[ $(objects .sql.gz.age) == 1 && $(objects .manifest.json) == 1 ]] || n247t_fail "expected one data object and one manifest"
enc=$(find "$archive" -name '*.sql.gz.age')
manifest=$(find "$archive" -name '*.manifest.json')
[[ $(head -c 21 "$enc") == age-encryption.org/v1 ]] || n247t_fail "data object is not age-encrypted"
if grep -rqF "$marker" "$archive" "$t/tmp" || grep -rq 'COPY app' "$archive" "$t/tmp"; then n247t_fail "plaintext found on disk"; fi
[[ -z $(ls -A "$t/tmp") ]] || n247t_fail "temporary files left behind"
n247t_ok "encrypted object uploaded; no plaintext or temporary files on disk"

jq -e --arg s "$(sha256sum "$enc" | cut -d' ' -f1)" --argjson b "$(stat -c %s "$enc")" --arg r "$sha" \
  '.sha256 == $s and .bytes == $b and .release_sha == $r and .schema == "app" and .format == 1
   and (.pg_dump_version | test("PostgreSQL\\) 18"))' "$manifest" >/dev/null || { cat "$manifest"; n247t_fail "manifest fields"; }
api_q -F $'\t' <<<"$counts_sql" | sort > "$t/db-counts.tsv"
jq -r '.tables | to_entries[] | "\(.key)\t\(.value)"' "$manifest" | sort > "$t/manifest-counts.tsv"
diff "$t/db-counts.tsv" "$t/manifest-counts.tsv" || n247t_fail "manifest row counts differ from the database"
grep -qx $'app.users\t25' "$t/manifest-counts.tsv" && grep -qx $'app.sessions\t40' "$t/manifest-counts.tsv" \
  && grep -qx $'app.profiles\t10' "$t/manifest-counts.tsv" && grep -qx $'app.auth_flows\t0' "$t/manifest-counts.tsv" \
  || n247t_fail "unexpected synthetic counts"
n247t_ok "manifest: sha256, size, release SHA, PostgreSQL 18 client, $(wc -l < "$t/manifest-counts.tsv") table counts match"

# The dump holds app only: decrypt in a pipe (never to disk) and look.
users_tables=$(age -d -i "$t/identity.txt" "$enc" | gzip -dc | grep -c '^CREATE TABLE app\.users ' || true)
[[ $users_tables == 1 ]] || n247t_fail "dump lacks app.users"
jobs_refs=$(age -d -i "$t/identity.txt" "$enc" | gzip -dc | grep -cE '(^|[^a-z_])jobs\.' || true)
[[ $jobs_refs == 0 ]] || n247t_fail "dump mentions jobs objects"
n247t_ok "dump contains app only (no jobs objects)"

[[ $(n247t_ntfy_count "$t/sink.log") == 0 ]] || n247t_fail "a successful backup sent an alert"
jq -se --arg p "/ping/$hcid" '[.[] | select(.method == "GET") | .path] == [($p + "/start"), $p]' "$t/sink.log" >/dev/null \
  || n247t_fail "expected Healthchecks start + success pings"
jq -se 'length == 1 and .[0].key_ok' "$t/api.log" >/dev/null || n247t_fail "release SHA lookup did not use the gateway key"
n247t_ok "Healthchecks start/success pinged; no ntfy alert"

# 2. Restore drill (identity on stdin) passes and drops the scratch database.
drill "$cfg" "$t/drill1.log" --identity - < "$t/identity.txt" || { cat "$t/drill1.log"; n247t_fail "drill failed"; }
grep -q '^RESTORE DRILL PASS: ' "$t/drill1.log" || n247t_fail "drill did not print PASS"
no_scratch "drill pass"
n247t_ok "$(grep '^RESTORE DRILL PASS' "$t/drill1.log")"

# 3. Drill with the identity as a file and an explicit backup id.
id=$(basename "$manifest" .manifest.json); id=${id#naukri247-app-}
drill "$cfg" "$t/drill2.log" --identity "$t/identity.txt" --backup "$id" || { cat "$t/drill2.log"; n247t_fail "drill by id failed"; }
no_scratch "drill by id"
n247t_ok "drill by explicit id passed"

# 4. Wrong identity fails and cleans up.
if drill "$cfg" "$t/drill3.log" --identity "$t/other-identity.txt"; then n247t_fail "wrong identity passed"; fi
grep -q "RESTORE DRILL FAIL: step 'restore'" "$t/drill3.log" || { cat "$t/drill3.log"; n247t_fail "wrong identity: unexpected failure"; }
no_scratch "wrong identity"
n247t_ok "wrong identity fails at restore; scratch database dropped"

# 5. A damaged object fails the sha256 check before any database is created.
install -d -m 700 "$t/cfg-tamper" "$t/archive-tamper"
cp "$cfg"/* "$t/cfg-tamper/"; write_backup_env "$t/cfg-tamper" "$t/archive-tamper"
cp "$archive"/* "$t/archive-tamper/"
python3 -I -c 'import sys; p = sys.argv[1]; b = bytearray(open(p, "rb").read()); b[200] ^= 1; open(p, "wb").write(b)' \
  "$(find "$t/archive-tamper" -name '*.sql.gz.age')"
if drill "$t/cfg-tamper" "$t/drill4.log" --identity - < "$t/identity.txt"; then n247t_fail "tampered backup passed"; fi
grep -q 'sha256 differs' "$t/drill4.log" || { cat "$t/drill4.log"; n247t_fail "tamper: no sha256 error"; }
if grep -q 'created scratch' "$t/drill4.log"; then n247t_fail "tamper: database created before verification"; fi
no_scratch "tamper"
n247t_ok "damaged backup refused by sha256 before restore"

# 6. Manifest counts that do not match the restored data fail the drill.
rm -f "$t/archive-tamper"/*; cp "$archive"/* "$t/archive-tamper/"
m2=$(find "$t/archive-tamper" -name '*.manifest.json')
jq '.tables["app.users"] += 1' "$m2" > "$m2.new" && mv "$m2.new" "$m2"
if drill "$t/cfg-tamper" "$t/drill5.log" --identity - < "$t/identity.txt"; then n247t_fail "count mismatch passed"; fi
grep -q 'row counts differ' "$t/drill5.log" && grep -q 'app.users' "$t/drill5.log" || { cat "$t/drill5.log"; n247t_fail "count mismatch not reported"; }
no_scratch "count mismatch"
n247t_ok "row-count mismatch detected; scratch database dropped"

# 7. A failing backup (wrong password) alerts, pings /fail and leaves nothing behind.
install -d -m 700 "$t/cfg-bad"; cp "$cfg"/* "$t/cfg-bad/"
bad_password=wrong-$(n247t_rand)
sed -i "s|^NAUKRI247_DATABASE_PASSWORD=.*|NAUKRI247_DATABASE_PASSWORD=$bad_password|" "$t/cfg-bad/api.env"
if backup "$t/cfg-bad" "$t/backup-bad.log"; then n247t_fail "backup with a wrong password succeeded"; fi
[[ $(n247t_ntfy_count "$t/sink.log") == 1 ]] || n247t_fail "no failure alert"
n247t_ntfy_last "$t/sink.log" title | grep -qx 'naukri247 backup FAILED' || n247t_fail "alert title"
n247t_ntfy_last "$t/sink.log" body | grep -q "step 'dump'" || n247t_fail "alert does not name the step"
jq -se --arg p "/ping/$hcid/fail" 'any(.[]; .path == $p)' "$t/sink.log" >/dev/null || n247t_fail "no Healthchecks /fail ping"
[[ $(objects .sql.gz.age) == 1 && $(objects .manifest.json) == 1 ]] || n247t_fail "failed backup left objects"
[[ -z $(ls -A "$t/tmp") ]] || n247t_fail "failed backup left temporary files"
n247t_ok "failed backup: ntfy alert, Healthchecks /fail, no partial upload, no temp files"

# 8. A second backup the same day replaces the first under the daily rule; the drill uses the newest.
sleep 1
api_q -c "INSERT INTO app.security_log (event, created_at) VALUES ('ci-second-run', now())" >/dev/null
backup "$cfg" "$t/backup2.log" || { tail -n 30 "$t/backup2.log"; n247t_fail "second backup failed"; }
[[ $(objects .sql.gz.age) == 1 && $(objects .manifest.json) == 1 ]] || n247t_fail "same-day older backup not pruned"
[[ $(find "$archive" -name '*.manifest.json') != "$manifest" ]] || n247t_fail "the newest backup was pruned"
jq -e '.tables["app.security_log"] == 8' "$(find "$archive" -name '*.manifest.json')" >/dev/null || n247t_fail "second manifest counts"
drill "$cfg" "$t/drill6.log" --identity - < "$t/identity.txt" || { cat "$t/drill6.log"; n247t_fail "drill on second backup failed"; }
no_scratch "second drill"
n247t_ok "second backup kept, older same-day backup pruned, drill passed"

# 9. Activity, observation, heartbeats, intake gaps and the recording generation are omitted.
#     Consent, the collection-start marker and the synthetic intake witness remain.
#     Scenarios 1 and 2 already restored a dump from before these tables existed, with the exclude flags present.
api_q -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE app.usage_activity_consent (
    user_id bigint PRIMARY KEY REFERENCES app.users (id) ON DELETE CASCADE,
    opted_in_at timestamptz NOT NULL,
    generation bigint NOT NULL
);
CREATE TABLE app.usage_activity_days (
    user_id bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    activity_day date NOT NULL,
    PRIMARY KEY (user_id, activity_day)
);
CREATE TABLE app.usage_observed_days (activity_day date PRIMARY KEY);
CREATE TABLE app.usage_collection_beats (beat_at timestamptz PRIMARY KEY);
CREATE TABLE app.usage_intake_gaps (gap_at timestamptz PRIMARY KEY);
CREATE TABLE app.usage_recording_generation (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    generation bigint NOT NULL
);
CREATE TABLE app.usage_collection_start (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    started_at timestamptz NOT NULL
);
CREATE TABLE app.usage_intake_canary (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    user_id bigint NOT NULL UNIQUE REFERENCES app.users (id) ON DELETE CASCADE
);
INSERT INTO app.usage_activity_consent (user_id, opted_in_at, generation)
SELECT id, '2026-03-03 03:33:33+00', 1 FROM app.users ORDER BY id LIMIT 1;
INSERT INTO app.usage_activity_days (user_id, activity_day)
SELECT user_id, DATE '2026-12-07' FROM app.usage_activity_consent;
INSERT INTO app.usage_observed_days (activity_day) VALUES (DATE '2026-12-07');
INSERT INTO app.usage_collection_beats (beat_at) VALUES ('2026-12-07 18:40:00+00');
INSERT INTO app.usage_intake_gaps (gap_at) VALUES ('2026-12-07 12:00:00+00');
INSERT INTO app.usage_recording_generation (id, generation) VALUES (true, 7);
INSERT INTO app.usage_collection_start (id, started_at) VALUES (true, '2026-04-04 04:44:44+00');
INSERT INTO app.usage_intake_canary (id, user_id)
SELECT true, user_id FROM app.usage_activity_consent;
SQL
sleep 1
backup "$cfg" "$t/backup-usage.log" || { tail -n 30 "$t/backup-usage.log"; n247t_fail "usage backup failed"; }
usage_manifest=$(find "$archive" -name '*.manifest.json')
jq -e '.tables["app.usage_activity_consent"] == 1
  and .tables["app.usage_activity_days"] == 0
  and .tables["app.usage_observed_days"] == 0
  and .tables["app.usage_collection_beats"] == 0
  and .tables["app.usage_intake_gaps"] == 0
  and .tables["app.usage_recording_generation"] == 0
  and .tables["app.usage_collection_start"] == 1
  and .tables["app.usage_intake_canary"] == 1' "$usage_manifest" >/dev/null \
  || { cat "$usage_manifest"; n247t_fail "usage table counts"; }
usage_enc=$(find "$archive" -name '*.sql.gz.age')
age -d -i "$t/identity.txt" "$usage_enc" | gzip -dc | awk '
  /^CREATE TABLE app\.usage_activity_days / { days = 1 }
  /^CREATE TABLE app\.usage_observed_days / { observed = 1 }
  /^CREATE TABLE app\.usage_collection_beats / { beats = 1 }
  /^CREATE TABLE app\.usage_intake_gaps / { gaps = 1 }
  /^CREATE TABLE app\.usage_recording_generation / { generation = 1 }
  /^CREATE TABLE app\.usage_collection_start / { started = 1 }
  /^CREATE TABLE app\.usage_intake_canary / { canary = 1 }
  /^COPY app\.usage_activity_days / { day_copy = 1 }
  /^COPY app\.usage_observed_days / { observed_copy = 1 }
  /^COPY app\.usage_collection_beats / { beat_copy = 1 }
  /^COPY app\.usage_intake_gaps / { gap_copy = 1 }
  /^COPY app\.usage_recording_generation / { generation_copy = 1 }
  /^COPY app\.usage_activity_consent / { consent = 1 }
  /^COPY app\.usage_collection_start / { start_copy = 1 }
  /^COPY app\.usage_intake_canary / { canary_copy = 1 }
  consent && /2026-03-03 03:33:33/ { kept = 1 }
  start_copy && /2026-04-04 04:44:44/ { start_kept = 1 }
  END { exit !(days && observed && beats && gaps && generation && started && canary && consent && kept && start_copy && start_kept && canary_copy && !day_copy && !observed_copy && !beat_copy && !gap_copy && !generation_copy) }
' || n247t_fail "usage rows were copied or the empty tables were dropped"
drill "$cfg" "$t/drill-usage.log" --identity - < "$t/identity.txt" || { cat "$t/drill-usage.log"; n247t_fail "usage drill failed"; }
no_scratch "usage drill"
n247t_ok "Jobs activity data excluded; consent, start marker, canary and empty tables restore"

# 10. No secret in any argv or log.
grep -q '^pg_dump --schema=app' "$argv" && grep -q '^age --encrypt' "$argv" && grep -q '^rclone copyto' "$argv" || n247t_fail "argv log incomplete"
secrets=("$api_password" "$bad_password" "$admin_password" "$key" "$topic" "$hcid" "AGE-SECRET-KEY")
n247t_no_secrets "argv of every tool" "$argv" "${secrets[@]}"
for log in "$t"/backup*.log "$t"/drill*.log; do n247t_no_secrets "output" "$log" "${secrets[@]}"; done
n247t_ok "backup round trip: all scenarios passed"
