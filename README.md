# Hammock

A set of agent skills, tools, and harnesses that take repetitive maintenance work off the open source maintainer's plate.

Started in [HackWeek 26](https://hackweek.opensuse.org/26/projects/project-hammock-llm-powered-oss-maintenance).

## Why

Much of what open source maintainers do is routine: keep dependencies current, review and merge low-risk PRs, cut releases, keep docs and tests from rotting. This work is important but often crowds out the work that actually needs a human. Each of these tasks is well-defined, has clear success criteria, and is verifiable — which makes them good candidates for delegation to coding agents.

Hammock aims to make that delegation practical and safe, so maintainers stay in the loop where it matters and stop being the bottleneck where it doesn't.

## Approach

Hammock is built as **agent skills and tools** rather than a monolithic CI bot:

- Skills are portable instructions that work with all agent harnesses, maintainers can run them locally or in automation.
- Tools and harnesses provide the plumbing and automation hooks.

## How to use

Skills follow the [Agent Skills](https://agentskills.io) spec: symlink or copy this repo's `.agents/skills/` into your project (or `~/.agents/skills/`), and your harness picks them up. See your harness's skill docs for other locations.

To check Hammock readiness or improve a project, ask your agent **is this project hammock ready?**: it sweeps the `ensure-*` skills one level at a time and proposes to apply fixes for the next level with your approval.

## Build the CLI

The `hammock` command line tool is written in Go. Run `make build` to build it into `bin/hammock`. Run `make test` to run the tests. See [CONTRIBUTING.md](CONTRIBUTING.md) for more.

## Levels

Skills carry a `hammock-level`, so a project can climb instead of facing everything at once:

| Level | What it asks | Skills |
|---|---|---|
| `essential` | Only docs and metadata files change | readme, license, agents, contributing, github-templates |
| `recommended` | Adds tooling and CI checks, with mechanical fixes | zizmor, commitlint, tests, renovate, release-notes, autoreleases |
| `advanced` | Can require changing project code or ongoing effort | golangci-lint, golangci-lint golden config |

A project at a level passes every skill at that level and below.

## Status

Early — started at HackWeek 26. Expect the structure and scope to change. See [openSUSE HackWeek 26 project page](https://hackweek.opensuse.org/26/projects/project-hammock-llm-powered-oss-maintenance) for the current plan.
