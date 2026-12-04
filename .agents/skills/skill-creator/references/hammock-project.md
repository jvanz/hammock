# Hammock project specifics

Only applies when the current project is hammock — the repo you are working in. Do not apply to skills created for any other project.

Two skill properties are orthogonal: being **in hammock** (the skill carries `metadata.hammock-level`) and being an **invariant** (the `ensure-*` prefix, with the invariant structure every project requires). A skill can have either, both, or neither.

## metadata.hammock-level

Required for every skill in hammock — the bundled validator (`scripts/validate_skill.py`) enforces it when run with `--hammock`, and rejects the key without it. Adopters climb the levels in order, so the level says how much work the skill asks of a project:

- `essential` — touches only docs and metadata files (README, LICENSE, AGENTS.md). Nothing in the build, CI, or code changes.
- `recommended` — adds tooling or a CI check whose findings are mechanical to clear.
- `advanced` — can require changing project code or ongoing effort, and can fail CI on existing code.

One skill, one level. When parts of an invariant fall at different levels, split it into two skills — the higher one named after the lower one plus its subject (`ensure-golangci-lint`, `ensure-golangci-lint-golden-config`) — and have the higher skill state that it builds on the lower one instead of repeating it.

## Invariant design principles

Principles for `ensure-*` skills:

- **Avoid special cases.** Prefer a design that works in every context — every org, every merge strategy, every shell. Add a context-specific branch only where no viable general design exists, and report to the user developing the skill why it is unavoidable.
- **Leave working machinery alone.** When the invariant can be stated at input/output level, check existing setups against that bar, not against the skill's own canon: the references are what the skill offers when nothing exists, not what it demands. Machinery that meets the bar is reported satisfied, never migrated.

## Canon marking

When a skill's invariant references a canon — a template, a borrowed config, or an offered file with placeholders — every project-specific change to it carries a `custom: <reason>` comment, in the file's own comment dialect (`//`, `#`, YAML inline), next to the changed line. An unmarked deviation from the canon is a finding. State the rule inline in the skill, with its dialect and any idioms (banner comments, in-place markers); the why needs no repetition in every skill — one line of rationale in the referencing unit suffices.

## Relationships between skills

Two modes for runtime cross-references; state which applies in one line:

- **Precondition** (a level split, e.g. `ensure-golangci-lint-golden-config` on `ensure-golangci-lint`): the higher skill's Check verifies the lower skill first, reports its gaps, and stops — it never restates or duplicates the lower invariant. Canonical phrasing: "If `X` does not hold, report its gaps first and stop."
- **Sub-concern** (the skill needs one piece of another skill's territory, e.g. Renovate setup): name the owner and delegate wholly — "`ensure-y`'s setup itself is `ensure-x`; run its Converge when the repo lacks it" — never implement fragments of the other invariant.

Cross-references always name the sibling skill explicitly; they never point at skill-creator or its references, because a runtime skill must stay self-sufficient when adopted outside this repo.

## Report format

Read-only checks report as a list of verdict lines, never a table. One line per checked item: a status emoji (🟢 meets the invariant, 🟡 meets it with caveats or could not be checked, 🔴 drift) and the one-line verdict; findings indented beneath the line they belong to. State the emoji legend inline in the skill — never point at this file, a runtime skill must stay self-sufficient. Every `ensure-*` skill's `## Check (read-only)` section ends, as its last line, with: "Apply fixes only after the user approves them." The validator enforces this.
