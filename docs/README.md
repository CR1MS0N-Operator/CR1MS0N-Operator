# Documentation

Maintainer documentation for the CR1MS0N-Operator GitHub profile repository.

This repository is small but security-sensitive: [`README.md`](../README.md) is the public GitHub profile, and automation publishes the generated release/research artifacts embedded there. The documentation separates editorial guidance, operating procedures, and architecture decisions so future changes do not blur those boundaries.

## Start here

1. [Profile content guide](PROFILE.md) — what the public profile may claim, how project links are selected, and the checklist for editing `README.md`.
2. [Daily profile feed](PROFILE_FEED.md) — source rules, generation/publication flow, local verification, and recovery for the automated digest.
3. [Maintenance runbook](MAINTENANCE.md) — validation matrix and safe-change procedure for copy, generator, workflow, and publishing-boundary changes.
4. [Architecture decision records](adr/README.md) — the accepted decisions behind the generated-feed boundary, input validation, and canonical research catalog.

## Document map

| Document | Purpose | Update it when |
| --- | --- | --- |
| [`README.md`](../README.md) | Public profile page and curated project narrative | Positioning, project selection, certifications, or profile links change |
| [Profile content guide](PROFILE.md) | Editorial rules, public-link policy, and README review checklist | Profile structure or link policy changes |
| [Daily profile feed](PROFILE_FEED.md) | Operational reference for feed sources, validation, publishing, and recovery | Generator behavior, sources, workflow behavior, or recovery procedure changes |
| [Maintenance runbook](MAINTENANCE.md) | Safe-change matrix, validation commands, and documentation-sync triggers | Maintenance procedure or validation requirements change |
| [Architecture decision records](adr/README.md) | Durable rationale and tradeoffs behind the feed architecture | A decision is made, superseded, or reversed |
| [`SECURITY.md`](../SECURITY.md) | Vulnerability reporting and security invariants | Trust boundaries, credentials, publication permissions, or scan policy changes |
| [`BRANCH_PROTECTION.md`](../.github/BRANCH_PROTECTION.md) | Intended branch-protection configuration | Branch strategy or protection requirements change |
| [`AGENTS.md`](../AGENTS.md) and [`CLAUDE.md`](../CLAUDE.md) | Agent-specific repository rules and command references | Agent workflow, language policy, or command requirements change |

## Documentation contract

- Keep maintainer documentation in `main` so it is reviewed with the source it describes.
- Update documentation in the same pull request as the behavior, workflow, or public claim it describes.
- Describe what is implemented. Label planned or retired behavior explicitly instead of letting it read as current.
- Never treat generated feed output as source: do not commit it to `main`, hand-edit it on `profile-feed`, or copy local `.profile-feed/` output into the repository.
- Do not publish credentials, private infrastructure details, unverifiable metrics, or invented claims.
- Verify repository visibility and archive status live before adding a project link. Never use the archived `security-research` repository as a profile or feed destination.
- Put operating procedure in the operational docs and enduring rationale in ADRs; do not use an ADR as a runbook or a runbook as a decision record.

## Wiki posture

In-repo documentation is canonical because it is versioned and reviewed alongside the source it describes, with validation running in the same repository workflow. A GitHub wiki must not become a parallel source of truth for this repository. If wiki pages are used later for narrative guides, screenshots, videos, or onboarding material, they should link back to the canonical documents here rather than duplicating operational rules.

## Choosing where a note belongs

| Information | Canonical location |
| --- | --- |
| A visitor-facing claim, project description, or public profile link | [`README.md`](../README.md), checked against [PROFILE.md](PROFILE.md) |
| Feed source eligibility, validation, publication, or recovery | [PROFILE_FEED.md](PROFILE_FEED.md) |
| A repeatable maintenance or validation procedure | [MAINTENANCE.md](MAINTENANCE.md) |
| Why a boundary or tradeoff exists | A new or updated [ADR](adr/README.md) |
| Vulnerability reporting or a security invariant | [`SECURITY.md`](../SECURITY.md) |
| Agent-only workflow constraints | [`AGENTS.md`](../AGENTS.md) and [`CLAUDE.md`](../CLAUDE.md) |

## Writing standard

- Use exact project and component names, and keep descriptions grounded in the canonical repository or site they reference.
- Distinguish current implementation from planned work; do not describe aspirations as shipped capability.
- Prefer stable canonical links over branch-, commit-, or generated-artifact URLs unless the generated artifact is the intended destination.
- Do not pin live operational facts that should be resolved at runtime, such as repository visibility, package versions, service availability, or deployment state. Record the rule and the check instead.
- Keep the public README concise. Long-form maintainer detail belongs here, not on the profile page.

When adding, renaming, or retiring a document, update this index and the cross-links from the affected operational documents in the same change.
