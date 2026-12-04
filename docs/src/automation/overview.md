# Unattended work

Some Hammock work runs with no person at the keyboard. The work starts from an event on your forge, for example a failed check. A person reviews the result before it reaches the main branch.

## Rules for all automation

- The agent works on code that nobody has reviewed yet. Hammock treats the code, the logs, and the agent as untrusted.
- The agent runs in a sandbox with a short list of rights. It cannot write to your repository.
- A separate step with no agent opens the result as a draft change request. A person must review and merge it.
- Your own checks decide if a fix works. They run on the change request that Hammock opens.

## Scenarios

| Scenario | What it does |
|---|---|
| [Fix red Renovate PRs](fix-red-renovate-prs.md) | An agent proposes a fix when [Renovate](https://docs.renovatebot.com) opens a pull request that fails the checks. |

## Forges

A forge is the service that hosts your repository and runs your checks. The scenarios do not depend on one forge in their design. The setup does.

| Forge | Status |
|---|---|
| [GitHub](github.md) | Supported |
| Others | Not supported yet. See [Other forges](other-forges.md). |

## Models

An agent needs a language model. [Choose a model](llm-providers.md) explains how to use the [GitHub Copilot](https://github.com/features/copilot) models or another provider.
