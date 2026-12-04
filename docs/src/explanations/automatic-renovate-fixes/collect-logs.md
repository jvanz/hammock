# Stage 1: collect-logs

This stage saves the information that the agent needs about the failed run. It runs on the runner and calls the GitHub API through `gh`.

It reads these environment variables:

| Variable | Value |
|---|---|
| `GITHUB_REPOSITORY` | The repository, as `owner/name`. |
| `GITHUB_RUN_ID` | The workflow run that failed. |
| `OUT_DIR` | The directory for the output files. |
| `PR_NUMBER` | The number of the pull request. Optional. |
| `HEAD_REF`, `HEAD_SHA` | The branch and the commit of the pull request. Optional. |
| `BASE_REF` | The base branch of the pull request. Optional. |

The stage does these steps:

1. It lists the failed jobs of the run and skips the jobs that match `ignoreJobs`.
2. It saves the log of each failed job to `logs/<job>.log`. It removes the colors and the timestamps. If GitHub deleted a log, the file holds a note instead.
3. It writes `failed-jobs.json`, the list of the failed jobs.
4. It saves the diff of the pull request to `pr.diff`, at most 200000 bytes. If `gh` cannot get the diff, the file stays empty and the stage continues.
5. It writes `context.md` with the pull request, the branch, the commit, and a link to the run.

At the end, the stage prints `failed jobs: N`.
