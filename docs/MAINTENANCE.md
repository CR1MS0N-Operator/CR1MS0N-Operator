# Maintenance runbook

This runbook covers safe maintenance of the public profile source and the automated feed pipeline. It complements [PROFILE_FEED.md](PROFILE_FEED.md), which is the operational reference for feed inputs and recovery, and [PROFILE.md](PROFILE.md), which governs public profile content.

## Branch and artifact boundary

| Location | Role | Maintainer rule |
| --- | --- | --- |
| `main` | Reviewed source: profile README, artwork, generator, tests, workflows, and documentation | Changes land through pull request and required checks |
| `profile-feed` | Generated data-only output: `LATEST.md`, `feed.json`, `latest-light.svg`, and `latest-dark.svg` | Machine-maintained only; never hand-edit or use as a source branch |
| `.profile-feed/` | Ignored local preview output from `go run` | Safe to delete; never commit |

## Change matrix

| Change type | Required local validation | Documentation to sync |
| --- | --- | --- |
| Profile copy, certifications, project descriptions, or curated links | `git diff --check`; inspect rendered Markdown; audit every changed link in a signed-out browser | [PROFILE.md](PROFILE.md) when structure, editorial policy, or destinations change |
| Banner or feed-embed presentation | `git diff --check`; inspect light/dark and narrow-width rendering | [PROFILE.md](PROFILE.md); [PROFILE_FEED.md](PROFILE_FEED.md) if the embed contract changes |
| Generator behavior, validation, rendering, or tests | Full Go validation and a local feed generation preview | [PROFILE_FEED.md](PROFILE_FEED.md); the relevant ADR if a policy or architectural tradeoff changes |
| Workflow YAML | Full Go validation plus `actionlint` for all workflow files | [PROFILE_FEED.md](PROFILE_FEED.md), this runbook, and [`SECURITY.md`](../SECURITY.md) when permissions or publication behavior change |
| Credential handling, network validation, publishing boundary, or security policy | Full validation plus focused review of the trust-boundary tests and workflow permissions | [`SECURITY.md`](../SECURITY.md) and the relevant ADR |
| Documentation-only restructuring | `git diff --check` and relative-link review | [docs index](README.md) and affected cross-links |

## Standard validation

Use the Go version declared in [`go.mod`](../go.mod). The feed helper has no third-party modules.

```bash
git diff --check
go test ./...
go vet ./...
test -z "$(gofmt -l cmd/profile-feed)"
go run ./cmd/profile-feed -output .profile-feed
```

`go run` reads live public GitHub metadata and the deployed Azrael Security catalog. `.profile-feed/` is ignored local preview output. If anonymous GitHub API access is rate-limited, supply `GITHUB_TOKEN` through the environment only; never place it in files, command arguments, or commits.

When workflow YAML changes, also run:

```bash
"$(go env GOPATH)/bin/actionlint" .github/workflows/feed-checks.yml .github/workflows/refresh-profile.yml .github/workflows/security-scan.yml
```

## Link audit procedure

Run this audit whenever curated project links change and periodically when repository visibility may have changed:

1. Extract the changed Markdown links from the diff and compare them with the [current curated destinations](PROFILE.md#current-curated-destinations).
2. Verify each repository destination is public and not archived at review time.
3. Open each external destination in a signed-out browser session.
4. Confirm research links resolve under `https://azraelsecurity.vercel.app/research/` rather than `security-research` or another repository.
5. Confirm no private repository, temporary branch, generated artifact, or commit-specific URL is presented as a curated project destination.
6. Check that generated-feed links are limited to the intended `profile-feed` artifacts.

## Feed failure triage

| Symptom | Likely boundary | First check |
| --- | --- | --- |
| `generate` job fails before artifact upload | Source fetch, source validation, or generator error | Read the workflow log line beginning `profile-feed:` |
| `publish` job fails | Artifact missing, git publication error, or permission/protection problem | Check artifact upload/download steps and the publish job's git error |
| Feed appears stale after a green run | GitHub image proxy cache or a delayed schedule | Compare the `profile-feed` commit time and `LATEST.md` checked date before rerunning |
| A deployed research item does not appear | Catalog schema, date, host/path validation, duplicate URL, or future publication date | Fetch `https://azraelsecurity.vercel.app/research/publications.json` without authentication and compare the entry with the documented rules |
| A public release does not appear | Repository visibility, fork status, draft/future release, malformed release metadata, or the three-item display limit | Check the repository and release metadata through the public GitHub interface |
| Manual rerun is unavailable or skipped | Workflow is restricted to `main` and the canonical repository | Confirm the branch and repository context before changing workflow logic |

Do not repair a stale feed by editing `profile-feed`. Fix the source catalog, generator, or workflow through a normal pull request, then rerun the workflow on `main` as described in [PROFILE_FEED.md](PROFILE_FEED.md#recovery).

## Security invariants to preserve

- The built-in workflow token is sent only to the GitHub API; the catalog host receives no credential.
- HTTP redirects are rejected and responses are size-limited.
- The publication job writes exactly the four generated data artifacts and does not check out or execute output-branch content.
- `main` is not edited by the refresh workflow.
- Generated output is escaped for Markdown and SVG before publication.
- A source, API, or validation failure stops publication instead of replacing the last good snapshot with partial data.
- No personal access token, external stats service, model API, or paid service is required for normal operation.

If a proposed change weakens one of these invariants, treat it as a security-sensitive design change rather than routine maintenance.

## Documentation synchronization triggers

| Repository change | Required documentation review |
| --- | --- |
| Generator source eligibility or validation changes | [PROFILE_FEED.md](PROFILE_FEED.md) and [ADR 0002](adr/0002-validate-untrusted-feed-inputs.md) |
| Publication branch, artifact set, or workflow job boundary changes | [PROFILE_FEED.md](PROFILE_FEED.md) and [ADR 0001](adr/0001-separate-source-and-generated-feed.md) |
| Research catalog host, schema, or canonical-source policy changes | [PROFILE_FEED.md](PROFILE_FEED.md), [PROFILE.md](PROFILE.md), and [ADR 0003](adr/0003-azrael-security-canonical-research-catalog.md) |
| Public profile sections or curated project destinations change | [`README.md`](../README.md) and [PROFILE.md](PROFILE.md) |
| Workflow permissions, token use, or scan policy changes | [`SECURITY.md`](../SECURITY.md) and this runbook |
| New maintainer document or ADR is added | [docs index](README.md) and [ADR index](adr/README.md) |

## Pre-PR checklist

- The branch contains only intentional documentation or profile-source changes.
- No generated feed output, `.profile-feed/`, credential, or local environment file is included.
- Relative links resolve to files that exist in the branch.
- Current implementation is distinguished from planned or retired behavior.
- The documentation index and ADR index are updated when files are added or retired.
- Required validation for the change matrix has run, or the PR explicitly states what could not be run and why.
