# Check a whole project

The skill `ensure-hammock-readiness` runs the other skills for you, one level at a time.

Level: `essential`.

## How to use it

Ask your agent: "Is this project hammock ready?"

## What happens

1. The agent reads the level of every skill.
2. It finds the highest level that the project fully passes. The target is the next level above it. If you name a level, or ask for "everything", that level is the target.
3. It runs the check mode of each skill at or below the target. It changes nothing.
4. It reports the result and stops.

## The report

The report names the highest level that the project passes. Then it lists the skills of the target level, one line for each:

- 🟢 The project meets the rule.
- 🟡 The project meets the rule with caveats, or the skill could not be checked.
- 🔴 The project does not meet the rule. The findings follow.

## Fix the findings

After the report, you choose one way:

- Fix all: the agent proposes one batch of fixes for the target level, with the most important first. It applies the batch after you approve, and then it checks again.
- Step by step: the agent handles one skill at a time. It reports, proposes, applies, and checks. You can change course between steps.

The agent fixes only what the target level needs. It does not fix what higher levels need.

Related: [Skills and levels](../explanations/skills-and-levels.md).
