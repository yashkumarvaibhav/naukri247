#!/bin/bash
# Copy this repo to Mudit's server and build the crawler there.
# Everything stays inside ~/Crypto_Paper_2/naukri247/. Does not read or print secrets.
# Usage (from the repo root):
#   scripts/mudit_run.sh build
#   scripts/mudit_run.sh crawl -- --platform greenhouse --limit 2
#   scripts/mudit_run.sh verify -- --keep /tmp/kept.csv
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
REMOTE=${MUDIT_HOST:-collegeVM-Mudit}
DEST='~/Crypto_Paper_2/naukri247/app/'
cmd=${1:-build}
shift || true

rsync -az --delete \
  --exclude .git \
  --exclude '.env*' \
  --exclude out \
  --exclude logs \
  --exclude crawler/bin \
  "$ROOT/" "${REMOTE}:${DEST}"

args_q=$(printf '%q ' "$cmd" "$@")
ssh "$REMOTE" "bash -s" <<EOF
set -euo pipefail
source "\$HOME/Crypto_Paper_2/naukri247/env.sh"
cd "\$N247_HOME/app/crawler"
go build -o "\$N247_HOME/bin/naukri247" ./cmd/naukri247
export NAUKRI247_ENV_FILE="\$N247_HOME/config/crawler.env"
set -- ${args_q}
cmd=\$1
shift
case "\$cmd" in
  build)
    echo "built \$N247_HOME/bin/naukri247"
    ;;
  crawl|migrate|stats|reclassify)
    exec nice -n 19 "\$N247_HOME/bin/naukri247" "\$cmd" "\$@"
    ;;
  verify)
    exec nice -n 19 "\$N247_HOME/bin/naukri247" seeds verify "\$@"
    ;;
  *)
    echo "unknown command: \$cmd" >&2
    exit 2
    ;;
esac
EOF
