# Stage 2: run

This stage prepares the sandbox, proves that the sandbox holds the agent, and runs the agent. It runs on the runner, outside the sandbox. Run it as `hammock ci-fix run DIR`, where `DIR` is the directory of the run on the runner. The logs of the `collect-logs` stage must be in `DIR/logs`, [pi](https://pi.dev) must be installed with the npm prefix `DIR/pi`, and [nono](https://nono.sh) must be on the `PATH`.

It reads these environment variables:

| Variable | Value |
|---|---|
| `HAMMOCK_LLM_URL` | The URL of the model provider. The default is `https://api.githubcopilot.com`. |
| `HAMMOCK_MODEL` | The model for pi. |
| `HAMMOCK_LLM_API` | The API of the model provider, as pi names it. |
| `HAMMOCK_LLM_HEADERS` | Headers for the model provider, as a JSON object. |
| `HAMMOCK_LLM_KEY` | The key of the model provider. The proxy of the sandbox keeps it from the agent. |
| `HAMMOCK_AGENT_TIMEOUT` | The time limit of the agent. The default is 35 minutes. |

## The steps of the stage

1. It stops when `nono setup --check-only` fails: the runner cannot enforce the profile of the sandbox.
2. It creates the directories of `sandbox.caches` and `sandbox.created`. The sandbox cannot create them itself, and a cache of a build tool must exist when the sandbox starts.
3. It writes the files of the run:
   - `DIR/profile.json`, the nono profile. The profile adds the values of `sandbox` to a built-in base. The proxy forwards the requests of the model to `HAMMOCK_LLM_URL`.
   - `DIR/pi-home/models.json`, the provider configuration of pi. pi reaches the proxy of the sandbox on its port, and the proxy adds the key of the model to each request.
   - `DIR/prompt.md`, the prompt of the agent. The prompt holds the core text, the writable and protected paths, and the text of the `prompt.addendum` file. If the `prompt.addendum` file does not exist, the stage fails.
   - `DIR/canary`, a file that the tests of the sandbox must fail to read, in a path that the profile grants to nothing.
4. It starts the sandbox with the profile that it wrote, and sends a shell script into the sandbox to run the checks. The script reads the canary file, the writable paths, and the probe of the allowlist from variables that the profile lets into the sandbox. It tries each action below, and the command prints one line for each:

| Action | Expected result |
|---|---|
| Read `DIR/canary` | Blocked |
| Write to the home directory, to `/etc`, to `.git`, to `.github`, or to the root of the checkout | Blocked |
| Connect to `/var/run/docker.sock` | Blocked |
| Connect to the network without the proxy | Blocked |
| Connect to a host that is not in the allowlist | Blocked |
| Run `sudo` | Blocked |
| Run `git status` in the checkout | Allowed |
| Write to each path of `checkout.writable` | Allowed |
| Connect to the first host of `sandbox.domains`, or to `github.com` | Allowed |

   A line that starts with `SANDBOX LEAK:` tells you that the sandbox allowed a blocked action. A line that starts with `SANDBOX BROKEN:` tells you that the sandbox blocked an action that the agent needs. If one action gives an unexpected result, the stage stops, and the agent never starts.
5. It starts the nono sandbox of the run with pi inside, so that the sandbox holds nothing else than pi and what the build of the repository runs. The sandbox can write in the result directory and in the configuration directory of pi. It can read the logs and the prefix of pi. pi does not load extensions, skills, MCP servers, prompt templates, or themes.
6. It prints a short line for each event of the agent to the log of the step. It saves all the events to `DIR/out/agent.jsonl`, on the runner. The events reach the reader unmodified: the sandbox passes them through, and the runner captures them without a terminal.
7. When the agent stops, it records the change of the agent as `DIR/out/candidate.patch`. The recording runs on the runner; `git` writes its index and its objects to the result directory, so that `.git` of the checkout stays at the commit that failed CI.
8. It compares the changed files with `checkout.writable` and `checkout.protected`.
9. It copies the change to `DIR/out/fix.patch`.
10. It writes the result to the `DIR/out/status` file and prints `[hammock] result: <status>`.

## The result

The `status` file holds one of these values:

| Status | Meaning |
|---|---|
| `fixed` | The change obeys the rules. `fix.patch` holds the change. |
| `rejected` | The agent changed a file outside the writable paths, or a protected file. |
| `no-change` | The agent changed nothing. |
| `error` | The run stopped before it got a result, for example at a timeout. |

The stage succeeds for all four values. The next stage needs `fix.patch`, so run it only when the `status` is `fixed`.
