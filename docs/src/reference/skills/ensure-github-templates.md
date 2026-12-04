# ensure-github-templates

Makes sure that the project has issue templates and a pull request template on GitHub.

Level: `essential`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must have a bug report form, a feature request form, an issue template configuration file, and a pull request template. A template can come from the `.github` repository of your organization. The skill checks that each template has the required sections.

## What it fixes

Missing templates are created from the examples of the skill, with the project name filled in. An old Markdown issue template can become a YAML form, and the skill keeps the content. The skill does not copy templates that your organization already provides.

## Example request

"Add issue and pull request templates."

To check without changes, ask the agent to verify only.

## Related

[ensure-contributing](ensure-contributing.md)
