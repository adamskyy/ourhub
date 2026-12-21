# ADR-0004 — Run Go static analysis with golangci-lint

## Status

Accepted. Supersedes the standalone Go vet step in
[ADR-0003](0003-git-hook-management.md).

## Context

`errcheck` caught an ignored `os.Chdir` error that passed tests and vet.
Go 1.27.5 and golangci-lint v2.16.0 shared 34 of 35 active vet analyzers.
The only standalone check missing from `govet` was `loopclosure`, which
[doesn't apply to our Go version](https://go.dev/doc/go1.22#vet).

## Decision

Run golangci-lint with `govet` from `backend/` on pull requests and on demand
locally. Pin the release in [CI](../../.github/workflows/ci.yaml).

## Alternatives considered

Keeping standalone vet would pick up new Go checks immediately but repeat
most analysis.

## Consequences

Match the local linter to CI manually. Recheck analyzer coverage when
upgrading Go or golangci-lint.
