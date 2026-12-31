# Contributing

## Local setup

Install [Go](https://go.dev/dl/), [golangci-lint](https://golangci-lint.run/docs/welcome/install/), [actionlint](https://github.com/rhysd/actionlint/blob/main/docs/install.md), [ShellCheck](https://github.com/koalaman/shellcheck#installing), [zizmor](https://docs.zizmor.sh/installation/) and [Node.js](https://nodejs.org/). On Windows, use `winget`:

```powershell
winget install GoLang.Go
winget install GolangCI.golangci-lint
winget install rhysd.actionlint
winget install koalaman.shellcheck
winget install zizmor.zizmor
winget install OpenJS.NodeJS.LTS
```

Then install the page and Markdown linters:

```powershell
npm ci --ignore-scripts
```

Build a page into `_site` for any public repo. It doesn't need that repo's Pages site or history. GitHub allows more requests with a token, and this uses the one from the [GitHub CLI](https://cli.github.com/):

```powershell
$env:GITHUB_TOKEN = gh auth token
go run . preview --repo mostlybirds/chickadee
```

The page loads its data with a request, so open it through any local web server, not as a file. Add `?season=winter`, `spring`, `summer` or `autumn` to the address to see another season, `?visitor=cardinal` or `blue-jay` to see a rare visitor without a milestone, and `?mercury=retrograde` or `direct` to see either Mercury message. Join them with `&`.

## Checks

CI runs these on every PR. Run the same commands before pushing:

```powershell
go test ./...
golangci-lint run
actionlint
zizmor .
npm run lint
npm test
npx "github:mostlybirds/pebble#d7642baa3a7bf4d3fb253dbff7d24a8943812b0e" rules
```

The last one is `pebble / check` without the PR description. Keep its commit the same as the one in `pebble.yml`.

`actionlint` checks the shell scripts in workflows too, but skips them without a warning if ShellCheck isn't installed.

`golangci-lint fmt` fixes Go formatting. `npm run fix` fixes what it can in the page files and docs.

## Branch naming

One branch per Jira ticket, named after the key (e.g. `BIRD-2`). Small changes with no ticket use `type/short-description`, e.g. `fix/broken-link`.

## Commits

Ticket work is one commit with the key and a brief title: `BIRD-123 Brief title`. Anything else gets a past-tense title and one commit per logical change. No body on either.

## Pull requests

- Fill out the PR template.
- Start the description with "In this PR I:" and a short list. `pebble / check` looks at that, the branch name, the commit titles and the comments in Terraform, Python and YAML files.
- CI must pass before merging.
- New architecturally significant decision? Add an ADR to [`docs/adr`](../docs/adr), don't only describe it in a PR.

## Releasing

Other repos call Chickadee as `@v1`, a tag that moves to each new `v1.x.y` release ([ADR 0004](../docs/adr/0004-releases.md)). Merging alone releases nothing. To release what's on `main`, use Actions > Release > Run workflow and pick:

- **Patch:** a fix.
- **Minor:** new behavior that callers get without changing anything.
- **Major:** callers have to edit their own files, such as for a new permission. It creates a new tag, such as `v2`, and leaves `v1` alone.

If a run fails, re-run it. If its version is already on the Releases page, point `v1` at that version with the commands below instead.

### Rolling back

As the admin, point `v1` at the last good version, here `v1.0.0`:

```powershell
git fetch --force origin tag v1.0.0
git push --force origin v1.0.0:refs/tags/v1
```

Don't go back past a release that raised `schema` in [`metrics.go`](../internal/metrics/metrics.go). The older version can't read the newer history, so every page would stop updating. Going back past a new section, setting or input stops only the repos that already use it.

The next release moves `v1` forward again, so fix `main` first.

### Replacing the deploy key

The Release workflow pushes tags with a write deploy key, stored only as `RELEASE_DEPLOY_KEY` in the `release` environment. If it's lost, add a new one and update the secret. If it leaked, delete it from Settings > Deploy keys first, then delete any tag, branch or release you didn't make, check that `v1` points at a version you released, and replace the `ANTHROPIC_API_KEY` too.

## Review

Solo for now: self-review before merge. Claude also reviews each PR once, when it opens or leaves draft. Close and reopen the PR to get another review. PRs from forks and Dependabot are skipped, because they don't get the API key, and so are PRs that only change Markdown. [CODEOWNERS](CODEOWNERS) requests review automatically once a second contributor joins.
