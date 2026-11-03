#!/bin/bash
# Copy this repo to Mudit's server and build the crawler there.
# Everything stays inside ~/Crypto_Paper_2/naukri247/. Does not read or print secrets.
# Usage (from the repo root):
#   scripts/mudit_run.sh build
#   scripts/mudit_run.sh crawl -- --platform greenhouse --limit 2
#   scripts/mudit_run.sh classify -- status
#   scripts/mudit_run.sh burst -- --in "$HOME/Crypto_Paper_2/naukri247/out/prompts.jsonl" --out "$HOME/Crypto_Paper_2/naukri247/out/answers.jsonl" --summary "$HOME/Crypto_Paper_2/naukri247/out/burst.json" --model-version MODEL@p1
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
  classify)
    exec nice -n 19 "\$N247_HOME/bin/naukri247" classify "\$@"
    ;;
  burst)
    export HF_HOME="\$N247_HOME/hf"
    export HUGGINGFACE_HUB_CACHE="\$N247_HOME/hf/hub"
    export TRANSFORMERS_CACHE="\$N247_HOME/hf/transformers"
    export VLLM_CACHE_ROOT="\$N247_HOME/cache/vllm"
    export XDG_CACHE_HOME="\$N247_HOME/cache"
    export XDG_CONFIG_HOME="\$N247_HOME/xdg-config"
    export XDG_DATA_HOME="\$N247_HOME/xdg-data"
    export TMPDIR="\$N247_HOME/tmp"
    export TRITON_CACHE_DIR="\$N247_HOME/cache/triton"
    export TRITON_HOME="\$N247_HOME/cache/triton-home"
    export FLASHINFER_WORKSPACE_BASE="\$N247_HOME/cache"
    export TORCH_HOME="\$N247_HOME/cache/torch"
    export TORCHINDUCTOR_CACHE_DIR="\$N247_HOME/cache/torchinductor"
    export CUDA_CACHE_PATH="\$N247_HOME/cache/nv-compute"
    export CUDA_VISIBLE_DEVICES=0
    export HF_HUB_DISABLE_TELEMETRY=1
    export HF_HUB_DISABLE_XET=1
    exec nice -n 19 uv run --no-project --python "\$N247_HOME/venvs/gpu129/bin/python" "\$N247_HOME/app/crawler/gpu/burst.py" "\$@"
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
