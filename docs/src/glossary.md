# Glossary

- Runner: the virtual machine of GitHub Actions that runs a job.
- Checkout: the copy of the repository on the runner, at the commit that failed CI.
- Agent: the [pi](https://pi.dev) coding agent. It reads the failure and changes the code.
- Harness: the program that runs the agent and everything around it: the sandbox, the proxy, and the checks. Hammock ships [Sherpa](https://github.com/moio/hammock), its harness, as the `sherpa` command.
- Sandbox: a process that runs with limited access to files, to the network, and to other processes. Sherpa uses [nono](https://nono.sh) to make the sandbox. nono is a sandbox for AI agents, and the kernel of the operating system enforces its limits.
- Profile: the JSON file that tells nono what the sandbox can and cannot do.
- Proxy: the network gate of the sandbox. All traffic of the agent goes through it, and it allows only a list of hosts.
- Patch: a file that holds changes to files, in the format of `git apply`.
- Skill: a folder with a `SKILL.md` file that tells a coding agent how to do one task. See [Skills and levels](explanations/skills-and-levels.md).
- Level: the group of a skill. It is `essential`, `recommended`, or `advanced`.
- Forge: the service that hosts a repository and runs its checks, for example GitHub.
- Scenario: a task that Sherpa, the harness of Hammock, does without a person at the keyboard. See [Automatic fixes for Renovate pull requests](explanations/automatic-renovate-fixes.md).
