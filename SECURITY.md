# Security Policy

## Reporting a vulnerability

Report vulnerabilities in this repository privately through **Security > Report a
vulnerability** on [CR1MS0N-Operator/CR1MS0N-Operator](https://github.com/CR1MS0N-Operator/CR1MS0N-Operator/security).
Do not open a public issue for an undisclosed vulnerability.

Include what is affected, how to reproduce it, and the impact. Say whether the
report involves the workflow token, the generated `profile-feed` branch, or the
publication boundary between them.

## Why this repository is security-sensitive

This repository publishes the public GitHub profile and generates the daily
release/research feed embedded there. Reviewed source stays on `main`; generated
feed output is data on the separate `profile-feed` branch.

- The generator treats GitHub metadata and the Azrael Security catalog as
  untrusted input. Keep its host, path, date, visibility, and rendering checks
  intact, including Markdown and SVG escaping.
- The built-in `GITHUB_TOKEN` is sent only to the GitHub API. Redirects are
  rejected, responses are size-limited, and no credential is sent to the catalog
  host.
- The refresh workflow separates generation from publication: the read-only job
  generates artifacts, and the write job publishes only `LATEST.md`,
  `feed.json`, `latest-light.svg`, and `latest-dark.svg` to `profile-feed`. It
  must not check out or execute output-branch content, and it must not edit
  `main`.
- Do not commit credentials, personal access tokens, or generated feed output
  to `main`.

## Deterministic security scanning

Every pull request and push to `main` runs the estate's deterministic `secscan`
through `.github/workflows/security-scan.yml`. This repository's configuration
is `.security/secscan.json`; findings at `low` severity and above fail the scan.
The rule set and local invocation are documented in
[CR1MS0N-Operator/.github](https://github.com/CR1MS0N-Operator/.github/blob/main/docs/security-scanning.md).

Fix findings rather than weakening rules. Suppress only a false positive, inline
and with a reason. There are no accepted security risks in this repository, so
there is no findings baseline.

## Supported versions

Only `main` is supported. The `profile-feed` branch is generated output, not a
supported source branch.
