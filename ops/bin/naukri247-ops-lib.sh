# shellcheck shell=bash
# Shared helpers for the naukri247 safety-net tools (SPEC BK-2, BK-4, BK-5). Sourced, never executed.
# Rules: no secret in argv or logs. Secret URLs (ntfy topic, Healthchecks) reach curl through
# `--config -` on stdin; the database password reaches libpq through a 0600 passfile in a private
# temporary directory. See docs/BACKUP.md.

n247_log() { printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*" >&2; }

# Configuration directory: an explicit override (CI), else systemd's LoadCredential directory, else /etc.
n247_config_dir() { printf '%s' "${NAUKRI247_OPS_CONFIG_DIR:-${CREDENTIALS_DIRECTORY:-/etc/naukri247}}"; }

# n247_env_get FILE KEY -> prints the value of the last KEY=value line. Plain systemd-style lines only:
# optional `export `, optional surrounding single or double quotes, no shell expansion. Returns 1 if absent.
n247_env_get() {
  local file=$1 key=$2 line value='' found=1
  [[ -r $file ]] || return 1
  [[ $key =~ ^[A-Z0-9_]+$ ]] || return 1
  local re="^[[:space:]]*(export[[:space:]]+)?${key}[[:space:]]*=(.*)$"
  while IFS= read -r line || [[ -n $line ]]; do
    line=${line%$'\r'}
    [[ $line =~ $re ]] || continue
    value=${BASH_REMATCH[2]}
    value="${value#"${value%%[![:space:]]*}"}"
    value="${value%"${value##*[![:space:]]}"}"
    if [[ ${#value} -ge 2 ]]; then
      if [[ ${value:0:1} == '"' && ${value: -1} == '"' ]] || [[ ${value:0:1} == "'" && ${value: -1} == "'" ]]; then
        value=${value:1:${#value}-2}
      fi
    fi
    found=0
  done < "$file"
  [[ $found -eq 0 ]] || return 1
  printf '%s' "$value"
}

# n247_setting FILE KEY DEFAULT -> value, or DEFAULT when the key is absent or empty.
n247_setting() {
  local v
  v=$(n247_env_get "$1" "$2") || v=''
  if [[ -z $v ]]; then v=$3; fi
  printf '%s' "$v"
}

# A URL that may be handed to curl through a config file: http(s), no quotes, backslashes or spaces.
n247_valid_url() { [[ $1 =~ ^https?://[^[:space:]\"\\]+$ ]]; }

# n247_curl_secret_url URL [curl args...] -- the URL is read from stdin config, never from argv.
n247_curl_secret_url() {
  local url=$1; shift
  n247_valid_url "$url" || return 2
  printf 'url = "%s"\n' "$url" | curl --config - --proto =http,https "$@"
}

# n247_ntfy URL TITLE PRIORITY MESSAGE -> 0 when the push was accepted. Never prints the URL.
n247_ntfy() {
  local url=$1 title=$2 priority=$3 message=$4
  if [[ -z $url ]]; then
    n247_log "WARNING: no NAUKRI247_NTFY_URL configured; alert not sent: $title"
    return 1
  fi
  if n247_curl_secret_url "$url" -fsS -m 15 --retry 2 --retry-delay 2 -o /dev/null \
      -H "Title: $title" -H "Priority: $priority" -H "Tags: naukri247" --data-binary "$message" 2>/dev/null; then
    return 0
  fi
  n247_log "WARNING: ntfy push failed: $title"
  return 1
}

# n247_hc_ping BASE_URL SUFFIX -> optional Healthchecks ping (SUFFIX: "", "/start", "/fail"). Never fatal.
n247_hc_ping() {
  local base=$1 suffix=$2
  [[ -n $base ]] || return 0
  if ! n247_curl_secret_url "${base%/}$suffix" -fsS -m 10 --retry 3 --retry-delay 2 -o /dev/null 2>/dev/null; then
    n247_log "WARNING: Healthchecks ping${suffix:+ $suffix} failed"
  fi
  return 0
}

# n247_pg_bin DIR NAME -> path of a PostgreSQL >= 18 client tool, or exits.
n247_pg_bin() {
  local dir=$1 name=$2 path version major
  path=$dir/$name
  [[ -x $path ]] || { n247_log "ERROR: $path not found; install postgresql-client-18 (PGDG), see docs/BACKUP.md"; return 1; }
  version=$("$path" --version)
  [[ $version =~ \)\ ([0-9]+) ]] || { n247_log "ERROR: cannot read the $name version"; return 1; }
  major=${BASH_REMATCH[1]}
  if (( major < 18 )); then
    n247_log "ERROR: $name is PostgreSQL $major; the server is 18, a PostgreSQL 18 client is required"
    return 1
  fi
  printf '%s' "$path"
}

# n247_backup_id NAME -> prints the YYYYMMDDTHHMMSSZ id of a backup object name and its kind (data|manifest).
n247_backup_id() {
  if [[ $1 =~ ^naukri247-app-([0-9]{8}T[0-9]{6}Z)\.(sql\.gz\.age|manifest\.json)$ ]]; then
    if [[ ${BASH_REMATCH[2]} == manifest.json ]]; then printf '%s manifest' "${BASH_REMATCH[1]}"
    else printf '%s data' "${BASH_REMATCH[1]}"; fi
    return 0
  fi
  return 1
}

# n247_id_epoch YYYYMMDDTHHMMSSZ -> seconds since the epoch.
n247_id_epoch() {
  [[ $1 =~ ^([0-9]{4})([0-9]{2})([0-9]{2})T([0-9]{2})([0-9]{2})([0-9]{2})Z$ ]] || return 1
  date -u -d "${BASH_REMATCH[1]}-${BASH_REMATCH[2]}-${BASH_REMATCH[3]} ${BASH_REMATCH[4]}:${BASH_REMATCH[5]}:${BASH_REMATCH[6]}" +%s
}

# n247_retention_keep DAILY WEEKLY TZ < ids -> ids to keep (newest first).
# Keeps: the newest backup overall; the newest backup of each of the DAILY most recent local days that
# have one; the newest backup of each of the WEEKLY most recent local Sundays that have one.
n247_retention_keep() {
  local daily=$1 weekly=$2 tz=$3 id epoch day dow keep first=1 nd=0 nw=0
  local -A seen_day=() seen_sunday=()
  local -a ids=()
  mapfile -t ids < <(sort -r -u)
  for id in "${ids[@]}"; do
    epoch=$(n247_id_epoch "$id") || continue
    read -r day dow < <(TZ=$tz date -d "@$epoch" '+%F %u')
    keep=0
    if (( first )); then keep=1; first=0; fi
    if [[ -z ${seen_day[$day]+x} ]] && (( nd < daily )); then
      seen_day[$day]=1; nd=$((nd + 1)); keep=1
    fi
    if [[ $dow == 7 && -z ${seen_sunday[$day]+x} ]] && (( nw < weekly )); then
      seen_sunday[$day]=1; nw=$((nw + 1)); keep=1
    fi
    if (( keep )); then printf '%s\n' "$id"; fi
  done
  return 0
}
