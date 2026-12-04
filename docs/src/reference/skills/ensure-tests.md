# ensure-tests

Makes sure that the project has a fast and stable test run that guards against broken dependency updates.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

For each main language, the test run must cover at least 10% of the code. Every direct dependency must be used by at least one test. The run must be green, finish in under 15 minutes, and need no network and no credentials. `AGENTS.md` must give the command. CI must run it on every pull request.

## What it fixes

The skill reuses existing tests first. It adds a new test only for a dependency that no test uses. It does not remove tests that fail or that are flaky. It fixes them. It checks that the run stays green over 10 runs in a row.

## Example request

"Check the tests of this project."

To check without changes, ask the agent to verify only.

## Related

[ensure-renovate](ensure-renovate.md), [ensure-agents](ensure-agents.md)
