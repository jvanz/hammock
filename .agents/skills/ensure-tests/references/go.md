# Go reference

## Enumerate direct dependencies

In `go.mod`: every `require` line without the `// indirect` comment. `tool` directives are build tooling and excluded. Stdlib needs no tests.

If a dependency is in `go.mod` but no longer imported by any source file, report it as a finding (stale requirement) rather than writing a test for it.

Framework: `go test` (stdlib) — no test framework install needed.

## Testsuite and coverage

```sh
go test ./...
go test -coverpkg=./... -coverprofile=cover.out ./... && go tool cover -func=cover.out
```

- Use `-coverpkg=./...`: without it, Go only measures packages that contain test files, so untested packages go uncounted and the number looks better than reality — with the flag they count as 0% in the denominator, which is the honest reading of the coverage floor.
- Total is the `total:` line of `go tool cover -func`. Excludes vendored and generated code (mark generated files with a ` Code generated ... DO NOT EDIT.` header, which Go's coverage already ignores).

## Interaction tests

Minimal shape — call the dependency's public API and assert:

```go
func TestRetryBackoff(t *testing.T) {
    c := retryablehttp.NewClient()
    if c.RetryWaitMin <= 0 {
        t.Fatal("expected positive default backoff")
    }
}
```

Hermetic replacements for common I/O dependencies:

- HTTP clients/servers → `httptest.NewServer` / `httptest.NewRecorder` (stdlib).
- Databases → SQLite/driver pointed at a temp file or in-memory DB; interfaces faked with simple in-memory structs.
- Redis, queues, object storage → lightweight local fakes or the driver against an embedded server.
- Filesystem → `t.TempDir()`.
- Time → inject a clock interface or use `time.Sleep`-free designs; avoid real sleeps in testsuite tests.

Prefer one test per uncovered dependency calling the deepest realistic API that needs no infrastructure.

## Stability probe

`-count` reruns the tests without recompiling:

```sh
go test -count=10 ./...
```

Flaky findings: usually map iteration order, `t.Parallel()` races, ports, or timing — seed maps deterministically, use `t.TempDir()`, pick free ports via listeners on `:0`. Flaky tests get fixed, not skipped — a skipped testsuite test counts as uncovered, both for the dependency it exercised and for the coverage floor; never leave red.
