# Daily profile feed

This is the operational reference for the generated “Latest releases & research” digest embedded in the public profile. Architectural rationale lives in the ADRs: [source/output separation](adr/0001-separate-source-and-generated-feed.md), [input validation](adr/0002-validate-untrusted-feed-inputs.md), and the [canonical research catalog](adr/0003-azrael-security-canonical-research-catalog.md). Use [MAINTENANCE.md](MAINTENANCE.md) for the broader change-validation matrix.

The README shows up to three of the newest public releases and up to three of the newest published research items, with matching light/dark SVGs. Each image links to a full-text Markdown edition with individual publication links. The text edition also provides a screen-reader-friendly alternative to the artwork.

## Artifact contract

The generator and publishing workflow have exactly four output files:

| Artifact | Format | Purpose |
| --- | --- | --- |
| `LATEST.md` | Markdown | Text edition linked from the README; complete titles, dates, and individual links |
| `feed.json` | JSON | Machine-readable snapshot for inspection or future integrations |
| `latest-light.svg` | SVG | Light-theme digest embedded by the README |
| `latest-dark.svg` | SVG | Dark-theme digest embedded by the README |

These files are generated data. They belong only on the `profile-feed` branch or in ignored local preview output; they are never source on `main`.

## Sources and publication rules

- Releases come from GitHub's public owner-repository list, excluding forks and private repositories. All release pages are checked, then sorted by `published_at`; drafts and future entries are excluded. Prereleases are included and explicitly labeled. Repository names and tags are displayed, not unverified release-body claims.
- Research comes from the public [Azrael Security publication catalog](https://azraelsecurity.vercel.app/research/publications.json). Entries must have a real title, a `YYYY-MM-DD` publication date, a raw-source `url`, and site-hosted links under `https://azraelsecurity.vercel.app/research/`. A source edit or commit is not a new publication. Future-dated items are withheld; duplicate URLs are deduplicated.
- `url` points to the site's raw Markdown source; optional `summary_url` points to a **published** executive report. The site-hosted Markdown is the public canonical source. Choosing and writing the site's top 3–10 executive reports is a separate editorial workflow, not something this refresh invents or automatically writes.

The site catalog must be deployed before the first successful refresh. A valid empty `publications` array renders an honest empty state; a missing or malformed catalog fails the run instead of erasing the last good snapshot.

## Trust boundaries

- GitHub metadata and the Azrael Security catalog are untrusted input. Host, path, date, visibility, and rendering checks must stay intact.
- The built-in `GITHUB_TOKEN` is sent only to GitHub API calls. The catalog receives no credential.
- HTTP redirects are rejected, responses are size-limited, and requests have a timeout.
- Markdown and SVG output escapes externally controlled titles and validates URLs before rendering.
- Independent repository release reads run concurrently, bounded to eight repositories at once; release/catalog reads also run concurrently. A source failure cancels remaining work while error reporting prefers the underlying failure over secondary cancellation errors.
- A source, API, or validation failure stops publication and leaves the previous feed unchanged.

## How it updates

[`Refresh profile feed`](../.github/workflows/refresh-profile.yml) runs daily at **13:17 UTC**, on changes to its generator on `main`, or via **Run workflow** on its [Actions page](https://github.com/CR1MS0N-Operator/CR1MS0N-Operator/actions/workflows/refresh-profile.yml). Manual publication is restricted to `main` as well.

1. A read-only job fetches public metadata and generates the four artifacts. Only GitHub API calls receive the built-in `GITHUB_TOKEN`; the site catalog receives no credential.
2. A separate write-permission job publishes only those four data files on `profile-feed`. It never checks out or executes output-branch content. New commits are append-only, and identical snapshots are skipped.
3. The README embeds those public SVGs and links to the text edition. `main` is not edited or pushed by the refresh, so its PR and review requirements remain intact. No personal token, external stats service, model API, or paid service is required.

The checked date is the last successful snapshot's UTC date, not a claim that a release or paper was published that day. Check failed workflow runs before assuming the feed is current. GitHub schedules can be delayed, and inactive public repositories can have scheduled workflows disabled after 60 days; the [GitHub schedule documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) covers those limits. GitHub's image proxy may also cache an image briefly after publication.

## Local verification and preview

Requires the Go version in [`go.mod`](../go.mod), with no third-party modules:

```bash
go test ./...
go vet ./...
test -z "$(gofmt -l cmd/profile-feed)"
go run ./cmd/profile-feed -output .profile-feed
```

The first three commands use fixture-based tests and static checks. `go run` reads live public GitHub metadata and the deployed Azrael Security catalog, then writes a local preview under `.profile-feed/`:

```bash
ls .profile-feed
sed -n '1,80p' .profile-feed/LATEST.md
```

Local reads work anonymously. Optionally supply a GitHub token through `GITHUB_TOKEN` to avoid the anonymous API rate limit; public visibility is still checked before releases are fetched. Never paste credentials into arguments, files, or commits.

When workflow YAML changes, also validate the workflow files with:

```bash
"$(go env GOPATH)/bin/actionlint" .github/workflows/feed-checks.yml .github/workflows/refresh-profile.yml .github/workflows/security-scan.yml
```

To preview a proposed catalog, pass its public URL with `-catalog`. The scheduled workflow always uses the deployed Azrael Security catalog. No network request is needed for the fixture-based tests, which cover visibility, drafts, future dates, pagination, sorting/deduplication, catalog URL validation, credential isolation, failed refresh preservation, Markdown/SVG escaping, deterministic output, and concurrent source reads.

## Recovery

Fix the source catalog or generator through a normal PR, then rerun the workflow on `main`. If the generated branch was deleted, a successful run recreates it automatically. If output-branch protection or Actions permissions prevent publication, the job fails visibly; do not loosen `main` protections or add a privileged personal token to bypass them.

Never repair the digest by editing `profile-feed` directly. The generated branch is replaceable output; `main` and the deployed catalog are the reviewed sources of truth. For symptom-specific triage, use the [feed failure table](MAINTENANCE.md#feed-failure-triage).
