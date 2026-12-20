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

## Development workflow

- Read the relevant requirements in docs/spec.md.
- Separate planning, implementation and review.
- Keep changes focused on the requested task.
- Add tests for new behavior.
- Run relevant checks before completing a task.
- Report remaining risks and unverified assumptions.