# naukri247 — traceability

_Implementors keep this table current: every requirement ID from `docs/SPEC.md` you implement gets a row with where
the code is and which tests prove it. Auditors check it against the code._

| ID | Status (todo / partial / done) | Code | Tests | Notes |
|---|---|---|---|---|
| CR-1 | todo | | | |
| CR-2 | todo | | | |
| CR-3 | todo | | | |
| CR-4 | todo | | | |
| CR-5 | todo | | | |
| CR-6 | todo | | | |
| CR-7 | todo | | | |
| CR-8 | todo | | | |
| CR-9 | todo | | | |
| CR-10 | todo | | | |
| CR-11 | todo | | | |
| CR-12 | todo | | | |
| CR-14 | todo | | | |
| DM-1 | todo | | | |
| WE-1 | partial | `web/src/http.ts`, `web/src/render.ts` | `web/src/http.test.ts` | Preview always returns a branded page. A missing snapshot says the packaged list is unavailable. Per-user saved lists are a later milestone. |
| WE-2 | partial | `web/src/styles.ts`, `web/src/render.ts`, `web/src/http.ts` | `web/src/http.test.ts` | Preview pages work from 360px, controls are keyboard reachable, and motion stops for `prefers-reduced-motion`. There is no pause-motion control. Not a formal WCAG audit. |
| WE-3 | partial | `web/src/styles.ts`, `web/src/render.ts`, `web/src/http.ts` | `web/src/http.test.ts` | Homepage scroll scenes are content-sized. The second card joins the first, and each section has its own moving background. Off on small screens and for reduced motion. Browse and job pages stay static. Phone LCP was not measured. |
