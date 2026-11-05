#!/usr/bin/env bash
# CI only: heartbeat alerting against fake API (loopback + tunnel), fake site and fake ntfy/Healthchecks.
set -Eeuo pipefail
# shellcheck source=ops/tests/common.sh
. "$(dirname "$0")/common.sh"

t=$(n247t_tmp heartbeat)
cfg=$t/config
install -d -m 700 "$cfg"
key=ci-gateway-$(n247t_rand)
topic=ci-topic-$(n247t_rand)
hcid=ci-hc-$(n247t_rand)

n247t_start api 18781 "$t/loopback.mode" "$t/loopback.log" --key "$key"
n247t_start api 18782 "$t/tunnel.mode" "$t/tunnel.log" --key "$key"
n247t_start site 18783 "$t/site.mode" "$t/site.log"
n247t_start sink 18784 "$t/sink.mode" "$t/sink.log"

cat > "$cfg/alerts.env" <<EOF
NAUKRI247_NTFY_URL=http://127.0.0.1:18784/$topic
NAUKRI247_HEARTBEAT_HC_URL="http://127.0.0.1:18784/ping/$hcid"
NAUKRI247_HEARTBEAT_LOCAL_URL=http://127.0.0.1:18781/api/health
NAUKRI247_HEARTBEAT_API_URL=http://127.0.0.1:18782/api/health
NAUKRI247_HEARTBEAT_SITE_URL=http://127.0.0.1:18783/
EOF
printf 'header = "X-Naukri247-Gateway: %s"\n' "$key" > "$cfg/health.curl"
chmod 600 "$cfg"/*

shim=$t/shim
n247t_shim "$shim" curl "$(command -v curl)" "$t/argv.log"

runs=0
hb() {
  runs=$((runs + 1))
  printf -- '--- run %s\n' "$runs" >> "$t/out.log"
  PATH="$shim:$PATH" NAUKRI247_OPS_CONFIG_DIR=$cfg NAUKRI247_HEARTBEAT_STATE_DIR=$t/state \
    "$n247t_root/ops/bin/naukri247-heartbeat" >> "$t/out.log" 2>&1 || n247t_fail "heartbeat exited non-zero on run $runs"
}
modes() { echo "$1" > "$t/loopback.mode"; echo "$2" > "$t/tunnel.mode"; echo "$3" > "$t/site.mode"; echo "$4" > "$t/sink.mode"; }
expect_count() {
  local got
  got=$(n247t_ntfy_count "$t/sink.log")
  [[ $got == "$1" ]] || { tail -n 30 "$t/out.log"; n247t_fail "$2: expected $1 ntfy pushes, got $got"; }
  n247t_ok "$2 ($got pushes total)"
}
last_has() { n247t_ntfy_last "$t/sink.log" "$1" | grep -qF -- "$2" || n247t_fail "last push $1 lacks '$2'"; }
last_lacks() { if n247t_ntfy_last "$t/sink.log" "$1" | grep -qF -- "$2"; then n247t_fail "last push $1 has '$2'"; fi; }

# 1. Healthy: no alert, Healthchecks pinged, key only to the API, never to the site.
modes ok ok ok ok
hb
expect_count 0 "healthy run sends nothing"
[[ $(jq -s '[.[] | select(.method == "GET" and .path == "/ping/'"$hcid"'")] | length' "$t/sink.log") == 1 ]] || n247t_fail "no Healthchecks ping"
n247t_ok "healthy run pinged Healthchecks"
jq -se 'all(.[]; .key_ok)' "$t/loopback.log" "$t/tunnel.log" >/dev/null || n247t_fail "API calls lacked the gateway key"
jq -se 'length > 0 and all(.[]; .gateway == false)' "$t/site.log" >/dev/null || n247t_fail "gateway key was sent to the site"
n247t_ok "gateway key sent to both API URLs and never to the site"

# 2. Tunnel fails: nothing after one failure, one alert after two, no repeats while it stays down.
modes ok bad ok ok
hb; expect_count 0 "one tunnel failure stays quiet"
hb; expect_count 1 "second tunnel failure alerts"
last_has title "naukri247 DOWN"; last_has body "api-tunnel"; last_has body "HTTP 502"; last_lacks body "api-loopback"
last_has priority urgent
hb; hb; expect_count 1 "still down: no alert spam"

# 3. The site also stops answering: its own alert only.
modes ok bad drop ok
hb; expect_count 1 "first site failure stays quiet"
hb; expect_count 2 "second site failure alerts"
last_has body "site"; last_has body "no response"; last_lacks body "api-tunnel"

# 4. Both recover: exactly one recovery message naming both.
modes ok ok ok ok
hb; expect_count 3 "recovery message"
last_has title "naukri247 recovered"; last_has body "api-tunnel"; last_has body "site"
hb; hb; expect_count 3 "no repeat recovery"

# 5. Database unreachable while ntfy is down: alert retried and delivered when ntfy is back.
modes dbdown ok ok down
hb; hb; expect_count 3 "alert not delivered while ntfy is down"
modes dbdown ok ok ok
hb; expect_count 4 "alert retried after ntfy returns"
last_has body "api-loopback"; last_has body "HTTP 503"
hb; expect_count 4 "no repeat after delivered alert"

# 6. Recovery while ntfy is down: recovery retried later.
modes ok ok ok down
hb; expect_count 4 "recovery not delivered while ntfy is down"
modes ok ok ok ok
hb; expect_count 5 "recovery retried after ntfy returns"
last_has title "naukri247 recovered"; last_has body "api-loopback"
hb; expect_count 5 "quiet after recovery"

# 7. Malformed health body and a wrong key both count as failures.
modes badbody ok ok ok
hb; hb; expect_count 6 "unexpected health body alerts"
last_has body "unexpected health body"
modes ok ok ok ok
hb; expect_count 7 "recovered from bad body"
printf 'header = "X-Naukri247-Gateway: wrong-%s"\n' "$(n247t_rand)" > "$cfg/health.curl"
hb; hb; expect_count 8 "wrong gateway key alerts"
last_has body "HTTP 403"; last_has body "api-loopback"; last_has body "api-tunnel"
printf 'header = "X-Naukri247-Gateway: %s"\n' "$key" > "$cfg/health.curl"
hb; expect_count 9 "recovered with the right key"

# 8. No secret in argv or output.
grep -q -- '--config' "$t/argv.log" || n247t_fail "argv log is empty"
n247t_no_secrets "heartbeat argv" "$t/argv.log" "$key" "$topic" "$hcid"
n247t_no_secrets "heartbeat output" "$t/out.log" "$key" "$topic" "$hcid"
jq -se 'all(.[] | select(.role == "site"); .gateway == false)' "$t/site.log" >/dev/null || n247t_fail "gateway key reached the site"
n247t_ok "heartbeat: $runs runs, all scenarios passed"
