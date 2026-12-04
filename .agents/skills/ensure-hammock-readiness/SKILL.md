---
name: ensure-hammock-readiness
description: Check or bring a project up to Hammock's maintenance readiness standard, one level at a time. Use when asked to check "everything", do a maintenance sweep, ensure hammock readiness, or get a project up to standard.
metadata:
  hammock-level: essential
---

# ensure-hammock-readiness

Invariant: the project passes every available `ensure-*` readiness skill.

Skills carry a `metadata.hammock-level` of `essential`, `recommended`, or `advanced`. The levels are ordered: essential only touches docs and metadata, recommended adds tooling and CI, advanced can require changes to project code. A project at a level passes every skill at that level and below.

Idempotence: applying this skill twice produces no further changes.

## Check (read-only)

1. Read the `hammock-level` of every skill in your skill list.
2. Run each skill at or below the target level in read-only check mode (its Check section), gathering findings. The target level is the next one above the highest level the project fully passes; when the user names a level or asks for "everything", that is the target.
3. Report, then stop and let the user choose how to proceed.

A skill that does not apply to the project (a Go skill in a non-Go repo) counts as passed.

Not every skill follows hammock's structure (an invariant plus a read-only Check section) — workflow skills have no Check section at all. Handle the ones that don't by marking the skill 🟡 with a one-line note that it couldn't be checked — never fail the sweep over a foreign skill's structure.

Apply fixes only after the user approves them.

## Report

State the highest level fully passed, then the next level's skills: one line each with a status emoji and a one-line verdict, findings beneath.

- 🟢 — meets the invariant
- 🟡 — meets it with caveats (borderline items, things worth a look), or could not be checked
- 🔴 — drift; findings listed

Do not report levels beyond the target unless the user asked for them.

```
Level: none passed — target: essential
🟢 ensure-license   MIT, attribution OK
🔴 ensure-readme    no what-is paragraph; 2 broken links
    - no what-is paragraph: first section is a changelog
    - broken links: docs/setup.md, CONTRIBUTING.md
🟢 ensure-changelog format matches Keep a Changelog
```

## Fixing

The goal is one level at a time: fix what the target level needs, not what higher levels would.

After the report, offer two paths and let the user pick:

- **Fix all in one go**: propose the combined batch of fixes for the target level with an importance ordering (🔴 first, then 🟡; within a level, order by how much the fix unblocks the rest — e.g. a license fix before changelog work that references it). At the `recommended` level, `ensure-zizmor` always goes first regardless of its status: it establishes the security-scan baseline that every other skill's generated workflow content follows (see ensure-zizmor's "Local check for workflow-producing skills"). Apply only after approval, then re-run each touched skill's check to confirm convergence — workflow files are already zizmor-clean at that point, since each skill checked its own output as it generated it.
- **Step by step**: walk through skills in the same importance ordering, one at a time — report, propose, apply, re-check — so the user can steer between steps.
