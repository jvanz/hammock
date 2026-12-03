# Ruby reference

## Enumerate direct dependencies

- `Gemfile` entries (`gem '...'`) in the runtime groups. Exclude test frameworks and helpers (rspec, minitest, capybara, webmock, vcr, factory_bot, simplecov, ...), linters (rubocop, ...), debugging tools, and asset/build tooling.
- Transitive gems from `Gemfile.lock` are never listed.
- Gems in groups that the test environment does not load (e.g. a `:production` group) cannot be exercised; report them as a gap.

Framework: RSpec (or Minitest when the repo already uses it). Use the one the repo has.

## Classify actual usage (measure, do not guess)

Method-level coverage of gem code during the testsuite. Keep these helper files outside the repo's tracked files.

```ruby
# gemcov_start.rb, loaded via RUBYOPT=-r/path/gemcov_start.rb
require 'coverage'
Coverage.start(lines: true, methods: true) unless Coverage.running?
```

```ruby
# gemcov_rspec.rb, loaded via: rspec -r /path/gemcov_rspec.rb
require 'coverage'
require 'json'
RSpec.configure do |c|
  c.before(:suite) { Coverage.result(stop: false, clear: true) } # drop load-time execution
  c.after(:suite) do
    gems = Hash.new { |h, k| h[k] = { 'methods' => 0, 'called' => 0 } }
    Coverage.peek_result.each do |file, data|
      m = file.match(%r{/gems/([^/]+)-(\d[^/]*)/}) or next
      next unless data.is_a?(Hash) && data[:methods]
      data[:methods].each_value { |n| gems[m[1]]['methods'] += 1; gems[m[1]]['called'] += 1 if n.to_i > 0 }
    end
    File.write(ENV.fetch('GEMCOV_OUT', '/tmp/gemcov.json'), JSON.pretty_generate(gems))
  end
end
```

A gem with `called == 0` is not exercised. Caveats:
- Gems that define methods through string `eval` report 0 methods; verify by reading the code.
- Gems whose real service is replaced by a mock or spy also report 0. Add a test through the real client with HTTP stubbed (WebMock), or flag the gap when real infrastructure is needed.

## Testsuite and coverage

SimpleCov prints `Line coverage: X / Y (Z%)` at the end of a run. Coverage is per run, so for a sharded testsuite use the highest shard or merge the result sets.

Exclude browser/system tests and anything needing services beyond a database. Measure hermeticity by running with those services stopped.

## Interaction tests

- Call the gem through the path the app uses (service, view, helper) and assert on the result.
- HTTP clients -> WebMock `stub_request`; let the real client build the request.
- Template and view gems -> render the real template or a view spec.
- Message brokers and similar services -> if only a mock is available, record it as a hermeticity exception.

## Stability probe

Repeat the whole testsuite, ideally in CI where runs are independent and free:

```sh
for i in 1 2 3 4 5 6 7 8 9 10; do bundle exec rspec <paths> --format progress || exit 1; done
```

Order dependence is a common flake in Rails suites: random ordering plus autoloading. A constant defined in a file whose name does not match the constant only exists once something else loaded that file. Fix it by moving the constant to a correctly named file, not by skipping the test. Reproduce with a single example: `rspec path/to_spec.rb:LINE`.
