# How We Write Go

Librarian follows standard idiomatic Go. For general Go conventions, refer to:

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Test Comments](https://go.dev/wiki/TestComments)
- [Google's Go Style Guide](https://google.github.io/styleguide/go/decisions)
- [Idiomatic Go](https://dmitri.shuralyov.com/idiomatic-go)

This guide documents **Librarian-specific conventions** and recurring review
preferences.

## Naming, Spelling, and Comments

- **Capitalization:** Lowercase all letters of unexported multi-capital brands
  (`oauthToken`, `githubClient`, not `oAuthToken`, `gitHubClient`).
- **Collection names:** Use singular names for collection folders/packages
  (`example/`, `image/`, not `examples/`, `images/`).
- **Spelling:** Follow [Go Wiki Spelling](https://go.dev/wiki/Spelling)
  (`unmarshaling`, `marshaling`, `canceled`).
- **Package names:** Keep them short, descriptive, and non-redundant
  (`git.ShowFile`, `client.New`; avoid `common`, `helper`, `util`).
- **Doc comments vs. body comments:** Every exported symbol needs a doc comment
  explaining *what* it does and its contract. Put implementation details,
  historical context, or external-tool workarounds (with an issue link) inside
  the function body, not in the doc comment.
- **Explain "why":** Comment non-obvious decisions, workarounds, or complex
  type/generic manipulations; skip comments on obvious logic. Always include a
  single space after `//`.

## Writing Go

- **Errors:**
  - Prefer `errors.Is(err, fs.ErrNotExist)` over `os.IsNotExist` or
    `os.ErrNotExist`.
  - Check `err != nil` explicitly; do not combine `err == nil` with other
    conditions, and do not add redundant `err != nil` guards before `errors.Is`
    or `errors.AsType`.
  - Export and document sentinel errors returned by public functions so callers
    can match them with `errors.Is`.
  - Place `%w` at the end of `fmt.Errorf` for operational context, or at the
    front when wrapping a sentinel error. Do not wrap errors that are already
    descriptive with redundant generic prefixes.
- **Explicit mutations:** When a function mutates a pointer parameter, return
  the modified value (`func UpdateConfig(cfg *Config) (*Config, error)`) so the
  mutation is visible at call sites.
- **Control flow & declarations:** Prefer early returns and `continue` over
  unnecessary `else` blocks. Group consecutive `var`/`const` declarations. Use
  modern octal literals (`0o644`), `slices`/`maps` stdlib helpers, and
  `runtime.GOMAXPROCS(0)` (not `runtime.NumCPU()`).
- **Determinism & I/O:** Sort map keys before iterating when producing generated
  code, user output, or aggregated errors. Prefer `os.WriteFile` for complete
  files (or check `Close()` via named returns), and avoid rewriting unchanged
  files.
- **Constants & signatures:** Name unexplained numeric limits or paths as
  constants; remove unused parameters and avoid passing constant options into
  internal helpers.
- **Tooling & codegen:** Extend existing tool packages (`composer`, `pnpm`,
  `pip`) rather than adding ad-hoc `exec.Command` calls. Keep large foreign-code
  templates in `.gotmpl` files or package-level constants rather than inline
  formatted strings in Go logic. Split large files by cohesive sub-concern.

## Writing Tests

- **Standard helpers:** Always use `t.Context()` (never `context.Background()`),
  `t.TempDir()`, `t.Chdir()`, and `t.Cleanup()`.
- **Failure messages:** Pass errors directly to `t.Fatal(err)` / `t.Error(err)`
  unless adding context not already in the error.
- **Diffs (`cmp.Diff`):** Use `google/go-cmp/cmp` (never `reflect.DeepEqual`) in
  `want, got` order with this exact message format:

  ```go
  if diff := cmp.Diff(want, got); diff != "" {
  	t.Errorf("mismatch (-want +got):\n%s", diff)
  }
  ```

- **Table-driven tests:**
  - Use an unnamed inline slice: `for _, test := range []struct { ... }{ ... }`.
  - Always name the loop variable `test` (not `tt` or `tc`).
  - Use `got`, `want`, and `gotErr` consistently.
  - Run subtests with `t.Run(test.name, ...)` and initialize mutable state
    inside `t.Run`.
  - Avoid boolean flags in test structs when zero-values (e.g., `wantErr != nil`)
    express the same condition.
  - Skip table boilerplate when there is only a single test case.

  ```go
  func TestTransform(t *testing.T) {
  	for _, test := range []struct {
  		name  string
  		input string
  		want  string
  	}{
  		{"uppercase", "hello", "HELLO"},
  		{"empty", "", ""},
  	} {
  		t.Run(test.name, func(t *testing.T) {
  			got := Transform(test.input)
  			if diff := cmp.Diff(test.want, got); diff != "" {
  				t.Errorf("mismatch (-want +got):\n%s", diff)
  			}
  		})
  	}
  }
  ```

- **Error tests:** Split error cases into separate `TestXxx_Error` functions and
  verify them with `errors.Is` or `errors.AsType[E]`, not error-string matching.
- **Parallelism:** Use `t.Parallel()` for large or I/O-bound subtests, not
  millisecond-level unit tests or tests using `t.Chdir()` / shared process state.
- **Expectations & hermeticity:** Hardcode static `want` literals (use raw
  backtick strings for multi-line expectations) instead of computing them via
  production helpers. Keep tests hermetic within their own package or
  `testdata/`.
- **Layout & shared helpers:** Put `TestXxx` functions at the top of `*_test.go`
  files and helpers at the bottom. Reuse `internal/testhelper` and existing
  package test builders (such as `api.NewTest*` in `internal/sidekick/api/test.go`).

## Logging

- Use `log/slog` (configured with a text handler on `os.Stderr`; default
  `slog.LevelWarn`, `-v`/`--verbose` enables `slog.LevelDebug`).
- Return errors from nested helpers rather than logging and returning empty
  values. Log at boundaries with consistent structured key-value pairs (e.g.,
  `slog.Warn("missing version, defaulting to 0.1.0", "api", api, "error", err)`).

## Package-Specific Rules

- **`internal/config`:** Pure 1:1 data structs and constants mirroring
  `librarian.yaml`. Do not add functions or methods to this package.
