# Skill marks

## Progress

- Started from `5b74f4b`. Added the supplied 260 cases and four role combinations before changing the scorer. Awaiting API CI.
- Red CI on `44d9c9c`, [run 51646815373](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51646815373). Only SkillMarksTest failed. The old scorer disagreed on 207 cases and awarded 500 for an open role search. The broad page took 1,246 ms.
- Implemented the two rules and adjusted regression fixtures. Checking the changed scorer in API CI.
