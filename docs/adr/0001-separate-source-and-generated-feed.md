# ADR 0001: Keep reviewed source separate from generated feed output

## Status

Accepted — 2026-11-22

## Context

The profile README benefits from current public release and research information, but that information changes outside the repository's review cycle. `main` carries reviewed source and is the branch protected by pull-request and CI discipline. Publishing machine-generated data directly to `main` would either create noisy unreviewed commits or pressure the project to weaken branch protection for automation.

The embedded digest also needs stable public image URLs and a text alternative. Those artifacts are data derived from external sources, not source code or hand-written documentation.

## Decision

- `main` is the only reviewed source branch for the profile README, artwork, generator, tests, workflows, and documentation.
- `profile-feed` is a data-only output branch containing exactly four generated artifacts: `LATEST.md`, `feed.json`, `latest-light.svg`, and `latest-dark.svg`.
- The README embeds the generated SVGs and links to the generated text edition, but the generated snapshot itself is never committed to `main` or hand-edited on `profile-feed`.
- The refresh workflow separates generation from publication:
  - the generation job has read-only repository permissions and produces the artifacts;
  - the publication job receives write permission, hashes exactly those artifacts into a data-only git tree, and pushes that tree to `profile-feed`;
  - the publication job does not check out or execute output-branch content;
  - identical snapshots are skipped;
  - generation or validation failure stops publication and leaves the previous output in place.
- Local preview output uses ignored `.profile-feed/`, never a tracked path.

## Consequences

Positive consequences:

- `main` remains reviewable and protected even though the public digest updates automatically.
- Generated output can be recreated from source inputs and does not need manual reconciliation with reviewed source.
- The write-permission job has a narrow artifact contract and does not execute untrusted generated content.
- The last good snapshot remains available when a source or validation failure occurs.

Costs and obligations:

- Maintainers must understand two branches with different roles and must not treat `profile-feed` as source.
- GitHub's image proxy can briefly cache the embedded SVG after publication.
- Branch protection and Actions permissions must preserve the split rather than being loosened for convenience.
- Recovery happens by fixing source inputs or the generator and rerunning the workflow, not by editing generated files.

## Alternatives considered

- **Commit generated output to `main`:** rejected because it mixes unreviewed data with reviewed source and creates avoidable branch-protection pressure.
- **Update the README manually:** rejected because it is repetitive, stale-prone, and depends on operator availability.
- **Use an external stats or badge service:** rejected because it adds an unnecessary third-party dependency and would reduce control over validation and rendering.
- **Publish generated files beside source in the same tree:** rejected because generated artifacts would become indistinguishable from reviewed source.

## Implementation evidence

- [`.github/workflows/refresh-profile.yml`](../../.github/workflows/refresh-profile.yml) implements the read-only generation job, separate write-permission publication job, exact artifact list, unchanged-tree skip, and `profile-feed` push.
- [`cmd/profile-feed/main.go`](../../cmd/profile-feed/main.go) writes exactly `feed.json`, `LATEST.md`, `latest-light.svg`, and `latest-dark.svg`.
- [`cmd/profile-feed/main_test.go`](../../cmd/profile-feed/main_test.go) checks the four-artifact output contract and failure preservation behavior.
- [`.gitignore`](../../.gitignore) excludes local `.profile-feed/` preview output.
- The initial implementation landed in commit [`51ad23e`](https://github.com/CR1MS0N-Operator/CR1MS0N-Operator/commit/51ad23e8e17ae835e4b1ded0a6e07a77e2110159).
