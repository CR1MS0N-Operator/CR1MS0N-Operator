# Architecture decision records

Architecture decision records (ADRs) capture why the profile repository is built the way it is. Operational steps belong in the runbooks; ADRs record durable decisions, tradeoffs, consequences, and the implementation evidence that grounds them.

## Index

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-separate-source-and-generated-feed.md) | Keep reviewed source separate from generated feed output | Accepted |
| [0002](0002-validate-untrusted-feed-inputs.md) | Validate untrusted feed inputs and fail closed before rendering | Accepted |
| [0003](0003-azrael-security-canonical-research-catalog.md) | Use Azrael Security as the canonical public research catalog | Accepted |

## Format

Each ADR uses this structure:

```markdown
# ADR NNNN: Title

## Status

Accepted — YYYY-MM-DD

## Context

The forces, constraints, and problem being decided.

## Decision

The chosen policy or architecture.

## Consequences

Positive and negative consequences, including operational obligations.

## Alternatives considered

Rejected alternatives and why they do not fit.

## Implementation evidence

Files, tests, workflows, or commits that demonstrate the decision in the current repository.
```

## Maintenance rules

- Add an ADR when a durable architectural or trust-boundary decision is made.
- Update an ADR only to clarify the existing decision or add implementation evidence. If the decision changes, mark it superseded and write the replacement ADR rather than rewriting history.
- Keep ADRs specific and grounded. Name the files, tests, workflows, or commits that implement the decision.
- Do not use ADRs for ephemeral task state, release notes, or step-by-step recovery procedures.
- Update this index in the same pull request as any ADR addition or status change.
