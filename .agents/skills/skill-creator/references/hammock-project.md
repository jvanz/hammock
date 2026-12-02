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
