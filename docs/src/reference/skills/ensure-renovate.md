# ensure-renovate

Sets up [Renovate](https://docs.renovatebot.com) to keep all dependencies current.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

Renovate must track every manifest, GitHub Action, and container image. New versions must wait 7 days, except for security fixes. Updates that pass the test run must merge on their own. Pull request titles must use the [Conventional Commits](https://www.conventionalcommits.org) format. The configuration must be valid, and Renovate must have run in the last 7 days.

## What it fixes

The skill writes or adapts `renovate.json`. It removes [Dependabot](https://docs.github.com/en/code-security/dependabot) version updates, and it keeps Dependabot alerts. It keeps automerge only when `ensure-tests` passes and the test run is a required check. Changes to repository settings need admin rights. The skill shows you the commands and runs them only after you approve.

## Example request

"Set up Renovate with automerge."

To check without changes, ask the agent to verify only.

## Related

[ensure-tests](ensure-tests.md), [ensure-zizmor](ensure-zizmor.md), [Automatic fixes for Renovate pull requests](../../explanations/automatic-renovate-fixes.md)
