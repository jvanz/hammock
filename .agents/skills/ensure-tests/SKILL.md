---
name: ensure-tests
description: Set up or verify that a project meets a minimum testing bar — a fast, stable testsuite per main language or the repo's existing e2e suite, covering the repo and exercising every direct dependency. Use when asked to add or improve tests, set up a test suite, guard against dependency version bumps, or audit a testsuite against that bar.
metadata:
  hammock-level: recommended
---

# ensure-tests

Invariant: for each main programming language in the repo, a testsuite exists in that language's main test framework such that:

1. **Coverage floor.** It achieves ≥10% coverage of the repo's own source (excluding tests, vendored, and generated code), measured by that language's standard coverage tool per the language reference.
2. **Every direct dependency is exercised.** Each direct dependency other than the standard library is used by at least one test — through the code path the program actually uses it in, so a bump that breaks real behavior fails the testsuite. An import-only check does not count.
3. **Fast, green, stable, hermetic.** The whole testsuite is green, runs in under 15 minutes (ideally under 1), performs no network access, needs no credentials, and installs no software at test time. It is stable: 10 consecutive runs with zero failures and no skips of testsuite tests.
4. **Documented.** AGENTS.md documents, per language, the exact command to run the testsuite, roughly how long it takes, and says to run it after dependency changes ("the minimal testsuite", or similar wording an agent will trigger on).
5. **Runs in CI.** CI runs the testsuite on every pull request to the default branch, bot-authored ones included, with no path filters or conditions that could skip it on dependency-only changes.

Goal: confidence that a dependency version bump won't break the project, and a floor beneath the repo's own functionality. Optimize testsuite tests for realism over depth — they are a smoke testsuite, not full coverage.

**A floor, not a ceiling.** The invariant is the minimum, and reuse beats addition: when the repo already has a stronger, realistic suite — e2e, integration, exercising the shipped artifact — that is green and within the same time budget, that suite *is* the testsuite; extend it instead of adding language-level tests. Repos with no main language (shell scripts, Dockerfiles, manifests) are in scope this way: their testsuite is their existing e2e suite, and the coverage floor doesn't apply.

Idempotence: applying this skill twice produces no further changes.

## Scope

- **Direct dependency**: declared in the language's canonical manifest (e.g. `pyproject.toml` `dependencies`, `go.mod` `require` without `// indirect`) and used by the repo. Excluded: the test framework and test-only utilities, build/packaging/lint/type tooling, transitive dependencies. A dependency used only by the tests is still exercised when those tests run.
- **Actual usage matters.** For each dependency, classify how the program uses it: called for real work (I/O, computation) vs. imported only for struct/type reuse, constants, or helpers. The exercising test must match that usage — a dep imported only for its types doesn't need the testsuite to fake a network call for it, and a dep the program calls for I/O isn't covered by instantiating its config struct. Report the classification when it's surprising (e.g. a "network SDK" that is only used for its types).
- **Main language**: a language with real source code in the repo, evidenced by a manifest plus source files. Config-only and shell scripts don't count. When unsure whether a language qualifies, ask. A repo with none is still in scope — see the floor paragraph.
- **No executable artifact** (docs, static config): there is no testsuite to build. Report that instead of inventing one.
- Test location follows repo conventions; when there are none, use the language's standard layout (see the language reference).

## Converge

Compare the current state to the invariant, then apply the minimal action.

**Reuse first.** In order of preference:

1. **Existing tests already covering a gap** — the best outcome. Wire them into the testsuite if needed; don't rewrite them.
2. **Adapt existing tests** — extend or generalize an existing test to cover an uncovered dependency or code path.
3. **Net-new tests** — the last resort. Keep them minimal: one test per uncovered dependency, calling a core API and asserting the result.

**Hermeticity ladder** for I/O-bound dependencies. Go as far down as needed, no further:

1. In-memory backing provided by or built around the dependency's real code (in-process HTTP test servers, embedded stores, fakes of the backing service).
2. Local fixtures: temp directories, loopback sockets, ephemeral local servers, checked-in fixture files.
3. Tests that genuinely need network or credentials do not belong in the testsuite. If existing such tests exist and work, wire them in — their hermeticity exception is then a documented finding, not a blocker. A container runtime for an e2e suite is such an exception. If they don't exist, do not create them; flag the gap instead.

**Drift cases:**

- **No tests at all for a language** → create a minimal testsuite covering existing functionality: prefer tests through the public entry points of the most important code, using best judgment for what gets the repo to the floor and exercises its dependencies.
- **Dependency without an exercising test** → add the minimal test per the reuse ladder, honoring the actual-usage rule above.
- **Coverage below 10%** → report the gap; extending existing tests usually closes it. Don't pad with low-value tests — the dependency-exercising tests come first, then whatever covers core functionality best.
- **Slow, flaky, or non-hermetic testsuite** → treat as a finding. Flaky tests get fixed, not skipped — a skipped testsuite test counts as uncovered, both for the dependency it exercised and for the coverage floor. A testsuite that needs network/credentials at test time gets restructured per the hermeticity ladder.
- **Dependency declared but unused in source** (and not test-only) → report as a finding; removing it beats writing a test for it.
- **AGENTS.md missing run docs** → add a short section: per language, the exact command, expected duration, any hermeticity exceptions, and the after-dependency-changes instruction.
- **Testsuite not run in CI** → add a minimal job to the repo's CI (GitHub Actions when there is none): set up the language toolchain with its official setup action, install dependencies, run the documented testsuite command. Pin every `uses:`, set `persist-credentials: false` on `actions/checkout`.

Verify the testsuite after changes: one full run (green, timed), plus the stability probe — 10 consecutive runs with zero failures, using the per-language repeat mechanism in the reference. That probe is done when the testsuite is created or changed, not on every check.

## Check (read-only)

When the user asks to verify rather than fix:

1. Enumerate main languages and, for each, its direct non-stdlib dependencies classified by actual usage (per the language reference). With no main language, start from the existing suites and what they need.
2. Map each dependency to a test exercising it through its real usage; list uncovered ones.
3. Measure coverage and time one full run of the testsuite.
4. Check AGENTS.md for per-language run documentation, including the after-dependency-changes instruction, and check that CI runs the testsuite on every PR.
5. Unless the user asks for it explicitly, skip the 10-run stability probe and report the last known status instead.

Report one line per language (one line for a suite-only repo), then findings:

```
🟢 python   12/12 deps exercised, 34% coverage, 22s testsuite, AGENTS.md docs OK, CI OK
🔴 go       2/9 deps exercised (libpulse, go-retryablehttp), coverage 4%, no AGENTS.md docs, not in CI
    - libpulse, go-retryablehttp: no test touches their real usage paths
    - coverage 4% < 10%
    - testsuite 18 min > 15 min (one test hits real network)
```

Overall verdict follows the emoji convention: 🔴 if anything is red, else 🟡 for caveats, else 🟢. Apply fixes only after the user approves them.

## References

Read `references/<language>.md` for the language being worked on — it has the per-language enumeration, coverage, and stability-probe mechanics. Never improvise per-language commands. When a repo introduces a new main language, add `references/<language>.md` following the structure of the existing ones. A suite-only repo has no language reference: its command comes from AGENTS.md or the repo's own tooling.
