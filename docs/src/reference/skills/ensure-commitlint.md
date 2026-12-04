# ensure-commitlint

Makes sure that every commit message and pull request title follows the [Conventional Commits](https://www.conventionalcommits.org) format.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must have a `commitlint.config.js` that matches the template. Each change from the template must have a `custom:` comment with a reason. A CI job must check each commit of a pull request and the pull request title. `AGENTS.md` must tell agents to use the format.

## What it fixes

The skill copies the template and adds the CI job. It adds the missing note to `AGENTS.md`. It asks you before it replaces a configuration that already exists.

## Example request

"Set up [commitlint](https://commitlint.js.org)."

To check without changes, ask the agent to verify only.

## Related

[ensure-release-notes](ensure-release-notes.md), [ensure-agents](ensure-agents.md)
