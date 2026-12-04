# Climb to the recommended level

In this tutorial, you bring the project of the [first tutorial](make-a-project-ready.md) to the `recommended` level. The project gets tests in CI, commit checks, a linter, a workflow scan, release notes, and [Renovate](https://docs.renovatebot.com) with automerge. These are the checks that make [automatic fixes](../explanations/automatic-renovate-fixes.md) safe.

It takes about 30 minutes.

You need:

- The project of the first tutorial, at the `essential` level.
- A GitHub account and the [GitHub CLI](https://cli.github.com), logged in with `gh auth login`.
- The rights to install the Renovate app on your own repository.

## 1. Put the project on GitHub

Make the repository public. The workflow scan of the next steps needs this on a free account.

```sh
gh repo create hello-hammock --public --source . --push
```

## 2. Install the Renovate app

Open <https://github.com/apps/renovate>, and install the app. Under "Repository access", select "Only select repositories", and choose `hello-hammock`. Renovate is the bot that updates dependencies.

The skill `ensure-renovate` needs this step, and an agent cannot do it for you.

## 3. Run the sweep

Start your agent in the project, and type:

```text
Is this project hammock ready?
```

The report names `essential` as passed. It lists the skills of the `recommended` level. Expect mostly 🔴 lines.

## 4. Fix the findings, one skill at a time

Choose "step by step". Approve each proposal after you read it. Expect these changes:

- `ensure-tests`: the agent finds `make test`. It adds a CI workflow that runs it on every pull request. It adds the command to `AGENTS.md`.
- `ensure-commitlint`: the agent adds `commitlint.config.js` and a CI job that checks each commit and the title of each pull request.
- `ensure-golangci-lint`: the agent adds a linter configuration and a CI job.
- `ensure-zizmor`: the agent adds a workflow that scans your workflows for security problems.
- `ensure-renovate`: the agent writes `renovate.json`. It turns automerge on only because `ensure-tests` passes. It proposes commands that make the test job a required check on `main`. Read the commands, and approve them. They change the settings of your repository.
- `ensure-release-notes` and `ensure-autoreleases`: the agent adds a release notes workflow and a schedule. Accept the defaults.

The agent can ask more questions than this list shows. The answers depend on your project.

## 5. Push and look at the result

Commit the changes on a branch, and open a pull request:

```sh
git switch -c recommended
git add -A
git commit -m "ci: add the recommended checks"
git push -u origin recommended
gh pr create --fill
```

Wait for the checks of the pull request. They must all pass. If a check fails, ask your agent to read the log and fix it. Then merge the pull request.

## 6. Check again

On `main`, type the request again:

```text
Is this project hammock ready?
```

The report now says that the project passes the `recommended` level.

## 7. See Renovate work

Renovate runs in the next minutes or hours. It opens a pull request for each outdated GitHub Action in your workflows. Look at them:

```sh
gh pr list
```

Each Renovate pull request runs your tests. When the tests pass, Renovate merges the pull request. It never merges a pull request with no passing checks.

## What you learned

- The test run is the base for every other automation. Renovate merges only what the tests accept.
- Settings of the repository, such as required checks, need your approval.

## Next

[Your first automatic fix](first-automatic-fix.md).
