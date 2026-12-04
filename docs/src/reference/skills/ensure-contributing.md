# ensure-contributing

Makes sure that the project has a `CONTRIBUTING.md` that tells a new contributor how to test, lint, and submit changes.

Level: `essential`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The file must give the commands to run the tests and the linters. It must explain the development environment, the generated code, where to write tests, the commit rules, and the pull request process. Each item that does not apply to the project is skipped. The skill checks every command against the project.

## What it fixes

A missing file is drafted from the Makefile, the CI workflows, and the test suites. You see the draft before the skill writes it. The skill adds missing items and corrects old commands. It does not add a code of conduct or text from the README.

## Example request

"Write a CONTRIBUTING.md for this project."

To check without changes, ask the agent to verify only.

## Related

[ensure-agents](ensure-agents.md), [ensure-commitlint](ensure-commitlint.md), [ensure-github-templates](ensure-github-templates.md)
