# Install the skills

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

To learn what a skill is, see [Skills and levels](../explanations/skills-and-levels.md).
