# Safety layers

The agent reads the code of a pull request that nobody reviewed yet. The code, the logs, and the agent itself are thus untrusted. [Glossary](../../glossary.md) defines the terms on this page. [How a run works](how-a-run-works.md) describes the stages in the order that they run.

Hammock uses these layers, in the order of a run:

1. Hammock stops the run if the configuration file has a mistake that weakens the sandbox:
   - A writable path outside the checkout, or in `.git` or `.github`.
   - A field name that Hammock does not know, for example `protectd` instead of `protected`. Otherwise, Hammock would ignore the field and the protected files would have no protection.
   - A protected glob that has no reason or is not valid.

   See [Configure the agent](../../howtos/automatic-renovate-fixes-on-github/configure-the-agent.md#the-configuration-file).
2. The sandbox profile extends a built-in base that the configuration cannot change. The base blocks privilege escalation, isolates signals, and makes the checkout read-only except for the writable paths.
3. The proxy of the sandbox reads the key of the model provider from `HAMMOCK_LLM_KEY` and adds it to each request. The agent never sees the key.
4. The `sandbox-check` stage tests the sandbox before the agent starts. If one test fails, the job stops.
5. pi starts with `--no-extensions`, `--no-skills`, `--no-mcp`, `--no-prompt-templates`, and `--no-themes`. Thus nothing in the checkout can change the behavior of the agent.
6. Only pi and the build of the repository run in the sandbox. After the agent stops, Hammock records the change and compares it with the rules on the runner, outside the sandbox. It rejects a change to a file outside the writable paths or in a protected path. The agent cannot write to the files of this check.
7. Every `git` command disables hooks, the file system monitor, external diff programs, and the pager. The checkout cannot run code through `git`.
8. Text from untrusted sources gets a `| ` prefix in the log, so the runner does not read it as a workflow command. In the pull request body, Hammock shortens the summary of the agent and disables `@` mentions.
9. The `open-pr` stage has a token that can write, so it never runs code from the repository. It only runs `git` and `gh`.
10. Hammock opens a draft pull request against the branch of the failing pull request, not against `main`. A person must review and merge it. The checks of CI run on the pull request, and they are what decide whether the fix works.

## Limits

- The agent can run for a limited time. The default is 35 minutes.
- The scenario starts only for the authors that you choose. The example starts it only for Renovate.
