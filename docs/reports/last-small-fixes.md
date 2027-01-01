# Last small fixes · 2027-01-02

## Progress

- Admin fix ready for Actions. Lock now omitted JSON, ignored HTTP 415 and navigated even on network failure. Only HTTP 200 now navigates. API checks unchanged.
- Reviewed admin writes, accounts, account settings and header sign-out. No other missing JSON header. Inline verification, follow-up approval submission, undo and ending other sessions now surface network failures. Partial session failures no longer get a success toast.
- Connected admin-dashboard.spec.ts uses the existing owner unlock, simulates 415 and connection failure, then closes through the API and replays the old cookie to check revocation. Local check ran `git diff --check`. Builds and browser tests run in Actions only.
