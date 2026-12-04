# Fix red Renovate PRs

[Renovate](https://docs.renovatebot.com) opens a pull request to update a dependency. Sometimes the checks fail, because the new version changed something. This scenario asks an AI agent to propose a fix. A person reviews the fix.

## What you see

1. Renovate opens a pull request, and the checks fail.
2. A few minutes later, a draft pull request appears. It targets the branch of the Renovate pull request, not `main`.
3. You read the change. If it is good, you merge the draft into the Renovate branch. The checks run again on the Renovate pull request. If the fix is wrong, you close the draft.

Hammock never changes the Renovate branch by itself.

## What you need

- Renovate on the repository. See [ensure-renovate](../skills/ensure-renovate.md).
- A test run that tells good changes from bad ones. The agent must run it, and it must run in CI. See [ensure-tests](../skills/ensure-tests.md).
- A forge that Hammock supports. See [Forges](overview.md#forges).
- A language model. See [Choose a model](llm-providers.md).

## How it works

1. Collect: a job with no secret reads the logs of the failed checks and the diff of the pull request.
2. Prepare: Hammock writes the sandbox rules and the instructions for the agent.
3. Check the sandbox: Hammock tests that the sandbox blocks what it must block.
4. Fix: the agent reads the failure and changes the code in the sandbox. Then Hammock makes sure that the change obeys the rules and that `make test` and `make lint` pass.
5. Open: a job with a write token applies the change and opens the draft pull request. It never runs code from your repository.

## Limits

- The agent can change only the paths that your [configuration](../reference/configuration.md) lists as writable. It cannot change protected files.
- The agent can reach only a short list of network hosts, and the model through a proxy. The agent never sees the key of the model.
- The agent can run for a limited time. The default is 35 minutes.
- The scenario starts only for the authors that you choose. The example starts it only for Renovate.

[Stages of a run](../reference/stages.md) and [Architecture](../reference/architecture.md) describe each step and each safety layer.

## Set up

Follow the page for your forge: [GitHub](github.md).
