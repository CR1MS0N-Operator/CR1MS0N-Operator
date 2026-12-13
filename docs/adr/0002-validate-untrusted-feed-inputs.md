# ADR 0002: Validate untrusted feed inputs and fail closed before rendering

## Status

Accepted — 2026-11-22

## Context

The feed generator consumes data it does not control: GitHub repository and release metadata, plus the deployed Azrael Security publication catalog. That data is rendered into Markdown and SVG artifacts embedded on a public profile. Treating it as trusted would create several risks:

- private or forked repositories could be exposed through release enumeration;
- malformed or hostile titles could inject Markdown or SVG markup;
- URLs could point outside the intended release and research boundaries;
- the workflow token could leak to a non-GitHub host;
- transient source failures could replace a good snapshot with partial or misleading output.

The generator also runs unattended, so validation policy must be deterministic and visible rather than dependent on operator judgment during each refresh.

## Decision

Validate every feed input before rendering and fail closed when validation cannot be satisfied.

### Source eligibility

- Enumerate only owner repositories reported as public and non-fork; require repository visibility metadata instead of assuming it.
- Display repository names and release tags rather than unverified release-body claims.
- Skip draft releases and releases dated in the future. Treat malformed release metadata as a source error.
- Require the research catalog to contain a `publications` array. Require each entry to have a non-empty title, a valid `YYYY-MM-DD` publication date, and site-hosted research URLs. Withhold future-dated research entries and deduplicate by URL.
- A valid but empty source set renders an honest empty state; a missing or malformed source fails the run.

### Network and credential containment

- Send the built-in `GITHUB_TOKEN` only to GitHub API URLs; never send it to the research catalog host.
- Reject HTTP redirects rather than following them to a different host.
- Bound response size and use an HTTP timeout.
- Fetch independent repository release pages concurrently with a bounded fanout, canceling remaining work after a source error while reporting the underlying failure rather than only secondary cancellation errors.

### Rendering safety

- Validate URL scheme, host, path prefix, userinfo, query, and fragment before rendering links.
- Escape Markdown metacharacters in titles and encode parentheses in link destinations.
- Escape SVG text as XML/HTML content and bound long titles in the image rendering.
- Keep the linked Markdown edition as the complete accessible text representation when image width requires truncation.

### Failure behavior

- A source, API, or validation error aborts generation before artifact writing.
- Publication therefore preserves the last good snapshot instead of replacing it with partial output.
- Secondary cancellation errors do not hide underlying source errors.

## Consequences

Positive consequences:

- Private repository data, malformed metadata, and credential leakage are blocked by construction rather than by reviewer memory.
- Rendering is safe for untrusted titles and URLs in both Markdown and SVG.
- Operators can trust that a stale feed indicates a visible failure rather than silent partial corruption.
- Fixture-based tests can verify policy without network access.

Costs and obligations:

- A malformed catalog or unexpected API shape can block the whole feed even when older data is still acceptable. That fail-closed behavior is intentional.
- The site catalog must be deployed and valid before research can refresh.
- GitHub API availability and rate limits affect unattended refreshes.
- Validation rules must be updated deliberately when the source schema or publication policy changes.

## Alternatives considered

- **Best-effort partial rendering:** rejected because silently omitting failed sources makes the public digest misleading and hard to troubleshoot.
- **Trust GitHub metadata because it comes from a first-party API:** rejected because metadata is still externally controlled input rendered into markup.
- **Scrape public HTML pages:** rejected because HTML scraping is brittle, harder to validate, and unnecessary when APIs and a machine-readable catalog exist.
- **Render client-side from JavaScript:** rejected because the profile needs static, cacheable artifacts and a text fallback without adding a runtime dependency.

## Implementation evidence

- [`cmd/profile-feed/main.go`](../../cmd/profile-feed/main.go) implements repository visibility checks, release/catalog validation, redirect rejection, response limits, credential isolation, bounded concurrency, sorting, deduplication, and fail-closed generation.
- [`cmd/profile-feed/render.go`](../../cmd/profile-feed/render.go) implements Markdown escaping, link encoding, SVG escaping, and bounded title wrapping.
- [`cmd/profile-feed/main_test.go`](../../cmd/profile-feed/main_test.go) includes fixture coverage for public-only repository selection, catalog validation, credential isolation, failure preservation, pagination, concurrency, rendering escapes, and deterministic same-day output.
- [`SECURITY.md`](../../SECURITY.md) records the security invariants that future changes must preserve.
