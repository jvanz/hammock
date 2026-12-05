---
name: ensure-renovate-autofix
description: Set up or verify automatic fixes for failing Renovate pull requests with Sherpa, Hammock's AI agent in a sandbox that opens a draft pull request for a person to review. Use when asked to fix Renovate or dependency-update PRs automatically, add the Sherpa CI fix, or check that setup.
compatibility: requires git; gh is optional, without it the user gets the equivalent manual steps
metadata:
  hammock-level: advanced
---

# ensure-renovate-autofix

Invariant: the repo holds to `ensure-renovate`, **and** when a check fails on a Renovate pull request, Sherpa proposes a draft pull request against that branch for a person to review. It never changes the Renovate branch itself. Specifically:

1. **Wired safely.** One workflow has three jobs that follow the testsuite job, as in `references/workflow.yml`:
   - Collect and open-PR call the reusable workflows `ci-fix-collect.yml` and `ci-fix-open-pr.yml`. Fix calls the action `actions/ci-fix`. All three are from `moio/hammock`.
   - They run only when the testsuite job failed, on `pull_request`, for `renovate[bot]`.
   - Their names start with `Sherpa CI fix`, or `ignoreJobs` in the configuration covers the names.
   - No `pull_request_target` or `workflow_run` trigger, no `secrets: inherit`, and no permission beyond the template's.
   - `timeout-minutes` of the fix job is above the agent's limit, 35 minutes unless `SHERPA_AGENT_TIMEOUT` says otherwise.
2. **One release.** The refs of the three parts and every `sherpa-version` name the same release. Every `sherpa-sha256` is that release's SHA-256 of `sherpa_linux_amd64.tar.gz`, from its `checksums.txt`.
3. **Same toolchain as the testsuite.** Steps before the action install what the testsuite job installs. The `sandbox` section of the configuration allows what that toolchain needs, and nothing else.
4. **Least privilege.** In `.github/sherpa/ci-fix.json`, `checkout.writable` lists only the paths the agent must edit. `checkout.protected` covers manifests, lockfiles and build files, each with a `reason`. The file follows the rules in Configuration below.
5. **Repo state.** A GitHub App is installed on the repo with write access to contents and pull requests and none to workflows. The secrets `APP_ID` and `APP_PRIVATE_KEY` exist. The label of `pullRequest.label` exists.
6. **Model.** Either the default (Copilot models, `copilot-requests: write` on the fix job and no other secret), or a provider with `model`, `llm-url`, `llm-api`, `llm-key` and `llm-headers` all set, with the key in a secret.
7. **Renovate leaves the pins alone.** Renovate can bump the `uses:` ref but not `sherpa-sha256`, so a bump would break the fix job. A `packageRules` entry disables `moio/hammock`, with a `description` saying a person bumps release and checksum together.

Idempotence: applying this skill twice produces no further changes.

If `ensure-renovate` does not hold, report its gaps first and stop. Its automerge gate already requires a green testsuite that is a required check; this skill adds no testsuite rule of its own.

## Configuration

Sherpa refuses the file if it breaks these rules, so a mistake stops the run instead of weakening it:

- `version` is `1`. No unknown field.
- A `writable` path is relative, has no `..`, and is not in `.git` or `.github`.
- A `protected` entry has a valid `glob` and a `reason`.
- A sandbox path starts with `/` or `$HOME/`. Host and variable names are valid.

Sections: `checkout`, `ignoreJobs` (default `^Sherpa CI fix`), `sandbox` (`groups`, `read`, `caches`, `created`, `env`, `domains`), `prompt.addendum` (a file with extra instructions), `pullRequest` (`label`, `titlePrefix`, `signoff`, `author`). The file is read from the pull request's own checkout, so a pull request that edits it changes the rules of its own fix; tell the user to review such changes with care.

## Converge

**Reuse first.** When a CI fix setup exists, check it against the invariant and fix only the gaps; do not rewrite it into the template.

1. **Release.** Pick the latest stable release of `moio/hammock`. Pin the three `uses:` lines per the action-pinning rules in `ensure-renovate`. Read `sherpa-sha256` from `checksums.txt` of the release (`gh release download <tag> --repo moio/hammock --pattern checksums.txt --output -`).
2. **Workflow.** Add the jobs of `references/workflow.yml` to the workflow that runs the testsuite, set `needs:` to its job id, and add the toolchain setup steps of that job to the fix job. Mark every change from the template with `# custom: <reason>`; an unmarked deviation is a finding. Then run the local check of `ensure-zizmor` on the file; its Converge runs when the repo lacks a scan.
3. **Configuration.** Create `.github/sherpa/ci-fix.json` from the language reference. Propose `writable` from the source directories and `protected` from the manifests, lockfiles and build files, and ask the user to confirm: it sets what the agent may touch.
4. **Renovate.** Renovate setup itself is `ensure-renovate`; run its Converge when the repo lacks it. Add the opt-out of invariant 7 to the Renovate configuration.
5. **Repo state.** The user must create the GitHub App (Settings → Developer settings → GitHub Apps: webhook off, contents and pull requests read and write, install on this repo only). Give these steps, then the commands, which need admin rights and run only with approval: `gh secret set APP_ID --body <id>`, `gh secret set APP_PRIVATE_KEY < <pem file>`, `gh label create <label>`.
6. **Model.** Keep the default unless the user names a provider; then set the five inputs on the action, drop `copilot-requests: write`, and set the same `model` on the open-PR part.

**Gotchas:**

- Call each part once per workflow run: they share artifacts under fixed names.
- The checks that verify a fix run on the draft pull request that Sherpa opens, not in the fix job.
- The jobs must not be skipped when the testsuite job fails: keep `always()` in the collect job's `if:`.
- The fix job's checkout uses `ref: ${{ github.event.pull_request.head.sha }}` and `persist-credentials: false`.

## Check (read-only)

When the user asks to verify rather than fix:

1. Run the check of `ensure-renovate`. If it does not hold, report its gaps and stop.
2. Read the workflows for invariant 1 and 2, the configuration for 3 and 4, and the model inputs for 6. For 7 read the Renovate configuration.
3. With `gh`, check `gh secret list` and `gh label list` for 5; the GitHub App installation and permissions cannot be verified with a user token, so report them 🟡 "not checked" with the settings page. Without `gh`, all of 5 is 🟡.
4. Look for a run: `gh pr list --search "head:renovate" --state all` for a draft pull request labelled with `pullRequest.label`. None is no finding; report it as an info line.

Report one line per invariant item, findings indented beneath. 🟢 meets the invariant, 🟡 meets it with caveats or could not be checked, 🔴 drift:

```
🟢 wired      3 jobs after `test`, renovate[bot] only, timeout 75 min
🔴 release    action at v0.2.0, workflows at v0.1.0
🟢 toolchain  setup-go as in `test`, sandbox groups go_runtime
🟡 repo       secrets and label present; App installation and permissions not checked
🔴 renovate   moio/hammock is not disabled; a bump would break the fix job
```

Overall verdict: 🔴 if anything is red, else 🟡 for caveats, else 🟢. Apply fixes only after the user approves them.

## References

- `references/workflow.yml` — the three jobs, with pins and checksums left as placeholders. Pin at apply time, per Converge.
- `references/go.md` — the `ci-fix.json` and the toolchain steps for a Go project. Read it for a Go repo. For another language, derive `sandbox` from what the testsuite needs (runtime group, tool paths, caches, environment, hosts), then add `references/<language>.md` following `go.md`.
