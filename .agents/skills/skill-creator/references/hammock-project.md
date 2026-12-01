# Hammock project specifics

Only applies when the current project is hammock — the repo you are working in. Do not apply to skills created for any other project.

Two skill properties are orthogonal: being **in hammock** (the skill carries `metadata.hammock-level`) and being an **invariant** (the `ensure-*` prefix, with the invariant structure every project requires). A skill can have either, both, or neither.

## metadata.hammock-level

Required for every skill in hammock — the bundled validator (`scripts/validate_skill.py`) enforces it when run with `--hammock`, and rejects the key without it. Adopters climb the levels in order, so the level says how much work the skill asks of a project:

- `essential` — touches only docs and metadata files (README, LICENSE, AGENTS.md). Nothing in the build, CI, or code changes.
- `recommended` — adds tooling or a CI check whose findings are mechanical to clear.
- `advanced` — can require changing project code or ongoing effort, and can fail CI on existing code.

One skill, one level. When parts of an invariant fall at different levels, split it into two skills — the higher one named after the lower one plus its subject (`ensure-golangci-lint`, `ensure-golangci-lint-golden-config`) — and have the higher skill state that it builds on the lower one instead of repeating it.
