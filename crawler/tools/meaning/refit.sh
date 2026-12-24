#!/usr/bin/env bash
# Fits the profile table again, for example after skills were added to the catalog.
# Runs on Mudit's server on GPU 0 only, after: source ~/Crypto_Paper_2/naukri247/env.sh
#   refit.sh [CATALOG] [TABLE] [PARITY]      defaults: the files of this checkout
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
api="$here/../../../api/src"
catalog="${1:-$api/main/resources/profile-catalog.json}"
table="${2:-$api/main/resources/meaning-table.json}"
parity="${3:-$api/test/resources/meaning-parity.json}"
: "${N247_HOME:?run: source ~/Crypto_Paper_2/naukri247/env.sh}"
free="$(nvidia-smi --id=0 --query-gpu=memory.free --format=csv,noheader,nounits)"
if (( free < 12000 )); then
  echo "GPU 0 has only ${free} MB free. Others need it, try again later." >&2
  exit 1
fi
OMP_NUM_THREADS=8 nice -n 19 taskset -c 0-7 timeout 1500 \
  "$N247_HOME/venvs/vllm-cu128/bin/python" -I -B "$here/fit_table.py" \
  --catalog "$catalog" --table "$table" --parity "$parity"
