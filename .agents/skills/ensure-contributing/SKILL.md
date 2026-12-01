---
name: ensure-contributing
description: Set up or verify a repository's CONTRIBUTING.md, the guide that tells a new contributor how to test, lint, and submit changes. Use when asked to add, fix, improve, or check contributor documentation or CONTRIBUTING.md.
metadata:
  hammock-level: essential
---

# CONTRIBUTING.md

Invariant: the repository has a `CONTRIBUTING.md` that meets the **minimum bar** below. A new contributor can use it to run the tests, lint the code, and submit a change, with commands that work.

Idempotence: if you apply this skill two times, the second time changes nothing.

## Minimum bar

A `CONTRIBUTING.md` meets the bar when all of these items are true:

1. **Exists** at the repository root, in `.github/`, or in `docs/`. GitHub finds the file in all three locations. For a new file, use the root.
2. **Run tests.** The file gives the command for each test suite (for example unit tests, chart tests, end-to-end tests). Each command agrees with relevant scripts (eg. `Makefile`), manifests, CI workflows. A stale command is worse than a missing one.
3. **Lint and format.** If the project has lint or format commands, the file gives them.
4. **Development environment.** If the project has a local development environment (for example Tilt, Docker Compose, a devcontainer), the file tells you how to start it, stop it, and make sure that it works.
5. **Generated code.** If the project has generated code (for example CRDs, protobuf bindings, mocks), the file tells you which changes need a new generation, and which command to run.
6. **Write tests.** The file tells you where each type of test lives and which framework it uses.
7. **Commit conventions.** If tooling or CI enforces commit rules (for example commitlint, DCO sign-off), the file states the rules.
8. **Pull request process.** The file tells you how to open a pull request and what reviewers expect: CI must pass, tests for new code, and the content of the pull request template if one exists.

Items 3, 4, 5, and 7 are N/A when the project does not have the thing they describe.

Any instructions that are also relevant for coding agents must be aligned with `AGENTS.md`.

## Converge

Compare the current state to the minimum bar. Then do the smallest action that closes the gap:

- **Missing** → write a draft from the repository itself: describe any relevant scripts (e.g. `Makefile`), CI workflows, manifests, test suites, pull request templates. Use one section for each item that applies, in the bar order. Show the draft to the user before you write the file. Do not add a code of conduct, a project overview, or text from the README. Do not invent rules: if the repository does not show a review rule, ask the user.
- **Below the bar** → report each item that fails, and propose the smallest fix. You can add a missing item or correct a stale command. Do not change the structure of the file or remove content, unless the user asks.
- **Meets the bar** → say so, in one line that tells what you examined. Do not suggest improvements unless the user asks.

## Check (read-only)

If the user asks you to verify and not to fix, examine each item of the bar and report:

| Bar item                | Status                     | Note                                                    |
| ----------------------- | -------------------------- | ------------------------------------------------------- |
| Exists                  | OK / missing               |                                                         |
| Run tests               | OK / stale / missing       | list the commands that do not agree with the repository |
| Lint and format         | OK / stale / missing / N/A |                                                         |
| Development environment | OK / stale / missing / N/A |                                                         |
| Generated code          | OK / stale / missing / N/A |                                                         |
| Write tests             | OK / missing               |                                                         |
| Commit conventions      | OK / missing / N/A         |                                                         |
| Pull request process    | OK / missing               |                                                         |

Report first. Apply fixes only after the user approves them.
