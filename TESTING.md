# Testing Guide for Pedantigo AI Contributors

This guide describes how tests are written and run in Pedantigo AI.

## Table of Contents

1. [Principles](#principles)
2. [Table-Driven Tests](#table-driven-tests)
3. [Naming Conventions](#naming-conventions)
4. [Assertions and Errors](#assertions-and-errors)
5. [Test Organization](#test-organization)
6. [Coverage Requirements](#coverage-requirements)
7. [Commands](#commands)

---

## Principles

- **Table-driven.** Every test with more than one case uses a table and `t.Run`.
- **Offline.** Tests must not need the network or an API key. Use the fake models
  planned for Phase 2 of [ROADMAP.md](ROADMAP.md) (`TestModel`, `FunctionModel`).
  A test that calls a real provider is an integration test: it must skip itself
  unless the provider API key is set.
- **Strict.** Assert the exact outcome (value, error identity, error content), not
  only that "an error happened".
- **Self-contained.** A test defines the types it needs. It does not depend on
  state from another test.

---

## Table-Driven Tests

The pattern used in this repository (see `version_test.go`):

```go
func TestDependencyWiring_PedantigoValidator(t *testing.T) {
	type payload struct {
		Name string `json:"name" validate:"required"`
	}
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid payload - unmarshals and validates", input: `{"name":"ok"}`, want: "ok", wantErr: false},
		{name: "missing required key - returns error", input: `{}`, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validator.Unmarshal[payload]([]byte(tt.input))
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got.Name)
		})
	}
}
```

Rules:

1. **Types outside the table.** Define test structs once, above the table.
2. **Data in the table.** Each row holds the input and the expected result.
3. **One loop.** A single loop runs every row.
4. **Always `t.Run`.** Each row is a subtest with a descriptive name.
5. **Domain names.** Name test types after the domain (`payload`, `Plan`, `Step`), not `Foo` or `TestStruct`.

---

## Naming Conventions

### Test functions

Format: `TestFeatureName_Scenario` (the scenario suffix is optional).

```go
// Good
TestVersion_ReturnsDesignPhasePlaceholder
TestDependencyWiring_PedantigoValidator

// Avoid
TestStuff
TestCase1
```

### Test cases

Format: `"description - expected outcome"`.

```go
{name: "valid payload - unmarshals and validates", /* ... */},
{name: "missing required key - returns error", /* ... */},
```

---

## Assertions and Errors

- Use testify `require` for conditions that stop the test, and `assert` for
  conditions that should not. The `testifylint` linter is enabled in
  `.golangci.yml`, so `make lint` checks testify usage.
- Assert the specific error, not only its existence. Put the expected error in the
  table and compare it with `errors.Is` / `errors.As`:

```go
// Good: checks which error occurred
require.ErrorIs(t, err, tt.wantErr)

// Bad: passes for any failure
require.Error(t, err)
```

- When an error carries structured detail (a field name, a code), assert that
  detail too.

---

## Test Organization

- Tests sit next to the code they test: `foo.go` has `foo_test.go`.
- Use `package <name>` (white-box) for unit tests. Use `package <name>_test` when
  you need to test the public API only.
- Consider splitting a test file when it passes about 1000 lines and has clear
  groups. Keep files together when tests share type definitions or the file is
  under about 600 lines.

---

## Coverage Requirements

| Gate | Where | Minimum |
|---|---|---|
| `make test-coverage` | local, `pre-commit` hook | 85.0% total |
| CI coverage report | `.github/workflows/ci.yml` (`coverage-report.sh ... 90 96`) | 90% total (96% shows a healthy mark) |

Code below the CI minimum fails the CI job. Write tests so the CI number is met,
not only the local one.

**Essential coverage:**

1. Happy path (valid input).
2. Error paths (invalid input, provider failure, validation failure).
3. Edge cases: zero values, `nil`, empty collections, boundary values.
4. Retry and limit behaviour, where it applies.

**Do not over-test:**

- Standard library behaviour (`encoding/json`, and so on).
- Behaviour that belongs to a dependency (pedantigo's own constraints are tested in
  pedantigo). Test that Pedantigo AI *uses* them correctly.
- Several rows that run the same code path.

---

## Commands

All commands run through the `Makefile`.

```bash
make test                       # all tests, race detector on
make test-verbose               # same, verbose output
make test-run RUN=TestName      # one test or pattern (also PKG=./path TIMEOUT=5m)
make test-coverage              # coverage report + 85% gate (writes coverage.html)
make lint                       # golangci-lint
make check                      # lint + test
make pre-commit                 # fmt + vet + test-coverage
```

### Test checklist

- [ ] Table-driven, with `t.Run` subtests
- [ ] Test types defined outside the table
- [ ] Descriptive function and case names
- [ ] Covers the happy path, error paths and edge cases
- [ ] Asserts the specific error, not only that one occurred
- [ ] Runs offline (or skips itself without an API key)
- [ ] `make check` passes
- [ ] `make test-coverage` passes (and the CI minimum of 90% is met)
