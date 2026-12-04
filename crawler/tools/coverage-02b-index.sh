#!/usr/bin/env bash
set -euo pipefail
mkdir -p run02b/index
cd run02b/index
UA='naukri247-bot/02b-lite (+https://naukri247.tech/bot)'
fetch() {
    local dest=$1 url=$2 status
    shift 2
    [[ -f $dest || -f $dest.missing ]] && return
    sleep 5
    status=$(curl --noproxy '*' -sS --max-time 100 -A "$UA" -w '%{http_code}' -D headers.tmp -o page.tmp -G "$url" "$@") || status=000
    printf '%s %s %s\n' "$(TZ=Asia/Kolkata date -Is)" "$dest" "$status"
    case "$status" in
        200) mv page.tmp "$dest" ;;
        404) touch "$dest.missing" ;;
        403|429|503)
            awk 'tolower($1) == "retry-after:" { print }' headers.tmp
            rm -f page.tmp headers.tmp
            return 3 ;;
        000|500|502|504) rm -f page.tmp headers.tmp; return 4 ;;
        *) rm -f page.tmp headers.tmp; return 3 ;;
    esac
    rm -f page.tmp headers.tmp
}
fetch collinfo.json https://index.commoncrawl.org/collinfo.json
mapfile -t crawls < <(sed -n 's/.*"id": "\(CC-MAIN-[0-9-]*\)".*/\1/p' collinfo.json | head -2)
[[ ${#crawls[@]} == 2 ]]
while IFS='|' read -r label pattern; do
    for crawl in "${crawls[@]}"; do
        base="https://index.commoncrawl.org/$crawl-index"
        path="$crawl.$label.s1"
        rc=0
        fetch "$path.pages" "$base" --data-urlencode "url=$pattern" --data-urlencode 'showNumPages=true' --data-urlencode 'pageSize=1' || rc=$?
        if [[ $rc == 3 ]]; then exit "$rc"; fi
        [[ -f $path.pages ]] || continue
        pages=$(sed -nE 's/.*"pages"[ ]*:[ ]*([0-9]+).*/\1/p' "$path.pages")
        [[ $pages =~ ^[0-9]+$ ]]
        printf 'pages %s %s\n' "$path" "$pages"
        for ((i=0;i<pages;i++)); do
            rc=0
            fetch "$path.$i.cdx" "$base" --data-urlencode "url=$pattern" \
                --data-urlencode "page=$i" --data-urlencode 'pageSize=1' --data-urlencode 'output=json' \
                --data-urlencode 'fl=url,status' --data-urlencode 'filter=status:200' || rc=$?
            if [[ $rc == 3 ]]; then exit "$rc"; fi
        done
    done
done <<'PATTERNS'
keka|*.keka.com
zohorecruit-in|*.zohorecruit.in
zohorecruit-com|*.zohorecruit.com
ashby|jobs.ashbyhq.com/*
lever|jobs.lever.co/*
smartrecruiters|careers.smartrecruiters.com/*
smartrecruiters-jobs|jobs.smartrecruiters.com/*
workable|apply.workable.com/*
greenhouse-new|job-boards.greenhouse.io/*
greenhouse-old|boards.greenhouse.io/*
workday|*.myworkdayjobs.com
darwinbox-in|*.darwinbox.in
darwinbox-com|*.darwinbox.com
freshteam|*.freshteam.com
successfactors-com|*.successfactors.com
successfactors-eu|*.successfactors.eu
icims|*.icims.com
oraclecloud|*.fa.oraclecloud.com
bamboohr|*.bamboohr.com
recruitee|*.recruitee.com
teamtailor|*.teamtailor.com
PATTERNS
