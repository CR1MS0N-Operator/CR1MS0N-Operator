# Profile content guide

[`README.md`](../README.md) renders as the public GitHub profile for [`@CR1MS0N-Operator`](https://github.com/CR1MS0N-Operator). It is a curated portfolio page, not an exhaustive repository index. Reviewed narrative content lives on `main`; the “Latest releases & research” digest is generated output published separately on `profile-feed`.

## Content system

| Profile section | Source of truth | Maintenance rule |
| --- | --- | --- |
| Banner artwork | `assets/banner-light.svg` and `assets/banner-dark.svg` | Preserve the light/dark `<picture>` pair, image proportions, and meaningful fallback alt text |
| Identity and positioning | `README.md` copy | Keep it concise, factual, and consistent with the public body of work |
| Selected work | `README.md` editorial selection | Curate deliberately; verify descriptions against each project's canonical README or public site |
| Below the surface | `README.md` supporting links | Link research and secondary tooling without expanding the profile into a full catalog |
| Latest releases & research | Generated files on `profile-feed` | Never hand-edit; change the generator or source catalog instead |
| Certifications & community | `README.md` collapsible details | List only completed, accurately named credentials and confirmed community roles |
| Footer positioning line | `README.md` copy | Keep it short and subordinate to the portfolio content |

## Editorial rules

- Claims must be verifiable in current public source, project documentation, or the public Azrael Security site.
- Distinguish shipping software from planned work. For example, Lant3rn currently ships the C `aclguard` baseline; do not describe the planned Lantern Go rewrite as available.
- NightForge should be presented as the reproducible operator workstation: version-controlled configuration, security workflows, AI-agent integration, and rootless Podman toolchains. Do not headline TETHER; `harnessd`/TETHER is a legacy or supporting component, not the current profile highlight.
- Do not fabricate or imply stars, download counts, user counts, production adoption, or other popularity metrics.
- Do not expose private infrastructure details, internal network layouts, credentials, exact operator-specific local configuration, or sensitive engagement data.
- Keep the page scannable. The README is a profile landing page; detailed architecture and operations belong in repository documentation.

## Project link policy

### Canonical destinations

- Link to a GitHub repository only after verifying that it is public, not archived, and appropriate for a public security portfolio at the time of the edit.
- Use canonical repository roots such as `https://github.com/CR1MS0N-Operator/nightforge`, optionally with `#readme`; do not use temporary branches, generated content, or commit-specific URLs as project destinations.
- Use the deployed Azrael Security site as the canonical public destination for research and executive reports: `https://azraelsecurity.vercel.app` and paths under `/research/`.
- A private source repository is never a public profile destination. When a project has a public interface, as Azrael Security does, link the public interface rather than the private source repository.
- Do not link V3IL while it is private. If its visibility changes, re-evaluate editorial fit and operational-security exposure before adding it.
- Never link `security-research` from the profile or feed. That repository is archived and no longer the public research destination; research links belong on Azrael Security.
- “Selected work” is editorial, not exhaustive. Do not add every public repository merely because it exists; the “All repositories” link already provides the complete index.

### Current curated destinations

| Profile area | Destination | Rule it demonstrates |
| --- | --- | --- |
| Portfolio | [Azrael Security](https://azraelsecurity.vercel.app) | Public interface is canonical even when site source is not public |
| Research | [Azrael Security research](https://azraelsecurity.vercel.app/research) | Research links use the public site, never `security-research` |
| NightForge | [NightForge repository](https://github.com/CR1MS0N-Operator/nightforge) | Public flagship infrastructure/workstation repository |
| C4 | [C4 repository](https://github.com/CR1MS0N-Operator/c4) | Public control-plane tooling repository |
| Lant3rn | [Lant3rn repository](https://github.com/CR1MS0N-Operator/Lant3rn) | Public Active Directory auditing repository |
| Container boundary research | [site research page](https://azraelsecurity.vercel.app/research/container-boundaries) | Canonical research presentation on Azrael Security |
| All repositories | [repository index](https://github.com/CR1MS0N-Operator?tab=repositories) | Exhaustive index without crowding the curated profile |

The generated digest intentionally links to `profile-feed/LATEST.md` and the two generated SVG artifacts. Those are output destinations, not curated project links.

## Editing checklist for README or link changes

1. Read the canonical README or public project page for the project being described.
2. Check visibility and archive status live, for example with `gh repo view CR1MS0N-Operator/<repository> --json visibility,isArchived` or by opening the destination in a signed-out browser.
3. Confirm every external destination loads without authentication and lands on the intended page.
4. Check that the description reflects current implementation and does not overstate planned work.
5. Search the diff for private repository names or retired destinations that should not be public profile links.
6. Inspect the rendered profile Markdown for light/dark artwork behavior, narrow-viewport readability, alt text, and concise structure.
7. Update this guide when the profile structure, editorial policy, or curated destination set changes.

## Feed embed rule

The feed embed is part of the profile but not editorial copy. Change its layout, source rules, publication behavior, or recovery process only through the generator and workflow documented in [PROFILE_FEED.md](PROFILE_FEED.md). If the architecture or validation policy itself changes, update the relevant [architecture decision record](adr/README.md) in the same pull request.
