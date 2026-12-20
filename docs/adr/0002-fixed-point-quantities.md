# ADR-0002 — Represent portions and ingredient quantities with fixed-point integers

## Status

Accepted

## Context

Household members can plan different serving sizes, such as 1 and 0.75 portions of the same meal. The [product specification](../spec.md#portions-and-ingredient-quantities) allows hundredths of a portion. Ingredients need thousandths of a unit so that 1 g can be entered as 0.001 kg.

## Decision

Use distinct Go types backed by `int64` with a fixed scale for each. `Portions` counts hundredths of a portion and `Quantity` counts thousandths of the ingredient's unit. A fixed-width integer gives the same range on every target and leaves room for intermediate products when scaling ordinary recipe quantities.

## Alternatives considered

- `float64` simplifies arithmetic but cannot represent some allowed inputs, such as 0.01, exactly.
- A decimal library supports more flexible precision than these two fixed scales require and adds a dependency.
- Plain `int64` values use the same storage but let callers interchange the two scales without a compiler error.

## Consequences

Allowed inputs within range have exact representations. For example, scaling 300 g from 4 portions to 1.75 portions gives 131.25 g, stored as `131250`.

Mixed arithmetic requires explicit conversions. The types alone cannot enforce positivity or prevent overflow during multiplication. Division can still produce a remainder, as when splitting 100 g into three equal portions. The rounding policy remains open in the [implementation plan](../implementation-plan.md#unresolved-decisions).
