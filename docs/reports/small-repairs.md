# Welcome upload and crawl progress · 2027-01-02

## Progress

Implemented on `task/small-repairs`. Local `git diff --check` passed. The web and API task workflows run on push. See the final handoff for the SHA and Actions results.

## Welcome

Click, Enter or Space opens the native picker. Cancel leaves the prompt untouched. Both entry points use the same 2 MB reader, CSRF request, waiting notice, error messages and review editor. After a successful read, the editor loads its data and verifies the welcome session before acknowledging the prompt. It replaces the welcome section and sets the address to `/profile?edit=1` in the same document.

The picker clears immediately. The parsed response and File pass directly in memory, with no storage, logging or personal data in history. Failed reads are discarded. Start from scratch, sign-out and page exit clear the import. Saving clears it unless a private copy was requested, in which case the editor retains the file until the copy succeeds or the draft is discarded. Review alone saves nothing.

All three welcome actions share one live status below the upload card. Errors scroll into view automatically. The normal and error captures are viewport-only at 360×640 and 1280×900. The browser test checks header separation at 320, 360 and 390 px in both themes.

## Admin

The live lease stores only the run ID and expiry. Both admin views show “x boards so far” or just “Running” when progress is unknown. Saved run counts are unchanged.

## Evidence

Actions runs the reader and admin unit tests and connected Playwright tests. In `naukri247-release-review-<SHA>` and `naukri247-accounts-browser-<SHA>`, look for `profile-welcome-{normal,reading,error,review}-{mobile-360,desktop-1280}.png`. The synthetic PDF test also confirms the private copy after explicit save.
