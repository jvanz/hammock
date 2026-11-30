# Go reference

Renovate's `gomod` manager updates `go.mod` and `go.sum`, and runs `go mod vendor` when `vendor/modules.txt` exists. Indirect dependencies are skipped except for vulnerability fixes, which Renovate raises by default.

```json
{
  "postUpdateOptions": ["gomodTidyAll", "gomodUpdateImportPaths"],
  "packageRules": [
    {
      "description": "Go toolchain releases routinely carry security fixes: no soak",
      "matchDepNames": ["go", "golang"],
      "minimumReleaseAge": null
    },
    {
      "description": "Skip pseudo-version (commit) updates of untagged modules, except vulnerability fixes",
      "matchManagers": ["gomod"],
      "matchUpdateTypes": ["digest"],
      "matchJsonata": ["$not($exists(vulnerabilityFixVersion) or $exists(isVulnerabilityAlert))"],
      "enabled": false
    },
    {
      "description": "golang.org/x modules release in sync and go get forces co-updates",
      "matchManagers": ["gomod"],
      "matchPackageNames": ["golang.org/x/**"],
      "groupName": "golang.org/x dependencies"
    }
  ]
}
```

- `gomodTidyAll` runs `go mod tidy` for the updated module and for every module that depends on it through a local `replace`, keeping `go.sum` consistent. Renovate leaves tidying off by default because it can touch unrelated lines; an extra `go.sum` line in a bump PR costs less than a failing build.
- `gomodUpdateImportPaths` rewrites imports on major bumps (`/v2` → `/v3`). Renovate can't vendor major bumps: in vendored repos expect those PRs to fail and need a human.
- Similar sibling modules belong in one group: `go.opentelemetry.io/**`, `github.com/aws/**`, `k8s.io/**` with `sigs.k8s.io/controller-runtime`, `github.com/onsi/ginkgo/v2` with `github.com/onsi/gomega`. Add a group only for families the repo actually uses.

## `go` and `toolchain` directives

Renovate bumps the `toolchain` directive by default and leaves the `go` directive (the minimum supported version) alone. For applications bump `go` with each Go minor release:

```json
{
  "description": "Bump the go directive with minor and major Go releases",
  "matchManagers": ["gomod"],
  "matchDepNames": ["go"],
  "matchDepTypes": ["golang"],
  "allowedVersions": "/^\\d+\\.\\d+\\.0$/",
  "rangeStrategy": "bump"
}
```

For libraries, keep Renovate's default: raising `go` forces it on every consumer.

Go versions outside `go.mod` drift apart from it. `FROM golang:<version>` images and the `go-version:` input of `actions/setup-go` are tracked by default; prefer `go-version-file: go.mod` so CI follows `go.mod`. Values in `ARG`/`ENV` lines or workflow `env:` blocks are invisible: track them with a `customManagers` regex entry using the `golang-version` datasource ([regex manager docs](https://docs.renovatebot.com/modules/manager/regex/)).
