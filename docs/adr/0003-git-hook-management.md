# ADR-0003 — Run shared checks with prek

## Status

Superseded in part by [ADR-0004](0004-go-static-analysis.md).
Only the separate Go vet step changed. The decision to use prek still applies.

## Context

Developers need fast checks on staged files while preserving unstaged edits.
Pull requests must check all tracked files even when contributors skip local hooks.
Separate local installs and CI commands can drift to different linter versions.

## Decision

Use prek with `.pre-commit-config.yaml` for both paths. Pin yamllint and
actionlint by release in that file. Run gofmt from the Go toolchain.
Give the three independent checks equal priority so they can run concurrently.
Keep Go vet and tests as separate CI steps.

## Alternatives considered

Lefthook supports parallel commands and passed our partial staging tests.
Keeping it would require managing tool installations and matching their versions
in CI separately. A shared setup script could do this at the cost of more code.

## Consequences

The first run needs network access to prepare hook environments. Later runs
reuse cached tools. Review changes to remote hooks as executable code.
The YAML format lets Dependabot discover hook revisions. Update the prek
runner separately in the setup instructions and CI, and keep the minimum
version in the hook configuration compatible.
