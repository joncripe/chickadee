# ADR 0002: The live page is the history store

## Status

Accepted

## Context

GitHub deletes build history after 90 days, so Chickadee has to keep its own copy. It runs in other people's repos, where every extra permission or service is something the owner has to trust and look after.

## Decision

The page's `data.json` holds the whole history. Each run reads it from the live page, adds new points and publishes it again.

- `collect` gets `pages: read`, to ask GitHub for the page's address. Callers already grant `pages: write`, so they add nothing.
- A run stops if the history is missing, unreadable or from another repo. A renamed repo keeps its history. Only a person can start an empty one, with a checkbox on a manual run.
- A value that isn't known is saved as `null`, never as zero.
- If a section fails, its new points are kept and it's marked out of date. The next run starts from its last success. Sections split the time limit, so a slow one can't use it all.
- If a section's settings change, its next run starts from the beginning. Points it already saved stay.
- A section that's turned off stays in `data.json`, so turning it back on doesn't lose its history.

## Alternatives

- **A branch:** needs `contents: write`, which could change the repo's code, and adds a commit every day.
- **A database or an API:** needs a server, an account and a secret, and someone to pay for it.
- **Workflow artifacts or caches:** GitHub deletes both.

## Consequences

- Anyone can read the history, which suits a public repo. Nothing private can go in it.
- Deleting the Pages site deletes the history. Each published page is also kept as an artifact for 90 days, and can be restored for 30.
- The history has to stay small enough to download with the page.
- Pages can serve a copy that's up to 10 minutes old. A run that reads one starts from that copy's last success, so it collects the missing points again. Right after a new history or a restore, it would bring the previous history back, so [history.md](../history.md) says to wait.
- A site that Chickadee didn't make is recognized by its home page. One without a home page looks like an empty site and would be replaced.
