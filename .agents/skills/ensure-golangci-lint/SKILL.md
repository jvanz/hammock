---
name: ensure-golangci-lint
description: Set up or verify golangci-lint in a Go repo, with a configuration based on the maratori/golangci-lint-config golden config, a make lint task, a CI job, and Renovate version bumps. Use when asked to add linting, set up golangci-lint, enforce Go code style, or check that Go linting is wired up correctly.
---

# golangci-lint

Invariant: a Go repo (one with a root `go.mod`) has all four of these.

1. A `.golangci.yml` based on the [maratori/golangci-lint-config](https://github.com/maratori/golangci-lint-config) golden config. Every change from that base carries a `# custom: <reason>` comment.
2. A Makefile with `lint` and `lint-fix` tasks.
3. A CI job that runs golangci-lint on every push and pull request.
4. Renovate bumps `golangci-lint` in the Makefile and in CI from one source, so both update together.

Goal: catch bugs, security problems, and style problems before merge, with a configuration a new contributor can check against a known public base.

Idempotence: apply this skill twice. The second run makes no further changes.

## The golden config and the `custom:` marker

golangci-lint cannot load a remote configuration file, so `.golangci.yml` starts as a full copy of the golden config's text, with overrides inlined into it. Fetch it at apply time and at check time, never from a stored copy, because a stored copy goes stale:

```
https://raw.githubusercontent.com/maratori/golangci-lint-config/<tag>/.golangci.yml
```

Pick the highest golden-config tag at or below the pinned `GOLANGCI_LINT_VERSION`; its release tags mirror golangci-lint's own, though a few versions can be missing. Keep the MIT license header and the `Based on` comment line at the top of the file unchanged, since the upstream license requires them.

If the project's `.golangci.yml` is a v1 config (no `version: "2"` key at the top), run `golangci-lint migrate` on it first, then apply the golden config and carry over its settings as marked customizations.

Mark every project-specific change with a `# custom: <reason>` comment. Do not change the golden config silently. This rule matters most to future readers: five years in, a maintainer must be able to tell, line by line, which parts come from the public base and which parts this project decided to add.

The golden config lists every linter and formatter, with the unused ones commented out for easy discovery. Use that same style for every customization, grouped under one `## custom` banner comment at the end of the relevant list, instead of scattering changes through the golden config's own entries.

Enable a linter the golden config ships commented out:

```yaml
    ## custom
    - exhaustruct # custom: catch missing struct fields in config types
```

Disable a linter the golden config enables by default:

```yaml
    ## custom
    # - testpackage # custom: tests are not black-boxed in this project
```

Change a setting: a YAML map cannot be split into a golden-config part and a custom part, so mark the change in place.

```yaml
    goimports:
      local-prefixes:
        - github.com/my/project # custom: this project's module path
```

Add an exclusion rule the golden config does not have: append it after the golden config's own `exclusions.rules` list, under its own banner.

```yaml
    rules:
      # ... golden-config rules above, unchanged ...
      ## custom exclusions
      - path: '^api/.*\.go$'
        linters: [dupl]
        text: "custom: generated API types repeat by design"
```

Always set `formatters.settings.goimports.local-prefixes` to the project's module path, read from the first line of `go.mod`. Mark it with a `custom:` comment, since the golden config ships it as a placeholder.

Check: fetch a fresh copy of the golden config and diff it against the project's `.golangci.yml`. Every changed line must carry a `custom:` marker. A diff with no marker is a finding.

Resync: the golden config gains a new version with each golangci-lint release. When a newer golden-config version exists at or below the pinned `GOLANGCI_LINT_VERSION`, report it and offer to rebuild `.golangci.yml` on the new base, carrying over each marked customization and dropping the ones the new base makes redundant.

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

Turning on the golden config in an existing codebase usually reports many issues at once, so CI turns red right away. Handle this in order.

1. Run `make lint-fix`. It resolves every issue golangci-lint can fix on its own.
2. Run `make lint`. Group what remains by linter name (the bracketed name golangci-lint prints after each finding).
3. For a linter that produces many low-value findings for this project, propose disabling it with a `custom:` marked comment in the `## custom` banner, stating the reason and, when useful, how many findings it produced. Do this for rules that do not fit the project, not for rules that catch real bugs.
4. Leave every real finding for the project to fix in its own code. This skill wires up linting. It does not rewrite the project's code to satisfy every rule.

## Converge

Compare the current state to the invariant above, then apply the smallest fix for each gap.

- **No `.golangci.yml`** → create one from the golden config, as above.
- **A `.golangci.yml` exists but is not based on the golden config** → propose replacing it. Carry over settings that look intentional as marked customizations. Ask the user before you replace it.
- **A `.golangci.yml` is based on the golden config but has unmarked changes** → add markers. When a change's reason is not clear from context, ask the user for it instead of guessing.
- **The golden config has a newer version at or below the pinned golangci-lint version** → follow Resync above.
- **No `lint` or `lint-fix` task** → add them, per Makefile above.
- **No CI job for golangci-lint** → add one, per Placement above.
- **A CI job exists but drifts from the template** → report the differing lines and propose the minimal fix. Keep any extra triggers or permissions the project added on purpose; ask before you remove them.
- **Renovate configuration is missing a needed preset, or is missing entirely** → add it, per Renovate above.
- **The Makefile and CI pin different golangci-lint versions** → set both to the newer one.

After a change, run `make lint` once to confirm it executes without configuration errors, and report its output per Handling existing findings above.

## Check (read-only)

When the user asks to verify instead of fix:

1. Fetch the golden config at the tag matching the pinned `GOLANGCI_LINT_VERSION` and diff it against `.golangci.yml`. List every unmarked change.
2. Compare the pinned `GOLANGCI_LINT_VERSION` in the Makefile against the one in CI.
3. Make sure that `lint` and `lint-fix` tasks exist in the Makefile.
4. Make sure that a CI job runs golangci-lint, with every `uses:` line pinned to a commit SHA with a current tag comment.
5. Make sure that the Renovate configuration extends `customManagers:makefileVersions` and `customManagers:githubActionsVersions`.
6. If golangci-lint is installed, run it and summarize the findings by linter name. If it is not installed, say so.

Report as:

```
🟢 ensure-golangci-lint   golden v2.15.0, 3 marked customizations, make + CI + Renovate OK
🔴 ensure-golangci-lint   2 unmarked deviations; CI pins v2.14.0, Makefile pins v2.15.0
    - formatters.enable list differs from golden config with no custom: marker
    - CI and Makefile golangci-lint versions do not match
```

Apply fixes only after the user approves them.

## References

- `references/Makefile.mk` — the `lint` and `lint-fix` tasks
- `references/lint-job.yml` — the CI job, with `<SHA>` / `<TAG>` placeholders to resolve at apply time
