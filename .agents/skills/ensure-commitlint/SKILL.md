---
name: ensure-commitlint
description: Set up or verify commitlint so every pull request commit follows the Conventional Commits format, with a project configuration and a CI check. Use when asked to add commitlint, enforce conventional commits, lint commit messages, or check that commit messages are validated in CI.
metadata:
  hammock-level: recommended
---

# commitlint

Invariant: the repo has a `commitlint.config.js` file that matches `references/commitlint.config.js`. Every change from that base carries a `// custom: <reason>` comment. A CI job checks each commit of a pull request, and the pull request title, against this configuration. `AGENTS.md` tells a coding agent to write commits in the Conventional Commits format.

Goal: every commit message follows a fixed format. The pull request title is checked too, because it becomes the commit subject on a squash merge and release note tools read it. A change log tool can then build a release note from the git history, with no manual editing.

Idempotence: applying this skill twice produces no further changes.

## The configuration and the `custom:` marker

`references/commitlint.config.js` is the canon. Copy it to the project root as `commitlint.config.js` when the file does not exist yet. The canon extends `@commitlint/config-conventional` and turns off two rules that limit line length, so a long commit header or body still passes.

Mark every project-specific change with a `// custom: <reason>` comment, next to the changed line. Do not change the canon file without a mark. This rule helps a future maintainer tell, at a glance, which lines come from the shared base and which lines this project added on purpose.

## The CI job

Add the job from `references/commitlint-job.yml`. The job runs only on a pull request, because a push event gives commitlint no base commit to compare against. It runs on `ubuntu-slim`, a small GitHub-hosted runner image that already has Node.js and npm installed, so the job needs no `actions/setup-node` step.

Placement: when a workflow already runs on every pull request, such as a test or lint workflow, add this job there, as one more job in the same file. Make sure the workflow's `pull_request` trigger includes the `edited` type (`types: [opened, reopened, synchronize, edited]`), so a title fix triggers a new run. When no such workflow exists, create one with a `pull_request` trigger, following the project's existing workflow style for job names and conventions.

Resolve `<SHA>` and `<TAG>` for `actions/checkout` at apply time. Find the latest stable release tag and its commit with `git ls-remote --tags --refs <url>`, or through the GitHub API when git access is not available. Skip a prerelease tag, one with a hyphen such as `v22.0.0-rc1`, when a stable tag already covers it. A bare SHA with no tag comment blocks Renovate from tracking the action, so always add the comment.

Set `COMMITLINT_VERSION` in the job `env:` to the latest stable release of `@commitlint/cli` on the npm registry. Pin `@commitlint/config-conventional` to the same value, because the two packages release together.

After writing the workflow, follow ensure-zizmor's "Local check for workflow-producing skills": run zizmor on it locally, apply safe autofixes, and report what remains.

## Renovate

Renovate setup itself is `ensure-renovate`; run its Converge when the repo lacks it. Two items of its invariant make the commitlint CI job work with Renovate's commits — this skill adds no Renovate config of its own:

- The `customManagers:githubActionsVersions` preset, which tracks the `# renovate: datasource=npm ...` comment above `COMMITLINT_VERSION` in the workflow file, whatever datasource the comment names.
- `semanticCommits` set to `"enabled"`, so Renovate writes commits like `chore(deps): update X`, which pass this repo's commitlint configuration.

## AGENTS.md

Add a line to `AGENTS.md` that tells a coding agent to write commits in the Conventional Commits format. Give one short example, such as `feat: add X` or `fix(scope): correct Y`. This line lets a generated commit pass the CI check on the first try. Place it near any other contribution guidance already in the file, or add a short new section when the file has none.

## Converge

Compare the current state to the invariant, then apply the smallest fix for each gap.

- **No `commitlint.config.js`** → create one from the canon, as above.
- **A `commitlint.config.js` exists but is not based on the canon** → propose a replacement. Carry over settings that look intentional, as marked customizations. Ask the user before you replace the file.
- **A `commitlint.config.js` is based on the canon but has unmarked changes** → add marks. When a change's reason is not clear from context, ask the user for it instead of a guess.
- **No CI job for commitlint** → add one, per The CI job above.
- **A CI job exists but drifts from the template** → report the differing lines and propose the smallest fix. Keep any extra step the project added on purpose; ask before you remove it.
- **Renovate configuration is missing `customManagers:githubActionsVersions` or `semanticCommits: "enabled"`, or is missing entirely** → run `ensure-renovate`'s Converge, per Renovate above.
- **`AGENTS.md` has no note about the commit message format** → add one, per AGENTS.md above.

## Check (read-only)

When the user asks to verify instead of fix:

1. Compare `commitlint.config.js` against `references/commitlint.config.js`. List every change with no `custom:` mark.
2. Make sure a CI job runs commitlint on every pull request, with `fetch-depth: 0` on its checkout step. Without the full history, commitlint cannot read the commit range.
3. Make sure the job also lints the pull request title, and that the `pull_request` trigger includes `edited`.
4. Make sure every `uses:` line in that job is pinned to a commit SHA with a current tag comment.
5. Make sure the Renovate configuration extends `customManagers:githubActionsVersions` and sets `semanticCommits` to `"enabled"` (read the effective value, config plus extended presets). The rest of the Renovate setup is `ensure-renovate`'s Check, not this one.
6. Make sure `AGENTS.md` tells a coding agent to use the Conventional Commits format.
7. If commitlint and its configuration package are installed, run `npx commitlint --from <base> --to HEAD --verbose` against the current branch and report its findings. If they are not installed, say so.

Report as:

```
🟢 ensure-commitlint   config matches canon, CI job OK, AGENTS.md has the note
🔴 ensure-commitlint   2 unmarked deviations; no CI job found
    - rules.subject-case differs from canon with no custom: mark
    - no commitlint job in any workflow
```

Apply fixes only after the user approves them.

## References

- `references/commitlint.config.js` — the canon project configuration
- `references/commitlint-job.yml` — the CI job, with `<SHA>` / `<TAG>` / `<VERSION>` placeholders to resolve at apply time
