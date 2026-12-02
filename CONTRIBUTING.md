# Contributing to Pedantigo AI

Pedantigo AI is a type-safe LLM agent framework for Go, built on
[Pedantigo](https://github.com/Pedantigo/pedantigo). The design and build order are in
[ROADMAP.md](ROADMAP.md).

## Prerequisites

- Go 1.23 or later (see `go.mod`)
- `goimports` (used by `make fmt`)
- `golangci-lint` v2 (used by `make lint`; the config is `.golangci.yml`)
- `pre-commit` (runs the commit hooks)
- `go-junit-report` (only for the `test-ci` and `test-ci-cov` targets)

## Setup

```bash
# Clone
git clone git@github.com:Pedantigo/pedantigo-ai.git
cd pedantigo-ai

# Install dependencies
make install

# Install the git hooks
pre-commit install

# Verify setup (lint + tests)
make check
```

## Development

```bash
make help           # Show all commands
make build          # Build
make test           # Run tests (race detector on)
make test-run RUN=TestName   # Run one test or pattern (also PKG=./path TIMEOUT=5m)
make test-coverage  # Tests with coverage report and 85% gate
make fmt            # Format code (goimports + gofmt)
make vet            # Run go vet
make lint           # Run golangci-lint
make check          # lint + test
make pre-commit     # fmt + vet + test-coverage (does not run lint)
```

## Commit Hooks

`pre-commit install` registers the hooks in `.pre-commit-config.yaml`. On each commit
they run, in order: gitleaks, go-fmt, `make vet`, `make lint`, `make build` and
`make test-coverage`. To skip them once, use `git commit --no-verify`.

## Code Style

- Run `make fmt` before committing.
- Follow the testing rules in [TESTING.md](TESTING.md).
- Coverage: `make test-coverage` fails below 85%, and CI fails below 90%.
- Follow existing patterns in the codebase.

## Pull Requests

1. Fork and create a feature branch.
2. Write tests for new functionality (see [TESTING.md](TESTING.md)).
3. Run `make check` and `make test-coverage`.
4. Open a PR with a clear description.

## CI/CD

`.github/workflows/ci.yml` runs on every push to `main` and every PR to `main`. It runs
the pre-commit checks, the tests with coverage, and a coverage report. On `main` it also
updates a coverage badge stored in a GitHub Gist.

### Coverage Badge Setup (Maintainers)

The badge step in `ci.yml` needs two repo secrets. Set them up once:

1. Create a public GitHub Gist (can be empty)
2. Copy the Gist ID from the URL: `gist.github.com/username/GIST_ID`
3. Create a Personal Access Token with `gist` scope
4. Add repo secrets:
   - `GIST_TOKEN` - Your PAT
   - `GIST_ID` - The Gist ID
5. The workflow writes the file `pedantigo-ai-coverage.json` to that Gist. `README.md`
   has no coverage badge yet; add one that reads this file.

## Release Tagging

Releases use semantic versioning: `v{MAJOR}.{MINOR}.{PATCH}`

```bash
# Create annotated tag
git tag -a v0.1.0 -m "Release description"

# Push to remote
git push origin v0.1.0
```

| Version | When |
|---------|------|
| `v0.x.x` | Initial development |
| `v1.0.0` | First stable release |
| Patch (`0.0.x`) | Bug fixes |
| Minor (`0.x.0`) | New features (backward compatible) |
| Major (`x.0.0`) | Breaking changes |

```bash
# Other tag commands
git tag                          # List tags
git show v0.1.0                  # Show tag details
git tag -d v0.1.0                # Delete local tag
git push origin --delete v0.1.0  # Delete remote tag
```
