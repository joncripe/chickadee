# chickadee

<img src="internal/site/assets/chickadee.svg" alt="A birdhouse with three seeds inside" align="right" width="110">

[![CI](https://img.shields.io/github/actions/workflow/status/joncripe/chickadee/ci.yml?branch=main&event=push&label=CI&labelColor=434f5e)](https://github.com/joncripe/chickadee/actions/workflows/ci.yml)
[![Metrics](https://img.shields.io/github/actions/workflow/status/joncripe/chickadee/metrics.yml?branch=main&label=Metrics&labelColor=434f5e)](https://github.com/joncripe/chickadee/actions/workflows/metrics.yml)

A metrics page for any public GitHub repo. GitHub deletes build history after 90 days. Chickadee remembers it, with no server or database.

Chickadees do this for a living: they hide seeds in the fall and still find them months later.

**Live:** [joncripe.github.io/chickadee](https://joncripe.github.io/chickadee/)

**Stack:** Go · GitHub Actions · GitHub Pages

This is an early version. It publishes a placeholder page, and the metrics come next.

## Add it to your repo

1. In your repo, open Settings > Pages and set **Source** to **GitHub Actions**.
2. Add `.github/workflows/metrics.yml` to your default branch. Replace `COMMIT_SHA` with the full SHA of the [latest commit](https://github.com/joncripe/chickadee/commits/main):

   ```yaml
   name: Metrics

   on:
     schedule:
       - cron: "23 9 * * *"
     workflow_dispatch:

   permissions: {}

   jobs:
     metrics:
       permissions:
         contents: read
         pages: write
         id-token: write
       uses: joncripe/chickadee/.github/workflows/publish.yml@COMMIT_SHA
   ```

The page updates every day. To update it now, use Actions > Metrics > Run workflow. GitHub pauses the schedule after 60 days without activity in the repo, and you can turn it back on under Actions > Metrics.

Chickadee replaces whatever is on the repo's Pages site, so don't add it to a repo that already uses Pages for something else.

## Restore an older page

1. In Actions > Metrics, open the run that published the page you want.
2. Re-run only its `deploy` job. Re-running the whole run builds a new page instead.

GitHub allows this for 30 days after the run. The next daily update replaces the restored page, so to keep it longer, disable the Metrics workflow after restoring.

## How it works

The shared workflow has two jobs. `collect` runs the Go code with read-only access and builds the page. `deploy` runs no Chickadee code and only publishes the result.

To work on Chickadee itself, see [CONTRIBUTING.md](.github/CONTRIBUTING.md).

## Built with AI

I build this with Claude Code as a coding assistant. I make the design decisions, review the changes, and own the result. The reasoning is in the [decision records](docs/adr/).
