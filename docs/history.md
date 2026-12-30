# Your history

The page is the only copy of the history. If a run can't read it, the run stops and the page stays as it is. Try again later, or restore an older page.

If one section fails, the others still publish and the run ends red. The failed section catches up on the next run that works, but a [one-off metric](one-off-metric.md) can't fill in a day it missed.

## Restore an older page

1. In Actions > Metrics, open the run that published the page you want.
2. Re-run only its `deploy` job. Re-running the whole run builds a new page instead.

GitHub allows this for 30 days after the run. The next update adds to the restored history. If an app shares the site, this brings back that run's app too, until the next update.

## Start over

Run the workflow with **Start new history** ticked. This erases the old history, and so does re-running that run later.

After starting over or restoring a page, wait 10 minutes before the next run. GitHub can keep serving the previous page for that long, and the run would bring its history back.
