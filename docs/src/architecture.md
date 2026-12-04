# Architecture of the hammock CLI

`hammock` is a command line tool that runs in a GitHub Actions workflow. Today it has one command, `hammock ci-fix`. This command proposes a fix when the CI run of a pull request fails. An AI agent writes the fix, and a person reviews it before anyone merges it.

This document describes the parts of the tool and the rules that keep the agent contained. [ci-fix-pipeline.md](ci-fix-pipeline.md) describes the stages of the workflow in the order that they run.

## Terms

This document uses these terms:

- Runner: the virtual machine of GitHub Actions that runs a job.
- Checkout: the copy of the repository on the runner, at the commit that failed CI.
- Agent: the [pi](https://pi.dev) coding agent. It reads the failure and changes the code.
- Sandbox: a process that runs with limited access to files, to the network, and to other processes. Hammock uses [nono](https://nono.sh) to make the sandbox. nono is a sandbox for AI agents, and the kernel of the operating system enforces its limits.
- Profile: the JSON file that tells nono what the sandbox can and cannot do.
- Proxy: the network gate of the sandbox. All traffic of the agent goes through it, and it allows only a list of hosts.
- Patch: a file that holds changes to files, in the format of `git apply`.

## Subcommands

Each subcommand of `hammock ci-fix` is one stage of the workflow:

| Subcommand | Runs | What it does |
|---|---|---|
| `collect-logs` | On the runner | Saves the logs of the failed jobs, the diff of the pull request, and the context of the run. |
| `prepare DIR` | On the runner | Writes the sandbox profile and the prompt of the agent. Creates the cache directories. |
| `sandbox-check CANARY_FILE` | In the sandbox | Makes sure that the sandbox blocks what it must block and allows what the agent needs. |
| `run-agent` | In the sandbox | Runs the agent and records its change. A change counts only when it obeys the rules; the checks that verify it run on the opened pull request. |
| `open-pr` | On the runner, with a token that can write | Applies the patch and opens a draft pull request. |

## Configuration

Every stage reads the same configuration file. The default path is `.github/hammock/ci-fix.json` in the checkout. The environment variable `HAMMOCK_CONFIG` sets a different path. [internal/profile/testdata/ci-fix.json](https://github.com/moio/hammock/blob/main/internal/profile/testdata/ci-fix.json) is a full example.

The file has these sections:

| Section | Purpose |
|---|---|
| `version` | The format version. It must be `1`. |
| `checkout.writable` | The paths in the checkout that the agent can change. All other paths are read-only. |
| `checkout.protected` | Globs of files in the writable paths that the agent must not change, each with a reason. |
| `ignoreJobs` | Regular expressions for the names of jobs that Hammock ignores. The default is `^Hammock CI fix`. |
| `sandbox` | The access that the build of the repository needs: nono groups, read paths, cache paths, environment variables, and network hosts. |
| `prompt.addendum` | A file in the checkout with extra instructions for the agent. |
| `limits` | The time limit for the agent (`agent`). The file may still set `target`; Hammock ignores it. |
| `pullRequest` | The label, the title prefix, the sign-off, and the commit author of the pull request that Hammock opens. |

The configuration file sets the trust boundary of a run. For this reason, the loader refuses fields that it does not know. A typo in a field name thus stops the run and cannot remove a protection without notice. The loader also refuses these values:

- A writable path that is absolute, that contains `..`, or that is in `.git` or `.github`.
- A protected glob with no reason, or with broken syntax.
- A sandbox path that does not start with `/` or `$HOME/`.
- A host name or an environment variable name that is not valid.
- A time limit that is not a positive Go duration, for example `35m`.

## Safety layers

The agent reads the code of a pull request that nobody reviewed yet. The code, the logs, and the agent itself are thus untrusted. Hammock uses these layers, in the order of a run:

1. Hammock stops the run if the configuration file has a mistake that weakens the sandbox:
   - A writable path outside the checkout, or in `.git` or `.github`.
   - A field name that Hammock does not know, for example `protectd` instead of `protected`. Otherwise, Hammock would ignore the field and the protected files would have no protection.
   - A protected glob that has no reason or is not valid.

   See [Configuration](#configuration).
2. The sandbox profile extends a built-in base that the configuration cannot change. The base blocks privilege escalation, isolates signals, and makes the checkout read-only except for the writable paths.
3. The proxy of the sandbox reads the key of the model provider from `HAMMOCK_LLM_KEY` and adds it to each request. The agent never sees the key.
4. The `sandbox-check` stage tests the sandbox before the agent starts. If one test fails, the job stops.
5. pi starts with `--no-extensions`, `--no-skills`, `--no-mcp`, `--no-prompt-templates`, and `--no-themes`. Thus nothing in the checkout can change the behavior of the agent.
6. After the agent stops, Hammock rejects a change to a file outside the writable paths or in a protected path.
7. Every `git` command disables hooks, the file system monitor, external diff programs, and the pager. The checkout cannot run code through `git`.
8. Text from untrusted sources gets a `| ` prefix in the log, so the runner does not read it as a workflow command. In the pull request body, Hammock shortens the summary of the agent and disables `@` mentions.
9. The `open-pr` stage has a token that can write, so it never runs code from the repository. It only runs `git` and `gh`.
10. Hammock opens a draft pull request against the branch of the failing pull request, not against `main`. A person must review and merge it. The checks of CI run on the pull request, and they are what decide whether the fix works.
