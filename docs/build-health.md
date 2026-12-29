# Build health

The `build-health` section shows two numbers for each GitHub Actions workflow. Workflows go by their file name, because names can repeat or change with every run.

- **Run time** is the median of passing runs on any branch, from start to finish, including time spent waiting for a runner.
- **Pass rate** counts runs on the default branch only. Runs started by a pull request don't count, because catching problems there is CI's job.

Only finished runs count. Cancelled, skipped and neutral runs are left out. A timeout or a workflow that couldn't start counts as failed.

## Titles

Each point shows the title of the pull request or commit that started the run. Scheduled and manual runs often have none, because GitHub's list doesn't show whether a title is only the workflow's name. Runs saved before titles were added stay without one, except those from the last 7 days.

## Re-runs

A re-run replaces the run's earlier result, so a run that fails and then passes counts as passed. Each update looks back 7 extra days to catch these.

A re-run never adds a run time. Re-running only the failed jobs takes less time than the whole workflow, and GitHub's list of runs doesn't show which kind it was.

## Limits

- The first update collects the last 90 days.
- GitHub changes a run's end time when it deletes the run's logs. A run that seems to take a day or more has no run time, and one saved earlier is kept. If your repo keeps logs for less than 90 days, the first update finds fewer run times.
- Some runs that couldn't start are listed under a made-up workflow called `BuildFailed`. They're left out, because GitHub doesn't say which workflow they belong to.
- GitHub lists at most 1,000 runs per search. Chickadee splits a longer period into shorter ones until each fits, and marks the section out of date if any runs are still missing.
- An update stops after 10 minutes. In a repo with tens of thousands of runs in 90 days, the first update may never finish, so the section stays out of date and only has the newest runs.
