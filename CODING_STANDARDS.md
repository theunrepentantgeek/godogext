# Coding standards

## Development workflow

- Use Task for development commands, golangci-lint for static analysis,
  gofumpt for formatting, and `go fix` for modernisation. Check tasks are
  read-only; fix tasks are explicit. See `Taskfile.yml` for current commands.

- Use Gomega with a dot import for all Go test assertions. Initialize it as
  `g := NewWithT(t)` before using `g.Expect`. Use `map[string]struct{...}`
  for table-driven cases.

- Organize unit tests as arrange, act, assert. End each test with one logical
  assertion; split independent behaviors into separately named tests or
  subtests. Setup checks may fail early to make the assertion safe.

- Use `github.com/rotisserie/eris` to wrap errors with context.

- Prefer straightforward statements and well-named local variables over dense,
  nested expressions. Do not avoid locals to reduce line count. Define complex
  callbacks separately, execute operations before handling or asserting their
  results, and explicitly check `err != nil` before wrapping errors.

- Put parameter lists with more than two parameters on multiple lines. Repeat
  each parameter's type rather than grouping same-typed parameter names.

- Generally construct struct literals in well-named local variables before
  using them in complex expressions, such as function arguments, append calls
  or nested initializers. Keep construction separate from use for clarity.
  Idiomatic `map[string]struct{...}` table tests are an exception: keep their
  case literals inline.
