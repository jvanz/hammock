# Perl reference

## Enumerate direct dependencies

- Declared dependencies: `cpanfile`, `Makefile.PL`/`Build.PL` `PREREQ_PM`, or packaging metadata (`Requires: perl(...)` in RPM spec files), plus the `use`/`require` lines of the repo's own modules and scripts (`grep -hE '^\s*(use|require) +[A-Z]'`).
- Exclude core modules (POSIX, Data::Dumper, Fcntl, Digest::*, Getopt::*, File::*, Storable, Socket, ...) and test-only modules (Test::More, Devel::Cover).
- A dependency declared but never loaded by any module is a finding. Optional dependencies loaded with `eval { require ... }` need a test for both the present and the absent case when feasible.

Framework: `Test::More` with `prove`.

## Testsuite and coverage

```sh
prove -I. t/
```

Coverage with Devel::Cover (only files that were loaded are reported, so the number is an upper bound):

```sh
HARNESS_PERL_SWITCHES='-MDevel::Cover=-db,/tmp/cover_db' prove -I. t/
cover -report text /tmp/cover_db
```

Executable scripts without a `.pm` extension are not loadable by tests. Dependencies used only there cannot be exercised by module tests; report them as a gap.

## Interaction tests

- Follow the repo's `t/` layout and naming.
- Databases -> DBD::SQLite in a `File::Temp::tempdir`.
- Sockets and descriptors -> `socketpair(AF_UNIX, ...)`.
- TLS -> a context built with a throwaway key and certificate generated inside the test (`openssl req -x509`), skipped when the `openssl` tool is missing.
- Some modules define accessors in `INIT` blocks (for example Socket::MsgHdr). Load them at compile time with `BEGIN { use_ok(...) }`, not with a runtime `require_ok`.

## Stability probe

```sh
for i in 1 2 3 4 5 6 7 8 9 10; do prove -I. t/ || exit 1; done
```

Perl suites usually run in seconds, so this is cheap to do locally.
