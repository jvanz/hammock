---
name: ensure-autoreleases
description: Set up or verify scheduled, unattended GitHub releases with manual dispatch for additional or urgent ones. Use when asked to automate cutting releases, publish on a cadence, or check an unattended release workflow.
metadata:
  hammock-level: recommended
---

# ensure-autoreleases

Invariant: releasing the default branch is automated on a schedule, with manual dispatch available for additional or urgent releases. An automated run releases eligible changes only after all required tests pass on the exact commit being released. The version, grouped notes, tag and artifacts refer to that revision. Retrying incomplete delivery finishes the same tag without duplicating a release or artifact.

Build on `ensure-release-notes` and reuse its single source of versions and notes; the two invariants compose. Leave any setup that meets both bars alone, regardless of workflow count or tool.

Idempotence: applying this skill twice produces no second diff. The first apply may set up the automation and produce the repo's first automated release; later applies do not dispatch, tag or publish.

## Check (read-only)

1. Identify the time-based release mechanism for the default branch: its schedule and the manual dispatch entry, and what the last run released and when.
2. Read `AGENTS.md`, `CONTRIBUTING.md`, release configuration, and tags. Identify the default branch, stable release stream, eligibility and version policy, and last release. If the `ensure-release-notes` bar is missing, report the gap and offer that skill first. If policy and practice conflict, ask rather than choosing one.
3. Trace the schedule and manual dispatch to the tag. Both must select a default-branch SHA, check eligible changes since the stable baseline, and require successful results for **every** required test on that SHA. Check the test identities and sources, not just an overall green status or the latest run on the branch. Missing, skipped, pending, cancelled or failed tests cannot authorize a tag; an empty set of required tests is not a pass.
4. Trace the tag to every promised output, including downstream `push: tags` and `release:` consumers. Verify that version and notes are bound to the tested revision, overlapping runs cannot cut conflicting tags, and delivery can resume for an existing tag without rebuilding from branch HEAD. Check job permissions, tag rules, and environment approvals. If repository settings or run history are unavailable, say what could not be verified.
5. Check the operator and contributor guidance below. Report **satisfied**, **drift**, or **blocked**, naming the missing capability or the specific failed handoff. Do not edit files or exercise a live publisher to check it.

Apply fixes only after the user approves them.

## Converge

Propose the smallest fix to each finding; apply only with approval. Preserve existing release formats and delivery channels. If no time-based mechanism exists, create one with the offered split below, reusing the repo's tooling. If the existing tool cannot tag the tested commit and publish from it unattended — for example, because its version advances only by merging a release PR — propose migrating to one that can.

- **Policy:** follow the repo's eligibility rules, version scheme and tag format, including non-SemVer policies. Only if none exists, offer SemVer with a patch for eligible `chore:` changes when no higher bump applies. Confirm the first release version if there is no stable baseline. Start with one stable default-branch stream; ask which one if ambiguous.
- **Check and tag:** offer an off-the-hour monthly UTC cron (e.g. `17 4 1 * *`), or the maintainer's GitHub Actions schedule, plus manual dispatch through the same gates. Serialize taggers, recheck the baseline before writing, and create the tag at the tested SHA without moving an existing tag. Distinguish an ineligible run (nothing to release) from a failed check or handoff.
- **Publish from tag:** reuse the existing delivery jobs. Give the publisher an independent dispatch for a previously gated tag; verify the tag and build from its commit. Resume missing outputs and report conflicting ones instead of overwriting them. With no existing delivery, publish a GitHub release with the generated notes. If delivery fails after tagging, report the exact tag and retry command.
- **Handoff:** a tag push or release publication by `GITHUB_TOKEN` does not trigger downstream tag or release workflows. Invoke the publisher and its consumers explicitly once. Scope permissions per job, set `persist-credentials: false` on `actions/checkout`, pass `${{ ... }}` values (including step outputs) via `env:` rather than interpolating them inside `run:` blocks, pin every `uses:` action to a full commit SHA with a version comment, and mark project-specific changes to offered workflow settings with `# custom: <reason>`. Report restrictions rather than bypassing them with extra credentials. After writing or editing any workflow, follow ensure-zizmor's "Local check for workflow-producing skills": run zizmor on it locally, apply safe autofixes, and report what remains.
- **Documentation:** in `AGENTS.md`, record the release owner, version policy, cadence and gates in place of stale manual release instructions. In `CONTRIBUTING.md`, explain which changes qualify, how to request an urgent release through the same gates, and how to retry delivery of one tag. Update existing guidance rather than duplicating it.

Re-run the read-only check after applying. For end-to-end verification, have the maintainer use a disposable repo: observe an eligible green SHA ship all expected outputs, verify empty and non-green runs create no tag, then interrupt delivery and retry the same tag without duplicates. Scheduled runs can be delayed, dropped, or disabled after inactivity in public repos; use manual dispatch to exercise the gates without waiting for cron.

## References

- `references/git-cliff-handoff.md` — use when adapting a git-cliff setup; shows how to carry the computed notes through tagging and retry publication without relying on a draft.
