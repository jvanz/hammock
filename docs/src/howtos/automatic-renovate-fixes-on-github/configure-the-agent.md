# Configure the agent

The configuration file sets what the agent can change and what the sandbox allows. Use this page to change it, and to look up each section.

## Restrict what the agent can change

The agent can change only the paths that the file lists as writable. To narrow or widen those paths:

1. Open `.github/hammock/ci-fix.json` in your repository. If the file does not exist, create it. Set `"version": 1`.
2. In `checkout.writable`, list the paths that the agent can change. All other paths are read-only. A path must be relative and inside the checkout. It cannot contain `..`, and it cannot be in `.git` or `.github`.
3. In `checkout.protected`, list the globs of files that the agent must not change, even inside a writable path. Give each glob a reason.
4. Run the fix on a test pull request. If the agent changes a protected file, Hammock rejects the change.

The configuration comes from the checkout of the pull request. A pull request that changes it changes the rules of its own fix. Review changes to this file with care.

## The configuration file

Every stage reads the same configuration file. The default path is `.github/hammock/ci-fix.json` in the checkout. The environment variable `HAMMOCK_CONFIG` sets a different path. [internal/profile/testdata/ci-fix.json](https://github.com/moio/hammock/blob/main/internal/profile/testdata/ci-fix.json) is a full example.

The file has these sections:

| Section | Purpose |
|---|---|
| `version` | The format version. It must be `1`. |
| `checkout.writable` | The paths in the checkout that the agent can change. All other paths are read-only. |
| `checkout.protected` | Globs of files in the writable paths that the agent must not change, each with a reason. |
| `ignoreJobs` | Regular expressions for the names of jobs that Hammock ignores. The default is `^Hammock CI fix`. |
| `sandbox` | The access that the build of the repository needs: [nono](https://nono.sh) groups, read paths, cache paths, environment variables, and network hosts. |
| `prompt.addendum` | A file in the checkout with extra instructions for the agent. |
| `pullRequest` | The label, the title prefix, the sign-off, and the commit author of the pull request that Hammock opens. |

The configuration file sets the trust boundary of a run. For this reason, the loader refuses fields that it does not know. A typo in a field name thus stops the run and cannot remove a protection without notice. The loader also refuses these values:

- A writable path that is absolute, that contains `..`, or that is in `.git` or `.github`.
- A protected glob with no reason, or with broken syntax.
- A sandbox path that does not start with `/` or `$HOME/`.
- A host name or an environment variable name that is not valid.
