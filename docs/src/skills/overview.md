# What a skill is

A skill is a folder with a `SKILL.md` file. The file tells a coding agent how to do one task. Skills follow the [Agent Skills](https://agentskills.io) format, so they work with any agent that supports it.

Every Hammock skill has a name that starts with `ensure-`. Each one states a rule that the project must meet. The skill compares the project to the rule and closes the gap.

## Install

You can install the skills with the [`skills`](https://github.com/vercel-labs/skills) command or by hand.

To install all the skills with the `skills` command, run this command in your project. The `npx` command comes with Node.js.

```sh
npx skills add moio/hammock
```

The command asks you which skills to install and for which agents. To install only one skill, give its name with `--skill`:

```sh
npx skills add moio/hammock --skill ensure-renovate
```

If you use `ensure-hammock-readiness`, install all the skills. That skill runs the other `ensure-*` skills.

To install the skills by hand:

1. Copy or link the `.agents/skills/` folder of the Hammock repository into your project. You can also use `~/.agents/skills/` to make the skills available for all projects.
2. Start your agent. It finds the skills on its own. If it does not, see the skill documentation of your agent.

## Two modes

Each skill works in two modes:

- Check mode only reads the project. The skill reports what is wrong and changes nothing.
- Fix mode makes the smallest change that closes each gap. The skill shows the plan, and it applies the change after you approve.

A skill is safe to run again. If the project already meets the rule, the skill changes nothing.

## Run one skill

Ask the agent in plain words. For example: "Check the license file of this project", or "Set up [commitlint](https://commitlint.js.org)". The agent picks the matching skill.

Each skill page in this book gives an example request.
