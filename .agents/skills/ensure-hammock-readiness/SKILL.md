---
name: ensure-hammock-readiness
description: Check or bring a project up to Hammock's maintenance readiness standard. Use when asked to check "everything", do a maintenance sweep, ensure hammock readiness, or get a project up to standard.
---

# Hammock readiness

Invariant: the project passes every available `ensure-*` readiness skill.

Not every `ensure-*` skill follows hammock's structure (an invariant plus a read-only Check section). Handle the ones that don't by marking the skill 🟡 with a one-line note that it couldn't be checked — never fail the sweep over a foreign skill's structure.

Idempotence: applying this skill twice produces no further changes.

## Sweep

1. Identify all available `ensure-*` skills from your skill list.
2. Run each in read-only check mode (its Check section, per the foreign-skill rules above), gathering findings.
3. Report, then stop and let the user choose how to proceed.

## Report

For each skill, one line with a status emoji and a one-line verdict; findings follow beneath:

- 🟢 — meets the invariant
- 🟡 — meets it with caveats (borderline items, things worth a look)
- 🔴 — drift; findings listed

Finish with an overall verdict and one line explaining it: overall is 🔴 if anything is 🔴, else 🟡 if anything is 🟡, else 🟢.

```
🟢 ensure-license   MIT, attribution OK
🔴 ensure-readme    no what-is paragraph; 2 broken links
    - no what-is paragraph: first section is a changelog
    - broken links: docs/setup.md, CONTRIBUTING.md
🟢 ensure-changelog format matches Keep a Changelog
Overall: 🔴 — readme drift is the only blocker
```

## Fixing

After the report, offer two paths and let the user pick:

- **Fix all in one go**: propose the combined batch of fixes with an importance ordering (🔴 first, then 🟡; within a level, order by how much the fix unblocks the rest — e.g. a license fix before changelog work that references it). Apply only after approval, then re-run each touched skill's check to confirm convergence.
- **Step by step**: walk through skills in the same importance ordering, one at a time — report, propose, apply, re-check — so the user can steer between steps.
