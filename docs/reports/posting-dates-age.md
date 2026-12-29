# Job dates and elapsed age

## Progress

2026-12-29 IST · Started from `20165cf52b091785cb65d8ef29a0f73ee1629ad0`
on `task/posting-dates-age`. Tests first. Run the existing Web and API task
workflows by pushing the web changes. The Web preview artifact contains
the publication gallery. Only repository fixtures are used.

[c2c54cd7, Web 52519914818](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52519914818)
failed at all six intended age assertions. [API 52519915066](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52519915066)
was superseded. [db61b5aa, Web 52520312918](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52520312918)
passed the unit tests, then typecheck rejected two element appends in
`publication.ts`. Switched those to `appendChild` for compatibility with
the shared Worker and DOM declarations.
