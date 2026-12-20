# ADR-0001 — Keep one Go module in the backend directory

## Status

Accepted

## Context

OurHub hosts a Go server and a TypeScript client in one repository. We want each application's source and tooling to be easy to locate. The backend features ship together and share a dependency set.

## Decision

Place the Go module in `backend/` alongside the client directory `web/`. Use the module path `github.com/adamskyy/ourhub/backend` to match its location. Keep server startup in `backend/cmd/ourhub/` and feature packages under `backend/internal/`.

## Alternatives considered

Keeping `go.mod` at the repository root would let developers run Go commands there. It would also put Go-specific directories such as `cmd/` and `internal/` alongside the client, infrastructure and documentation. We prefer grouping the server files under one directory.

## Consequences

All backend packages share one module path prefix and one set of dependency requirements. Developers and CI must account for the module directory when running Go commands. For example, run `go test ./...` from `backend/`.
