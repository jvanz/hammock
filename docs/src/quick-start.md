# Quick start

In this page, you check a project with Hammock and fix the first finding. It takes about 10 minutes.

You need:

- A project in a Git repository.
- Node.js, which provides the `npx` command.
- A coding agent that supports the [Agent Skills](https://agentskills.io) format.

## 1. Install the skills

Open a terminal in the root of your project. Run this command:

```sh
npx skills add moio/hammock
```

The command asks which skills to install and for which agents. Select all the skills and your agent.

## 2. Check the project

Start your agent in the project. Type this request:

```text
Is this project hammock ready?
```

The agent runs the check mode of the skills at the `essential` level. It changes nothing. Then it prints a report. Each line has one of these marks:

- 🟢 The project meets the rule.
- 🟡 The project meets the rule with caveats.
- 🔴 The project does not meet the rule. The findings follow.

Read the report. The first line names the highest level that the project passes. For a new project, this is usually `none`.

## 3. Fix the findings

The agent offers two ways to continue: fix everything in one batch, or go step by step. Choose "step by step". Then the agent shows the plan for the first finding. Read the plan, and approve it.

The agent applies the change and checks the same skill again. It then moves to the next finding. You can stop at any time.

## 4. Review the changes

Run this command:

```sh
git diff
```

Check that each change is what you expect. If it is, commit it. Hammock never commits for you.

## Next steps

- To learn on a sample project, follow the [tutorials](tutorials/make-a-project-ready.md).
- Ask "Is this project hammock ready?" again. When the `essential` level passes, the agent targets the `recommended` level.
- To learn why the skills have levels, read [Skills and levels](explanations/skills-and-levels.md).
- To run one skill, see [Check or fix one skill](howtos/check-one-skill.md).
- To fix broken [Renovate](https://docs.renovatebot.com) pull requests automatically with an AI agent, see [Automatic fixes for Renovate pull requests](explanations/automatic-renovate-fixes.md).
