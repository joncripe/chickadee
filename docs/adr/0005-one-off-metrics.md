# ADR 0005: One-off metrics come from the caller's own job

## Status

Accepted

## Context

A project may want to chart a number that only it has, such as bundle size. That takes the project's own script, its tools and a checkout of its code. Chickadee's workflow has none of these, and it shouldn't run a stranger's code next to its own.

## Decision

- The script runs in a job that the caller writes, with `contents: read`. The job uploads `.metrics/` as an artifact called `chickadee-metrics`.
- `collect` downloads that artifact from the same run, which needs no permission or input. It only reads the files, and never runs them.
- Each file is a section, turned on by its path in `sections`. The file has the title, description, unit, date and number.
- A section gets one point per UTC day, and a later file for that day replaces it. The date comes from the file, because re-running an old run can bring back an old file.
- A missing or invalid file adds no point. The section keeps its history and is marked out of date, and the other sections still publish.
- A file whose unit differs from the saved one is refused, because old numbers would show in the new unit.

## Alternatives

- **An input with a script to run:** a shorter setup, but a new input for every caller to trust, and the script would need its tools installed too.
- **Run the script in `collect`:** it could change the page or the history before they're published.
- **Commit the file:** needs `contents: write`, and a script that stopped working would go unnoticed.

## Consequences

- The caller's job needs about 15 lines of YAML.
- `metrics` needs `if: ${{ !cancelled() }}`, or a failed script would stop the whole page. `collect` has it too, in case GitHub counts the failed job there as well.
- Every caller's run now looks for the artifact, even without a one-off metric. If that step fails, only one-off sections do.
- A missed day stays missed, because the script only knows today's number.
- A new file name is a new section. The old one stays on the page, turned off.
