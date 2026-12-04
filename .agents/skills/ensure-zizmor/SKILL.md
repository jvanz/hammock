---
name: ensure-zizmor
description: Set up or verify a GitHub Actions security scan with zizmor. Use when asked to add zizmor, scan workflows for security issues, or check that a repo runs zizmor in CI.
metadata:
  hammock-level: recommended
---

# zizmor

Invariant: the repo has a GitHub Actions workflow at `.github/workflows/zizmor.yml` that matches `references/zizmor.yml`, with every `uses:` pinned to a full commit SHA and a version comment.

Scope: GitHub repos only. This skill manages the zizmor workflow file. It does not manage `zizmor.yml` or `.github/zizmor.yml`, the optional config file that tunes zizmor's own rules (see Configuration below). It does not manage branch protection or merge rulesets. That is a different skill.

Idempotence: applying this skill twice produces no further changes.

## Canon

`references/zizmor.yml` is the template. It has no pinned commits, because a stored SHA goes stale. At apply time, find the latest release tag and its commit for each action with `git ls-remote --tags --refs <url>`, then pin to the commit with the tag as a comment, for example `# v0.9.2`. Do this for every `uses:` line, including `actions/checkout`.

Skip prerelease tags (ones with a hyphen, such as `v0.10.0-rc1`) when they sort above the latest stable tag. Pick the highest stable version instead.

Do not pin the zizmor tool itself to a version. The template lets zizmor-action use its own default, so scans stay current.

## Detect visibility and Advanced Security

The workflow's permissions depend on facts about the repo that only the GitHub API gives you. Run this with `gh`, GitHub's command-line tool:

```sh
gh api repos/{owner}/{repo} --jq '{visibility, status: (.security_and_analysis.code_security.status // .security_and_analysis.advanced_security.status)}'
```

Read the result in order, and stop at the first line that applies:

- **`gh` fails, or is not installed or logged in** → you cannot detect anything. Ask the user whether the repo is public, and whether Advanced Security is on. Explain why it matters, using the Risk note below.
- **`visibility` is `public`** → Advanced Security uploads are free and always work. The job needs no `actions: read` permission.
- **`visibility` is `private` or `internal`** → the job also needs an `actions: read` permission. Then read `status`:
  - `enabled` → Advanced Security is on. No finding.
  - `disabled` → this is a finding. See the Risk note below.
  - `null` → you lack admin rights on the repo and cannot tell. Ask the user whether Advanced Security is on, using the Risk note below.

**Risk note.** On a private or internal repo without Advanced Security, zizmor runs, but GitHub rejects the upload of its results. As a result, the job fails on every push and pull request that touches a workflow. Because the findings go to the Security tab rather than the log, nobody sees them either. Fix this by turning on GitHub code security, or by setting `advanced-security: false` so the findings print to the job log instead.

## Converge

Compare the current state to the invariant, then apply the minimal action.

- **No workflow file** → copy `references/zizmor.yml` to `.github/workflows/zizmor.yml`, with commits resolved per Canon. Add `actions: read` to the job's permissions when the repo is private or internal, per Detect above.
- **Workflow differs from the template** → report the differing lines and propose the minimal fix. Preserve any extra permissions or triggers the user added on purpose. Ask before removing them.
- **A pin has no version comment, or trails the latest release** → propose the update. Renovate, set up by `ensure-renovate`, keeps pins current between applies; a bare SHA with no comment blocks it from tracking the pin, so always add the comment.
- **Advanced Security is disabled on a private or internal repo** → propose the fixes from the Risk note above.
- **Visibility or Advanced Security status can't be detected** → ask the user, per Detect above, then treat their answer as the fact for the two rules above.

After the workflow matches the template, if zizmor is installed locally, run it and report its findings. Do not fix findings yourself. That is the project's call.

```sh
zizmor .
```

When zizmor is not installed, say so and point to the GitHub Actions run instead.

## Local check for workflow-producing skills

Any skill that writes or edits GitHub Actions workflow content (not just this one) follows this convention instead of deferring validation to a final, end-of-sweep zizmor run:

1. Immediately after writing or editing the workflow file, if zizmor is installed locally, run `zizmor <path>` on it.
2. Apply safe autofixes with `zizmor --fix=safe <path>` on a clean working tree, then re-run `zizmor <path>` to confirm what remains. Never use `--fix=all` or `--fix=unsafe-only` unattended; those need human review.
3. Report any remaining findings to the user; do not fix those yourself, per Converge above.
4. When zizmor is not installed, say so and point to the GitHub Actions run instead.

This applies to every `uses:` line and permission the skill adds, not just lines copied from a template.

## Check (read-only)

When the user asks to verify rather than fix:

1. Compare `.github/workflows/zizmor.yml` against `references/zizmor.yml`, field by field (triggers, permissions, checkout step, scan step, runner).
2. Check that every `uses:` line is pinned to a full commit SHA with a version comment, and that the commit matches the latest release.
3. Run Detect visibility and Advanced Security above. Flag a private or internal repo with Advanced Security disabled, with the Risk note. When detection fails, ask the user instead of guessing.
4. If zizmor is installed, run it and summarize the findings by severity. If not, say so.

Report as:

```
🟢 ensure-zizmor   workflow matches template, 3/3 pins current, 0 findings
🔴 ensure-zizmor   checkout pin is 2 versions behind; private repo has no Advanced Security
    - actions/checkout pinned to v6.1.0, latest is v7.0.1
    - private repo: enable code security, or set advanced-security: false
🟡 ensure-zizmor   workflow OK, but Advanced Security status could not be checked
    - no admin rights on this repo: is Advanced Security on? (needed since the repo is private)
```

Apply fixes only after the user approves them.

## Configuration

zizmor reads an optional `zizmor.yml` or `.github/zizmor.yml` to tune its own rules:

- `rules.<id>.disable` turns a rule off entirely.
- `rules.<id>.ignore` silences specific findings by file and line.
- `rules.<id>.config` sets per-rule options.
- `rules.<id>.remap.severity` changes a rule's severity.

This skill does not create or edit that file. When a Check run finds something the user wants to accept, you can suggest an `ignore` entry for it. Creating the file stays the user's call.
