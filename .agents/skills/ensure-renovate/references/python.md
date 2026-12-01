# Python reference

## Managers

Pick by the files the repo has; all are on by default except `pip-compile`:

| Files | Manager |
|---|---|
| `pyproject.toml` (`[project]`, plus `uv.lock`, `pdm.lock`, hatch) | `pep621` |
| `pyproject.toml` with `[tool.poetry]`, `poetry.lock` | `poetry` |
| `Pipfile`, `Pipfile.lock` | `pipenv` |
| `requirements*.txt` | `pip_requirements` |
| `setup.py` / `setup.cfg` | `pip_setup` / `setup-cfg` |
| `.python-version` | `pyenv` |
| output of `pip-compile` / `uv pip compile` | `pip-compile` |

- `pip_requirements` only matches file names like `requirements.txt`, `requirements-dev.txt`, `dev-requirements.txt`. A `requirements/` directory of `*.txt` files is silently untracked: add its pattern to `pip_requirements.managerFilePatterns`.
- Compiled requirements (`.in` → `.txt`) need the `pip-compile` manager, which matches nothing by default: set `"pip-compile": { "managerFilePatterns": ["/(^|/)requirements\\.txt$/"] }` (the compiled `.txt`, not the `.in`). It reads the command from the file header, so files must be generated with the default header and all sources passed explicitly.
- `actions/setup-python`'s `python-version:` input is tracked by the `github-actions` manager; `python:<version>` images by `dockerfile`.

## Ranges and lockfiles

For `pep621` and `poetry`, Renovate's default `rangeStrategy` (`auto`) resolves to `replace`: it only acts when a release falls *outside* the declared range. With `requests>=2.28` and a lockfile, newer `requests` releases never reach the lockfile. When a lockfile exists, add:

```json
{
  "packageRules": [
    {
      "description": "Bump locked versions within declared ranges too",
      "matchManagers": ["pep621", "poetry"],
      "rangeStrategy": "update-lockfile"
    }
  ],
  "lockFileMaintenance": { "enabled": true }
}
```

`lockFileMaintenance` refreshes transitive pins weekly, which no per-dependency update does; it automerges with everything else. Libraries keep ranges in `[project] dependencies` for their consumers; applications pin exactly (`==`) in requirements files, where Renovate bumps the pin.

## Gotchas

- Package names are normalized (`Some_Package` → `some-package`): write `matchPackageNames` in normalized form.
- Private indexes from `requirements.txt` `--index-url` or `pyproject.toml` sources are used automatically; credentials go in `hostRules`.
