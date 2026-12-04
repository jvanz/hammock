---
name: ensure-renovate
description: Set up or verify automatic dependency updates with Renovate. Use when asked to set up Renovate, bump dependencies automatically, replace Dependabot, automerge dependency updates, or check a Renovate config.
compatibility: requires git and npx (config validator); gh is optional, without it the user gets the equivalent manual steps
metadata:
  hammock-level: recommended
---

# ensure-renovate

Invariant: Renovate is set up to keep every dependency current, updates that pass the test battery merge without a human. Specifically:

1. **Everything is tracked.** Manifests and lockfiles of every main language (as defined by `ensure-tests`), GitHub Actions, container images, and versions declared in `# renovate:` comments (the `customManagers:githubActionsVersions` preset, which other `ensure-*` skills rely on). Dependabot is an alert source only: Dependabot alerts on, Dependabot security updates off, no `dependabot.yml` — all bumping is Renovate's.
2. **Releases soak.** New versions wait `minimumReleaseAge` (7 days) before a PR opens. Vulnerability fixes and Go toolchain releases (which routinely carry security fixes) do not wait. Vulnerability fixes also skip schedules and limits, by Renovate default.
3. **Automerge, gated on the battery.** All update types automerge, majors included, unless a `packageRules` entry opts out with a `description` saying why. This requires `ensure-tests` to pass and its CI battery to be a required status check on every base branch.
4. **Semantic commits.** `semanticCommits` is `"enabled"`.
5. **Valid and live.** The config passes the validator, and Renovate ran in the last 7 days (a bot PR or Dependency Dashboard update).

Idempotence: applying this skill twice produces no further changes.

## Converge

**Reuse first.** Adapt an existing Renovate config rather than replacing it; keep its customizations unless they break the invariant. Migrate the intent of a `dependabot.yml` (ignores, groups, schedules) into Renovate rules, then delete it.

1. **Hosting.** With no working Renovate, write this to `renovate.json` (or wherever an existing config lives), then add the per-language rules from the references:

   ```json
   {
     "$schema": "https://docs.renovatebot.com/renovate-schema.json",
     "extends": ["config:recommended", "customManagers:githubActionsVersions"],
     "semanticCommits": "enabled",
     "minimumReleaseAge": "7 days",
     "minimumReleaseAgeBehaviour": "timestamp-optional",
     "osvVulnerabilityAlerts": true,
     "automerge": true
   }
   ```

   `timestamp-optional` keeps deps whose datasource has no release timestamps updating; the default (`timestamp-required`) silently holds them forever. Insrtruct to activate the Mend app, which is a user action: install https://github.com/apps/renovate on the repo with "Selected repositories" ("All repositories" puts Renovate in silent mode). A config already on the default branch skips the onboarding PR.
2. **Gate.** Run the `ensure-tests` Check yourself. Automerge stays on only if it's 🟢 and its CI battery job is a required status check on every base branch. Otherwise remove `automerge: true`, keep the rest, and report the gap — fix it via `ensure-tests` and branch settings, not by weakening the gate.
3. **Opt-outs.** Opting out majors (or a package) is one rule:

   ```json
   { "description": "<why>", "matchUpdateTypes": ["major"], "automerge": false }
   ```
4. **Dependabot.** Delete `.github/dependabot.yml`; `gh api -X PUT repos/<owner>/<repo>/vulnerability-alerts` (alerts on); `gh api -X DELETE repos/<owner>/<repo>/automated-security-fixes` (security updates off).
5. **Validate**: `npx --yes --package renovate -- renovate-config-validator --strict` (finds default locations; when passing a repo config by filename add `--no-global`, or it's validated as global config).

## Action pins and version comments

Every `ensure-*` skill that writes GitHub Actions workflows or pins tool versions follows these rules instead of restating them; they live here because their purpose is Renovate currency.

- Pin every `uses:` action to a full commit SHA, with the action's latest stable release tag as a comment on the same line. A bare SHA with no tag comment blocks Renovate from tracking the action.
- Resolve the pin at apply time with `git ls-remote --tags --refs <url>`, or through the GitHub API when git access is unavailable. Sort tags as versions (`sort -V`, not lexically — `v2.10` would sort before `v2.6`), and skip a prerelease tag (one with a hyphen, such as `v7.0.0-rc1`) when a stable tag covers it.
- A tool version placed in a workflow (usually an `env:` variable) carries a `# renovate: datasource=<datasource> depName=<dep>` comment above it, so the `customManagers:githubActionsVersions` preset keeps it current. Resolve it at apply time to the latest stable release; after apply, Renovate owns the value.

Repository settings (required checks, Dependabot, app installs) need admin rights: propose the exact commands and apply only with approval. Also flip `delete_branch_on_merge` when it is off (`gh api -X PATCH repos/<owner>/<repo> -f delete_branch_on_merge=true`): Renovate reuses branch names, and leftover merged branches pile up and get stale. `gh` is optional: when it is missing or not logged in, don't skip the step — give the user the `gh` line to run later ([`gh api` manual](https://cli.github.com/manual/gh_api)) or the settings page (Dependabot: Settings → Advanced Security; required checks: Settings → Branches or Rules).

**Gotchas** — non-obvious, each one has broken real setups:

- Renovate never automerges a branch with no status checks; never set `ignoreTests`.
- With platform automerge (the default), GitHub merges once *required* checks pass — a battery job that isn't required gates nothing. Without "Allow auto-merge", Renovate merges itself on a later run instead: it works, just slower.
- A CI job that doesn't run on a PR (path filters, `if:` conditions) counts as passing when skipped. The battery must run on manifest-only changes.
- Required reviews and CODEOWNERS block automerge: use an approver (for the Mend app, the renovate-approve helper apps) or a bypass.
- A group automerges only if every member does: don't group opted-out deps with automerged ones.
- Every `packageRules` entry needs at least one `match*` selector, else the config is invalid.
- `config:recommended` ignores dependencies under `test/`, `tests/`, `examples/` directories.
- Renovate merges one PR per base branch per run; queues drain over several runs.

## Check (read-only)

When the user asks to verify rather than fix:

1. List main languages and other dependency sources; confirm each is tracked (`enabledManagers`, `ignorePaths`, disabled rules). Look for `dependabot.yml`; with admin rights, `gh api repos/<owner>/<repo>/vulnerability-alerts` (204 = alerts on, 404 = off) and `gh api repos/<owner>/<repo> --jq .security_and_analysis.dependabot_security_updates`.
2. Read effective soak, automerge, opt-outs, and `semanticCommits` from config plus extended presets.
3. Run the `ensure-tests` Check (reuse a result from the same session); read required checks with `gh api repos/<owner>/<repo>/branches/<branch>/protection` and `gh api repos/<owner>/<repo>/rules/branches/<branch>`.
4. Run the validator; find the latest Renovate PR or Dependency Dashboard update with `gh pr list --author <bot> --state all --limit 1` / `gh issue list`.

If the repo has no dependency manifests, workflows, or container images (markdown/docs only), coverage is 🟢 vacuous, soak/automerge/semantic are 🟢 n/a, and converge steps 1–5 are skipped — Renovate has nothing to manage. Vulnerability alerts are still checked and reported.

Items that need `gh` when it's unavailable are 🟡 "not checked", with the command or page to check by hand.

Report one line per invariant item, then findings, eg.:

```
🔴 coverage   pyproject.toml untracked (enabledManagers); dependabot.yml present
🟢 soak       7 days, Go toolchain and security fixes immediate
🔴 automerge  off: battery is not a required check on main
🔴 semantic   semanticCommits not set
🟢 live       validator OK, last Renovate PR 2 days ago
```

Overall verdict follows the emoji convention: 🔴 if anything is red, else 🟡 for caveats, else 🟢. Apply fixes only after the user approves them.

## References

Read `references/<language>.md` for each main language (`go.md`, `python.md`). For other languages, use Renovate's built-in manager (https://docs.renovatebot.com/modules/manager/) and its defaults; when a repo needs language-specific rules, add `references/<language>.md` following the existing ones.

Read `references/rancher.md` for projects in the `rancher`, `rancherlabs` or `rancher-sandbox` GitHub orgs, instructions in that file take precedence over this file and language-specific files.
