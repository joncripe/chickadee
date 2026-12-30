# Share the site with an app

- **No site, such as an iOS app, or a site hosted elsewhere:** follow the [README](../README.md#add-it-to-your-repo). The metrics page gets your GitHub Pages address to itself.
- **An app on GitHub Pages:** put the metrics page at `/metrics`, as below. Every deploy replaces the whole site, so Chickadee publishes both together.

## Put the page at `/metrics`

1. Remove any other workflow that deploys to Pages. It would erase the metrics and their history.

2. Start with the `metrics.yml` in the [README](../README.md#add-it-to-your-repo), and add these lines. Change the build command, the `dist` folder and the `main` branch to match your app:

   ```yaml
   on:
     push:
       branches: [main]

   concurrency:
     group: site
     cancel-in-progress: false

   jobs:
     app:
       runs-on: ubuntu-latest
       timeout-minutes: 10
       permissions:
         contents: read
       steps:
         - uses: actions/checkout@v7
           with:
             persist-credentials: false
         - run: npm ci && npm run build
         - uses: actions/upload-artifact@v7
           with:
             name: chickadee-app
             path: dist
             include-hidden-files: true
             if-no-files-found: error

     metrics:
       needs: app
       with:
         with-app: true
   ```

3. Merge it. If you already have a metrics page, its history moves by itself. If not, that run fails, because there's no history yet. Start one as in the README's last step.

## Good to know

- If the app doesn't build, or the history can't be read, the site stays as it is.
- The app can't have a `metrics` folder or a `metrics.html` of its own.
- To go back to an older app, revert the change in Git. Re-running an old run only brings its app back until the next run.
- Keep `with-app` on. Without it, Chickadee stops, so that it can't erase the app.
