# ensure-golangci-lint-golden-config

Raises the [golangci-lint](https://golangci-lint.run) configuration to the [golden configuration](https://github.com/maratori/golangci-lint-config) of the maratori/golangci-lint-config project.

Level: `advanced`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must meet `ensure-golangci-lint` first. The `.golangci.yml` file must be based on the golden configuration. Each change from it must have a `custom:` comment with a reason. A Makefile must have `lint` and `lint-fix` tasks that use the same version as CI. [Renovate](https://docs.renovatebot.com) must update both versions together.

## What it fixes

The skill downloads the current golden configuration and carries over your settings as marked changes. It can also migrate a v1 file. The stricter rules can report many problems in existing code. This is the reason for the `advanced` level.

## Example request

"Adopt the golangci-lint golden config."

To check without changes, ask the agent to verify only.

## Related

[ensure-golangci-lint](ensure-golangci-lint.md)
