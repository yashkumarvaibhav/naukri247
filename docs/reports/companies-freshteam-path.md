# Freshteam reader repair

## Progress

Base origin/main 19e716f4ca32930b8869d5cfa1056cc72befc8b3.
Tests 356e63fbc21a7c771268381d6dc72f7c0411b603 failed in Actions
[53131353055, crawler / other, 164528362751](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53131353055/job/164528362751).
TestFreshteamCard28 and TestFreshteamPartialPages returned zero with
"invalid careers portal: malformed Freshteam job card". TestFreshteamNoUsableCards
got nil error for an empty list with no-jobs-found. Fix ready for CI.
