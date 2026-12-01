---
name: ensure-golangci-lint-golden-config
description: Raise a Go repo's golangci-lint configuration to the maratori/golangci-lint-config golden config, marking every project-specific change so it stays traceable across upstream releases. Use when asked to adopt the golden config, strengthen Go linting, enable more linters, or check the config against a known public base.
metadata:
  hammock-level: advanced
---

# golangci-lint golden config

Invariant: the repo holds to `ensure-golangci-lint`, **and** all of these.

1. Its `.golangci.yml` is based on the [maratori/golangci-lint-config](https://github.com/maratori/golangci-lint-config) golden config, with every change from that base carrying a `# custom: <reason>` comment.
2. A Makefile with `lint` and `lint-fix` tasks that run golangci-lint at the same version the CI job pins.
3. The repo's Renovate configuration extends `customManagers:makefileVersions`, so the Makefile pin and the CI pin update together.

Goal: a lint set chosen by maintainers, not by defaults, so bugs and security problems are caught before merge; a developer running `make lint` gets exactly what CI runs; and a new contributor can check the configuration against a known public base.

Idempotence: apply this skill twice. The second run makes no further changes.

If `ensure-golangci-lint` does not hold, report its gaps first and stop. Its wiring is a precondition; this skill does not duplicate it.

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

## Makefile

Add the `lint` and `lint-fix` tasks from `references/Makefile.mk`. They run golangci-lint at the same `GOLANGCI_LINT_VERSION` the CI job pins — `go run` builds it from source on first use, so a developer's machine and CI lint identically with no install step or `bin/` directory. When the Makefile already has `lint` or `lint-fix` tasks for another language, rename the new ones to `lint-go` and `lint-fix-go`, and make the existing `lint` and `lint-fix` tasks depend on them too.

## Renovate

`ensure-golangci-lint` already added `customManagers:githubActionsVersions` for the CI job. Add `customManagers:makefileVersions` to the repo's Renovate configuration `extends` list too — it tracks the `# renovate: datasource=... depName=...` comment above `GOLANGCI_LINT_VERSION` in the Makefile. Check that the Makefile and the CI job pin the same version; a mismatch means one of the two goes stale while the other updates.

Resync: the golden config gains a new version with each golangci-lint release. When a newer golden-config version exists at or below the pinned `GOLANGCI_LINT_VERSION`, report it and offer to rebuild `.golangci.yml` on the new base, carrying over each marked customization and dropping the ones the new base makes redundant.

## Handling existing findings

The golden config reports more than the golangci-lint defaults, so an existing codebase usually lights up. Handle this in order.

1. Run `make lint-fix`. It resolves every issue golangci-lint can fix on its own.
2. Run `make lint`. Group what remains by linter name (the bracketed name golangci-lint prints after each finding).
3. For a linter that produces many low-value findings for this project, propose disabling it with a `custom:` marked comment in the `## custom` banner, stating the reason and, when useful, how many findings it produced. Do this for rules that do not fit the project, not for rules that catch real bugs.
4. Leave every real finding for the project to fix in its own code. This skill raises the lint set. It does not rewrite the project's code to satisfy every rule.

## Converge

Compare the current state to the invariant above, then apply the smallest fix for each gap.

- **No `.golangci.yml`** → create one from the golden config, as above.
- **A `.golangci.yml` exists but is not based on the golden config** → propose replacing it. Carry over settings that look intentional as marked customizations. Ask the user before you replace it.
- **A `.golangci.yml` is based on the golden config but has unmarked changes** → add markers. When a change's reason is not clear from context, ask the user for it instead of guessing.
- **A project-specific `custom:` marker the golden config now covers** → drop the marker and its comment, keeping the golden config's own text.
- **No `lint` or `lint-fix` task in the Makefile** → add them, per Makefile above.
- **Renovate configuration is missing `customManagers:makefileVersions`** → add it, per Renovate above.
- **The Makefile and CI pin different versions** → set both to the newer one.
- **The golden config has a newer version at or below the pinned golangci-lint version** → follow Resync above.

After a change, run `make lint` once to confirm it executes without configuration errors, and report its output per Handling existing findings above.

## Check (read-only)

When the user asks to verify instead of fix:

1. Make sure `ensure-golangci-lint` holds. If it does not, report its gaps and stop.
2. Make sure `lint` and `lint-fix` tasks exist in the Makefile and pin the same `GOLANGCI_LINT_VERSION` as the CI job, and that the Renovate configuration extends `customManagers:makefileVersions`.
3. Fetch the golden config at the tag matching the pinned `GOLANGCI_LINT_VERSION` and diff it against `.golangci.yml`. List every unmarked change.
4. Report a newer golden-config version at or below the pinned golangci-lint version as a finding, per Resync above.
5. If golangci-lint is installed, run it and summarize the findings by linter name. If it is not installed, say so.

Report as:

```
🟢 ensure-golangci-lint-golden-config   golden v2.15.0, 3 marked customizations, make + Renovate OK
🔴 ensure-golangci-lint-golden-config   2 unmarked deviations; golden v2.16.0 available
    - formatters.enable list differs from golden config with no custom: marker
    - golden config has a newer version than the one in use
```

Apply fixes only after the user approves them.

## References

- `references/Makefile.mk` — the `lint` and `lint-fix` tasks, with the Renovate-tracking version comment
