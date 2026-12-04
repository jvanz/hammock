# ensure-golangci-lint

Wires up [golangci-lint](https://golangci-lint.run) in a Go project.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must have a golangci-lint v2 configuration file. A CI job must run the linter on every push and pull request. [Renovate](https://docs.renovatebot.com) must keep the version in that job current. The skill applies only to a project with a `go.mod` file at the root.

## What it fixes

A missing configuration gets a minimal v2 file. A v1 file is migrated, and the skill reports what changed. The skill does not rewrite your code to satisfy the linters. If the linters report problems, they remain for you to fix.

## Example request

"Add golangci-lint to this Go project."

To check without changes, ask the agent to verify only.

## Related

[ensure-golangci-lint-golden-config](ensure-golangci-lint-golden-config.md), [ensure-renovate](ensure-renovate.md)
