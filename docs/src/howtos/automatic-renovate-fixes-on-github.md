# Set up automatic fixes for Renovate pull requests on GitHub

This page shows how to add the [scenario](../explanations/automatic-renovate-fixes.md) to a repository on [GitHub Actions](https://docs.github.com/en/actions). GitHub is the only forge that Hammock supports today.

The scenario has three parts on GitHub. Each part runs in its own job, so the code of the pull request and the agent never run next to a token that can write.

| Part | Kind | Rights |
|---|---|---|
| `moio/hammock/.github/workflows/ci-fix-collect.yml` | reusable workflow | reads the logs of the run. No secret. |
| `moio/hammock/actions/ci-fix` | action | runs the agent in the sandbox. Cannot write to the repository. |
| `moio/hammock/.github/workflows/ci-fix-open-pr.yml` | reusable workflow | opens the pull request with the token of a GitHub App. Runs no code of the repository. |

The agent is an action and not a workflow, so that your own steps can install the toolchain of your repository in the same job, before the agent starts.

## Example

```yaml
  hammock-collect:
    name: "Hammock CI fix: collect"
    needs: ci
    if: >-
      ${{ always() && needs.ci.result == 'failure'
      && github.event_name == 'pull_request'
      && github.event.pull_request.user.login == 'renovate[bot]' }}
    permissions:
      contents: read
      actions: read
      pull-requests: read
    uses: moio/hammock/.github/workflows/ci-fix-collect.yml@<sha> # v0.1.0
    with:
      hammock-version: v0.1.0
      hammock-sha256: <sha256 of hammock_linux_amd64.tar.gz>

  hammock-fix:
    name: "Hammock CI fix: fix"
    needs: hammock-collect
    runs-on: ubuntu-latest
    timeout-minutes: 75
    concurrency:
      group: hammock-ci-fix-${{ github.event.pull_request.head.ref }}
      cancel-in-progress: true
    permissions:
      contents: read
      copilot-requests: write # only to use the Copilot models
    steps:
      - uses: actions/checkout@<sha> # v7
        with:
          ref: ${{ github.event.pull_request.head.sha }}
          persist-credentials: false
      # The steps that install the toolchain of your repository go here.
      - uses: moio/hammock/actions/ci-fix@<sha> # v0.1.0
        with:
          hammock-version: v0.1.0
          hammock-sha256: <sha256 of hammock_linux_amd64.tar.gz>

  hammock-open-pr:
    name: "Hammock CI fix: open PR"
    needs: hammock-fix
    permissions: {}
    uses: moio/hammock/.github/workflows/ci-fix-open-pr.yml@<sha> # v0.1.0
    with:
      hammock-version: v0.1.0
      hammock-sha256: <sha256 of hammock_linux_amd64.tar.gz>
    secrets:
      app-id: ${{ secrets.APP_ID }}
      app-private-key: ${{ secrets.APP_PRIVATE_KEY }}
```

## Inputs

All parts take `hammock-version`, `hammock-sha256` and `config`.

| Input | Default | Meaning |
|---|---|---|
| `hammock-version` | none | Release tag of the `hammock` binary, for example `v0.1.0`. Use the same release as the ref of the workflow and of the action: the pins of the sandbox and of the agent come from the ref. |
| `hammock-sha256` | none | SHA-256 of `hammock_linux_amd64.tar.gz` in that release. `checksums.txt` of the release lists it. The download must match it. Keep it next to the version, so a tool such as [Renovate](https://docs.renovatebot.com) can update both together. |
| `config` | `.github/hammock/ci-fix.json` | Configuration of Hammock in the checkout. See [Configure the agent](automatic-renovate-fixes-on-github/configure-the-agent.md). |

The action also takes inputs for the model. See [Choose a model](automatic-renovate-fixes-on-github/choose-a-model.md).

## Rules

- Call the parts once per run. They share their artifacts through fixed names, so a second call in the same run would overwrite them. A second workflow file is a second run, and that is fine.
- Name the three jobs `Hammock CI fix: …`. Otherwise the agent tries to fix the failure of its own jobs. A different name needs `ignoreJobs` in the configuration.
- The collect part fails unless the event is `pull_request` and the branch is in the same repository. The other two parts need it, so they do not run after a failure. Never call it from `pull_request_target` or `workflow_run`.
- The caller decides who may start it, for example only Renovate.
- `timeout-minutes` of the fix job must be longer than the time limit of the agent (`HAMMOCK_AGENT_TIMEOUT`, 35 minutes by default). The checks that verify the fix run on the pull request that Hammock opens, not in the fix job.
- Pass the secrets one by one. Do not use `secrets: inherit`.
- The GitHub App needs the rights to write contents and pull requests, and no right for workflows.
- The configuration comes from the checkout of the pull request. A pull request that changes it changes the rules of its own fix.

## Next

- [Choose a model](automatic-renovate-fixes-on-github/choose-a-model.md)
- [Configure the agent](automatic-renovate-fixes-on-github/configure-the-agent.md)
