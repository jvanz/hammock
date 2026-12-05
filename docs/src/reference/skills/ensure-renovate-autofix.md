# ensure-renovate-autofix

Sets up [automatic fixes for Renovate pull requests](../../explanations/automatic-renovate-fixes.md): when a check fails on a Renovate pull request, an AI agent proposes a fix as a draft pull request.

Level: `advanced`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must meet `ensure-renovate` first. Then the skill checks that:

- The three jobs of Sherpa follow the testsuite job, run only for Renovate, and use one release of Hammock with its `sherpa` checksum.
- The fix job installs the same toolchain as the testsuite job, and the sandbox allows only what that toolchain needs.
- The configuration file `.github/sherpa/ci-fix.json` lets the agent change only the paths that it must, and protects manifests, lock files, and build files.
- The GitHub App, its secrets, and the label of the pull request exist.
- The model is chosen.
- Renovate does not bump the Hammock release by itself, because it cannot update the checksum.

## What it fixes

The skill adds the jobs to your workflow, writes the configuration file, and stops Renovate from bumping Hammock. You create the GitHub App, and the skill gives you the steps and the commands for the secrets and the label. The skill asks you to confirm the paths that the agent can change. The agent costs model usage and needs secrets. This is the reason for the `advanced` level.

## Example request

"Set up automatic fixes for Renovate pull requests."

To check without changes, ask the agent to verify only.

## Related

- [ensure-renovate](ensure-renovate.md)
- [Set up automatic fixes for Renovate pull requests on GitHub](../../howtos/automatic-renovate-fixes-on-github.md)
