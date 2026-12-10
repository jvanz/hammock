# Hammock

A set of [Agent Skills](https://agentskills.io) and harnesses that take repetitive maintenance work off the open source maintainer's plate.

## Why

Much of what open source maintainers do is routine: keep dependencies current, review and merge low-risk PRs, cut releases, keep docs and tests from rotting. This work is important but often crowds out the work that actually needs a human. Each of these tasks is well-defined, has clear success criteria, and is verifiable — which makes them good candidates for delegation to coding agents.

Hammock aims to make that delegation practical and safe, so maintainers stay in the loop where it matters and stop being the bottleneck where it doesn't.

## How to use

Install the skills: `npx skills add moio/hammock` or symlink this repo's `.agents/skills/` into your project (or `~/.agents/skills/`), and your harness picks them up.

Then, to check Hammock readiness or improve a project, ask your agent **is this project hammock ready?**


The [book]([docs/src/SUMMARY.md](https://moio.github.io/hammock/)) explains how to use this project and how it is structured in much greater detail.

## Build the harness

Sherpa is the harness of Hammock: the `sherpa` command runs the agent of a scenario, such as a fix for a failed CI run, in its sandbox. It is written in Go. Run `make build` to build it into `bin/sherpa`. Run `make test` to run the tests. See [CONTRIBUTING.md](CONTRIBUTING.md) for more.

## Status

Early — started during [HackWeek 26](https://hackweek.opensuse.org/26/projects/project-hammock-llm-powered-oss-maintenance). Expect structure changes.

_Feedback is super welcome!_
