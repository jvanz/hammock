# Project Hammock — Hack Week 26 Intro Video Script

- **Target runtime:** ~2:45 (fits in the 2:30–3:00 window at ~145 wpm)
- **Spoken word count:** ~410 words
- **Format:** Animated slides / lightweight terminal & diagram motion + voiceover
- **Audience:** SUSE engineers (especially OSS maintainers) + Hack Week 26 award committee

---

## Scene 1 — The Maintainer Tax & What Hammock Is (0:00–0:25)

**Visuals**
- Title card with the Hammock cow-in-sunglasses illustration: **Project Hammock — Leave the gruntwork to agents, so maintainers can chill.**
- Split screen: on the left, a maintainer buried under stacked notifications (*17 Dependabot PRs, stale `CONTRIBUTING.md`, broken CI on bump, overdue release tag*); on the right, clean green checks ticking past while the cow relaxes in the hammock.
- Architecture diagram pops in: **Hammock = Methodology + Portable Agent Skills (`ensure-*`) + Sherpa (Go automation harness) + Documentation Book**.

**Voiceover**
> Maintaining slow-moving open source projects is death by a thousand dependency bumps, rotting docs, and release chores — routine work that crowds out the engineering that actually needs a human.
>
> Project Hammock is a methodology, a library of portable agent skills, and an automation harness called **Sherpa** — built so coding agents handle repository upkeep safely, while maintainers stay in charge of the decisions that matter.

---

## Scene 2 — Why Skills, Idempotency & Opinions Without Imposition (0:25–1:15)

**Visuals**
- A folder icon `.agents/skills/ensure-*/SKILL.md` plugging cleanly into multiple agent logos/CLI prompts (`pi`, Claude Code, Copilot, Cursor, Gemini CLI) via the open `agentskills.io` spec.
- Diagram of a single `SKILL.md` splitting into two arrows:
  1. `Check (read-only)` → `🟢 / 🟡 / 🔴` verdict list
  2. `Converge` (after human approval) → minimal diff → second run = `0 changes` (idempotent).
- Visual contrast: **"Invariant Bar"** (green threshold line: *existing CircleCI / custom release script passes → left alone*) vs **"Default Canon"** (*offered when starting from zero, deviations tracked with `# custom: <reason>`*).
- Staircase of levels lighting up one step at a time: `essential` → `recommended` → `advanced`.

**Voiceover**
> Instead of a monolithic bot, Hammock is built on **Agent Skills** — plain Markdown files following the open Agent Skills spec. They work in whatever coding agent you already use, compose cleanly, and encode SUSE engineering know-how and security hygiene.
>
> Every `ensure-*` skill is **idempotent**: one short text defines the invariant, runs a read-only check first, and applies the minimal fix only after you approve. Run it twice and the second run changes nothing.
>
> Crucially, Hammock **has opinions without imposing them**. Each skill checks your repo against a clear bar and offers a default only when nothing exists — working setups are left alone. Use a single skill, or sweep a whole project level by level: `essential`, `recommended`, and `advanced`.

---

## Scene 3 — What Hammock Covers Today & Sherpa in Action (1:15–2:05)

**Visuals**
- Three-tier stack filling in:
  - **Essential:** `README`, SPDX `LICENSE`, `AGENTS.md`, `CONTRIBUTING.md`, GitHub issue/PR templates.
  - **Recommended:** hermetic smoke testsuites exercising every direct dependency, `zizmor` workflow security scans, `golangci-lint`, Conventional Commits + `git-cliff` notes, Renovate with 7-day soak & gated automerge, unattended scheduled releases.
  - **Advanced:** golden linter configs + `ensure-renovate-autofix`.
- Animated pipeline for **Sherpa** (`sherpa ci-fix`):
  `Renovate PR fails CI` → `1. collect-logs (no secrets)` → `2. run (pi agent inside nono OS sandbox, read-only repo, network proxy)` → `3. open-pr (isolated App token, runs zero repo code)` → `Draft PR against Renovate branch` → `Human reviews & merges`.

**Voiceover**
> Today, that takes a repo from baseline docs — `LICENSE`, `CONTRIBUTING`, `AGENTS.md` — to `zizmor`-scanned workflows, fast hermetic testsuites exercising every direct dependency, gated Renovate automerge, and unattended scheduled releases.
>
> When a Renovate bump *does* break CI, our **Sherpa** harness steps in unattended. Written in Go, Sherpa collects failure logs, runs an agent inside an OS-level `nono` sandbox with no write token and no raw API keys, and opens a **draft PR against the Renovate branch** — never `main` — for human review.

---

## Scene 4 — Hacked With Across SUSE, Extensible by Design & What's Next (2:05–2:35)

**Visuals**
- Repo collage with real Hack Week PR badges:
  - `rancherlabs/delve-debugger` (auto-merged bump in 3 min + first unattended release) & `rancherlabs/db-cache-dump` (full 9-PR readiness sweep)
  - `kubewarden/policies`, `gateway-protector`, `runtime-enforcer` (agentic CI-fix draft PRs)
  - a fork of `open-build-service` & `obs_deploy` (Ruby, Renovate + hermetic CI testsuite)
  - `moio/hammock` itself + screenshot of the full Divio-structured **mdBook** docs, morphing into the **O RLY?** book cover: *"Software Maintenance with Agents — Make bumping and releasing non-events"* by Flavio Castelli & Silvio Moioli (*"Coming Soon™"* stamp).

**Voiceover**
> During Hack Week, we hacked with Hammock on repos small and large: dogfooding on Hammock itself, sweeping `delve-debugger` and `db-cache-dump` up to unattended releases, opening automated fix PRs on Kubewarden, and wiring Renovate and hermetic tests into a fork of `open-build-service` and `obs_deploy`.
>
> Today it targets GitHub and cloud-native stacks like Go — with test skills already covering Python, Ruby, and Perl — and its principles extend cleanly to Forgejo, GitLab, and upcoming GitHub and Jira issue triaging. Full Divio-structured docs are live in the repo — O RLY? book *coming soon, trademark*.

---

## Scene 5 — Call to Action (2:35–2:50)

**Visuals**
- Clean terminal card typing out:
  ```sh
  npx skills add moio/hammock
  ```
  followed by agent prompt:
  ```text
  > Is this project hammock ready?
  ```
- Closing card: `github.com/moio/hammock` · Hack Week 26 link · Contributors: **Flavio Castelli, Silvio Moioli, Dario Leidi** — *"Try one skill, sweep a repo, or contribute your own."*

**Voiceover**
> Try it on one of your repos in two minutes: run `npx skills add moio/hammock`, fire up your coding agent, and ask *"Is this project hammock ready?"*
>
> Steal a single skill, wire up Sherpa, or pack your own engineering know-how into a new skill and send a PR. Happy chilling!
