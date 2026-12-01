---
name: skill-creator
description: Create new skills or edit existing ones. Use whenever the user wants to create a skill, turn a workflow into a skill, or modify a skill's instructions or description.
---

# Skill Creator

Create skills that are small, harness-agnostic, and easy for a model to follow. Less is more: every line in a skill costs context and attention on every future invocation.

## Capture intent

The conversation often already contains the workflow ("turn this into a skill"). In that case, extract what you need from history — tools used, sequence of steps, corrections the user made — and confirm with the user. Otherwise ask:

1. What should the skill enable the model to do?
2. When should it trigger?
3. What does good output look like?
4. What kind is it — does it enforce a fixed end state on the project (invariant, the default), or is it a multi-step process with no fixed end state (workflow)?
5. What level — essential (docs only), recommended (tooling or CI), or advanced (can change project code)?

## Anatomy and frontmatter

```
skill-name/
├── SKILL.md (required)
│   ├── YAML frontmatter (name, description, metadata, optional compatibility)
│   └── Markdown instructions
├── references/  (optional — docs loaded into context as needed)
└── scripts/  (optional — Python, stdlib only)
```

Place skills in `.agents/skills/<skill-name>/`.

- **name**: kebab-case identifier, same as the directory name. The name says what the skill enforces, never its level. The name signals the kind decided in Capture intent:
  - **Invariant skills** (the default) get the `ensure-` prefix: `ensure-license`, `ensure-changelog`. The prefix reads as the desired state ("ensure the license is right") and composes predictably.
  - **Workflow skills** get a role name, with no verb: `skill-creator`, `release-manager`. The name describes what the skill *is*, not an action.
- **metadata.hammock-level**: required for `ensure-*` skills. Adopters climb the levels in order, so the level says how much work the skill asks of a project:
  - `essential` — touches only docs and metadata files (README, LICENSE, AGENTS.md). Nothing in the build, CI, or code changes.
  - `recommended` — adds tooling or a CI check whose findings are mechanical to clear.
  - `advanced` — can require changing project code or ongoing effort, and can fail CI on existing code.

  One skill, one level. When parts of an invariant fall at different levels, split it into two skills — the higher one named after the lower one plus its subject (`ensure-golangci-lint`, `ensure-golangci-lint-golden-config`) — and have the higher skill state that it builds on the lower one instead of repeating it.
- **description**: the only triggering mechanism. State what it does AND when to use it, including contexts where the user wouldn't name it explicitly. Slightly pushy descriptions counter undertriggering: instead of "Builds dashboards", write "Builds internal dashboards. Use whenever the user mentions dashboards, metrics, or displaying company data."
- **compatibility**: optional and rarely needed. Only add it when the skill requires specific tools, commands, or dependencies to be present in the environment (e.g. "requires gh and jq").
- **Body**: instructions only. All "when to use" info goes in the description, not the body.

## Writing the body

### Writing rules

- Imperative form, explain the *why* instead of stacking MUSTs and NEVERs. Models follow reasoning better than rigid rules.
- Keep the body well under 500 lines. If it grows past that, move detail into `references/*.md` files and point to them with clear guidance on when to read each one. For large reference files (>300 lines), include a table of contents.
- Generalize: instructions should work across many prompts, not just the examples that inspired the skill. Watch for overfitted rules and all-caps rigidness — reframe them.
- Harness-agnostic: don't assume subagents, special tools, browser access, or a specific product. Say "do X yourself or in parallel if the harness allows".
- Scripts, if any, must be Python with stdlib only.
- When a skill supports multiple domains or frameworks, organize by variant so the model only reads what's relevant:

  ```
  cloud-deploy/
  ├── SKILL.md (workflow + which reference to pick)
  └── references/
      ├── aws.md
      ├── gcp.md
      └── azure.md
  ```

### Invariant-driven skills

Many skills enforce a desired state on a project rather than perform a one-off task — a license file present with correct attribution, a config matching a template, a check passing. Write these as a **specification plus convergence**, not a procedure:

- State the **invariant** first, before any instructions: what must be true, phrased independently of the current state. Everything else in the skill derives from comparing reality to that statement.
- Frame the work as **detect drift, then converge**: report what diverges from the invariant and propose/apply minimal fixes. Modes like "create" and "verify" are just convergence actions derived from that comparison — don't write them as disconnected procedures.
- Where the invariant has a canonical reference (template, pinned text, example), bundle it in `references/` or `assets/` so checking is diff-against-canon, not judgment.
- Say what idempotence means for the skill: running its apply step twice changes nothing the second time. This doubles as a self-test when you validate the skill.

The approach scales down to softer domains too: an invariant can be qualitative ("all user-facing error messages follow the project's tone guide"), with the canon as a reference doc and convergence as editorial suggestions. But don't force it onto skills that are genuine workflows with no fixed end state — an invariant nobody could ever check is dead weight.

## Test

Ask 1–3 test prompts a real user would type (share them with the user first). Run each by reading the skill and following its instructions yourself — one at a time is fine. Present outputs to the user, ask for feedback, improve, and repeat until they're satisfied. Skip elaborate baselines and metrics unless the user asks.

## Validate

Before finishing, check the skill structurally:

```sh
python3 .agents/skills/skill-creator/scripts/validate_skill.py <skill-dir>
```

Checks frontmatter format, name conventions, description limits, the `hammock-level` requirement, and that `ensure-*` skills have an `Invariant:` line and a `## Check (read-only)` section.

## Editing an existing skill

- Preserve the original name and directory.
- Make targeted edits; don't rewrite wholesale unless asked.
- After each meaningful change, rerun a test prompt and the validator.
