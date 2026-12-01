---
name: ensure-release-notes
description: Set up or verify automatic release notes generated from Conventional Commits with release-drafter, or with release-please. Use when asked to add release notes, a changelog, release-drafter or release-please automation.
metadata:
  hammock-level: recommended
---

# Release notes

Invariant: the repo uses exactly one release notes tool, chosen by owner. A repo owned by the `rancher`, `rancherlabs` or `rancher-sandbox` GitHub organization uses release-please. Every other repo uses release-drafter. The tool's files match the references, and every `uses:` is pinned to a full commit SHA with a version comment.

Goal: the maintainer writes no release notes. Pull requests with Conventional Commits titles are grouped into Breaking changes, Features, Bug Fixes and Maintenance, and the next version is derived from them. This needs `ensure-commitlint`, which makes every pull request title conventional.

Idempotence: applying this skill twice produces no further changes.

## Choose the tool

Read the owner from the `origin` remote URL. When the repo is a fork, use the upstream owner from `gh repo view --json owner,parent`. Compare case-insensitively. When neither works, ask the user. The org choice bundles the three Rancher GitHub organizations: `rancher`, `rancherlabs` and `rancher-sandbox`.

| Tool | Files | Release notes end up in |
| --- | --- | --- |
| release-drafter | `.github/release-drafter.yml`, `.github/workflows/release-drafter.yml` | A draft GitHub release, updated on each push to the default branch. The maintainer publishes it. |
| release-please | `release-please-config.json`, `.release-please-manifest.json`, `.github/workflows/release-please.yml` | A release pull request that updates `CHANGELOG.md`. Merging it creates the tag and the GitHub release. |

## The references

Copy each reference to its target path when the target does not exist. Resolve the placeholders at apply time. Replace `main` in the workflow with the repo's default branch.

- `<SHA>` and `<TAG>`: the latest stable release of the action. Find it with `git ls-remote --tags --refs <url>`, skip prerelease tags (ones with a hyphen), and pin to the commit with the tag as a comment. A bare SHA blocks Renovate from tracking the action. The actions are `release-drafter/release-drafter` and `googleapis/release-please-action`.
- `<RELEASE_TYPE>` (release-please): the release-please strategy for the repo's main language, such as `go`, `node`, `python` or `rust`. Use `simple` when none fits. The list is in the action's README.
- `.release-please-manifest.json` (release-please): `{".": "<VERSION>"}`, where `<VERSION>` is the latest stable `v*` tag without the `v`. With no tag yet, use `{}`.

Mark every project-specific change in a YAML file with a `# custom: <reason>` comment, so a maintainer can tell the base from later changes. JSON has no comments, so treat a changed `release-please-config.json` value as intentional, except for the placeholders.

The two tools differ in one way. release-drafter counts every conventional type as a patch release. release-please releases only for `feat`, `fix` and breaking changes, so a `chore:` alone does not open a release.

## release-please prerequisites

Releases and pull requests created with `GITHUB_TOKEN` do not trigger other workflows. Report these as findings, and do not change the workflow token. Fixing them needs a GitHub App or personal access token, which is the user's call.

- Any workflow in `.github/workflows` triggered by `push: tags` or `release:` will not run for releases that release-please creates.
- CI will not run on the release pull request.
- The repo setting "Allow GitHub Actions to create and approve pull requests" must be on. Read it with `gh api repos/{owner}/{repo}/actions/permissions/workflow --jq .can_approve_pull_request_reviews`. When `gh` fails, ask the user.

## Converge

Compare the current state to the invariant, then apply the smallest fix for each gap.

- **No files for the chosen tool** → create them from the references.
- **The other tool is present, or both** → propose a migration to the chosen tool and ask before removing anything.
- **Label-based leftovers**, such as an `autolabeler` workflow or `kind/*` labels in `release-drafter.yml` → propose replacing them with the reference. The reference reads conventional titles directly and needs no labels.
- **A file differs from its reference** → report the differing lines and propose the smallest fix. Keep changes marked `custom:`. Ask before removing other differences.
- **A pin has no version comment, or trails the latest release** → propose the update.
- **`ensure-commitlint` is not satisfied** → report it and offer to run it.

## Check (read-only)

1. Identify the expected tool, per Choose the tool, and list any file of the other tool.
2. Compare each of the tool's files against its reference, ignoring placeholders and `custom:` changes.
3. Check that every `uses:` is pinned to a full SHA with a tag comment, and that the commit matches the latest release.
4. Check that `ensure-commitlint` is satisfied, because it lints the pull request title.
5. For release-please, run the prerequisite checks above.

Report as:

```
🟢 ensure-release-notes   release-drafter, files match, pins current
🔴 ensure-release-notes   release-drafter present, release-please missing
    - owner rancher: repos in rancher, rancherlabs and rancher-sandbox use release-please
🟡 ensure-release-notes   release-please OK, but release.yml runs on tags
    - release.yml will not run for releases created with GITHUB_TOKEN
```

Apply fixes only after the user approves them.

## References

- `references/release-drafter.yml` — release-drafter configuration
- `references/release-drafter-workflow.yml` — release-drafter workflow, with `<SHA>` / `<TAG>` placeholders
- `references/release-please-config.json` — release-please configuration, with a `<RELEASE_TYPE>` placeholder
- `references/release-please-workflow.yml` — release-please workflow, with `<SHA>` / `<TAG>` placeholders
