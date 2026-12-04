---
name: skill-creator
description: Create new skills or edit existing ones. Use whenever the user wants to create a skill, turn a workflow into a skill, or modify a skill's instructions or description.
metadata:
  hammock-level: essential
---

# skill-creator

Create skills that are small, harness-agnostic, and easy for a model to follow. Less is more: every line in a skill costs context and attention on every future invocation.

## Capture intent

The conversation often already contains the workflow ("turn this into a skill"). In that case, extract what you need from history — tools used, sequence of steps, corrections the user made — and confirm with the user. Otherwise ask:

1. What should the skill enable the model to do?
2. When should it trigger?
3. What does good output look like?
4. What kind is it — does it enforce a fixed end state on the project (invariant, the default), or is it a multi-step process with no fixed end state (workflow)?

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
- **metadata**: skip it unless the skill needs project-specific metadata (see References).
- **description**: the only triggering mechanism. State what it does AND when to use it, including contexts where the user wouldn't name it explicitly. Slightly pushy descriptions counter undertriggering: instead of "Builds dashboards", write "Builds internal dashboards. Use whenever the user mentions dashboards, metrics, or displaying company data."
- **compatibility**: optional and rarely needed. Only add it when the skill requires specific tools, commands, or dependencies to be present in the environment (e.g. "requires gh and jq").
- **Body**: instructions only. All "when to use" info goes in the description, not the body. The body starts with an H1 heading equal to the skill name, e.g. `# ensure-license` — the title the harness and readers see must match what the skill is called.

## Writing the body

### Writing rules

- Imperative form, explain the *why* instead of stacking MUSTs and NEVERs. Models follow reasoning better than rigid rules.
- Keep the body well under 500 lines.
- Generalize: instructions should work across many prompts, not just the examples that inspired the skill. Watch for overfitted rules and all-caps rigidness — reframe them.
- Harness-agnostic: don't assume subagents, special tools, browser access, or a specific product. Say "do X yourself or in parallel if the harness allows".
- Scripts, if any, must be Python with stdlib only.
- **References**: when the body grows past 500 lines, or the invariant has a canon — a template, pinned text, or per-variant mechanics — move that detail into `references/*.md` files. Describe every reference only in a `## References` section at the bottom of the body — what each holds and when to read it — never inline; that section is the last one, after all instructions. For large reference files (>300 lines), include a table of contents.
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
- Where the invariant has a canon, checking is diff-against-canon, not judgment.
- Say what idempotence means for the skill: running its apply step twice changes nothing the second time. This doubles as a self-test when you validate the skill.

The approach scales down to softer domains too: an invariant can be qualitative ("all user-facing error messages follow the project's tone guide"), with the canon as a reference doc and convergence as editorial suggestions. But don't force it onto skills that are genuine workflows with no fixed end state — an invariant nobody could ever check is dead weight.

## Test

Ask 1–3 test prompts a real user would type (share them with the user first). Run each by reading the skill and following its instructions yourself — one at a time is fine. Present outputs to the user, ask for feedback, improve, and repeat until they're satisfied. Skip elaborate baselines and metrics unless the user asks.

## Validate

Before finishing, check the skill structurally:

```sh
python3 .agents/skills/skill-creator/scripts/validate_skill.py [--hammock] <skill-dir>
```

Checks frontmatter format, name conventions, description limits, and that `ensure-*` skills have an `Invariant:` line and a `## Check (read-only)` section.

## Editing an existing skill

- Preserve the original name and directory.
- Make targeted edits; don't rewrite wholesale unless asked.
- After each meaningful change, rerun a test prompt and the validator.

## References

When the current project is hammock, read `references/hammock-project.md` — it adds a metadata requirement for every skill and an extra Capture-intent question (what level), and it is why the validator above takes `--hammock`. For any other project, skip it: skill-creator stays generic.
