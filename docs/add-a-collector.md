# Add a collector

A collector gathers the numbers for one section of the page. Sections describe themselves, so a new one needs no page code. For a number that only one project needs, use [a script](one-off-metric.md) instead.

1. **Copy a real one.** Start from [`build_health.go`](../internal/collectors/build_health.go), or [`claude_code_cost.go`](../internal/collectors/claude_code_cost.go) if yours has settings or reads logs. Change the ID, title, description, metrics and `Collect` function.

2. **Register it.** Add one line to [`all.go`](../internal/collectors/all.go).

3. **Test it.** Save a real answer from GitHub in `internal/collectors/testdata`, remove anything private, and serve it from a fake server as the other tests do. Then try it on a real repo:

   ```powershell
   $env:GITHUB_TOKEN = gh auth token
   go run . preview --repo owner/name --sections "your-section name=value"
   ```

4. **Turn it on.** Add it to `sections` in [`metrics.yml`](../.github/workflows/metrics.yml), and describe it in the README and a page in `docs`.

## Rules for points

- Give each point an ID that never changes. A point with a saved ID replaces the old one, and points can't be deleted.
- Use a `nil` value for unknown, never zero.
- Set `Title` to what the point was about, such as a pull request's title. Leave it empty if there's nothing useful.
- Use the units `seconds` and `dollars` for times and money. The page shows any other unit as written, after the number.
- In a `share` metric, a 1 is good. The overview turns green when the newest value is 1 and red when it's 0.
- The page shows points with the same series name together, even from different sections. Use names people know, such as a workflow's file name.
- `Since` is the last success, or zero on the first run and after a settings change. `Saved` has the IDs already saved, so you can skip work.
- If something fails partway, return the points you have and the error. The next run tries again from the same `Since`.
- Everything is public. Never save anything private.

Your token can do more than the workflow's, so check that `collect` in [`publish.yml`](../.github/workflows/publish.yml) has the permissions you need. If you need to read logs, see [ADR 0003](adr/0003-separate-workflow-for-logs.md). Ask before adding any other permission.
