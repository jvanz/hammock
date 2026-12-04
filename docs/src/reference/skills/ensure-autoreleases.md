# ensure-autoreleases

Makes releases happen on a schedule, with no person at the keyboard.

Level: `recommended`. See [Skills and levels](../../explanations/skills-and-levels.md).

## What it checks

A scheduled workflow must release the default branch. A manual start must also work, for urgent releases. The release must happen only when all required tests pass on the exact commit. The version, the notes, the tag, and the files must all refer to that commit. A retry must finish the same tag with no duplicate.

## What it fixes

The skill builds on `ensure-release-notes`. It adds the schedule and the manual start, and it adds notes for operators and contributors. It checks the setup without starting a real release.

## Example request

"Check that releases are automated."

To check without changes, ask the agent to verify only.

## Related

[ensure-release-notes](ensure-release-notes.md), [ensure-tests](ensure-tests.md)
