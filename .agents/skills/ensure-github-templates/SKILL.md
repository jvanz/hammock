---
name: ensure-github-templates
description: Set up or verify a repository's GitHub issue and pull request templates. Use when asked to add issue templates, a bug report or feature request form, a pull request template, or to check that they are in place. Not for workflows, CODEOWNERS, or CONTRIBUTING guides.
---

# GitHub templates

Invariant: the repo has four templates: a bug report form, a feature request form, an issue template configuration file, and a pull request template. Each template meets the required sections below. The repo can hold a template itself, or it can inherit the template from the organization's `.github` repo.

Scope: this skill covers GitHub issue templates and the pull request template only. It does not cover workflows, CODEOWNERS files, CONTRIBUTING guides, or project-specific issue forms such as release checklists. Leave those files alone. Do not report on them.

Idempotence: when you apply this skill twice, the second run makes no further changes.

## Required sections

A template meets the bar when it has the sections listed below. The exact wording does not matter. An extra field is never a finding by itself.

- **Bug report** (`ISSUE_TEMPLATE/*bug*.yml`, a YAML issue form): the labels `bug` and `triage`, a checkbox to search for duplicate issues, an Environment field, and fields for expected behavior, current behavior, and steps to reproduce.
- **Feature request** (`ISSUE_TEMPLATE/*feature*.yml`, a YAML issue form): the label `triage`, a problem statement, a proposed solution, and a list of alternatives considered.
- **`ISSUE_TEMPLATE/config.yml`**: this file sets `blank_issues_enabled` to true or false. The `contact_links` field is optional.
- **`PULL_REQUEST_TEMPLATE.md`**: a description of what the change does and why, a link to the issue it fixes (`fixes #`), notes for the reviewer, and a checklist. Adjust the checklist to fit the project. For example, remove the "end-to-end (e2e) tests" item when the project has no end-to-end tests.

An old-style Markdown issue template has front matter and a body, but no `body:` form fields. Count this template as present, but outdated. Propose converting it to a YAML form.

The `references/` directory holds a generic version of each file. Each file uses `<project>` as a placeholder for the project name. Use these files as a starting point when you create a template. Do not treat them as an exact target to match. What matters is that the required sections are present, not that the text matches these files word for word.

## Detect

1. **Templates in the repo.** Look in `.github/`, `.github/ISSUE_TEMPLATE/`, `docs/`, and the repo root. Treat file names as case-insensitive. Count both `.md` and `.yml` files as issue templates.
2. **Organization fallback.** GitHub uses templates from the organization's `.github` repo only when the repo has no template files of its own in that category. Issue templates and the pull request template fall back on their own, independent of each other. Run these commands to find out:

   ```sh
   gh api repos/<owner>/.github/contents/.github/ISSUE_TEMPLATE
   gh api repos/<owner>/.github/contents/.github/PULL_REQUEST_TEMPLATE.md
   ```

   When the organization fallback satisfies a category, that category meets the invariant. Report it, and name the organization as the source. Do not copy any file into the repo.

3. **Labels.** Run `gh label list --json name` in the target repo. GitHub drops a label from an issue form without a warning when the repo does not have that label. Treat a form that uses a missing label as a finding.
4. If `gh` is missing or not logged in, say so. Ask the user whether the organization provides default templates. Mark the label check as unknown instead of guessing.

## Converge

Compare the detection results with the invariant. Then apply the smallest fix needed for each category.

- **The template is missing, and no organization fallback exists** → Create it from the matching `references/` file. Replace `<project>` with the project's name.
- **The template is present, but it is missing a required section** → Propose adding only that section. Keep everything else the project already has.
- **The template is an old-style Markdown issue template** → Propose converting it to a YAML form. Carry the existing content into the new fields.
- **A form uses a label that does not exist** → Propose the command `gh label create <name>`.
- **The template already meets the bar** → Say so. Do not propose new wording or extra fields.

## Check (read-only)

When the user wants a report instead of a fix:

1. Run Detect above.
2. For each of the four categories, mark it against its required sections.
3. Make sure that every label a form uses exists in the repo.

Report as:

| Template              | Source                                 | Status                | Note |
| --------------------- | -------------------------------------- | --------------------- | ---- |
| Bug report            | repo / organization fallback / missing | OK / missing sections |      |
| Feature request       | repo / organization fallback / missing | OK / missing sections |      |
| config.yml            | repo / organization fallback / missing | OK / missing          |      |
| Pull request template | repo / organization fallback / missing | OK / missing sections |      |
| Labels                | N/A                                    | OK / missing: `name`  |      |

Apply fixes only after the user approves them.
