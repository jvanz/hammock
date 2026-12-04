# How a run works

The `hammock ci-fix` command runs in a [GitHub Actions](https://docs.github.com/en/actions) workflow with the name "Hammock CI fix". The repository that uses Hammock calls it through [the reusable parts](../../howtos/automatic-renovate-fixes-on-github.md). Each stage of the workflow is one subcommand. The [glossary](../../glossary.md) defines the terms that this page uses.

## Overview

The stages run in this order:

```text
 CI jobs of the pull request fail
              |
              v
 +--------------------------+
 | 1. collect-logs          |  runner
 +--------------------------+
              |
              v
 +--------------------------+
 | 2. run DIR               |  runner; writes the files of the run, checks
 |                          |  the sandbox, and runs the agent in it
 +--------------------------+
              |  status = fixed
              v
 +--------------------------+
 | 3. open-pr               |  runner, token that can write
 +--------------------------+
              |
              v
 Draft pull request for a person to review
```

Every stage runs from the root of the checkout of the failing commit. Every stage reads the configuration file that `HAMMOCK_CONFIG` names, or `.github/hammock/ci-fix.json` when the variable is not set.

The names of the jobs of the workflow start with "Hammock CI fix". The `collect-logs` stage ignores the jobs with this name. Thus a failure of Hammock itself does not start a new attempt to fix it.

## The stages

Each subcommand of `hammock ci-fix` is one stage. The pages below describe them in order:

| Stage | Runs | What it does |
|---|---|---|
| [`collect-logs`](collect-logs.md) | On the runner | Saves the logs of the failed jobs, the diff of the pull request, and the context of the run. |
| [`run DIR`](run.md) | On the runner | Writes the files of the sandbox (profile, prompt, provider configuration), creates the cache directories, proves that the sandbox blocks what it must block, starts the nono sandbox, runs pi in it, and records the change. A change counts only when it obeys the rules; the checks that verify it run on the opened pull request. |
| [`open-pr`](open-pr.md) | On the runner, with a token that can write | Applies the patch and opens a draft pull request. |

The `run` command sends the sandbox checks into the sandbox as a shell script, so that the checks run in the same sandbox that the agent gets. The script reads the values of the run (the canary file, the writable paths, the probe of the allowlist) from variables that the profile lets into the sandbox. The check needs a file that the profile grants to nothing; the command writes it next to the profile.
