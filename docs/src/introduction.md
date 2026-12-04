# Hammock

Hammock takes routine maintenance work off the maintainers of open source projects. Examples are current dependencies, a working test run, and release notes. A person stays in charge of every decision that matters.

Hammock has two parts.

## Skills

A skill is a set of instructions for a coding agent. Each skill checks one part of a project, for example the license file or the lint setup. It can also fix what it finds. You run skills on your own machine, with the agent that you already use.

Skills have three levels, so a project can improve one step at a time. Start with [Skills and levels](explanations/skills-and-levels.md).

## Automation

Automation runs without a person at the keyboard. The automation runs on Sherpa, the harness of Hammock: the `sherpa` command runs the [pi](https://pi.dev) coding agent in a sandbox and turns what the agent did into a pull request. Today there is one scenario: when [Renovate](https://docs.renovatebot.com) opens a pull request and the checks fail, the agent proposes a fix. A person reviews the fix before anyone merges it. Start with [Automatic fixes for Renovate pull requests](explanations/automatic-renovate-fixes.md).

## Where to start

1. To improve a project, follow the [Quick start](quick-start.md).
2. To get automatic fixes for Renovate pull requests, follow the [tutorials](tutorials/first-automatic-fix.md) or read [Automatic fixes for Renovate pull requests](explanations/automatic-renovate-fixes.md).
