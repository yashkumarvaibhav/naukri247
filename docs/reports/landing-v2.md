# Landing v2 — D-173
## Progress
- Done — inherited U-1 through a255c1c. Replaced the fixed marquee total with two identical ordered copies of a nonempty list of distinct, nonblank names.
- Left — verify connected run, implement U-3 through U-6, review gallery and record coverage.
- Runs — web 48966709837 passed, API 48966709790 failed on the variable system count.
- Assumptions — aggregate system names are unique.
- 446b532 — web 48968086678 passed. API 48968086746 passed the marquee but polish counted hidden scene widths. Check clipping and viewport bounds on hero/product and retain scrollWidth checks on their copy, document and remaining sections.
- 45e7219 — web 48969330655 and API 48969330668 passed.
- Account implementation — split wall, aggregate-only count, responsive forms, progress, feedback, display-only strength and existing recovery gating. Profile cards use the existing prompt acknowledgement and editor, with a fragment targeting the upload label. The user still chooses the file in Profile. Factor keeps the combined recovery/authenticator input. No new validation.
