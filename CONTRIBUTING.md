# Contributing to Hammock

## Open a pull request

1. Fork the repository and create a branch.
2. Make your change.
3. Write commit messages and the pull request title in the Conventional Commits format, for example `feat: add X` or `fix(scope): correct Y`. CI checks them.
4. Open a pull request to `main`. Fill in the pull request template. It asks for a description, the issue that the change fixes, notes for the reviewer, and a checklist.
5. A reviewer reads the change. Fix the points that the reviewer raises, and push to the same branch.

## Releases

Changes that qualify: anything merged to `main` that follows the Conventional Commits format — the commit types drive the next version (`feat:` bumps minor, `fix:` and `chore:` bump patch, a `!` or `BREAKING CHANGE` bumps major).

Releases are cut automatically on a monthly cadence after the tests pass. To request an urgent release, ask a maintainer to run the same gates through manual dispatch (`gh workflow run release.yml`).

If delivery of a tag fails, a maintainer can resume it without re-cutting: `gh workflow run publish.yml -f tag=<tag>`.
