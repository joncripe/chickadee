# ADR 0001: One shared workflow, with separate collect and deploy jobs

## Status

Accepted

## Context

Chickadee runs in other people's repos, so its setup has to be small and its access easy to check. Publishing to GitHub Pages needs write access, but collecting data doesn't.

## Decision

- Repos call one shared workflow, `publish.yml`, or its copy that can read logs ([ADR 0003](0003-separate-workflow-for-logs.md)). There is no server and nothing to install.
- `collect` runs all the Go code with read-only access. `deploy` can write to Pages, but only publishes what `collect` built.
- `collect` checks out Chickadee at the same commit as the workflow and runs it with `go run`.

## Consequences

- The commit a repo pins decides both the workflow and the code it runs.
- A bug in `collect` can put wrong content on the page, but it can't change the repo.
- A new permission or input changes what every caller has to trust, so it needs a good reason.
- Every run compiles the Go code, which takes a little longer than downloading a built program.
