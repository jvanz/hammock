# ensure-release-notes

Makes sure that release notes come from [Conventional Commits](https://www.conventionalcommits.org), with no manual writing.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

The project must have one source of release notes. It must derive the next version from the commits and the pull request titles. It must group the notes into breaking changes, features, fixes, and maintenance. Where nothing exists, the skill offers [git-cliff](https://git-cliff.org). A working [release-drafter](https://github.com/release-drafter/release-drafter) or [release-please](https://github.com/googleapis/release-please) setup is left alone.

## What it fixes

The skill adds `cliff.toml` and a workflow. On each push to the default branch, the workflow updates a draft GitHub release. You publish the draft to make the release. The skill also adds a note about this to `AGENTS.md` and `CONTRIBUTING.md`.

## Example request

"Set up release notes."

To check without changes, ask the agent to verify only.

## Related

[ensure-commitlint](ensure-commitlint.md), [ensure-autoreleases](ensure-autoreleases.md)
