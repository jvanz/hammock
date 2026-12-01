---
name: ensure-golangci-lint
description: Set up or verify golangci-lint in a Go repo, with a make lint task, a CI job, and Renovate version bumps, keeping any existing configuration. Use when asked to add linting, set up golangci-lint, enforce Go code style, or check that Go linting is wired up correctly.
metadata:
  hammock-level: recommended
---

# golangci-lint

Invariant: a Go repo (one with a root `go.mod`) has all four of these.

1. A valid golangci-lint v2 configuration file (`.golangci.yml`, `.golangci.yaml`, or under `.golangci/`). The content is the project's own business; this skill only requires that the file is v2 and that golangci-lint loads it.
2. A Makefile with `lint` and `lint-fix` tasks.
3. A CI job that runs golangci-lint on every push and pull request.
4. Renovate bumps `golangci-lint` in the Makefile and in CI from one source, so both update together.

Goal: catch bugs before merge on every change, with no manual lint runs and no version drift between a developer's machine and CI.

Idempotence: apply this skill twice. The second run makes no further changes.

This skill wires up linting. Raising the configuration above the golangci-lint defaults is `ensure-golangci-lint-golden-config`, a separate skill.

## Configuration

Create a minimal v2 config only when none exists. Keep golangci-lint's own defaults: `version: "2"` and the standard linter set. Add `goimports` with the project's module path, read from the first line of `go.mod`, so imports group local code separately. Mark that one line with a `# custom: <reason>` comment, so it is clear that it is project-specific.

When a config exists, leave its content alone. Only check that it is v2 and loads. If it is v1 (no `version: "2"` key), run `golangci-lint migrate` and report what the migration changed.

## Makefile

Add the `lint` and `lint-fix` tasks from `references/Makefile.mk`. `go run` builds golangci-lint from source on first use and is not an officially supported install method, but it needs no extra install step or `bin/` directory, and it works well in practice.

When the Makefile already has `lint` or `lint-fix` tasks for another language, rename the new ones to `lint-go` and `lint-fix-go`, and make the existing `lint` and `lint-fix` tasks depend on them too.

## CI job

Add the job from `references/lint-job.yml`.

Placement: when a workflow already runs the project's unit tests, add this job there, as one more job in the same file. When no such workflow exists, create a new one with `push` and `pull_request` triggers and `permissions: {}` at the workflow level, following the project's existing workflow style for job names and conventions.

Resolve `<SHA>` and `<TAG>` for `actions/checkout`, `actions/setup-go`, and `golangci/golangci-lint-action` at apply time. Find the latest stable release tag and its commit with `git ls-remote --tags --refs <url>`, or through the GitHub API when `git` access is unavailable. Skip prerelease tags, the ones with a hyphen such as `v7.0.0-rc1`, when a stable tag already covers them. A bare SHA with no tag comment blocks Renovate from tracking the action, so always add the comment.

Set `GOLANGCI_LINT_VERSION` in the workflow `env:` to the same value as `GOLANGCI_LINT_VERSION` in the Makefile. Renovate uses `env:` rather than a bare `with: version:` string because its GitHub Actions preset only tracks `_VERSION` environment variables, not arbitrary `with:` fields.

## Renovate

Add these two presets to the repo's Renovate configuration `extends` list:

- `customManagers:makefileVersions` — tracks the `# renovate: datasource=... depName=...` comment above `GOLANGCI_LINT_VERSION` in the Makefile.
- `customManagers:githubActionsVersions` — tracks the same comment style above `GOLANGCI_LINT_VERSION` in the workflow file.

When the repo has no Renovate configuration, create a minimal `renovate.json` with `config:recommended` plus these two presets.

Check that the Makefile and the CI job pin the same `GOLANGCI_LINT_VERSION` value. A mismatch means one of the two goes stale while the other updates.

## Handling existing findings

Turning linting on in an existing codebase may report issues at once, so CI turns red right away. Handle this in order.

1. Run `make lint-fix`. It resolves every issue golangci-lint can fix on its own.
2. Run `make lint`. Group what remains by linter name (the bracketed name golangci-lint prints after each finding).
3. Leave every real finding for the project to fix in its own code. This skill wires up linting. It does not rewrite the project's code to satisfy every rule.

## Converge

Compare the current state to the invariant above, then apply the smallest fix for each gap.

- **No config** → create the minimal v2 config, as above.
- **A v1 config** → run `golangci-lint migrate`, report its changes.
- **A config golangci-lint fails to load** → report the error and propose the minimal fix. Ask before changing linter settings.
- **No `lint` or `lint-fix` task** → add them, per Makefile above.
- **No CI job for golangci-lint** → add one, per Placement above.
- **A CI job exists but drifts from the template** → report the differing lines and propose the minimal fix. Keep any extra triggers or permissions the project added on purpose; ask before you remove them.
- **Renovate configuration is missing a needed preset, or is missing entirely** → add it, per Renovate above.
- **The Makefile and CI pin different golangci-lint versions** → set both to the newer one.

After a change, run `make lint` once to confirm it executes without configuration errors, and report its output per Handling existing findings above.

## Check (read-only)

When the user asks to verify instead of fix:

1. Make sure a v2 config exists and that golangci-lint loads it.
2. Make sure that `lint` and `lint-fix` tasks exist in the Makefile.
3. Make sure that a CI job runs golangci-lint, with every `uses:` line pinned to a commit SHA with a current tag comment.
4. Make sure that the Renovate configuration extends `customManagers:makefileVersions` and `customManagers:githubActionsVersions`.
5. Make sure the Makefile and CI pin the same `GOLANGCI_LINT_VERSION`.
6. If golangci-lint is installed, run it and summarize the findings by linter name. If it is not installed, say so.

Report as:

```
🟢 ensure-golangci-lint   make + CI + Renovate OK, v2 config loads
🔴 ensure-golangci-lint   no lint task; CI pins v2.14.0, Makefile pins v2.15.0
    - Makefile has no lint or lint-fix task
    - CI and Makefile golangci-lint versions do not match
```

Apply fixes only after the user approves them.

## References

- `references/Makefile.mk` — the `lint` and `lint-fix` tasks
- `references/lint-job.yml` — the CI job, with `<SHA>` / `<TAG>` placeholders to resolve at apply time
