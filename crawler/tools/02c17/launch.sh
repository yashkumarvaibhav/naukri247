#!/bin/bash
# Run on Mudit's server, inside the task directory, after env.sh is available.
# Does not crawl from any other directory and does not edit the production seed.
set -euo pipefail
source "$HOME/Crypto_Paper_2/naukri247/env.sh"
TASK="$N247_HOME/app/02c-17-parallel-board-verification"
cd "$TASK/src/crawler"
go build -o "$TASK/bin/naukri247-02c-17" ./cmd/naukri247
PY="$N247_HOME/python/cpython-3.12.13-linux-x86_64-gnu/bin/python3.12"
if [ ! -x "$PY" ]; then
  echo "task python 3.12 is missing" >&2
  exit 1
fi
exec nice -n 19 taskset -c 0,1 "$PY" "$TASK/src/crawler/tools/02c17/runner.py" \
  --root "$TASK/run" \
  --manifest "$TASK/inputs/02c-17-manifest.csv" \
  --seed "$TASK/inputs/02c-17-live-seed.csv" \
  --hashes "$TASK/inputs/02c-17-inputs.sha256" \
  --binary "$TASK/bin/naukri247-02c-17" \
  --lock "$N247_HOME/run/crawl.lock" \
  --workdir "$TASK" \
  --env-file "$N247_HOME/config/crawler.env" \
  --apply-host-limits \
  --source-sha "${SOURCE_SHA:-}"
