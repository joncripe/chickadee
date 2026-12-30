# ADR 0006: Chickadee publishes the app and the metrics together

## Status

Accepted

## Context

Every deploy replaces the whole Pages site, so an app and Chickadee would erase each other. The live page is also the only copy of the history ([ADR 0002](0002-live-page-is-the-history.md)).

## Decision

- With `with-app: true`, Chickadee makes every deploy, with the app at the root and the metrics at `/metrics`.
- The caller's own job builds the app on every run and uploads it as `chickadee-app`. `collect` downloads it, which needs no permission, and never runs its code.
- If either half is missing, nothing is published.
- If `/metrics` has no history, `collect` looks at the root, so an existing page keeps its history.
- The caller's workflow has a concurrency group around the build too, or an older app could replace a newer one.

## Alternatives

- **Copy the live app:** Pages can't list its files.
- **Reuse the last run's app:** needs `actions: read`, and artifacts expire.
- **No input, only the artifact:** a failed upload would look like a repo without an app.
- **A branch for the history:** needs `contents: write`.
- **Wait for a fresh copy of the page:** could hold up a deploy for 10 minutes.

## Consequences

- An app that doesn't build stops the metrics too.
- Re-running an older run publishes its older app.
- Close runs can read an old copy of the page. They collect the missing points again, but a one-off metric can lose a day.
