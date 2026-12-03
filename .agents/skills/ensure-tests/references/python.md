# Python reference

## Enumerate direct dependencies

- Preferred: `[project] dependencies` in `pyproject.toml`, plus the runtime requirements files the project actually installs (`requirements.txt`), if present. Exclude dev/test extras and requirements (`requirements-dev.txt`, `[project.optional-dependencies]` used only for testing, lint/type tooling).
- If packaging metadata is missing, infer from imports in the repo source (e.g. via `import` scanning) and confirm the list with the user.
- Stdlib is never listed; it needs no tests.

Framework: pytest.

## Testsuite and coverage

```sh
python -m pytest tests/ -x -q --cov=<import-name> --cov-report=term-missing
```

- `--cov` needs `pytest-cov`; set it up in dev tooling, not inside the tests.
- Coverage is measured over the repo's own importable package(s), excluding tests, vendored code, and generated files (configure via `.coveragerc` / `[tool.coverage.run] omit` when needed).
- If the repo has no test layout, default to `tests/` with `test_*.py` files.

## Interaction tests

Minimal shape — call the dependency's public API and assert on the result:

```python
import yaml

def test_yaml_roundtrip():
    assert yaml.safe_load(yaml.safe_dump({"a": 1})) == {"a": 1}
```

Hermetic replacements for common I/O dependencies (fake what the dep talks to, not the dep itself):

- HTTP clients (`requests`, `httpx`) → in-process server (`http.server` on loopback via thread) or `httpx.MockTransport`.
- Databases → SQLite (`sqlite3`, or the driver pointed at an in-memory/temp-file DB); `fakeredis` for Redis clients.
- Object storage/cloud SDKs (`boto3`, GCS) → SDK-provided stubs (`botocore.stub.Stubber`) or local fakes (`moto` in-server mode).
- Filesystem-sensitive deps → pytest `tmp_path`.
- Time-dependent deps → `freezegun`/patched clocks.

For each uncovered dependency, one small test is enough — prefer the deepest realistic call its API allows without infrastructure.

## Stability probe

No plugin required:

```sh
for i in 1 2 3 4 5 6 7 8 9 10; do python -m pytest tests/ -q || exit 1; done
```

Flaky findings: often time-, ordering-, or randomness-dependent — pin clocks, sort inputs, use `random.seed`. Flaky tests get fixed, not skipped — a skipped testsuite test counts as uncovered, both for the dependency it exercised and for the coverage floor; never leave red.
