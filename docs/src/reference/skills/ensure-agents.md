# ensure-agents

Makes sure that the project has an `AGENTS.md` file that a coding agent can use.

Level: `essential`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The file exists at the root. It gives working commands to install, build, test, and lint. It states the conventions that an agent cannot read from the project files. The skill checks each command against the manifests and the CI workflows, because a wrong command is worse than a missing one.

## What it fixes

The skill creates the file or corrects it. It removes nothing that you wrote. It does not add text that the agent can find in the project files.

## Example request

"Check that AGENTS.md is correct."

To check without changes, ask the agent to verify only.

## Related

[ensure-contributing](ensure-contributing.md), [ensure-tests](ensure-tests.md)
