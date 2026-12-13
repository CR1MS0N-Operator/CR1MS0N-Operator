# ADR 0003: Use Azrael Security as the canonical public research catalog

## Status

Accepted — 2026-12-01

## Context

The first feed implementation read a publication catalog from the `security-research` GitHub repository. The public research presentation later moved to Azrael Security, and `security-research` was archived because its content had moved. Continuing to use the old repository as the feed or profile destination would send visitors to the wrong canonical source and could couple public output to repository visibility that is not part of the public contract.

The profile feed needs a machine-readable publication catalog with stable public URLs. Human visitors also need polished research pages, while raw Markdown remains useful as a canonical source format.

## Decision

- The canonical machine-readable research source is the deployed Azrael Security catalog at `https://azraelsecurity.vercel.app/research/publications.json`.
- Each catalog entry's `url` points to site-hosted raw Markdown under `https://azraelsecurity.vercel.app/research/`; an optional `summary_url` points to a published executive report under the same site-hosted research boundary.
- The site-hosted Markdown is the public canonical source for feed purposes. A source edit or commit is not a publication event until it is represented in the deployed catalog.
- Human-facing profile research links also use Azrael Security rather than `security-research`.
- `security-research` must not be reintroduced as a profile or feed destination; feed inclusion requires publication through the Azrael Security catalog.
- A missing or malformed catalog fails the refresh; a valid empty `publications` array renders an honest empty state.

## Consequences

Positive consequences:

- Public research links survive repository restructuring and do not depend on the visibility of a source repository.
- Raw research, executive reports, and the machine-readable catalog share one public boundary.
- The archived `security-research` repository cannot accidentally become the public face of current research.
- Catalog validation gives the feed deterministic publication semantics.

Costs and obligations:

- Feed freshness depends on the Azrael Security deployment being available and correctly deployed.
- Research publication requires an explicit catalog entry; committing Markdown alone is not enough.
- The schema must remain compatible with the generator or be migrated deliberately with tests and documentation.
- Executive-report selection remains an editorial workflow; automation does not invent or promote reports on its own.

## Alternatives considered

- **Keep `security-research` as canonical:** rejected because it is archived and no longer represents the intended public reader experience.
- **Treat GitHub commits or file edits as publication events:** rejected because a commit is not proof that research is ready for public presentation.
- **Scrape the rendered research index:** rejected because HTML scraping is brittle and less explicit than a machine-readable catalog.
- **Link directly to a private or archived source repository:** rejected because repository access and archive state are not the public research contract.

## Implementation evidence

- [`cmd/profile-feed/main.go`](../../cmd/profile-feed/main.go) defines the Azrael Security catalog URL and validates research URLs under the site-hosted `/research/` boundary.
- [`cmd/profile-feed/main_test.go`](../../cmd/profile-feed/main_test.go) covers catalog shape, date, host/path validation, future entries, sorting, deduplication, and credential isolation.
- [`README.md`](../../README.md) links research to Azrael Security pages rather than `security-research`.
- [PROFILE_FEED.md](../PROFILE_FEED.md) documents the deployed catalog requirement and recovery behavior.
- The migration landed in commit [`776f5f7`](https://github.com/CR1MS0N-Operator/CR1MS0N-Operator/commit/776f5f7f1081a7c6255ab44433241e6324f8407b), which repointed the profile and feed from the retired repository catalog to the Azrael Security catalog.
