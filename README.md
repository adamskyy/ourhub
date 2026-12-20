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
On macOS with Homebrew, run these commands from the repository root in each fresh clone.

```sh
brew install lefthook yamllint actionlint
lefthook install
lefthook run pre-commit --all-files
```

Git now runs the checks in parallel on staged files before each commit.
Use `lefthook run pre-commit` to test the staged changes without committing.
The hook checks Go formatting, YAML style and GitHub Actions workflows.
Fix any reported issues and stage the corrections before retrying.
If you use VS Code, install [EditorConfig](https://marketplace.visualstudio.com/items?itemName=EditorConfig.EditorConfig)
to apply the repository's whitespace settings on save.

To run the checks directly, start at the repository root.

```sh
yamllint .
actionlint
cd backend
gofmt -d .
go vet ./...
go test ./...
```

## First increment

G1 starts with scaling an ingredient for a planned meal. A recipe for four uses 300 g of rice. Two portions require 150 g. Six require 450 g.

The next increment combines quantities for matching products and units. Another meal that requires 100 g of rice brings the two-portion example to 250 g.
