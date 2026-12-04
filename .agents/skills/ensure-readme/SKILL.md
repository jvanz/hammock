---
name: ensure-readme
description: Set up or verify a repository's README. Use when asked to add a README, fix or improve one, or check that it meets a minimum bar. Not for writing deep documentation or marketing copy.
metadata:
  hammock-level: essential
---

# ensure-readme

Invariant: the project root has a README that meets the **minimum bar** below. There is no upper limit — longer READMEs are fine. The floor is what this skill enforces.

Idempotence: applying this skill twice produces no further changes.

## Minimum bar

A README meets the bar when all of the following hold:

1. **Exists** at the project root. Follow sibling conventions for the filename (`README.md`, `README.rst`, `readme.md`); default to `README.md`.
2. **First paragraph says what this is.** A reader with zero context can say, after one paragraph, what the project does and for whom. Do not count slogans or badges toward this.
3. **Install/run.** If the project can be installed, built, or run, the README shows how (or links to the canonical place that does).
4. **No dead ends.** Essential links (docs, install) resolve. Non-essential broken links are worth noting but not the bar.

## Converge

Compare the current state to the minimum bar, then apply the minimal action. "Fix" and "verify" are just convergence with and without edits.

- **No README** → create one, minimal by default:

  ```markdown
  # <Project name>

  <One paragraph: what it does and for whom.>

  <Install / usage, if applicable.>

  <License and status line, if applicable.>
  ```

  Nothing else: no badges, no table of contents, no contribution or changelog sections, no marketing. Draw the description from existing material — package metadata, an architecture doc, the commit history — and confirm the draft's one-paragraph pitch with the user before writing. If the project clearly warrants more (a user-facing tool with usage examples, a library with an API), ask before adding sections; minimalism is the default for new READMEs, not a rule for existing ones.
- **Below the bar** → report which items fail and propose the minimal fix. Adding a missing item is in scope; restructuring or trimming existing content is not — "more is ok" means extra content is never a finding by itself. Only trim when the user explicitly asks for it (e.g. "make it minimal").

- **Meets the bar** → say so, with one line on what you checked. Do not suggest improvements unless asked.

## Check (read-only)

When the user asks to verify rather than fix, evaluate against each minimum-bar item and report a verdict line per item (🟢 meets the invariant, 🟡 meets it with caveats or could not be checked, 🔴 drift) — Exists (OK / missing), What-is paragraph (OK / vague / absent), Install/run (OK / missing / N/A), No dead ends (OK / broken links) — with findings indented beneath the line they belong to: broken links under No dead ends.

Apply fixes only after the user approves them.
