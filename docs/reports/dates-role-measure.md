# MA-13 role timing across publication views

## Progress

Diagnostic ready on `task/dates-role-measure` from `efc3a4959d4f79a219da68d8b32192945d129a96`.
No product change. Decision pending the same-run comparison.

[API 52704888975, core 163112857999](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888975/job/163112857999)
at `c2aa406e8acae45a896b60f6f2da2f9a8bf1d527` failed MA-13. Off times were
497, 496, 525, 488, 475, 485 ms. On times were 516, 529, 529, 568, 529, 505 ms.
The gate saw 505 − 475 = 30 ms against 25 × 1.186692401016926 = 29.66731002542315 ms.

The diagnostic compares the median within-round extra cost (on minus off)
under each view. Subtract old from new. Require more than 5 ms and a 95%
interval excluding zero before changing 048. Also report the difference of
page medians. Keep the gate's difference of minima separate.
