# ADR 0004: Versioned releases that callers use as `@v1`

## Status

Accepted

## Context

Chickadee is released the same way as Steel Ledger's shared workflows, for the reasons in [their ADR](https://github.com/joncripe/steel-ledger-infra/blob/main/docs/adr/0013-shared-workflow-releases.md). The steps are in [CONTRIBUTING.md](../../.github/CONTRIBUTING.md#releasing). This ADR only covers what's different: the repos that call Chickadee belong to other people, and each has a history to keep.

## Decision

- **Callers choose between `@v1` and a full SHA.** Steel Ledger only offers `@v1`, because it owns every caller. Here a caller has to trust us not to move `v1` to something bad, so the README also shows the stricter choice.
- **A version covers the Go code too**, not only the workflows, because `collect` runs the code from the same commit ([ADR 0001](0001-shared-workflow.md)).
- **A new permission or a changed input is a major version**, because callers would have to edit their own file.
- **Rollback stops at a change to the history format.** An older version can't read a newer `schema`, so going back past one would stop every page from updating. Fix those with a new release. Going back past a new section, setting or input only stops the callers that already use it.

## Consequences

- Fixes reach callers on `@v1` by themselves. Callers on a SHA have to update it.
- Whoever holds the release deploy key can run code in every repo on `@v1`, with write access to its Pages site.
- Chickadee's own page runs the workflow from `main`, so a change is tried there before it's released.
