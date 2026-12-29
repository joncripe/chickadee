# Claude Code cost

The `claude-code-cost` section shows what each run of one workflow cost, the typical (median) cost and the total. It works with any workflow that prints Claude Code's `total_cost_usd` in its log, such as one that uses [claude-code-action](https://github.com/anthropics/claude-code-action).

The numbers are Claude Code's own estimates, not your bill.

## Turn it on

Reading logs needs `actions: read`, so this section has [its own workflow](adr/0003-separate-workflow-for-logs.md). In your `metrics.yml`, call `publish-with-logs.yml` instead of `publish.yml`, add the permission, and name the workflow to read. `COMMIT_SHA` is the same full SHA as [in the README](../README.md#add-it-to-your-repo):

```yaml
    permissions:
      actions: read
      contents: read
      pages: write
      id-token: write
    uses: mostlybirds/chickadee/.github/workflows/publish-with-logs.yml@COMMIT_SHA
    with:
      sections: |
        build-health
        claude-code-cost workflow=claude-review.yml
      start-new-history: ${{ inputs.start-new-history || false }}
```

If you name a different workflow later, its past runs are added and the old workflow's costs stay.

## What counts

- A run's cost is the sum of every `total_cost_usd` in its jobs' logs.
- A re-run is a point of its own. Jobs that GitHub carries over from an earlier attempt count once.
- A finished run with no cost in its logs is unknown, not $0. So is one that couldn't start.
- Skipped runs, runs nobody approved, and runs whose logs are gone are left out.

## Limits

- The first update reads the last 90 days. Later ones look back 30 extra days, because GitHub allows a re-run for that long.
- Each log is read once. GitHub limits how many requests a run can make, so a workflow with hundreds of runs can take a few updates to catch up. Until then the section is marked out of date.
