# ensure-zizmor

Adds a scan of the [GitHub Actions](https://docs.github.com/en/actions) workflows with [zizmor](https://docs.zizmor.sh), a tool that finds security problems in workflows.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must have `.github/workflows/zizmor.yml` that matches the template of the skill. Every `uses:` line must point to a full commit SHA, with the version in a comment. The skill also reads the visibility of the repository. A private repository without [GitHub Advanced Security](https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security) cannot upload the results, and the skill reports it.

## What it fixes

The skill writes the workflow and resolves the current commit of each action. It does not fix the findings of zizmor. Those are decisions for the project.

## Example request

"Set up zizmor for this repository."

To check without changes, ask the agent to verify only.

## Related

[ensure-renovate](ensure-renovate.md)
