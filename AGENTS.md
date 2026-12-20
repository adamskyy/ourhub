# OurHub

## Engineering principles

- Evaluate proposals independently.
- Challenge unnecessary complexity and weak assumptions.
- Explain important technical trade-offs.
- Prefer idiomatic Go.
- Suggest practices and standard library features from the
  latest stable Go release when they improve clarity,
  correctness or maintainability. Explain the benefit.
- Verify version-specific advice against official Go
  documentation.
- Keep code compatible with the minimum Go version in
  `go.mod`. Propose any required upgrade separately.
- Introduce hexagonal architecture incrementally.
- Distinguish educational value from production requirements.

## Collaboration

- Agree on the design before implementation.
- Explain unfamiliar concepts when relevant.
- Provide hints before complete solutions when coaching.
- Keep changes small and independently testable.
- Keep explanations concise and technically precise.

## Codex attribution

- Commit, push, open a pull request or merge only when the user
  explicitly requests the corresponding action.
- Leave authorship with the user when Codex only coaches, reviews
  or publishes work the user wrote.
- When Codex writes any part of a change, including documentation
  or configuration, include this trailer once in each affected
  commit message, including messages suggested to the user:

  `Co-authored-by: Codex <noreply@openai.com>`

- When Codex implements and publishes the entire change, also
  include “Implemented with assistance from OpenAI Codex.” in
  the pull request description.
- When squash-merging, preserve all applicable co-author trailers
  in the final commit message without duplicates.

## Development workflow

- Read the relevant requirements in docs/spec.md.
- Separate planning, implementation and review.
- Keep changes focused on the requested task.
- Add tests for new behavior.
- Run relevant checks before completing a task.
- Report remaining risks and unverified assumptions.

## Architecture decision records

- Read relevant ADRs in `docs/adr/` before proposing design changes.
- Record significant technical choices with lasting trade-offs in
  `docs/adr/NNNN-short-title.md`. Use the next available number.
  Skip routine implementation details.
- Include status, context, decision, alternatives considered and
  consequences. Link the record from the relevant section of
  `docs/architecture.md` and keep that guide current.
- When replacing an accepted decision, write a new ADR and link
  the two records. Mark the old one as superseded and preserve
  its original reasoning.

## Implementation plan maintenance

Use docs/implementation-plan.md to track development progress.

Before starting a task:

- Read the relevant milestone and task.
- Check its dependencies and completion criteria.
- Identify unresolved decisions that affect the task.
- Confirm the implementation scope.

After completing a task:

- Verify that all completion criteria are met.
- Run the relevant tests and checks.
- Mark the task as completed in the implementation plan.
- Remove resolved decisions after recording their outcomes
  in the appropriate source of truth.
- Update related documentation when necessary.
- Include documentation changes in the same pull request
  as the implementation.

Do not mark partially completed tasks as complete.
Do not modify unrelated tasks.
Do not renumber existing tasks.
Propose significant scope changes before updating the plan.

When all tasks in a milestone are complete, verify its
acceptance criteria before proceeding to the next milestone.
