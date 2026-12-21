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

The first run downloads and caches yamllint and actionlint. Go provides gofmt.
Git runs the checks in parallel on staged files before each commit.
Use `prek run` to test the staged changes without committing.
The hook checks Go formatting, YAML style and GitHub Actions workflows.
Fix any reported issues and stage the corrections before retrying.
If you use VS Code, install [EditorConfig](https://marketplace.visualstudio.com/items?itemName=EditorConfig.EditorConfig)
to apply the repository's whitespace settings on save.

CI runs the same hooks on all tracked files. Run the remaining Go checks from the repository root.

```sh
cd backend
go vet ./...
go test ./...
```

## Dependency updates

Dependabot checks GitHub Actions, Go modules and remote hooks weekly.
Security alerts and security updates are enabled. Review the release notes
and diff, then merge manually only after CI passes. Keep auto-merge off.

Update Go (including gofmt) and prek manually. Keep the prek versions
in this guide and CI in sync, and check that the hook configuration
still declares a compatible minimum version.

## First increment

G1 starts with scaling an ingredient for a planned meal. A recipe for four uses 300 g of rice. Two portions require 150 g. Six require 450 g.

The next increment combines quantities for matching products and units. Another meal that requires 100 g of rice brings the two-portion example to 250 g.
