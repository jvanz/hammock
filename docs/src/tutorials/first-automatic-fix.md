# Your first automatic fix

In this tutorial, you see an AI agent fix a broken pull request. [Renovate](https://docs.renovatebot.com) does not open a pull request on demand. You open a pull request yourself, and you tell Hammock to treat you as the author of dependency updates. The pull request renames a function of the package `libs/greeter`. This package stands for a dependency that changed its API.

It takes about 30 minutes.

You need:

- The project of the [second tutorial](climb-to-recommended.md), on GitHub, at the `recommended` level.
- A [GitHub Copilot](https://github.com/features/copilot) subscription. The tutorial uses the Copilot models, so it needs no other secret. To use another model, see [Use another model provider](../howtos/automatic-renovate-fixes-on-github/choose-a-model.md#use-another-model-provider).
- A release of Hammock that has binaries. In the steps below, `<version>` stands for its tag.

## 1. Create a GitHub App

Hammock opens the fix with the token of a GitHub App, so that your own checks run on the fix.

1. In GitHub, go to Settings, Developer settings, GitHub Apps. Choose "New GitHub App". The [GitHub documentation](https://docs.github.com/en/apps/creating-github-apps) has the details.
2. Give the app a name, and a homepage URL. Turn off "Webhook".
3. Under "Repository permissions", set "Contents" to "Read and write", and "Pull requests" to "Read and write". Leave all other permissions off. In particular, do not give the right for workflows.
4. Create the app. Write down its App ID.
5. On the page of the app, choose "Generate a private key". GitHub downloads a `.pem` file.
6. Choose "Install App" and install it on `hello-hammock` only.

Store both values as secrets of the repository:

```sh
gh secret set APP_ID --body "<the App ID>"
gh secret set APP_PRIVATE_KEY < <path of the .pem file>
```

## 2. Create the label

The pull request of the fix has a label. The label must exist.

```sh
gh label create automation
```

## 3. Write the configuration

Create `.github/hammock/ci-fix.json`:

```json
{
  "version": 1,
  "checkout": {
    "writable": ["app"],
    "protected": [
      { "glob": "libs/**", "reason": "the libraries stand for dependencies, and people maintain them" }
    ]
  },
  "sandbox": {
    "groups": ["go_runtime", "go_runtime_linux"],
    "read": ["/opt/hostedtoolcache"],
    "caches": ["$HOME/go/pkg"],
    "created": ["$HOME/.cache/go-build"],
    "env": ["GOROOT", "GOPATH", "GOFLAGS", "GOTOOLCHAIN"],
    "domains": ["proxy.golang.org", "sum.golang.org"]
  },
  "pullRequest": {
    "label": "automation",
    "titlePrefix": "fix:",
    "signoff": false,
    "author": { "name": "Hammock", "email": "hammock@example.com" }
  }
}
```

The agent can change only files in `app`. It cannot change `libs`. [Configure the agent](../howtos/automatic-renovate-fixes-on-github/configure-the-agent.md#the-configuration-file) explains each section.

## 4. Add the three parts to your workflow

Find the workflow file that runs `make test` for pull requests. The second tutorial created it. Check that the job that runs the tests has the id `ci`. Rename the id if it is different.

Get the commit and the checksum of the Hammock release:

```sh
gh api repos/moio/hammock/commits/<version> --jq .sha
gh release download <version> --repo moio/hammock --pattern checksums.txt --output -
```

The first command prints the commit that you use for `<sha>`. The second prints the checksums. Use the one for `hammock_linux_amd64.tar.gz`.

Add these jobs to the workflow. Replace each value in angle brackets. For `<your login>`, use your GitHub user name. The check `user.login` is the only change from the usual setup. It lets Hammock treat you as the dependency bot.

```yaml
  hammock-collect:
    name: "Hammock CI fix: collect"
    needs: ci
    if: >-
      ${{ always() && needs.ci.result == 'failure'
      && github.event_name == 'pull_request'
      && github.event.pull_request.user.login == '<your login>' }}
    permissions:
      contents: read
      actions: read
      pull-requests: read
    uses: moio/hammock/.github/workflows/ci-fix-collect.yml@<sha> # <version>
    with:
      hammock-version: <version>
      hammock-sha256: <sha256>

  hammock-fix:
    name: "Hammock CI fix: fix"
    needs: hammock-collect
    runs-on: ubuntu-latest
    timeout-minutes: 75
    permissions:
      contents: read
      copilot-requests: write
    steps:
      - uses: actions/checkout@<sha of actions/checkout>
        with:
          ref: ${{ github.event.pull_request.head.sha }}
          persist-credentials: false
      - uses: actions/setup-go@<sha of actions/setup-go>
        with:
          go-version-file: go.mod
      - uses: moio/hammock/actions/ci-fix@<sha> # <version>
        with:
          hammock-version: <version>
          hammock-sha256: <sha256>

  hammock-open-pr:
    name: "Hammock CI fix: open PR"
    needs: hammock-fix
    permissions: {}
    uses: moio/hammock/.github/workflows/ci-fix-open-pr.yml@<sha> # <version>
    with:
      hammock-version: <version>
      hammock-sha256: <sha256>
    secrets:
      app-id: ${{ secrets.APP_ID }}
      app-private-key: ${{ secrets.APP_PRIVATE_KEY }}
```

For the `uses:` lines of `actions/checkout` and `actions/setup-go`, copy the lines that already exist in your workflow. [Set up automatic fixes on GitHub](../howtos/automatic-renovate-fixes-on-github.md) explains each part and each rule.

Commit these two files on a branch, open a pull request, and merge it. Your checks must pass before you merge.

```sh
git switch -c hammock
git add -A
git commit -m "ci: add the automatic fixes"
git push -u origin hammock
gh pr create --fill
```

## 5. Break the project with a "dependency update"

On `main`, create a branch. Rename `Greet` to `Hello` in `libs/greeter/greeter.go`:

```go
// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello, " + name + "!"
}
```

Do not change `app/app.go`. It still calls `Greet`, so the build fails.

```sh
make test
```

The command prints a build error. This is what a breaking update does to a project.

Commit, push, and open a pull request. Use a title in the [Conventional Commits](https://www.conventionalcommits.org) format, because your commit checks run on it:

```sh
git switch -c bump-greeter
git add -A
git commit -m "chore(deps): update greeter to the new API"
git push -u origin bump-greeter
gh pr create --title "chore(deps): update greeter to the new API" --body "Update of the greeter library."
```

## 6. Watch the fix

Watch the checks of the pull request:

```sh
gh pr checks --watch
```

The `ci` job fails. Then the three jobs `Hammock CI fix: collect`, `Hammock CI fix: fix`, and `Hammock CI fix: open PR` run. The fix job can take several minutes.

When the last job ends, list the pull requests:

```sh
gh pr list
```

A new draft pull request appears with the label `automation`. Its base is `bump-greeter`, not `main`.

## 7. Review the fix

Open the draft pull request:

```sh
gh pr view --web <number>
```

Read the description. It says which check failed, the cause, and what the agent changed. Open the "Files changed" tab. You expect one change in `app/app.go`: the call `greeter.Greet` becomes `greeter.Hello`. Nothing in `libs` changed, because the agent cannot change it.

The checks of your repository run on the draft pull request. When they pass, choose "Ready for review", and merge it into `bump-greeter`. The checks run again on your first pull request, and they pass.

The agent can make a different change from the one in this tutorial. For a break this small, any change that makes the checks pass is correct. If the fix is wrong, close the draft pull request. Hammock never changes your branch by itself.

## What you learned

- The agent fixes the cause in the paths that you allow.
- The fix is a separate draft pull request that a person reviews.
- Your own checks decide if the fix works.

## Next

- To use the scenario with the real bot, change `<your login>` in the workflow to `renovate[bot]`.
- To change what the agent can edit, see [Configure the agent](../howtos/automatic-renovate-fixes-on-github/configure-the-agent.md#restrict-what-the-agent-can-change).
- To learn how the layers protect you, read [Safety layers](../explanations/automatic-renovate-fixes/safety-layers.md).
