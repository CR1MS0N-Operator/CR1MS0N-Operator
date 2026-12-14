# AGENTS.md

Agent-facing rules for the CR1MS0N-Operator profile repository.

## Repository boundary

Reviewed source stays on `main`: the profile README, theme-aware SVG artwork, the Go feed generator, tests, and workflows. Generated feed artifacts are published only to the `profile-feed` branch. Never hand-edit generated feed output or commit it to `main`.

## Implementation rules

`cmd/profile-feed` is a Go tool and uses only the standard library. Do not add another implementation language, a Node backend, or third-party module dependencies for it. Keep feed behavior, tests, and `docs/PROFILE_FEED.md` in step when the generator changes.

## Validation

```bash
gofmt -w cmd/profile-feed
go test ./...
go vet ./...
test -z "$(gofmt -l cmd/profile-feed)"
```

When workflow YAML changes, also run:

```bash
"$(go env GOPATH)/bin/actionlint" .github/workflows/*.yml
```

`go run ./cmd/profile-feed -output .profile-feed` is a network-dependent preview, not a required offline validation step. If anonymous GitHub API access is rate-limited, supply `GITHUB_TOKEN` through the environment only; never write it to files, arguments, or commits.

## Content guardrails

- Keep the README concise; it renders as the GitHub profile page.
- Do not add projects that are not public.
- Do not fabricate stars, downloads, or other statistics.
- Commit locally unless the operator explicitly authorizes a push. Use conventional commits; commitlint enforces the accepted types.

## Live state outranks the record

A current measurement outranks any document or memory that contradicts it. Do not pin live facts such as model IDs, prices, ports, or versions unless the document is deliberately recording historical evidence.
