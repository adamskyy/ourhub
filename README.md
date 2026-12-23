# OurHub

A mobile-friendly web app for two household members to plan meals, share a shopping list and manage chores.

[Release 1 requirements and acceptance examples](docs/spec.md)

## Status

Design stage. There is no runnable application yet.

## Technical direction

One repository will contain a Go API and a React client written in TypeScript. Develop locally first. Google Cloud is the deployment target.

Keep business rules independent of the delivery and storage mechanisms. The same shopping calculation should run in a Go test and in a request handler.

## Local checks

Install the Go version specified in [backend/go.mod](backend/go.mod) or later.
Install [uv](https://docs.astral.sh/uv/getting-started/installation/) and run
`uv tool install prek==0.6.1` once. In each fresh clone, run these commands
from the repository root.

```sh
prek install
prek run --all-files
```

The first run downloads and caches hook tools. Git checks staged files before
each commit. Run `prek run` to check staged files or `prek run -a` to check
all tracked files, as CI does. The file size limit is 500 KiB with no
project-specific exceptions.

Only the trailing whitespace and end-of-file hooks edit files. They preserve
Markdown hard breaks. If a hook changes a file, review the diff, stage the
corrections and retry. All other hooks report issues for you to fix.

If you use VS Code, install [EditorConfig](https://marketplace.visualstudio.com/items?itemName=EditorConfig.EditorConfig)
to apply the repository's whitespace settings on save.

### Commit messages and pull requests

Run `prek install` again in existing clones to register the `commit-msg`
hook. Use [Conventional Commits](https://www.conventionalcommits.org/),
for example `feat: scale rice for two portions`. To test the hook without
creating a commit, run each example from the repository root.

```sh
message=$(mktemp)
echo "added shopping calculation" > "$message"
git hook run commit-msg -- "$message"  # Expect failure.
echo "feat: add shopping calculation" > "$message"
git hook run commit-msg -- "$message"  # Expect success.
rm "$message"
```

CI checks the commits introduced by the pull request. If one fails,
correct that commit's message. Adding another commit leaves the original
message in the range. Keep the commitlint version in
`.pre-commit-config.yaml` and `.github/workflows/ci.yaml` in sync manually.

The [main branch rules](https://github.com/adamskyy/ourhub/rules/30050253)
require an up-to-date pull request with passing `commitlint`, `lint`,
`tests` and `vulncheck` checks.

### Go lint and tests

Install the [golangci-lint release](https://github.com/golangci/golangci-lint/releases)
pinned by `version` under **Run Go static analysis** in [CI](.github/workflows/ci.yaml).
Add the binary to your `PATH`, then run these checks from the repository root.

```sh
cd backend
golangci-lint version
golangci-lint run ./...
go test ./...
```

### Investigate Go vulnerabilities

From `backend/`, run the same scan as [CI](.github/workflows/govulncheck.yaml).

```sh
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

For each finding, identify the affected package and follow the call stack
from OurHub code to the vulnerable function. For the full stack, add
`-show traces` before `./...`. Upgrade the dependency to a listed fixed
version, or update the Go toolchain for a standard library finding.
Rerun the scan and `go test ./...` to verify the fix.

### Go test coverage

Download and extract the `go-coverage` artifact from a pull request's CI run,
or generate the same report locally from `backend/`.

```sh
go test -coverprofile=coverage.txt ./...
go tool cover -func=coverage.txt
go tool cover -html=coverage.txt -o coverage.html
```

Open `coverage.html` in a browser and select a file. Green marks statements
the tests ran. Red marks statements they missed. Start with red error paths
and boundary cases. Even 100% coverage can miss incorrect results if tests
never check them. CI reports coverage without enforcing a minimum.

## Dependency updates

Dependabot checks GitHub Actions, Go modules and remote hooks weekly.
Security alerts and security updates are enabled. Review the release notes
and diff, then merge manually only after CI passes. Keep auto-merge off.

Update Go (including gofmt) and prek manually. Keep the prek versions
in this guide and CI in sync, and check that the hook configuration
still declares a compatible minimum version.

Dependabot updates the Action. Update the linter pin manually, install the
matching release locally and rerun the [Go checks](#go-lint-and-tests).

## First increment

G1 starts with scaling an ingredient for a planned meal. A recipe for four uses 300 g of rice. Two portions require 150 g. Six require 450 g.

The next increment combines quantities for matching products and units. Another meal that requires 100 g of rice brings the two-portion example to 250 g.
