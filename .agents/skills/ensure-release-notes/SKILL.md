---
name: ensure-release-notes
description: Set up or verify release-notes automation from Conventional Commits — offer git-cliff where nothing exists, and check existing release-drafter, release-please or git-cliff setups against the bar. Use when asked to add release notes, a changelog, release automation, to check an existing setup, or to migrate away from release-drafter or release-please.
metadata:
  hammock-level: recommended
---

# Release notes

Invariant: the repo has exactly one source of release notes, derived from Conventional Commits and pull request titles, so maintainers do not have to write notes manually (they still may). The next version is derived from them, and notes are grouped (breaking changes, features, bug fixes, maintenance) onto a durable surface: a draft GitHub release, a release pull request updating CHANGELOG.md, or a release created from a tag. One tool owns the process, every `uses:` is pinned to a full commit SHA with a version comment, and permissions are least-privilege. `AGENTS.md` tells agents that release notes are machine-generated; `CONTRIBUTING.md` tells contributors that pull request titles become release notes.

The mechanism does not matter: git-cliff is the implementation this skill *offers* when nothing exists, or when what exists is below the bar. Existing setups that meet the bar are left alone, never migrated.

Note: ensuring Conventional Commits, including pull request titles, is `ensure-commitlint`'s job. This skill assumes the project meets that bar, reports it as a finding when it does not, and never sets it up itself.

Idempotence: applying this skill twice produces no further changes.

## The offered implementation

Two files, copied from the references when they do not exist: `cliff.toml` at the repo root and `.github/workflows/git-cliff.yml`. On every push to the default branch, the workflow computes the next version, generates grouped notes, and replaces the draft GitHub release for that version. The maintainer publishes the draft to cut the release. Publishing is a human action, so `release:` events fire normally, but tags created that way do not fire `push: tags` workflows. When no commits are unreleased, the workflow exits without touching the draft. The draft is machine-owned: it is replaced on every push, so nothing hand-attached to it survives; ship release artifacts from a `release: published` workflow instead. `cliff.toml` sets `tag_pattern = "v?[0-9]+"` so v-prefixed and unprefixed semver tags are both seen as release boundaries; with the git-cliff default only `v`-prefixed tags count, and unprefixed tags make the notes span too far back. Repos that prefix another way need a `# custom:` pattern.

After writing the workflow, follow ensure-zizmor's "Local check for workflow-producing skills": run zizmor on it locally, apply safe autofixes, and report what remains.

After applying, run the workflow once (`workflow_dispatch`) and confirm it succeeds. Startup failures only surface at run time — the most common cause is an org action-allowlist policy, which is why the workflow has no third-party `uses:`: a `run:` step installs git-cliff from the first-party release and checks the tarball against the release's own `.sha512`. The version is a `# renovate:`-annotated `CLIFF_VERSION` env (the `customManagers:githubActionsVersions` preset, as in `ensure-golangci-lint` and `ensure-commitlint`), so Renovate keeps it current; a hash pinned at apply time would go stale on the first Renovate bump and break the automerge gate.

Notes are read from pull request titles: the GitHub integration (`commit.remote.pr_title`, resolved with the job's token) maps each commit to its pull request, so any merge strategy produces correct notes. Commit-message parsers remain as fallback for pull-request-less commits. A non-conventional title lands in Maintenance and contributes at most a patch bump; nothing is silently dropped.

The draft is advisory, not a version oracle. Version and notes are computable at any commit from `cliff.toml` alone; automation should rely on that, never on draft state.

Resolve the placeholders at apply time:

- `<VERSION>` for `CLIFF_VERSION`: the git-cliff release tag, with the leading `v` (the install step strips it). Resolve it once at apply time to the latest stable release, found with `git ls-remote --tags --refs <url> | sort -V` — version sort, not lexical, which would place `v2.10` before `v2.6`; skip a prerelease tag (one with a hyphen) when a stable tag covers it. After apply, Renovate owns it via the `# renovate:` comment.
- `<SHA>` and `<TAG>` for `actions/checkout`: the latest stable release, found the same way. Pin to the commit and add the tag as a comment; a bare SHA blocks Renovate from tracking the action.
- `main`: the repo's default branch.

Mark every project-specific change in the two files with a `# custom: <reason>` comment.

## AGENTS.md and CONTRIBUTING.md

What the automation expects from people is written where those people look, not implied.

- **AGENTS.md**: a short note that release notes, tags and releases are generated by the tool in place, never hand-written, and how a release is cut — publish the draft (git-cliff, release-drafter) or merge the release pull request (release-please). An agent asked to prepare a release must find this. Place it near the other contribution guidance.
- **CONTRIBUTING.md**: a line that pull request titles become release notes entries, so write them for users to read. Place it with the other commit conventions (ensure-contributing's bar). The commit format itself is `ensure-commitlint`'s line, not this one.

## Converge

Compare the current state to the invariant, then apply the smallest fix for each gap.

- **No release-notes automation** → create the offered files from the references and add the two doc notes.
- **Present and meets the bar** (one owner, version derived from Conventional Commits, grouped notes on a durable surface) → leave it, report satisfied. For the offered files, exact match to the references is the fast path; differences fall back to the bar check — propose reverting a difference only when it breaks the bar, and ask first.
- **Below the bar** → report and propose the smallest fix: an unpinned or stale `uses:`; two tools owning releases (ask which one stays); label-driven grouping instead of conventional titles; a workflow that never runs.
- **Migration requested, or repair impractical** → replace with the offered implementation. Ask before removing any file or closing a release pull request. Keep an existing CHANGELOG.md untouched; it stops auto-updating, which is fine.
- **A doc note missing** → add it, per AGENTS.md and CONTRIBUTING.md above.
- **`ensure-commitlint` is not satisfied** → report it and offer to run that skill: the bar's input rule depends on it.

## Check (read-only)

1. Identify what is present: `cliff.toml` plus a workflow that uses git-cliff; `.github/release-drafter.yml` plus its workflow; `release-please-config.json` plus its workflow; something else; nothing. Two tools at once is below the bar.
2. Check the bar items: conventional input (no label-driven grouping), derived next version, grouped notes, durable surface, least-privilege permissions, one owner.
3. For the offered files, diff against the references, ignoring placeholders and `# custom:` marks.
4. Check every `uses:` in the release workflows: full SHA with a tag comment, and the tag is the latest release.
5. Check that the doc notes exist in AGENTS.md and CONTRIBUTING.md.
6. Check that `ensure-commitlint` is satisfied: it lints the pull request titles the notes are built from.
7. Report caveats — findings only, never changes:
   - release-please: releases and pull requests created with `GITHUB_TOKEN` do not trigger other workflows, so any workflow on `push: tags` or `release:` will not run for them, and CI will not run on the release pull request. The repo setting "Allow GitHub Actions to create and approve pull requests" must be on: `gh api repos/{owner}/{repo}/actions/permissions/workflow --jq .can_approve_pull_request_reviews`. When `gh` fails, ask the user.
   - git-cliff: tags from published drafts do not fire `push: tags` workflows; consumers should use `release:` triggers. A release workflow that still uses a third-party action (e.g. `orhun/git-cliff-action`) fails with `startup_failure` when the org restricts third-party actions; the offered workflow avoids them. When merge commits are allowed (`gh api repos/{owner}/{repo} --jq '{allow_squash_merge, allow_rebase_merge, allow_merge_commit}'`), note that squash merges give the cleanest notes: a multi-commit pull request merged as a merge commit produces one note entry per commit, and pull-request-less commits render without a link.

Report as:

```
🟢 ensure-release-notes   git-cliff meets the bar; pins current; doc notes present
🔴 ensure-release-notes   no release-notes automation
    - offer: cliff.toml + .github/workflows/git-cliff.yml from the references
🟡 ensure-release-notes   release-please meets the bar, with caveats
    - push: tags workflows will not fire for releases created with GITHUB_TOKEN
    - repo setting "Allow GitHub Actions to create and approve pull requests" is off
```

Apply fixes only after the user approves them.

## References

- `references/cliff.toml` — grouping canon: pull-request-title parsers with a first-line message fallback, breaking via the `!` marker or a `BREAKING CHANGE` footer, the four sections, and a `tag_pattern` that accepts v-prefixed and unprefixed semver tags
- `references/git-cliff-workflow.yml` — draft-release workflow with a checksum-pinned git-cliff install (no third-party `uses:`), a `# renovate:`-annotated `CLIFF_VERSION` env, and the `<SHA>` / `<TAG>` / `<VERSION>` placeholders to resolve at apply time
