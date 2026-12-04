# Architecture

Hammock is a set of agent skills, tools, and harnesses that take repetitive maintenance work off the open-source maintainer's plate (see the README for the why and for adoption). This document covers how the skillset itself is put together: the layers, the shape of an invariant skill, and how skills relate. Day-to-day process — validation battery, commit conventions, releases — lives in AGENTS.md and CONTRIBUTING.md.

- `.agents/skills/<skill-name>/` holds one skill each: `SKILL.md` (required), optional `references/` (canon files and per-language mechanics), optional `scripts/` (Python, stdlib only). Anatomy, naming, and frontmatter rules are owned by `skill-creator`.

## Layers

- **`skill-creator`** (workflow skill — authors skills). Harness-agnostic by design: it must work in any project, so nothing in it assumes hammock. It owns the skill anatomy, the naming conventions (`ensure-` prefix = invariant skill; otherwise a workflow/role name), and the structural validator (`scripts/validate_skill.py`); the `--hammock` flag adds project-specific checks. Everything hammock-specific about *authoring* — `metadata.hammock-level`, report conventions, canon marking, skill relationships — lives in its `references/hammock-project.md`, which is authoring-time policy only.
- **`ensure-*` invariant skills** — one maintenance concern per skill (license, README, AGENTS.md, CONTRIBUTING.md, tests, Renovate, linting, commitlint, release notes, releases, GitHub templates, zizmor, …). These are the runtime product, adopted onto foreign repos. Each carries `metadata.hammock-level` (`essential` → `recommended` → `advanced`): adopters climb the levels in order, one skill covers one level, and a concern spanning levels is split into two skills, the higher stating it builds on the lower (e.g. `ensure-golangci-lint` → `ensure-golangci-lint-golden-config`).
- **`ensure-hammock-readiness`** — the adoption sweep: runs every skill's read-only Check up to a target level, reports, and converges after approval.

## Runtime self-sufficiency

An `ensure-*` skill must keep working when copied out of this repo. It therefore never depends on skill-creator or hammock-project.md being loaded: recurring conventions are stated inline in each skill, and runtime cross-references point at sibling `ensure-*` skills, never at authoring docs. hammock-project.md rules exist so *authors* keep the inline statements consistent, not so runtime skills can abbreviate them.

## Shape of an invariant skill

State the invariant first (what must be true, independent of the current state), then idempotence, then convergence as drift → minimal fix. Sections: `## Check (read-only)`, ending — validator-enforced — with "Apply fixes only after the user approves them.", and `## Converge`, plus a bottom `## References` describing every reference file. Checks report as verdict lines, not tables (🟢 / 🟡 / 🔴 legend stated inline, findings indented beneath the line they belong to).

Recurring conventions, each stated inline:

- **Canon.** Reference files are canons — what the skill *offers* when nothing exists, not what it demands. Machinery that already meets the invariant is reported satisfied, never migrated. Every project-specific change to a canon carries a `custom: <reason>` mark in the file's comment dialect; an unmarked deviation is a finding.
- **Pins and versions.** GitHub-Actions pinning and Renovate-tracked version comments follow the rules owned by `ensure-renovate` ("Action pins and version comments"); skills that write workflows point there instead of restating them.
- **Delegation.** Concerns that overlap with another skill are delegated: the other skill's Converge runs when the repo lacks the concern; invariant fragments are never re-implemented.

## Relationships between skills

Two modes, with canonical phrasings in hammock-project.md:

- **Precondition** (a level split): the higher skill's Check verifies the lower skill first, reports its gaps, and stops — never restates or duplicates ("If `X` does not hold, report its gaps first and stop.").
- **Sub-concern**: the skill needs one piece of another skill's territory and delegates wholly ("`ensure-y`'s setup itself is `ensure-x`; run its Converge when the repo lacks it.").
