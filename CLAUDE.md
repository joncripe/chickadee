# CLAUDE.md

Chickadee gives a public GitHub repo a metrics page. Overview: [README](./README.md). Checks, branches and commits: [CONTRIBUTING.md](./.github/CONTRIBUTING.md). Decisions: [docs/adr](./docs/adr). Jira: project `BIRD`.

- Any repo can use this. Never build in anything specific to one user's project.
- `publish.yml` runs in other people's repos. Adding a permission or an input there changes what every caller has to trust, so ask first.
- Code that runs in `collect` never moves to `deploy`, which can write to Pages.
- In `publish.yml`, `job.workflow_sha` is Chickadee's commit and `github.workflow_sha` is the caller's. Check out the first one.
- Keep it small. Don't add a dependency, option or layer until a ticket needs it.
