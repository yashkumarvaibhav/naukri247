# shellcheck shell=bash
# CI-only helpers for the ops tests (sourced). Never run on the laptop or the VM.

export LC_ALL=C
n247t_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
n247t_pids=()

n247t_cleanup() {
  local pid
  for pid in "${n247t_pids[@]}"; do kill "$pid" 2>/dev/null || true; done
}
trap n247t_cleanup EXIT

n247t_fail() { printf 'TEST FAILED: %s\n' "$*" >&2; exit 1; }
n247t_ok() { printf 'ok - %s\n' "$*"; }
n247t_rand() { od -An -N8 -tx1 /dev/urandom | tr -d ' \n'; }

# n247t_tmp NAME -> fresh private directory under RUNNER_TEMP (or TMPDIR).
n247t_tmp() {
  local d=${RUNNER_TEMP:-${TMPDIR:-/tmp}}/n247t-$1
  rm -rf -- "$d"
  mkdir -p -m 700 "$d"
  printf '%s' "$d"
}

# n247t_start ROLE PORT MODEFILE LOG [extra args] -> starts a fake endpoint and waits for it.
n247t_start() {
  local role=$1 port=$2 modefile=$3 log=$4 i
  shift 4
  : > "$log"
  python3 -I "$n247t_root/ops/tests/fake_endpoints.py" --role "$role" --port "$port" \
    --mode-file "$modefile" --log "$log" "$@" &
  n247t_pids+=("$!")
  for i in $(seq 1 50); do
    if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then : > "$log"; return 0; fi
    sleep 0.1
  done
  n247t_fail "fake $role on port $port did not start"
}

# n247t_shim DIR NAME REAL LOG -> a wrapper that appends its full argv to LOG, then execs REAL.
n247t_shim() {
  local dir=$1 name=$2 real=$3 log=$4
  mkdir -p "$dir"
  cat > "$dir/$name" <<EOF
#!/bin/sh
{ printf '%s' '$name'; for a in "\$@"; do printf ' %s' "\$a"; done; printf '\n'; } >> '$log'
exec '$real' "\$@"
EOF
  chmod 755 "$dir/$name"
}

# n247t_no_secrets LABEL FILE SECRET... -> fails if any secret value occurs in FILE.
n247t_no_secrets() {
  local label=$1 file=$2 s
  shift 2
  [[ -f $file ]] || n247t_fail "$label: $file missing"
  for s in "$@"; do
    if grep -qF -- "$s" "$file"; then n247t_fail "$label: a secret value appears in $(basename "$file")"; fi
  done
  n247t_ok "$label: no secret values in $(basename "$file")"
}

# n247t_ntfy_count LOG -> number of accepted ntfy pushes (POST).
n247t_ntfy_count() { jq -s '[.[] | select(.method == "POST" and .accepted)] | length' "$1"; }
n247t_ntfy_last() { jq -rs "[.[] | select(.method == \"POST\" and .accepted)] | last | .$2" "$1"; }
