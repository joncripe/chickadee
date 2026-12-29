# Contributing

## Local setup

Install [Go](https://go.dev/dl/), [golangci-lint](https://golangci-lint.run/docs/welcome/install/), [actionlint](https://github.com/rhysd/actionlint/blob/main/docs/install.md), [ShellCheck](https://github.com/koalaman/shellcheck#installing), [zizmor](https://docs.zizmor.sh/installation/) and [Node.js](https://nodejs.org/). On Windows:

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

The page loads its data with a request, so open it through any local web server, not as a file. Add `?season=winter`, `spring`, `summer` or `autumn` to the address to see another season.

## Checks

CI runs these on every PR. Run the same commands before pushing:

```powershell
go test ./...
golangci-lint run
actionlint
zizmor .
npm run lint
```

`actionlint` checks the shell scripts in workflows too, but skips them without a warning if ShellCheck isn't installed.

`golangci-lint fmt` fixes Go formatting. `npm run fix` fixes what it can in the page files and docs.

## Branch naming

One branch per Jira ticket, named after the key (e.g. `DEE-2`). Small changes with no ticket use `type/short-description`, e.g. `fix/broken-link`.

## Commits

Ticket work is one commit with the key and a brief title: `DEE-123 Brief title`. Anything else gets a past-tense title and one commit per logical change. No body on either.

## Pull requests

- Fill out the PR template.
- CI must pass before merging.
- New architecturally significant decision? Add an ADR to [`docs/adr`](../docs/adr), don't only describe it in a PR.

## Review

Solo for now: self-review before merge. Claude also reviews each PR once, when it opens or leaves draft. Close and reopen the PR to get another review. PRs from forks and Dependabot are skipped, because they don't get the API key. [CODEOWNERS](CODEOWNERS) requests review automatically once a second contributor joins.
