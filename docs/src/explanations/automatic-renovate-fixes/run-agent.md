# Stage 4: run-agent

This stage runs the agent and records its change. It runs on the runner, outside the sandbox. The stage starts the [nono](https://nono.sh) sandbox of the run with pi inside, so that the sandbox holds nothing else than pi and what the build of the repository runs.

It reads these environment variables:

| Variable | Value |
|---|---|
| `HAMMOCK_PROFILE` | The `profile.json` file of the `prepare` stage. |
| `HAMMOCK_PI_PREFIX` | The npm prefix of pi on the runner, which the sandbox reads. |
| `HAMMOCK_LOGS` | The output directory of the `collect-logs` stage. The agent can only read it. |
| `HAMMOCK_OUT` | The result directory. The agent writes `summary.md` here. |
| `HAMMOCK_PI_DIR` | The configuration directory of pi. |
| `HAMMOCK_PROMPT` | The `prompt.md` file of the `prepare` stage. |
| `HAMMOCK_MODEL` | The model for [pi](https://pi.dev). |
| `HAMMOCK_LLM_KEY` | The key of the model provider. The proxy of the sandbox keeps it from the agent. |
| `HAMMOCK_AGENT_TIMEOUT` | The time limit of the agent. The default is 35 minutes. |

The stage does these steps:

1. It starts the sandbox with the profile of the `prepare` stage, and pi with the prompt inside it. The sandbox can write in the result directory and in the configuration directory of pi. It can read the logs and the prefix of pi. pi does not load extensions, skills, MCP servers, prompt templates, or themes.
2. It prints a short line for each event of the agent to the log of the step. It saves all the events to `agent.jsonl`, on the runner. The events reach the reader unmodified: the sandbox passes them through, and the runner captures them without a terminal.
3. When the agent stops, it records the change of the agent as `candidate.patch`. The recording runs on the runner; `git` writes its index and its objects to the result directory, so that `.git` of the checkout stays at the commit that failed CI.
4. It compares the changed files with `checkout.writable` and `checkout.protected`.
5. It copies the change to `fix.patch`.
6. It writes the result to the `status` file and prints `[hammock] result: <status>`.

The `status` file holds one of these values:

| Status | Meaning |
|---|---|
| `fixed` | The change obeys the rules. `fix.patch` holds the change. |
| `rejected` | The agent changed a file outside the writable paths, or a protected file. |
| `no-change` | The agent changed nothing. |
| `error` | The run stopped before it got a result, for example at a timeout. |

The stage succeeds for all four values. The next stage needs `fix.patch`, so run it only when the `status` is `fixed`.
