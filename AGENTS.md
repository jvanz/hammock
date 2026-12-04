# THE GOLDEN RULE: Less is more.

Do not add code, text, or solve problems unless absolutely required or explicitly given permission.

Strive for DRY and conciseness without sacrificing clarity.

No cruft: whenever you restructure things, clean up what you touch.

No backwards compatibility: do not add wrappers, compatibilty layers, etc. Correct callers when changing signatures.

# Coding rules

 - Use `skill-creator` to author or improve skills
 - Validate changed skills: `python3 .agents/skills/skill-creator/scripts/validate_skill.py --hammock .agents/skills/<name>`
 - When you add a skill or change what it checks, fixes, or its `hammock-level`, update the docs in the same change: its page `docs/src/reference/skills/<name>.md`, `docs/src/SUMMARY.md`, and the table in `docs/src/reference/skills/index.md`. Run `mdbook build` in `docs/`.
 - In the docs, link each external tool or project at its first mention on a page.
 - assume `sh` as the shell

# Tests

Minimal test battery (Go, about 2 seconds): `make test`. Run it after every dependency change.

Linters: `make lint`. Run it after every code change.

# Commits

Write commit messages and pull request titles in the Conventional Commits format, for example `feat: add X` or `fix(scope): correct Y`. CI checks them with commitlint.

# Tests

Run the testsuite once per change:

```sh
for dir in .agents/skills/*/; do
  python3 .agents/skills/skill-creator/scripts/validate_skill.py --hammock "$dir" || exit 1
done
```

Hermetic, stdlib only, takes seconds. After dependency changes re-run the testsuite (none today: the validator has no dependencies). CI runs the testsuite on every pull request and push to `main`.

# Releases

Release owner: the maintainers — release notes, tags, and the next version are machine-generated (git-cliff); never hand-write them. An agent asked to prepare a release publishes the draft, it does not edit notes. Scheme: SemVer with v-prefixed tags; the first release is `v0.1.0` (no stable baseline). Cadence: monthly, off the hour (`17 4 1 * *` UTC), plus manual dispatch of the `Release` workflow for urgent cuts.

Gates: the run tags the candidate SHA only when git-cliff finds eligible commits and the `Validate skills` testsuite is green on exactly that SHA (Workflow `Publish release` then publishes from the tag, with GoReleaser building the `hammock` binaries from `.goreleaser.yml`; its notes are stored on the annotated tag).

Retry a failed delivery for one tag:

```sh
gh workflow run publish.yml -f tag=<tag>
```
