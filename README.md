# chickadee

<img src=".github/logo.svg" alt="A blue birdhouse with three seeds inside, on a butter wrapper" align="right" width="110">

[![CI](https://img.shields.io/github/actions/workflow/status/mostlybirds/chickadee/ci.yml?branch=main&event=push&label=CI&labelColor=434f5e)](https://github.com/mostlybirds/chickadee/actions/workflows/ci.yml)
[![Metrics](https://img.shields.io/github/actions/workflow/status/mostlybirds/chickadee/metrics.yml?branch=main&label=Metrics&labelColor=434f5e)](https://github.com/mostlybirds/chickadee/actions/workflows/metrics.yml)

Project metrics, looked after by chickadees. Any public GitHub repo gets a metrics page of its own, with charts to poke at and two birds to feed in every season.

Underneath, it's one workflow file with no server or database. Collecting is read-only, and a separate job publishes the page. GitHub deletes build history after 90 days, and Chickadee is built to remember it. Chickadees do this for a living: they hide seeds in the fall and still find them months later.

**Live:** [mostlybirds.dev/chickadee](https://mostlybirds.dev/chickadee/)

**Stack:** Go · GitHub Actions · GitHub Pages

This is an early version. It charts build health and Claude Code costs, and more sections come next.

## Add it to your repo

1. In your repo, open Settings > Pages and set **Source** to **GitHub Actions**.

2. Add `.github/workflows/metrics.yml` to your default branch:

   ```yaml
   name: Metrics

   on:
     schedule:
       - cron: "23 9 * * *"
     workflow_dispatch:
       inputs:
         start-new-history:
           description: Start new history (erases the saved one)
           type: boolean
           default: false

   permissions: {}

   jobs:
     metrics:
       permissions:
         contents: read
         pages: write
         id-token: write
       uses: mostlybirds/chickadee/.github/workflows/publish.yml@v1
       with:
         sections: build-health
         start-new-history: ${{ inputs.start-new-history || false }}
   ```

   `v1` moves to each new `v1.x.y` release, so you get fixes without doing anything. To choose when you update, replace `v1` with the full commit SHA of a [release](https://github.com/mostlybirds/chickadee/releases).

   What each permission is for:

   - `contents: read` reads your repo's details and downloads Chickadee's code.
   - `pages: write` finds your page and publishes the new one.
   - `id-token: write` proves to GitHub Pages that the new page came from your workflow.

   To show Claude Code costs too, [change a few lines](docs/claude-code-cost.md#turn-it-on) before you run it.

3. In Actions > Metrics > Run workflow, tick **Start new history** and run it. Only do this once. When it finishes, the page's address is on the run's `deploy` job. Wait 10 minutes before you run it again, so GitHub has time to serve the new page.

`sections` lists what to collect, one per line:

- [`build-health`](docs/build-health.md): how long each workflow takes, and how often it passes.
- [`claude-code-cost workflow=claude-review.yml`](docs/claude-code-cost.md): what each run of a Claude Code workflow costs. This one reads job logs, so it calls [a different workflow with one more permission](docs/claude-code-cost.md#turn-it-on).
- [`.metrics/bundle-size.json`](docs/one-off-metric.md): any number of your own, from a script in your repo.

The page updates every day, or when you run the workflow with the box unticked. GitHub pauses the schedule after 60 days without activity in the repo, and you can turn it back on under Actions > Metrics.

Chickadee stops if the site has a home page that it didn't make. If that's your app, [put the metrics at `/metrics`](docs/share-with-an-app.md).

The page is the only copy of the history. See [Your history](docs/history.md) to restore an older page or start over.

## How it works

The shared workflow has two jobs. `collect` runs the Go code with read-only access and adds to the history on the live page. `deploy` runs no Chickadee code and only publishes the result.

If you add a script for [a number of your own](docs/one-off-metric.md), it runs in your job, apart from both.

To work on Chickadee itself, see [CONTRIBUTING.md](.github/CONTRIBUTING.md) and [Add a collector](docs/add-a-collector.md).

## Built with AI

I build this with Claude Code as a coding assistant. I make the design decisions, review the changes, and own the result. The reasoning is in the [decision records](docs/adr/).
