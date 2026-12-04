# Stage 5: open-pr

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
6. It writes the body of the pull request. The body holds a warning and the summary of the agent.
7. If a pull request from the fix branch is open, it updates the title and the body. If not, it opens a new draft pull request with the label.

At the end, the stage prints `created: <url>` or `updated: #<number>`.
