# Fill missing skills

## Progress

- Started from `d7387fd` on `task/fill-skills`. Added regression coverage before implementation for the supplied lines and vocabulary, duty threshold, primary role, and title handling.
- [Test-only crawler run 51683534148](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51683534148) failed in the race suite at `92b2982`. Lint completed first.
- Collected the version 8 title and hash changes, threshold and role handling, registry additions, profile resolver checks and section changes for one push. The API workflow checks the old catalog against its fresh export, then uploads the result even on a mismatch.
