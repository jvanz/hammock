# Hammock

Hammock takes routine maintenance work off the maintainers of open source projects. Examples are current dependencies, a working test run, and release notes. A person stays in charge of every decision that matters.

Hammock has two parts.

## Skills

A skill is a set of instructions for a coding agent. Each skill checks one part of a project, for example the license file or the lint setup. It can also fix what it finds. You run skills on your own machine, with the agent that you already use.

Skills have three levels, so a project can improve one step at a time. Start with [What a skill is](skills/overview.md).

## Automation

Automation runs without a person at the keyboard. Today Hammock has one scenario: when [Renovate](https://docs.renovatebot.com) opens a pull request and the checks fail, an agent proposes a fix. A person reviews the fix before anyone merges it. Start with [Unattended work](automation/overview.md).

## Where to start

1. To improve a project, ask your agent: "Is this project hammock ready?" See [Check a whole project](skills/readiness-sweep.md).
2. To get fixes for red Renovate pull requests, read [Fix red Renovate PRs](automation/fix-red-renovate-prs.md).
