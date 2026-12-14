# Repository Guidelines

This repository contains a Go 1.22 command-line tool for administering groups on a groups.io server. Use this guide to build, run, contribute, and keep changes consistent.

## Project Structure & Module Organization
- `go/`: Go module root (`module main`).
  - `go/main.go`: CLI entrypoint.
  - `go/groupsclient/`: HTTP client used by the CLI.
  - `go/go.mod`, `go/go.sum`: module metadata.
- Top-level: `README.md`, `LICENSE`, `.envrc`. Tests live next to sources as `_test.go` files.

## Build, Test, and Development Commands
- Build: `cd go && go build .` — compiles the CLI in-module.
- Run (example): `cd go && go run . --baseUrl <url> --srcEmail <email> --srcPass <pass> --cmd srcUserSubs --filter 'k8s-.*'`.
- Test: `cd go && go test ./...` — runs all package tests.
- Vet: `cd go && go vet ./...` — basic static checks.
- Format: `cd go && gofmt -s -w .` — standard Go formatting.
- Deps: `cd go && go mod tidy` — keep module files clean.

## Makefile Usage
- Build: `make build` — outputs `go/groups-admin`.
- Run: `make run ARGS="--baseUrl <url> --srcEmail <email> --srcPass <pass> --cmd srcUserSubs"`.
- Quality: `make test`, `make vet`, `make fmt`, `make tidy`.
- Clean: `make clean` — removes the built binary.
- Help: `make help` — shows common targets and an example.
- Notes: local caches are configured via the Makefile to use `go/.gocache`, avoiding global pollution.

## Coding Style & Naming Conventions
- Formatting: always run `gofmt -s -w .` before pushing.
- Packages: short, lowercase (e.g., `groupsclient`).
- Files: lowercase; tests end with `_test.go`.
- Identifiers: exported `CamelCase`; unexported `camelCase`.
- Errors: return errors with context; avoid panics/exits in library code.

## Testing Guidelines
- Framework: standard `testing` package; prefer table‑driven tests.
- Location: alongside sources (e.g., `go/groupsclient/client_test.go`).
- Scope: add tests when changing `groupsclient` behavior and CLI flag parsing.
- Run: `cd go && go test ./...`.

## Commit & Pull Request Guidelines
- Commits: imperative subject (≤72 chars). Explain rationale in the body.
- Reference issues: `Fixes #123` or `Refs #123`.
- PRs: describe changes, include sample CLI invocations/output, and note any flags or files affected (e.g., `members.psv`). Ensure build, vet, and tests pass.

## Security & Configuration Tips
- Do not commit secrets. Pass credentials via flags (`--srcEmail`, `--srcPass`).
- `.envrc` is for local convenience; never commit secrets to it.
- If adding config, document env var names and read them explicitly in code.
