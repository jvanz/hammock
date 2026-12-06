---
name: ensure-agents
description: Set up or verify a repository's AGENTS.md (the cross-tool agent instructions file). Use when asked to add, fix, improve, or check AGENTS.md, including when asked for CLAUDE.md or similar agent guidance. Not for writing deep project documentation or READMEs.
metadata:
  hammock-level: essential
---

# ensure-agents

Invariant: the repo root has an `AGENTS.md` that gives a coding agent what it needs to build, test, and follow project conventions — accurately, and without padding.

Idempotence: applying this skill twice produces no further changes.

Scope: the root `AGENTS.md` only. Nested `AGENTS.md` files are valid in monorepos; don't touch them, but note if subprojects exist and the root file ignores that structure.

## Minimum bar

A root `AGENTS.md` meets the bar when all of the following hold:

1. **Exists** at the repo root, named `AGENTS.md`. A legacy `AGENT.md` or `CLAUDE.md` without one is a finding; the spec's migration is `mv AGENT.md AGENTS.md && ln -s AGENTS.md AGENT.md`.
2. **Working setup and test commands.** The agent can run the project: install, build, test, lint. Verify commands against manifests and CI workflows (`package.json`, `Makefile`, `.github/workflows/`) — stale or broken commands are the worst failure mode, worse than missing ones.
3. **Non-derivable conventions.** Things an agent can't infer from manifests or tooling: style rules no linter enforces, commit/PR conventions, gotchas ("tests need a local Postgres"). Content that *is* derivable elsewhere (e.g. restating every script from `package.json`) is drift, not coverage.
4. **No noise.** Doesn't restate the README, no marketing, no secrets or credentials, no aspirational prose an agent can't act on. Brevity is a feature: this file is loaded into context on every agent invocation.

## Converge

Compare the current state to the minimum bar, then apply the minimal action:

- **Missing** → derive a minimal draft from the repo itself — manifests, CI configs, lint configs, README — and confirm it with the user before writing:

  ```markdown
  # AGENTS.md

  ## Setup
  - <install/build commands>

  ## Test & lint
  - <commands, including how to scope to one package/test, rough duration, and when to run — e.g. after dependency changes>

  ## Conventions
  - <only what tooling doesn't already enforce>
  ```

  Nothing else: no project overview (the agent reads the README/code), no contributing sections, no tool-specific config blocks — one `AGENTS.md` serves all agents.
- **Below the bar** → report which items fail and propose the minimal fix. Fixing stale commands or adding a missing convention is in scope; restructuring or trimming is not, unless the user asks (e.g. "make it minimal").
- **Meets the bar** → say so, with one line on what you checked. Do not suggest improvements unless asked.

## Check (read-only)

When the user asks to verify rather than fix, evaluate against each bar item and report a verdict line per item (🟢 meets the invariant, 🟡 meets it with caveats or could not be checked, 🔴 drift) — Exists (OK / missing / legacy name only), Setup/test commands (OK / stale / absent), Non-derivable conventions (OK / derivable padding / missing), No noise (OK / noise found) — with findings indented beneath the line they belong to: commands that don't match reality under Setup/test, the padding or noise itself under its item.

Apply fixes only after the user approves them.
