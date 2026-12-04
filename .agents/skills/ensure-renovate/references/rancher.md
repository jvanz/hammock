# Rancher reference

Rancher-related projects (the `rancher`, `rancherlabs` and `rancher-sandbox` orgs) must use the setup documented in [rancher/renovate-config](https://github.com/rancher/renovate-config). They use the self-hosted option, not Mend. This special case is unavoidable: the org-level reconciler overwrites repo-local configs, so a setup converged per SKILL.md would not survive its next sync.

The setup changes often, so never write its files from memory or from this reference: read them from a fresh checkout of the `release` branch, which consumers point to:

```sh
git clone --depth 1 --branch release https://github.com/rancher/renovate-config /tmp/renovate-config
```

Read, from the checkout:

1. `README.md` — presets, release-branch presets, "Opting into automerge", "GitHub requirements for automerge", "Go generation dependencies".
2. `.github/workflows/renovate-deploy.yml` — what the official Deploy Renovate workflow does to a repo. Don't dispatch it; reproduce its effect for this repo yourself, so the changes below land in the same PR.
3. The templates it installs: `files/renovate.json`, `files/renovate-vault.yml`, plus `files/auto-approve-bot-prs.yml` when base branches require approvals.

Rancher's own guides are the [user-facing documentation](https://github.com/rancher/security-team/tree/main/docs/guides/renovate) (GitHub login required). Take usage guidance from them, and point users there. They lag the checkout (older workflow name, option names), so where they differ, the checkout wins.

## Changes on top of the templates

These come from this skill, not from Rancher:

- `"semanticCommits": "enabled"` at top level, and `customManagers:githubActionsVersions` in `extends`.
- Automerge: extend the `automerge` preset as the README documents, which keeps Rancher's exceptions (e.g. Kubernetes minors), and add top-level `"automerge": true` so majors and every other update type automerge too. Both are subject to the gate in SKILL.md.
- Soak: the preset soaks Go toolchain updates and vulnerability fixes for 2 days; the invariant says none. Add a rule with `"minimumReleaseAge": null` for the same packages (copy the matchers of the preset's "Keep Go updates, including security bumps, on a two day release age" rule) and set `"vulnerabilityAlerts": { "minimumReleaseAge": null }`.
- Base branches: keep only the branches the repo maintains, each mapped to its `rancher-<version>` preset. If branch names don't reveal the Rancher version, ask.
- Go is covered by the presets: don't add `references/go.md` rules. Python and other languages are not: apply their references.

## What the user has to do

The skill can't do these; hand the user this list once the PR is up:

1. Review and merge the PR.
2. As repo admin, set up the branch rules from "GitHub requirements for automerge" in the README: allow auto-merge, make the battery a required check, add `renovate-rancher` to the push-restriction list, and either add the auto-approve workflow or have the app allowed to merge without approvals.
3. Start the first run without waiting for the schedule (Actions → Renovate → Run workflow, "Override all schedules" = true): `gh workflow run renovate-vault.yml -f overrideSchedule=true`.
4. If that run fails to start, or Renovate PRs can't merge, the repo isn't enabled for the shared Renovate app yet: ask EIO to enable it (see "Deploy / install in repository" in the operations guide).
5. To watch Renovate across repos, use the "Renovate dashboard" issue in `rancher/security-team`.

## Check

Compare the repo against the freshly fetched templates, ignoring the changes above and the repo's own customizations. The official reconciler is the Sync Renovate configs workflow; without `dryRun=false` it only reports:

```sh
gh workflow run renovate-sync.yml -R rancher/renovate-config -f target=<owner>/<repo>
gh run list -R rancher/renovate-config --workflow renovate-sync.yml --limit 1   # wait until completed
gh run download <run-id> -R rancher/renovate-config -n renovate-config-sync -D /tmp/renovate-config-report
```

Without `gh` or without permission to dispatch it, run the same script from the checkout (`--out` writes the report; only `--apply` changes anything):

```sh
cd /tmp/renovate-config && GH_TOKEN=<token> python3 .github/scripts/sync_renovate_configs.py --target <owner>/<repo> --out /tmp/renovate-config-report
```

Its proposed changes in `summary.md` (outdated workflow caller, preset references, EOL or missing release presets) are 🔴 hosting findings.
