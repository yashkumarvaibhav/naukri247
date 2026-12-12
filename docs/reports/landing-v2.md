# Landing v2 — D-173
## Progress
- Done — inherited U-1 through a255c1c. Replaced the fixed marquee total with two identical ordered copies of a nonempty list of distinct, nonblank names.
- Left — verify connected run, implement U-3 through U-6, review gallery and record coverage.
- Runs — web 48966709837 passed, API 48966709790 failed on the variable system count.
- Assumptions — aggregate system names are unique.
- 446b532 — web 48968086678 passed. API 48968086746 passed the marquee but polish counted hidden scene widths. Check clipping and viewport bounds on hero/product and retain scrollWidth checks on their copy, document and remaining sections.
- 45e7219 — web 48969330655 and API 48969330668 passed.
- 769cc1b — web 48971209696 found account client copy on Privacy. Include ACCOUNT_SCRIPT only where its panel exists. Account gallery uses synthetic loopback responses, including a nonfunctional QR pattern and sample codes.
- Account implementation — split wall, aggregate-only count, responsive forms, progress, feedback, display-only strength and existing recovery gating. Profile cards use the existing prompt acknowledgement and editor, with a fragment targeting the upload label. The user still chooses the file in Profile. Factor keeps the combined recovery/authenticator input. No new validation.
- b0186c0 — web 48971459187 and API 48971459120 caught phone entry animation bleed and selectors for the previous privacy, profile and signup links. Constrain motion to the form column and check panel width after settling. Match the reference pill, password row and wall details.
- 81b3446 — web 48972878345 caught the CSS marquee running without JavaScript and the second source at 0.977 opacity when Collect stops. Disable no-script animation, finish the source fade earlier, and measure individual form controls against the column after entry.
- d52051b — web 48973392900 passed. Downloaded 325 PNGs and two recordings, inspected all 13 review sheets. API 48973392853 failed the exact profile button name. Use explicit names, decorative icons and choice descriptions. Improve pills, feedback, step readability, mobile stage framing and tall-section capture.
- bf01337 — web 48974704847 and API 48974704826 passed. Reviewed the regenerated 325 PNGs on 13 sheets. A global squircle selector still outranked the landing link rule. Scope the pill override to landing anchors and check the computed radius. Require exact fallback text inside its label.
