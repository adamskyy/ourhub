# OurHub architecture

## Overview

OurHub is a modular monolith. One Go server serves the web client and a JSON API on the same origin. One PostgreSQL database stores application data and browser sessions. Each household is a separate access boundary. The first deployment serves two people. The same design supports additional households.

This document defines technical boundaries. The [product specification](spec.md) defines release behavior and acceptance tests. The paths below describe the planned repository.

## Technology stack

| Area | Decision and reason |
| --- | --- |
| Client | React and TypeScript for one responsive web client. Tailwind CSS and shadcn/ui provide styles and components for phone and desktop layouts. Vite builds the client. |
| Server | Go with `net/http` and `encoding/json`. The current API needs only standard HTTP routing and JSON. |
| Storage | PostgreSQL on Neon. Foreign keys, unique constraints, transactions, and joins fit the household data and future finance module. Local development uses the same database engine. |
| Identity | Google Identity Services verifies the member's Google identity. Go validates the result and manages the OurHub session. |
| Delivery | Cloud Run runs one container. Artifact Registry stores the image. Terraform defines infrastructure. GitHub Actions runs checks and deploys releases. |

```mermaid
flowchart LR
    Browser["Browser · React client"]
    Google["Google Identity Services"]
    App["Cloud Run · Go server"]
    DB[("Neon PostgreSQL")]
    Browser -->|Sign in| Google
    Google -->|Sign-in credential via browser| Browser
    Browser -->|HTTPS · web files and JSON API| App
    App -->|SQL over TLS| DB
```

## Module boundaries

| Module | Responsibility |
| --- | --- |
| Identity | Map a verified external identity to an OurHub user. Create, resolve, expire, and revoke browser sessions. |
| Household | Own households, time zones, member profiles, and membership checks. |
| Meals | Own recipes and weekly plans. Supply ingredient quantities for a planned week. Planned meals use the latest recipe. |
| Shopping | Own regular products, list generation, manual changes, and purchase state. Read meal requirements through the meals module. Regenerate on request. |
| Chores | Own schedules and occurrences. Keep the original occurrence date when a member changes its due date. |
| Activity | Own the event format, append operation, and history query. Keep the actor ID and display name at the time of the event. |

## Ports and Adapters

Keep the rules and use cases inside each module. Expose a use case as a Go method. An incoming adapter, such as an HTTP handler, translates a request and calls that method. When a use case needs storage or an external service, define a small interface (a port) in the package that consumes it. An outgoing adapter implements the interface.

- Dependencies point toward the core. Keep HTTP types, SQL transactions, and Google SDK types in adapters.
- Use direct Go calls between modules. Each module controls writes to its own data. Wire concrete dependencies in `backend/cmd/ourhub`. Add ports as use cases need them.
- Make transaction guarantees part of the port contract. For example, the shopping adapter checks the item version, saves the purchase, advances the list version, and calls the activity append operation within **one PostgreSQL transaction**. Return success only after commit.

## Repository structure

[ADR-0001](adr/0001-backend-module-layout.md) explains why the Go module lives in `backend/`.

Local commits and pull requests share the file checks in `.pre-commit-config.yaml`.
[ADR-0003](adr/0003-git-hook-management.md) explains how prek manages these checks.
The [commit message check](../README.md#commit-messages-and-pull-requests) runs
commitlint on the proposed message locally and on the PR commit range in CI.
CI runs [golangci-lint with `govet`](adr/0004-go-static-analysis.md) and Go tests in separate jobs.

| Path | Contents |
| --- | --- |
| `backend/go.mod` | Single Go module `github.com/adamskyy/ourhub/backend` with Go 1.27.0 as the minimum version. |
| `backend/cmd/ourhub/` | Server startup and dependency wiring. |
| `backend/internal/{identity,household,meals,shopping,chores,activity}/` | Feature packages and their tests. Add HTTP and storage adapter subpackages as needed. |
| `db/migrations/` | Ordered SQL migrations shared by local development, CI, and production. |
| `web/` | React source, feature screens, shared components, and browser tests. |
| `infra/`, `.github/workflows/` | Terraform configuration and GitHub Actions workflows. |
| `docs/` | Product requirements, architecture guide and implementation plan. |
| `docs/adr/` | Architecture decision records (ADRs) and their rationale. |

## Portions and ingredient quantities

The backend uses two distinct Go types backed by `int64` to represent the [specified decimal precision](spec.md#portions-and-ingredient-quantities). [ADR-0002](adr/0002-fixed-point-quantities.md) explains the choice of fixed-point arithmetic and its limits.

| Go type | One integer step | Example |
| --- | --- | --- |
| `Portions` | One hundredth of a portion | 1.75 portions = `175` |
| `Quantity` | One thousandth of the ingredient's unit | 131.25 g = `131250` |

## Authentication and household authorization

1. The browser signs in with Google. The Go identity adapter uses a supported verifier to check the credential signature, issuer, audience, and expiration. For a Google redirect POST, validate the login CSRF token before creating a session. Map Google's stable subject ID to an internal user ID.
2. Create a fresh random session secret per browser with `crypto/rand`. Store its hash, user ID, and expiry in PostgreSQL. Send the secret in a host-only cookie with `Secure`, `HttpOnly`, `SameSite=Lax`, and path `/`. The initial design uses a seven-day absolute lifetime.
3. On each protected request, resolve the cookie to an unexpired session. Separately check membership in the requested household and scope the operation to that household. An OurHub user can belong to several households. Assign the first two memberships manually.
4. Protect authenticated writes, including logout, with an origin check and a session-bound CSRF token. Keep GET requests free of user-requested mutations. Render user content as text and use a content security policy compatible with Google sign-in.
5. On logout, invalidate the session row and clear the cookie. The next request with that session fails. Other browser sessions stay active. Removing a membership withdraws access to that household on the next request.

## Database design and synchronization

- Include the household ID in household-owned records and queries. Use constraints to prevent duplicate business keys and references across households. Apply schema changes through versioned migrations.
- Keep generated shopping quantities separate from manual overrides and removals. Use a stable product ID and unit for aggregation. Preserve overrides, purchase state, and manually added items when the list is generated again.
- Use a list version to check freshness and an item version to detect conflicting edits. Send the desired purchase state. A retry of a successful purchase must not reverse it or create a second event.
- In release one, poll the shopping list version about every five seconds while the screen is visible and online. Fetch the list when its version changes. Show a stale-edit conflict to the member.
- Store chore due dates as calendar dates. Use the household time zone to determine overdue status. Store event times as instants.

## Local development and testing

### Local development modes

Run Go commands such as `go test ./...` from the `backend/` directory.

Start with native Go and Vite in M02. Introduce Docker Compose when PostgreSQL is needed in M03. Keep one `compose.yaml` with a shared PostgreSQL service and two optional profiles. The commands below are planned entry points.

| Mode | Compose command | How to run the application |
| --- | --- | --- |
| Hybrid (M03) | `docker compose up -d db` | Run Go and Vite on the host. Go connects to the published database port on localhost. |
| Fully containerized (M03) | `docker compose --profile dev up --build` | Start PostgreSQL, Go and Vite together. Bind-mount the source. Go rebuilds and restarts on edits. Vite applies hot updates in the browser. |
| Production simulation (M04) | `docker compose --profile sim up --build` | Run the production image against local PostgreSQL. Go serves the compiled React client and API on one origin. Keep Vite and source mounts out of this mode. |

Use the same database volume and production PostgreSQL major version in all modes. Containerized Go connects to `db`. Reuse the same migrations everywhere. In the fully containerized mode, wait for database readiness and apply pending migrations before Go starts.

In both development modes, Vite proxies `/api/` to Go. Configure the target for the host or the Compose service. Keep container dependencies separate from host dependencies so source mounts do not hide installed packages.

### Production image

Use one multi-stage Dockerfile for local simulation and Cloud Run. Build the React assets and Go binary in separate stages. Include the binary and compiled assets in the runtime image. Keep build tools and reload tools in build or development stages. Reuse the build stages for development where practical. Select the database through runtime configuration.

### Verification

Use two browser profiles for two members.

| Check | Scope |
| --- | --- |
| Go unit tests | Exercise business rules directly. Supply dates and times as inputs when testing date boundaries. |
| HTTP and PostgreSQL integration tests | Use `httptest`, a test identity verifier, and real session storage. Check membership isolation, expiry, logout on one device, stale edits, and transaction rollback. Wire the test verifier only in tests. |
| Browser acceptance tests | Use Playwright with two browser contexts. Run the specification examples, check live updates, and exercise phone and desktop layouts. |
| Deployment smoke test | Check real Google sign-in, session creation, and a household-scoped operation through the deployed URL. |

## Cloud infrastructure and deployment

Use one GCP project and one Cloud Run service with request-based billing and zero minimum instances. Start on Neon Free. Select nearby Cloud Run and Neon regions and measure request latency. Bound the database connection pool per instance and account for Cloud Run scaling.

On a pull request, GitHub Actions runs the relevant checks. For a release, build one container with the Go server and built frontend, then push it to Artifact Registry. Apply compatible database migrations before code that needs them. Terraform deploys the image by digest. Keep Terraform state in a restricted Cloud Storage bucket. Use Workload Identity Federation for short-lived GCP deployment credentials restricted to the release workflow.

## Backup and recovery

Before relying on the app for household plans, configure backups and test a restore to a separate database. Before storing real expenses, verify both agreed finance targets:

- **Maximum data loss:** 24 hours. Check the age of the latest usable recovery point.
- **Maximum time to restore service:** 24 hours. Time a restore, check expenses and their shares, and confirm the application can use the restored data. Invalidate restored browser sessions before reopening access.

Single-zone operation is acceptable. Verify the selected Neon plan's retention and restore capabilities against these targets. An upgrade or a separate backup arrangement needs a decision if the free plan cannot meet them.

## Trade-offs and future work

| Current choice | Trade-off and reason to revisit |
| --- | --- |
| One deployment | Simple releases and transactions. Modules scale together. Measure a bottleneck before splitting a service. |
| Neon PostgreSQL | Preserves SQL integrity and local parity at low idle cost. Cloud SQL would keep storage on GCP at a fixed running cost. Firestore would require more application logic for relationships and financial reports. |
| Google sign-in and database sessions | Adds session and CSRF responsibilities. Gives per-device revocation and locally testable Go behavior. Revisit managed authentication if more sign-in methods become necessary. |
| Online shopping with polling | Simple coordination for two phones. Open screens can keep Neon compute active. Measure usage before changing the update mechanism. |

**Next increment:** add offline shopping edits with a local queue, safe retries, and explicit handling of item conflicts on reconnect.

**Future module:** finance will own expenses, receipt imports, recurring expenses, weighted settlements, and reports. Use exact monetary amounts, stable import and occurrence keys, and transactional settlement writes. Preserve the shares used for past settlements. Add its schema and adapters when finance work begins.
