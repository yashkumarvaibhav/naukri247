#!/usr/bin/env bash
# CI only: 14 daily + 8 weekly (Sunday, IST) pruning on a local rclone remote with dated fake backups.
set -Eeuo pipefail
# shellcheck source=ops/tests/common.sh
. "$(dirname "$0")/common.sh"

t=$(n247t_tmp retention)
cfg=$t/config
archive=$t/archive
install -d -m 700 "$cfg" "$archive"
printf '[n247local]\ntype = local\n' > "$cfg/rclone.conf"

write_env() {
  cat > "$cfg/backup.env" <<EOF
NAUKRI247_BACKUP_REMOTE=n247local:$archive
NAUKRI247_BACKUP_KEEP_DAILY=$1
NAUKRI247_BACKUP_KEEP_WEEKLY=$2
NAUKRI247_BACKUP_TZ=Asia/Kolkata
EOF
}
fake() { # fake ID [data|manifest|both]
  local id=$1 kind=${2:-both}
  if [[ $kind != manifest ]]; then printf 'age-encryption.org/v1 fake %s\n' "$id" > "$archive/naukri247-app-$id.sql.gz.age"; fi
  if [[ $kind != data ]]; then printf '{"fake":"%s"}\n' "$id" > "$archive/naukri247-app-$id.manifest.json"; fi
}
at() { # at DAYS_AGO HH:MM:SS -> backup id at that UTC time
  date -u -d "$(date -u -d "today - $1 days" +%F) $2" +%Y%m%dT%H%M%SZ
}
populate() {
  rm -rf -- "${archive:?}"/*
  local d
  # 70 nightly runs at 21:00 UTC (02:30 IST the next local day), newest first from yesterday.
  for d in $(seq 1 70); do fake "$(at "$d" 21:00:00)"; done
  # Manual extra runs on the same local day (05:00 UTC = 10:30 IST, same IST date as the 21:00Z run before).
  for d in 2 5 12 40; do fake "$(at "$((d - 1))" 05:00:00)"; done
  fake "$(at 5 06:00:00)" data        # interrupted, old: removed
  fake "$(date -u -d "now - 1 hour" +%Y%m%dT%H%M%SZ)" data                    # interrupted, recent: kept
  fake "$(at 3 12:00:00)" manifest    # orphan manifest: kept
  echo unrelated > "$archive/README.txt"                                      # foreign object: untouched
}
check() { # check DAILY WEEKLY LABEL
  write_env "$1" "$2"
  local before expected got
  before=$(ls "$archive" | wc -l)
  expected=$(ls "$archive" | python3 -I "$n247t_root/ops/tests/retention_expected.py" "$1" "$2" Asia/Kolkata "$(date -u +%s)")
  NAUKRI247_OPS_CONFIG_DIR=$cfg "$n247t_root/ops/bin/naukri247-backup" --prune-only > "$t/prune.log" 2>&1 \
    || { cat "$t/prune.log"; n247t_fail "$3: prune exited non-zero"; }
  got=$(ls "$archive" | sort)
  if [[ $got != "$expected" ]]; then
    diff <(printf '%s\n' "$expected") <(printf '%s\n' "$got") | head -n 20
    n247t_fail "$3: remaining objects differ from the model"
  fi
  n247t_ok "$3: $before objects -> $(wc -l <<<"$got") remain, matching the model"
}

populate
check 14 8 "14 daily + 8 weekly"
complete=$(find "$archive" -name '*.manifest.json' | wc -l)
sundays=0
for f in "$archive"/naukri247-app-*.manifest.json; do
  id=$(basename "$f"); id=${id#naukri247-app-}; id=${id%.manifest.json}
  [[ -f $archive/naukri247-app-$id.sql.gz.age ]] || continue
  e=$(date -u -d "${id:0:4}-${id:4:2}-${id:6:2} ${id:9:2}:${id:11:2}:${id:13:2}" +%s)
  if [[ $(TZ=Asia/Kolkata date -d "@$e" +%u) == 7 ]]; then sundays=$((sundays + 1)); fi
done
[[ $sundays -ge 8 ]] || n247t_fail "expected at least 8 Sunday backups kept, got $sundays"
n247t_ok "kept $complete manifests including $sundays Sunday (IST) backups"
check 14 8 "second prune is a no-op"

populate
check 1 0 "minimum retention keeps the newest only"
newest=$(find "$archive" -name 'naukri247-app-*Z.sql.gz.age' -printf '%f\n' | sort | tail -n 1)
[[ -n $newest ]] || n247t_fail "newest backup was deleted"

write_env 0 8
if NAUKRI247_OPS_CONFIG_DIR=$cfg "$n247t_root/ops/bin/naukri247-backup" --prune-only > "$t/prune.log" 2>&1; then
  n247t_fail "KEEP_DAILY=0 was accepted"
fi
n247t_ok "KEEP_DAILY=0 refused"
n247t_ok "retention: all scenarios passed"
