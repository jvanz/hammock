# The three levels

A new project cannot fix everything at once. Hammock puts each skill at one of three levels. You climb one level at a time.

| Level | What the skills change | Effort |
|---|---|---|
| `essential` | Only docs and metadata files | Low. No risk to the code. |
| `recommended` | Adds tooling and CI checks | Medium. The fixes are mechanical. |
| `advanced` | Can change project code, or need ongoing effort | High. A person must make decisions. |

## The rule

A project at a level passes every skill at that level and at the levels below it. A project at `recommended` passes all `essential` and all `recommended` skills.

## Why these levels

The `essential` skills build the base that people and agents read first. The `recommended` skills add the automatic checks that make later automation safe. For example, the test run from `ensure-tests` lets [Renovate](https://docs.renovatebot.com) merge updates without a person. The `advanced` skills raise the quality bar, and they can make CI fail until the code is fixed.

## How a skill gets its level

Each `SKILL.md` has a `hammock-level` value in its metadata. The [readiness sweep](readiness-sweep.md) reads this value to decide which skills to run.

## Skills by level

| Level | Skills |
|---|---|
| `essential` | `ensure-readme`, `ensure-license`, `ensure-agents`, `ensure-contributing`, `ensure-github-templates` |
| `recommended` | `ensure-zizmor`, `ensure-commitlint`, `ensure-golangci-lint`, `ensure-tests`, `ensure-renovate`, `ensure-release-notes`, `ensure-autoreleases` |
| `advanced` | `ensure-golangci-lint-golden-config` |

A skill that does not apply to a project counts as passed. For example, the Go skills pass in a project with no Go code.
