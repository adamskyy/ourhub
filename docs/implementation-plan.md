# OurHub implementation plan

Release 1 includes 10 milestones and 53 tasks. Finance and offline editing are outside this release.

Use the [product specification](spec.md) for requirements and [acceptance tests](spec.md#acceptance-tests). Use the [architecture](architecture.md) for technical boundaries and deployment details.

Work in milestone order. Aim for one focused session and one pull request per task. Check a task when its completion criteria are met, new behavior has tests, and relevant checks pass. Verify the milestone acceptance criteria before moving on.

## Milestone overview

| Milestone | Deliverable | Requirements | Depends on | Tasks |
| --- | --- | --- | --- | --- |
| [M01](#m01-shopping-calculation) | Shopping calculation | G1 | None | T01–T04 (including T02a–T02e) |
| [M02](#m02-local-web-application) | Local web application | G1 | M01 | T05–T08 |
| [M03](#m03-accounts-and-household) | Accounts and household | H1 | M02 | T09–T15 |
| [M04](#m04-first-cloud-deployment) | First cloud deployment | H1 | M03 | T16–T20 |
| [M05](#m05-recipes) | Recipes | M1, H1 | M03 | T21–T25 |
| [M06](#m06-weekly-meal-planning-and-activity) | Weekly meal planning and activity | M2, L1, H1 | M05 | T26–T30 |
| [M07](#m07-shopping-list-generation) | Shopping list generation | G1 | M01, M05, M06 | T31–T35 |
| [M08](#m08-shared-shopping) | Shared shopping | G2, L1 | M06, M07 | T36–T41 |
| [M09](#m09-chores) | Chores | C1, C2, L1 | M03, M06 | T42–T46 |
| [M10](#m10-release-verification-and-recovery) | Release verification and recovery | All | M01–M09 | T47–T48 |

Resolve [open decisions](#unresolved-decisions) before the affected tasks. Add packages, ports and adapters only when a task needs them.

## M01 Shopping calculation

- [x] **T01** Initialize the Go module and scale an ingredient. A four-portion recipe with 300 g of rice gives 150 g for two portions and 450 g for six.
- [x] **T02** Configure GitHub Actions. Pull requests check formatting and run `go vet ./...` and `go test ./...`.
- [x] **T02a** Add local pre-commit checks and extend the T02 workflow.
  1. Set whitespace and indentation rules in `.editorconfig`. Document how to install the tools and enable prek in a fresh clone.
  2. Run fast checks in parallel on staged files. Use `gofmt` for Go, `yamllint` for YAML and `actionlint` for GitHub Actions workflows. Leave unstaged edits untouched.
  3. Run the same checks across all relevant files on pull requests, even when local hooks were skipped. Keep Go vet and tests in CI.
  4. Verify that unformatted Go, trailing whitespace in YAML and a misplaced workflow key each fail locally and in CI. Correct the examples and verify both pass.
- [x] **T02b** Configure Dependabot after T02a.
  1. Check GitHub Actions, Go modules in `backend/` and remote hook revisions in `.pre-commit-config.yaml` weekly for version updates. Enable Dependabot alerts and security updates.
  2. Verify that Dependabot successfully scans all three ecosystems. Require manual review of dependency updates and passing CI before merging. Keep automatic merging disabled.
  3. Document how to review updates and which tools still need manual updates.
  4. Set `cache-dependency-path` to `backend/go.mod` in both Go setup steps. Verify that neither CI job reports a missing dependency file.
- [x] **T02c** Add repository and documentation checks after T02a.
  1. Use prek to detect oversized additions, case-conflicting paths and executable scripts without a shebang. Document the size limit and any exceptions.
  2. Add typos and markdownlint. Verify representative failures and corrections locally and confirm the corrected files pass PR CI.
  3. The CI lint step took [17 seconds before](https://github.com/adamskyy/ourhub/actions/runs/50705435723/job/156463759516) and [19 seconds after](https://github.com/adamskyy/ourhub/actions/runs/50715577037/job/156495836643) adding the hooks. Keep prek environments uncached in CI for now. A single two-second difference does not justify maintaining a cache.
- [x] **T02d** Add Go static analysis and security checks after T02a.
  1. Pin a Go-compatible version of `golangci-lint`. Start with its default linters. Run it from `backend/` in PR CI and document the same on-demand local command. Verify an unchecked error fails lint and its correction passes. Review overlap with `go vet` before changing existing checks.
  2. Run Gitleaks on staged changes through prek. Verify that a synthetic secret blocks the commit, the output redacts it and the corrected change passes. Keep `prek run --all-files` in PR CI. The Gitleaks hook only scans staged changes, so rely on GitHub push protection and secret scanning for remote coverage.
  3. Run `govulncheck ./...` from `backend/` on pull requests and on a schedule. Verify both triggers and document how to investigate findings.
  4. Report Go statement coverage by function in PR CI and publish an HTML artifact without enforcing a minimum. Document local generation and interpretation. Verify that adding a test turns an uncovered statement green.
- [x] **T02e** Enforce commit conventions and protect `main` after T02a–T02d.
  1. Validate Conventional Commits with commitlint at the `commit-msg` stage and in PR CI. Test valid and invalid messages.
  2. Require pull requests and passing checks on `main`. Verify that a failing check prevents merging and that a corrected pull request satisfies the rules.
- [ ] **T03** Validate portions and quantities. Tests cover invalid inputs and the agreed precision and rounding rules.
- [ ] **T04** Combine quantities by product and unit. Matching entries add up. Different products or units stay separate.

**Acceptance** — Table-driven tests produce 250 g from 150 g and 100 g of rice without HTTP or storage. A failing test fails CI.

**Learn** — Go modules, named types, functions, errors, maps, table-driven tests, Git hooks and CI.

## M02 Local web application

- [ ] **T05** Add a Go server and calculation endpoint. A valid JSON request returns the calculated quantity.
- [ ] **T06** Validate HTTP requests. Malformed JSON and invalid business inputs return appropriate errors in handler tests.
- [ ] **T07** Build a temporary React and TypeScript form with Vite. Users can enter quantities and portions and see the server result.
  - Add ESLint and a formatter under `web/`. Align formatting with `.editorconfig` and extend T02a's prek configuration to check staged frontend files. Verify a lint error and a formatting error each block a commit. Document setup and local commands.
- [ ] **T08** Serve the built client and API from one Go origin. CI runs the T07 lint and formatting checks across the frontend, checks TypeScript, builds the client and runs a Playwright calculation test.

**Acceptance** — Run Go and Vite natively without Docker. Verify the Vite API proxy, the 150 g and 450 g examples and a clear error for invalid input. Check phone and desktop layouts.

**Learn** — Go HTTP handlers, JSON, `httptest`, incoming adapters, React forms and same-origin delivery.

## M03 Accounts and household

- [ ] **T09** Introduce Docker Compose and ordered SQL migrations in two steps. Document both [development modes](architecture.md#local-development-modes).
  1. Start PostgreSQL in Compose. Initialize an empty database and verify that native Go and Vite work in hybrid mode.
  2. Add the development profile. One command starts PostgreSQL, applies migrations and starts Go and Vite with mounted source. Verify automatic Go restart and Vite hot updates after edits.
- [ ] **T10** Create users, households and memberships. Local setup assigns two members to one household. Constraints reject invalid references.
- [ ] **T11** Add a Google identity verification port and adapter. The same verified subject resolves to one user. Only tests can use the test verifier.
- [ ] **T12** Create and resolve browser sessions. PostgreSQL stores session hashes. Valid sessions identify users. Unknown and expired sessions fail.
- [ ] **T13** Protect the household endpoint. Members can read their household. Non-members and members of another household cannot.
- [ ] **T14** Protect authenticated writes and implement logout. Invalid origins and CSRF tokens fail. Logout revokes only the current session.
- [ ] **T15** Add sign-in and the household view. Both members can sign in locally and see the same household. CI runs authentication tests with PostgreSQL.

**Acceptance** — Verify the same household data in hybrid and fully containerized modes. Two accounts share access. Removing a membership blocks the next household request. Logging out on one device leaves the other session active.

**Learn** — Compose profiles, service networking, bind mounts, SQL constraints and migrations, consumer-defined ports, PostgreSQL adapters, authentication, authorization and session tests.

## M04 First cloud deployment

- [ ] **T16** Build the production image with a multi-stage Dockerfile. Run the [production simulation](architecture.md#local-development-modes) in Compose. With Vite stopped, load the compiled React client from Go and verify a household API request against local PostgreSQL.
- [ ] **T17** Set up restricted Terraform state, GCP resources and service identities. Terraform can manage the resources and passes validation in CI.
- [ ] **T18** Configure Neon, secrets, migrations and connection limits. The release configuration requires TLS and sets a connection pool limit.
- [ ] **T19** Configure GitHub Actions and Workload Identity Federation. The release workflow uses short-lived credentials, applies compatible migrations and deploys a selected image by digest.
- [ ] **T20** Verify the deployed database connection over TLS and configure Google sign-in for the deployed origin. Both members can sign in, access the correct household and sign out at the deployed URL.

**Acceptance** — One Cloud Run service serves the client and API with zero minimum instances. Record cold and warm request latency and connection use. Restore a compatible earlier revision. Use test data until T48 passes.

**Learn** — Multi-stage builds, runtime configuration, Artifact Registry, Cloud Run, Terraform state, IAM, secrets, managed PostgreSQL and rollback.

## M05 Recipes

- [ ] **T21** Add household product lookup, creation and unit selection. Members can reuse the same product ID across recipes.
- [ ] **T22** Save and retrieve a recipe with its name, portions and preparation instructions.
- [ ] **T23** Add ingredient entry and display. A saved recipe can contain several ingredients with valid quantities and units.
- [ ] **T24** Store and display calories, protein, carbohydrates and fat per portion.
- [ ] **T25** Add recipe browsing and editing. Member B can edit a recipe created by Member A. Both see the update.

**Acceptance** — All M1 fields survive a restart. An invalid ingredient rolls back the full save. Tests reject cross-household reads and product references.

**Learn** — Multi-table writes, transactions, storage ports, foreign keys and forms with repeated fields.

## M06 Weekly meal planning and activity

- [ ] **T26** Calculate the household week and display seven rows from Monday to Sunday. Test month and year boundaries.
- [ ] **T27** Add activity storage and a history query. Each event retains the actor ID, original display name, action, affected item and time.
- [ ] **T28** Save a planned meal with a recipe, portions and cook. The meal appears on the selected day with one event in the same transaction.
- [ ] **T29** Let either member change or remove a meal. Each change adds an event and preserves earlier history.
- [ ] **T30** Display activity history. A two-member browser test shows the newest event first with all required details.

**Acceptance** — Both members can change the week. Planned meals use the latest recipe. Invalid cook or recipe references fail. If the event write fails, the plan stays unchanged.

**Learn** — Calendar dates, joins, direct calls between modules, atomic changes and event ordering.

## M07 Shopping list generation

- [ ] **T31** Expose weekly ingredient requirements from the meals module. Shopping can read recipe quantities and planned portions for the selected week.
- [ ] **T32** Apply the M01 calculation to all meals in the week. Matching ingredients combine across recipes.
- [ ] **T33** Add shared regular products. Both members can add, edit and remove products with quantities and units.
- [ ] **T34** Generate and save the weekly list on request. The result combines planned ingredients and regular products by product ID and unit.
- [ ] **T35** Add the shopping screen and generation action. The rice acceptance test passes in Playwright. Retire the temporary calculation form.

**Acceptance** — The rice example produces one 250 g entry. Repeated generation leaves quantities unchanged for identical inputs. Test an empty plan, distinct units, regular products and recipe edits before generation.

**Learn** — Reuse of Go business rules, module ownership, aggregation, persistence and idempotent generation.

## M08 Shared shopping

- [ ] **T36** Add manual items. Both members can see them after regeneration.
- [ ] **T37** Add quantity overrides and removals. Regeneration preserves both.
- [ ] **T38** Implement purchase and reversal. Each successful state change commits with one activity event.
- [ ] **T39** Add item and list versions. Stale edits return a conflict. Retrying a successful purchase preserves its state and creates no extra event.
- [ ] **T40** Poll the list version about every five seconds while visible and online. The second browser shows changes without a reload and reports stale edits.
- [ ] **T41** Complete regeneration tests. The two-member coffee scenario passes in Playwright with manual changes and purchase state preserved.

**Acceptance** — Member B sees one purchased coffee entry after regeneration. Reversal clears the check mark. History shows both actions and original display names, newest first. A failed event write rolls back the item and list versions with the purchase.

**Learn** — Optimistic concurrency, conditional SQL updates, safe retries, polling and conflict feedback.

## M09 Chores

- [ ] **T42** Add one-time chores with a title, due date and assignee. Both members can create and view them. Creation adds an event.
- [ ] **T43** Add weekly schedules and stable occurrence identity. Each scheduled date has one occurrence across successive weeks.
- [ ] **T44** Reschedule or complete one occurrence and record the event. Later occurrences keep their scheduled dates.
- [ ] **T45** Calculate overdue status at household-local midnight after the due date. Open overdue chores remain visible in later weeks.
- [ ] **T46** Complete the chore screen. The two-member Saturday-to-Monday scenario passes in Playwright with controlled application time.

**Acceptance** — The open Saturday chore is overdue on Sunday. Moving it to Monday clears the overdue state. The next occurrence stays on Saturday. Test midnight, daylight saving changes, completed chores and event rollback.

**Learn** — Go time zones, PostgreSQL dates, recurrence, uniqueness constraints and deterministic time tests.

## M10 Release verification and recovery

- [ ] **T47** Run the full Go, PostgreSQL and browser suites and deployment smoke tests. Verify all requirements, mobile usability, household isolation and cloud resource use. Track defects separately.
- [ ] **T48** Configure backups and restore to a separate database. Verify restored data through the application, invalidate restored sessions before reopening access and document release and recovery procedures.

**Acceptance** — All three [specification acceptance tests](spec.md#acceptance-tests) pass. Verify real sign-in, clean migrations, compatible rollback and recovery before household use.

**Learn** — Release verification, regression testing, resource monitoring and database recovery.

## Unresolved decisions

The options below are proposals. Record each decision before the indicated task.

| Before | Decision | Proposed starting point |
| --- | --- | --- |
| T03 | Rounding | Define the result for 100 g divided into three portions. Prefer rounding after aggregation where practical. |
| T07 | Frontend formatter | Evaluate Prettier and Oxfmt for TypeScript, TSX, CSS and JSON. Use the same configuration in the editor, hooks and CI. |
| T09 | PostgreSQL driver and migrations | Use pgx, explicit SQL and a small migration tool. |
| T10 | Identifiers and household time zone | Use database-generated integer IDs and an IANA time zone name. |
| T11 | Initial account setup and local sign-in | Link verified identities to memberships manually. Use real Google sign-in for manual tests. |
| T18 | Cloud regions and connection limits | Compare nearby regions and set limits for the expected instance count. |
| T21 | Product names and units | Require unique normalized names per household. Start with a short unit list. |
| T24 | Missing nutrition values | Require all four values unless the specification permits unknown values. |
| T26 | Week selection and meal layout | Open the current week with direct access to next week. Allow several meals per day without fixed categories. |
| T34 | Weekly list boundaries | Keep a separate list per week. Start each week without previous manual changes. |
| T36 | Manual and generated items with the same key | Combine their contributions in one visible entry. Define how overrides and removals apply. |
| T37 | Changed or missing generated items | Keep overrides, removals and purchase state. Drop untouched items absent from the plan. Decide whether missing purchased items stay visible. Preserve their events. |
| T43 | Recurrence storage and editing | Evaluate on-demand dates with stored exceptions. Ensure older open chores remain discoverable. Defer schedule editing and reopening unless required. |
| T48 | Household recovery targets | Agree on acceptable data loss and restore time. Verify that the backup arrangement meets both. |
