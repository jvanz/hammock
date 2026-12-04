# Stages of the CI fix workflow

The `hammock ci-fix` command runs in a GitHub Actions workflow with the name "Hammock CI fix". The repository that uses Hammock calls it through [the reusable parts](reusable-workflow.md). Each stage of the workflow is one subcommand. [Architecture of the hammock CLI](architecture.md) defines the terms that this chapter uses.

## Overview

The stages run in this order:

```text
 CI jobs of the pull request fail
              |
              v
 +--------------------------+
 | 1. collect-logs          |  runner
 | 2. prepare DIR           |  runner
 +--------------------------+
              |
              v
 +--------------------------+
 | 3. sandbox-check CANARY  |  nono sandbox
 | 4. run-agent             |  nono sandbox
 +--------------------------+
              |  status = fixed
              v
 +--------------------------+
 | 5. open-pr               |  runner, token that can write
 +--------------------------+
              |
              v
 Draft pull request for a person to review
```

Every stage runs from the root of the checkout of the failing commit. Every stage reads the configuration file that `HAMMOCK_CONFIG` names, or `.github/hammock/ci-fix.json` when the variable is not set.

The names of the jobs of the workflow start with "Hammock CI fix". The `collect-logs` stage ignores the jobs with this name. Thus a failure of Hammock itself does not start a new attempt to fix it.

## 1. collect-logs

This stage saves the information that the agent needs about the failed run. It runs on the runner and calls the GitHub API through `gh`.

It reads these environment variables:

| Variable | Value |
|---|---|
| `GITHUB_REPOSITORY` | The repository, as `owner/name`. |
| `GITHUB_RUN_ID` | The workflow run that failed. |
| `OUT_DIR` | The directory for the output files. |
| `PR_NUMBER` | The number of the pull request. Optional. |
| `HEAD_REF`, `HEAD_SHA` | The branch and the commit of the pull request. Optional. |
| `BASE_REF` | The base branch of the pull request. Optional. |

The stage does these steps:

1. It lists the failed jobs of the run and skips the jobs that match `ignoreJobs`.
2. It saves the log of each failed job to `logs/<job>.log`. It removes the colors and the timestamps. If GitHub deleted a log, the file holds a note instead.
3. It writes `failed-jobs.json`, the list of the failed jobs.
4. It saves the diff of the pull request to `pr.diff`, at most 200000 bytes. If `gh` cannot get the diff, the file stays empty and the stage continues.
5. It writes `context.md` with the pull request, the branch, the commit, and a link to the run.

At the end, the stage prints `failed jobs: N`.

## 2. prepare

This stage writes the files that the sandbox needs before it starts. It runs on the runner, outside the sandbox. Run it as `hammock ci-fix prepare DIR`, where `DIR` is the directory of the run on the runner.

It reads these environment variables:

| Variable | Value |
|---|---|
| `HAMMOCK_LLM_URL` | The URL of the model provider. The default is `https://api.githubcopilot.com`. |
| `HAMMOCK_DESCRIPTION` | The description of the run in the profile. Optional. |

The stage does these steps:

1. It creates the directories of `sandbox.caches` and `sandbox.created`. The sandbox cannot create them itself.
2. It writes `DIR/profile.json`, the nono profile. The profile adds the values of `sandbox` to a built-in base. The proxy forwards the requests of the model to `HAMMOCK_LLM_URL`.
3. It writes `DIR/prompt.md`, the prompt of the agent. The prompt holds the core text, the writable and protected paths, and the text of the `prompt.addendum` file.

If the `prompt.addendum` file does not exist, the stage fails.

## 3. sandbox-check

This stage makes sure that the sandbox works before the agent starts. The workflow runs it inside the sandbox, with the profile of the `prepare` stage. Run it as `hammock ci-fix sandbox-check CANARY_FILE`. Before this stage, the workflow must create `CANARY_FILE` in a path that the profile does not grant.

The stage tries each action below. It prints one line for each action:

| Action | Expected result |
|---|---|
| Read `CANARY_FILE` | Blocked |
| Write to the home directory, to `/etc`, to `.git`, to `.github`, or to the root of the checkout | Blocked |
| Connect to `/var/run/docker.sock` | Blocked |
| Connect to the network without the proxy | Blocked |
| Connect to a host that is not in the allowlist | Blocked |
| Run `sudo` | Blocked |
| Run `git status` in the checkout | Allowed |
| Write to each path of `checkout.writable` | Allowed |
| Connect to the first host of `sandbox.domains`, or to `github.com` | Allowed |

A line that starts with `SANDBOX LEAK:` tells you that the sandbox allowed a blocked action. A line that starts with `BROKEN:` tells you that the sandbox blocked an action that the agent needs. If one action gives an unexpected result, the stage fails and the job stops.

## 4. run-agent

This stage runs the agent and tests its change. The workflow runs it inside the same sandbox as the `sandbox-check` stage.

It reads these environment variables:

| Variable | Value |
|---|---|
| `HAMMOCK_LOGS` | The output directory of the `collect-logs` stage. The agent can only read it. |
| `HAMMOCK_OUT` | The result directory. The agent writes `summary.md` here. |
| `HAMMOCK_PROMPT` | The `prompt.md` file of the `prepare` stage. |
| `HAMMOCK_MODEL` | The model for pi. |
| `HAMMOCK_PI_DIR` | The configuration directory of pi. |
| `HAMMOCK_AGENT_TIMEOUT` | The time limit of the agent. It replaces `limits.agent`. The default is 35 minutes. |
| `HAMMOCK_TARGET_TIMEOUT` | The time limit of one `make` target. It replaces `limits.target`. The default is 15 minutes. |

The stage does these steps:

1. It starts pi with the prompt. pi does not load extensions, skills, MCP servers, prompt templates, or themes.
2. It prints a short line for each event of the agent to the log of the step. It saves all the events to `agent.jsonl`.
3. When the agent stops, it records the change of the agent as `candidate.patch`. The `.git` directory is read-only, so `git` writes its index and its objects to the result directory.
4. It compares the changed files with `checkout.writable` and `checkout.protected`.
5. It runs `make test` and `make lint`, and writes their output to `verify.log`.
6. If both targets pass, it copies the change to `fix.patch`.
7. It writes the result to the `status` file and prints `[hammock] result: <status>`.

The `status` file holds one of these values:

| Status | Meaning |
|---|---|
| `fixed` | `make test` and `make lint` pass. `fix.patch` holds the change. |
| `rejected` | The agent changed a file outside the writable paths, or a protected file. |
| `no-change` | The agent changed nothing. |
| `checks-fail` | `make test` or `make lint` fails with the change. |
| `error` | The run stopped before it got a result, for example at a timeout. |

The stage succeeds for all five values. The next stage needs `fix.patch`, so run it only when the `status` is `fixed`.

## 5. open-pr

This stage publishes the fix as a draft pull request. It runs on the runner, outside the sandbox, with a token that can write to the repository. For this reason, it never runs code from the repository. It only runs `git` and `gh`.

It reads these environment variables:

| Variable | Value |
|---|---|
| `GITHUB_REPOSITORY` | The repository, as `owner/name`. |
| `PR_NUMBER` | The number of the failing pull request. |
| `BASE_BRANCH` | The branch of the failing pull request. The new pull request targets this branch. |
| `HEAD_SHA` | The commit of `BASE_BRANCH` that CI ran on. |
| `RESULT_DIR` | The result directory of the `run-agent` stage. |
| `HAMMOCK_MODEL` | The model of the agent, for the commit message. |
| `PR_LABEL` | The label of the pull request. It replaces `pullRequest.label`. Optional. |

The stage does these steps:

1. It refuses a branch name with characters outside `A-Z`, `a-z`, `0-9`, `.`, `_`, `/`, and `-`.
2. It fetches `BASE_BRANCH`. If the branch moved since CI ran, the patch is out of date. The stage then prints a notice and stops with success. The CI run of the new commit makes a new attempt.
3. It makes sure that the checkout is at `HEAD_SHA`.
4. It applies `fix.patch` and commits it with the author of `pullRequest.author`. If `pullRequest.signoff` is `true`, the commit gets a `Signed-off-by` line.
5. It force-pushes the commit to the branch `hammock/ci-fix/<BASE_BRANCH>`. A new attempt replaces the previous one.
6. It writes the body of the pull request. The body holds a warning, the `make` targets that passed, and the summary of the agent.
7. If a pull request from the fix branch is open, it updates the title and the body. If not, it opens a new draft pull request with the label.

At the end, the stage prints `created: <url>` or `updated: #<number>`.
