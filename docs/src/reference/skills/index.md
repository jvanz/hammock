# Skills

Every skill of Hammock, by level. [Skills and levels](../../explanations/skills-and-levels.md) explains the levels. A skill that does not apply to a project counts as passed. For example, the Go skills pass in a project with no Go code.

| Skill | Level | What it does |
|---|---|---|
| [`ensure-hammock-readiness`](../../howtos/check-a-project.md) | `essential` | Runs the other skills, one level at a time. |
| [`ensure-agents`](ensure-agents.md) | `essential` | Makes sure that the project has an `AGENTS.md` file that a coding agent can use. |
| [`ensure-contributing`](ensure-contributing.md) | `essential` | Makes sure that the project has a `CONTRIBUTING.md` that tells a new contributor how to test, lint, and submit changes. |
| [`ensure-github-templates`](ensure-github-templates.md) | `essential` | Makes sure that the project has issue templates and a pull request template on GitHub. |
| [`ensure-license`](ensure-license.md) | `essential` | Makes sure that the license file of the project has the correct terms and the correct copyright line. |
| [`ensure-readme`](ensure-readme.md) | `essential` | Makes sure that the project has a README that meets a minimum bar. |
| [`ensure-autoreleases`](ensure-autoreleases.md) | `recommended` | Makes releases happen on a schedule, with no person at the keyboard. |
| [`ensure-commitlint`](ensure-commitlint.md) | `recommended` | Makes sure that every commit message and pull request title follows the [Conventional Commits](https://www.conventionalcommits.org) format. |
| [`ensure-golangci-lint`](ensure-golangci-lint.md) | `recommended` | Wires up [golangci-lint](https://golangci-lint.run) in a Go project. |
| [`ensure-release-notes`](ensure-release-notes.md) | `recommended` | Makes sure that release notes come from [Conventional Commits](https://www.conventionalcommits.org), with no manual writing. |
| [`ensure-renovate`](ensure-renovate.md) | `recommended` | Sets up [Renovate](https://docs.renovatebot.com) to keep all dependencies current. |
| [`ensure-tests`](ensure-tests.md) | `recommended` | Makes sure that the project has a fast and stable test run that guards against broken dependency updates. |
| [`ensure-zizmor`](ensure-zizmor.md) | `recommended` | Adds a scan of the [GitHub Actions](https://docs.github.com/en/actions) workflows with [zizmor](https://docs.zizmor.sh), a tool that finds security problems in workflows. |
| [`ensure-golangci-lint-golden-config`](ensure-golangci-lint-golden-config.md) | `advanced` | Raises the [golangci-lint](https://golangci-lint.run) configuration to the [golden configuration](https://github.com/maratori/golangci-lint-config) of the maratori/golangci-lint-config project. |
| [`ensure-renovate-autofix`](ensure-renovate-autofix.md) | `advanced` | Sets up an AI agent that proposes a fix, as a draft pull request, when a check fails on a [Renovate](https://docs.renovatebot.com) pull request. |
