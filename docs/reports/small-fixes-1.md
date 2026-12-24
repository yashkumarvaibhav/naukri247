# Small fixes 1

## Progress

- Started at 77af26e. Added a connected browser regression for overlapping For you headings before changing CSS.
- Replaced the test that accepted a retained slot with an endless CPU loop and a recovery assertion.
- Moved extraction and draft rules into one short-lived JVM. Added cancellation, shutdown and packaged-jar checks.

## Resume reading

The previous executor could only interrupt a thread. Its lease deliberately kept the only permit while the thread was alive. A regex or library loop could therefore block every later request. The controller now owns the input until the pipe thread has joined and clears even a chunked oversized body. The reader clears its input before writing a bounded JSON reply. The parent kills and waits for the process before giving back admission. Spring shutdown takes the same cleanup path. The child also watches its parent for unexpected exit.

The child uses the same jar with a fixed argument before Spring starts. No filenames, content or secrets go in the command or environment. Stderr is discarded, library stdout is suppressed and crash dumps and JVM performance files are disabled. The heap cap is 96 MiB, metaspace 64 MiB, direct buffers 16 MiB and code cache 24 MiB. Serial GC and one active processor limit thread overhead. These JVM budgets do not cap total RSS. No unit change proposed.
- [51669574821](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51669574821) failed the endless-loop recovery assertion on the original parser.
- [51670079579](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51670079579) passed the reader checks and failed only the new connected geometry test on the original styles. Both P and H2 overlapped at the first width tested, 320 px.
- Applied the card fix and split the gallery widths between the two existing Playwright projects.
- Run 51672329050 caught inconsistent badge offsets with the first wrapping approach. Kept the existing placement assertion and moved the title to the second line on tight cards. The first attempt had a matching 503 and the second also saw a sign-in route error. Neither unrelated area was changed.

## Reader measurements

GitHub Actions run 51670079579, commit 042e939. ResumeParserTest passed four tests in 26.86 s including five consecutive five-second loops followed by a successful DOCX within the ten-second limit. ResumePackagedIT passed both tests. Each full draft and media type matched the original in-process extraction and rules.

| Synthetic fixture | In process ms | Boot jar ms | Added ms | Child peak KiB |
| --- | ---: | ---: | ---: | ---: |
| Linked PDF | 110 | 952 | 841 | 110976 |
| Linked DOCX | 70 | 1027 | 956 | 114796 |
| Plain PDF | 8 | 865 | 856 | 110576 |
| Plain DOCX | 20 | 1014 | 994 | 111588 |
| Original PDF | 11 | 879 | 868 | 110752 |
| Original DOCX | 21 | 968 | 946 | 111952 |

Times include process launch and cleanup. Each duration and difference is independently truncated to milliseconds. The largest added time was 994 ms. The largest observed child VmHWM was 114796 KiB (112.1 MiB), sampled every 5 ms through Linux /proc. Sampling can miss a final increase before exit. These are single-run fixture measurements, not a service-wide peak or a worst-case file bound. The 720 MB service limit and actual free memory were not tested on the Arm host. No live host or systemd testing. Request interruption and Spring shutdown were tested directly. A client disconnect that the servlet container does not report as interruption still has the five-second deadline.

## For you cards

The outer grid reserved the score width even when almost no room remained. The title's inner grid could grow past that space to fit an unbroken heading. The card header places the badge at the top right and wraps the title below if it cannot keep a 10rem basis beside the badge. The inner track can shrink to zero and long words wrap. The detail header keeps its existing grid. All jobs already places the score in a separate chip row below the metadata, so its markup and styling are unchanged.

The browser test measures both element and text rectangles on the connected cards and with synthetic long words and 21K School. It samples 320, 360, 600, 768, 900, 999, 1000, 1024, 1100, 1280, 1440 and 1920 px in both themes and panel states. The existing For you artifact collects for-you-gallery-*.png at 360, 768, 1024, 1280 and 1920. Intermediate pixels are covered by normal flex wrapping, not individually tested.

## Reproduction

Push the task branch with API and web changes. The existing API workflow runs
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`,
then the connected Playwright suite and production Worker selection including browser/for-you.spec.ts.
The web task runs separately. Only GitHub Actions ran builds and tests. No workflow, ops, migration, catalog, crawler or scoring changes.

The 7e5cf34 API attempts stopped in existing matching and outage tests. Applied the Actions formatter artifact (17804189333) to the reader and tests. The gallery test also checks computed grid tracks to confirm one through four columns are exercised.
- Disabled PostgreSQL JIT on test pool and seed connections to match production. The 20,000-candidate test and connected browser fixture check the API read setting with the original three-second limit unchanged.
