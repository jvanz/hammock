# Automatic fixes for Renovate pull requests

This scenario runs with no person at the keyboard. It starts from an event on your forge, a failed check. A person reviews the result before it reaches the main branch.

[Renovate](https://docs.renovatebot.com) opens a pull request to update a dependency. Sometimes the checks fail, because the new version changed something. This scenario asks an AI agent to propose a fix. A person reviews the fix.

## What you see

1. Renovate opens a pull request, and the checks fail.
2. A few minutes later, a draft pull request appears. It targets the branch of the Renovate pull request, not `main`.
3. You read the change. If it is good, you merge the draft into the Renovate branch. The checks run again on the Renovate pull request. If the fix is wrong, you close the draft.

Hammock never changes the Renovate branch by itself.

## What you need

- Renovate on the repository. See [ensure-renovate](../reference/skills/ensure-renovate.md).
- A test run that tells good changes from bad ones. The agent must run it, and it must run in CI. See [ensure-tests](../reference/skills/ensure-tests.md).
- A repository on GitHub. Hammock supports no other forge yet. We plan to support more, for example [GitLab](https://about.gitlab.com) and [Forgejo](https://forgejo.org), but we have no date.
- A language model. See [Choose a model](../howtos/automatic-renovate-fixes-on-github/choose-a-model.md).

## How it works

[How a run works](automatic-renovate-fixes/how-a-run-works.md) describes each stage in detail. In short:

1. Collect: a job with no secret reads the logs of the failed checks and the diff of the pull request.
2. Prepare: Hammock writes the sandbox rules and the instructions for the agent.
3. Check the sandbox: Hammock tests that the sandbox blocks what it must block.
4. Fix: the agent reads the failure and changes the code in the sandbox. Then Hammock makes sure that the change obeys the rules. The checks of your repository verify the fix later, on the draft pull request.
5. Open: a job with a write token applies the change and opens the draft pull request. It never runs code from your repository.

## Safety

The agent runs in a sandbox, and it cannot write to your repository. A person reviews every fix. [Safety layers](automatic-renovate-fixes/safety-layers.md) lists all the protections.

## Set up

Follow the page for your forge: [GitHub](../howtos/automatic-renovate-fixes-on-github.md).
