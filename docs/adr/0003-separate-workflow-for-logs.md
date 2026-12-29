# ADR 0003: A separate workflow for sections that read logs

## Status

Accepted

## Context

Some sections, such as `claude-code-cost`, read job logs. GitHub only allows that with `actions: read`, even in a public repo. A shared workflow can't ask for more than its caller grants, so adding the permission to `publish.yml` would stop every caller until it granted it, even one that doesn't read logs.

## Decision

`publish-with-logs.yml` is a copy of `publish.yml` whose `collect` job also has `actions: read`. Only repos that turn on a section that reads logs call it. A test fails if the two files differ in anything else.

## Alternatives

- **Add the permission to `publish.yml`:** every caller would have to grant it.
- **Share the steps in a composite action:** less repetition, but more parts for about 80 lines.
- **Have the other workflow post its own cost:** needs no permission, but it can't find past costs and every repo would have to change that workflow.

## Consequences

- `publish.yml` keeps the access it had.
- A change to one file has to be made in the other.
