# Skills and levels

A skill is a folder with a `SKILL.md` file. The file tells a coding agent how to do one task. Skills follow the [Agent Skills](https://agentskills.io) format, so they work with any agent that supports it.

Every Hammock skill has a name that starts with `ensure-`. Each one states a rule that the project must meet. The skill compares the project to the rule and closes the gap.

## Two modes

Each skill works in two modes:

- Check mode only reads the project. The skill reports what is wrong and changes nothing.
- Fix mode makes the smallest change that closes each gap. The skill shows the plan, and it applies the change after you approve.

A skill is safe to run again. If the project already meets the rule, the skill changes nothing.

## The three levels

A new project cannot fix everything at once. Hammock puts each skill at one of three levels. You climb one level at a time.

| Level | What the skills change | Effort |
|---|---|---|
| `essential` | Only docs and metadata files | Low. No risk to the code. |
| `recommended` | Adds tooling and CI checks | Medium. The fixes are mechanical. |
| `advanced` | Can change project code, or need ongoing effort | High. A person must make decisions. |

### The rule for levels

A project at a level passes every skill at that level and at the levels below it. A project at `recommended` passes all `essential` and all `recommended` skills.

### Why these levels

The `essential` skills build the base that people and agents read first. The `recommended` skills add the automatic checks that make later automation safe. For example, the test run from `ensure-tests` lets [Renovate](https://docs.renovatebot.com) merge updates without a person. The `advanced` skills raise the quality bar, and they can make CI fail until the code is fixed.

### How a skill gets its level

Each `SKILL.md` has a `hammock-level` value in its metadata. The [readiness sweep](../howtos/check-a-project.md) reads this value to decide which skills to run.

See the [list of skills by level](../reference/skills/index.md). To put the levels to use, see [Check a whole project](../howtos/check-a-project.md).
