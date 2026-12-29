# One-off metric

Chart any number your project can work out, such as its bundle size. A script in your repo writes today's number to a file, and Chickadee gives it a section of its own.

## 1. Write the script

Save this as `scripts/bundle-size.sh`, and change it to measure what you want:

```sh
set -eu

bytes=$(wc -c < dist/app.js)

mkdir -p .metrics
cat > .metrics/bundle-size.json <<END
{
  "title": "Bundle size",
  "description": "The JavaScript a visitor downloads, before compression.",
  "unit": "bytes",
  "date": "$(date -u +%F)",
  "value": $bytes
}
END
```

Add `.metrics/` to `.gitignore`. A committed file would hide a script that stopped working.

## 2. Check the file

Run the script, then check what it wrote. This needs [Go](https://go.dev/dl/):

```sh
sh scripts/bundle-size.sh
go run github.com/mostlybirds/chickadee@v1 check .metrics/bundle-size.json
```

If something's wrong, it says how to fix it.

## 3. Add it to the workflow

In your `metrics.yml`, add the `numbers` job. In your `metrics` job, add `needs`, `if` and the file's path, and keep everything else:

```yaml
jobs:
  numbers:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v7
        with:
          persist-credentials: false
      - run: npm ci && npm run build
      - run: sh scripts/bundle-size.sh
      - uses: actions/upload-artifact@v7
        with:
          name: chickadee-metrics
          path: .metrics/
          include-hidden-files: true
          if-no-files-found: error

  metrics:
    needs: numbers
    if: ${{ !cancelled() }}
    with:
      sections: |
        build-health
        .metrics/bundle-size.json
```

The script can only read your repo, and it runs apart from the job that publishes. If it fails, the rest of the page still updates.

## Rules

- Name the file with lowercase letters, numbers and dashes. Each file is a section, with one number per UTC day.
- If the number isn't known, write `null`, never 0.
- To change the unit, use a new file name. The old section stays on the page, turned off.
- Everything in `.metrics/` is public. Never put anything private in it.
