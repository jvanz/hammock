---
name: ensure-golangci-lint
description: Set up or verify golangci-lint in a Go repo. Use when asked to add linting, set up golangci-lint, enforce Go code style, or check those are wired up correctly.
metadata:
  hammock-level: recommended
---

# golangci-lint

Invariant: a Go repo (one with a root `go.mod`) has all four of these.

1. A valid golangci-lint v2 configuration file (`.golangci.yml`, `.golangci.yaml`, or under `.golangci/`). The content is the project's own business; this skill only requires that the file is v2 and that golangci-lint loads it.
2. A CI job that runs golangci-lint on every push and pull request.
3. Renovate keeps the golangci-lint version pinned in that job current.

Goal: catch bugs before merge on every change, with no manual lint runs and no stale pinned version.

Idempotence: apply this skill twice. The second run makes no further changes.

This skill wires up linting without mandating any particular runner setup — a repo without a Makefile passes. Local runner tasks and the golden config are `ensure-golangci-lint-golden-config`, a separate skill that builds on this one.

## Configuration

Create a minimal v2 config only when none exists. Keep golangci-lint's own defaults: `version: "2"` and the standard linter set. Add `goimports` with the project's module path, read from the first line of `go.mod`, so imports group local code separately. Mark that one line with a `# custom: <reason>` comment, so it is clear that it is project-specific.

When a config exists, leave its content alone. Only check that it is v2 and loads. If it is v1 (no `version: "2"` key), run `golangci-lint migrate` and report what the migration changed.

## CI job

Add the job from `references/lint-job.yml`.

Placement: when a workflow already runs the project's unit tests, add this job there, as one more job in the same file. When no such workflow exists, create a new one with `push` and `pull_request` triggers and `permissions: {}` at the workflow level, following the project's existing workflow style for job names and conventions.

Resolve `<SHA>` and `<TAG>` for `actions/checkout`, `actions/setup-go`, and `golangci/golangci-lint-action` at apply time. Find the latest stable release tag and its commit with `git ls-remote --tags --refs <url>`, or through the GitHub API when `git` access is unavailable. Skip prerelease tags, the ones with a hyphen such as `v7.0.0-rc1`, when a stable tag already covers them. A bare SHA with no tag comment blocks Renovate from tracking the action, so always add the comment.

Set `GOLANGCI_LINT_VERSION` in the workflow `env:`. Renovate uses `env:` rather than a bare `with: version:` string because its GitHub Actions preset only tracks `_VERSION` environment variables, not arbitrary `with:` fields.

After writing the workflow, follow ensure-zizmor's "Local check for workflow-producing skills": run zizmor on it locally, apply safe autofixes, and report what remains.

## Renovate

Renovate setup itself is `ensure-renovate`; run its Converge when the repo lacks it.

## Handling existing findings

Turning linting on in an existing codebase may report issues at once, so CI turns red right away. Run golangci-lint with `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@<pinned-version>` — it builds from source on first use, needs no install step, and works well in practice.

1. Run it with `--fix`. It resolves every issue golangci-lint can fix on its own.
2. Run it without. Group what remains by linter name (the bracketed name golangci-lint prints after each finding).
3. Leave every real finding for the project to fix in its own code. This skill wires up linting. It does not rewrite the project's code to satisfy every rule.

## Converge

Compare the current state to the invariant above, then apply the smallest fix for each gap.

- **No config** → create the minimal v2 config, as above.
- **A v1 config** → run `golangci-lint migrate`, report its changes.
- **A config golangci-lint fails to load** → report the error and propose the minimal fix. Ask before changing linter settings.
- **No CI job for golangci-lint** → add one, per Placement above.
- **A CI job exists but drifts from the template** → report the differing lines and propose the minimal fix. Keep any extra triggers or permissions the project added on purpose; ask before you remove them.
- **Renovate configuration is missing the preset, or is missing entirely** → run `ensure-renovate`'s Converge, per Renovate above.

After a change, run golangci-lint once to confirm it executes without configuration errors, and report its output per Handling existing findings above.

## Check (read-only)

When the user asks to verify instead of fix:

1. Make sure a v2 config exists and that golangci-lint loads it.
2. Make sure a CI job runs golangci-lint, with every `uses:` line pinned to a commit SHA with a current tag comment.
3. Make sure the Renovate configuration extends `customManagers:githubActionsVersions`. The rest of the Renovate setup is `ensure-renovate`'s Check, not this one.
4. If golangci-lint is installed, run it and summarize the findings by linter name. If it is not installed, say so.

Report as:

```
🟢 ensure-golangci-lint   CI + Renovate OK, v2 config loads
🔴 ensure-golangci-lint   no CI job for golangci-lint
    - Renovate does not extend customManagers:githubActionsVersions
```

Apply fixes only after the user approves them.

## References

- `references/lint-job.yml` — the CI job, with `<SHA>` / `<TAG>` placeholders to resolve at apply time
