# Room for jobs

## Progress

- Started from 90664bf with judge support. Reserved 043, leaving 042 for enterprise readers.
- First push adds failing boundary, projection and partial export checks. No production data.

## Switch-over

Keep the original matching view active through migration, fill and comparison. Switch only after zero differences. Restart with ready reads disabled to roll back.
