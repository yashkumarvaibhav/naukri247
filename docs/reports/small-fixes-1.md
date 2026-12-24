# Small fixes 1

## Progress

- Started at 77af26e. Added a connected browser regression for overlapping For you headings before changing CSS.
- Replaced the test that accepted a retained slot with an endless CPU loop and a recovery assertion.
- Moved extraction and draft rules into one short-lived JVM. Added cancellation, shutdown and packaged-jar checks.

## Resume reading

The previous executor could only interrupt a thread. Its lease deliberately kept the only permit while the thread was alive. A regex or library loop could therefore block every later request. The controller now owns the input until the pipe thread has joined and clears even a chunked oversized body. The reader clears its input before writing a bounded JSON reply. The parent kills and waits for the process before giving back admission. Spring shutdown takes the same cleanup path. The child also watches its parent for unexpected exit.

The child uses the same jar with a fixed argument before Spring starts. No filenames, content or secrets go in the command or environment. Stderr is discarded, library stdout is suppressed and crash dumps and JVM performance files are disabled. The heap cap is 96 MiB, metaspace 64 MiB, direct buffers 16 MiB and code cache 24 MiB. Serial GC and one active processor limit thread overhead. These JVM budgets do not cap total RSS. No unit change proposed.
