# Project Instructions for AI Agents

This file provides instructions and context for AI coding agents working on this project.

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:1105d646 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->


## Build & Test

Use the Go version in `go.mod`; the feed helper has no third-party modules.

```bash
gofmt -w cmd/profile-feed
go test ./...
go vet ./...
test -z "$(gofmt -l cmd/profile-feed)"
go run ./cmd/profile-feed -output .profile-feed
```

When workflow YAML changes, also run:

```bash
"$(go env GOPATH)/bin/actionlint" .github/workflows/feed-checks.yml .github/workflows/refresh-profile.yml .github/workflows/security-scan.yml
```

`go run` reads public GitHub metadata and the live Azrael Security catalog. `.profile-feed/` is ignored local preview output. If anonymous GitHub API access is rate-limited, supply `GITHUB_TOKEN` through the environment only; never paste it into files, arguments, or commits.

## Architecture Overview

This is a GitHub profile repository. Reviewed source stays on `main`:

- `README.md` is the public profile page; `assets/banner-light.svg` and `assets/banner-dark.svg` are its theme-aware artwork.
- `cmd/profile-feed/` is a standard-library Go generator. It reads public, non-fork GitHub repository release metadata and the Azrael Security publication catalog, validates and filters both sources, then writes `LATEST.md`, `feed.json`, `latest-light.svg`, and `latest-dark.svg`.
- `.github/workflows/refresh-profile.yml` generates those artifacts in a read-only job and publishes exactly those four files to the `profile-feed` branch. It never edits `main`, and it neither checks out nor executes output-branch content.
- `docs/PROFILE_FEED.md` is the operational reference for source rules, publishing, verification, and recovery.

## Conventions & Patterns

- Keep the README concise; it renders as the GitHub profile page.
- Do not add projects that are not public, and do not fabricate stars, downloads, or other statistics.
- Never hand-edit generated feed output or commit it to `main`.
- Keep feed behavior, tests, and `docs/PROFILE_FEED.md` in step when the generator changes; documentation-only tasks stay documentation-only.
- Use Conventional Commits. Preserve the managed Beads blocks above and keep this file consistent with `AGENTS.md`.
