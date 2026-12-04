# Go

Toolchain step for the fix job, copied from the testsuite job (pin per `ensure-renovate`):

```yaml
      - uses: actions/setup-go@<SHA> # <TAG>
        with:
          go-version-file: go.mod
```

`.github/hammock/ci-fix.json`. Set `writable` to the directories with Go source, and `pullRequest.label` to a label that exists:

```json
{
  "version": 1,
  "checkout": {
    "writable": ["<source dir>"],
    "protected": [
      { "glob": "**/go.mod", "reason": "dependencies are maintained by Renovate; propose the change in a comment instead" },
      { "glob": "**/go.sum", "reason": "the checksums follow go.mod; they must not change on their own" },
      { "glob": "**/Makefile", "reason": "the build files are maintained by people; propose the change in a comment instead" }
    ]
  },
  "sandbox": {
    "groups": ["go_runtime", "go_runtime_linux"],
    "read": ["/opt/hostedtoolcache"],
    "caches": ["$HOME/go/pkg"],
    "created": ["$HOME/.cache/go-build"],
    "env": ["GOROOT", "GOPATH", "GOFLAGS", "GOTOOLCHAIN"],
    "domains": ["proxy.golang.org", "sum.golang.org"]
  },
  "pullRequest": {
    "label": "<label>",
    "titlePrefix": "fix:",
    "signoff": false,
    "author": { "name": "<bot name>", "email": "<bot email>" }
  }
}
```

Add `$HOME/.cache/golangci-lint` to `caches` when the testsuite job runs golangci-lint. A `go.mod` that changes the `go` line needs `proxy.golang.org` and `storage.googleapis.com` for the toolchain download.
