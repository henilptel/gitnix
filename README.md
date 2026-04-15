# Gitnix

Gitnix is a Git-native CLI for working efficiently in very large repositories using partial clone, sparse checkout, and branch-on-demand workflows.

## Status

Bootstrap implementation in progress (`v0.1.0` foundation).

## Stack

1. Go + Cobra for CLI surface.
2. Bubble Tea ecosystem for interactive flows.
3. Zerolog for structured logging.
4. Native `git` subprocess execution for compatibility.
5. Cross-platform file locking and transaction journals for safety.

## Development

```bash
make fmt
make vet
make test
make build
```

## Quick Start

Build and run directly from the repository:

```bash
make build
./bin/gitnix
```

Or run without building a binary:

```bash
go run ./cmd/gitnix
```

`gitnix` now opens an interactive full-screen terminal dashboard by default.

The dashboard now asks for command inputs (repo URL, branch, folders/files, remote, tracking, etc.) before execution.

Dashboard keybindings:

1. `j`/`k` or arrow keys: move selection.
2. `enter`: run selected action.
3. `1`..`6`: quick-select action.
4. `d`: toggle dashboard dry-run mode.
5. `b`: return from result view to menu.
6. `q`: quit.
7. In input mode: type values, `enter` to continue, `backspace` to edit, `esc`/`b` to cancel.

## Manual Testing

Recommended smoke-test sequence (non-destructive):

```bash
go run ./cmd/gitnix
go run ./cmd/gitnix doctor --json
go run ./cmd/gitnix focus --paths packages/mobile-app,packages/sdk --verify --json
go run ./cmd/gitnix migrate --dry-run --json
go run ./cmd/gitnix branches fetch --branch main --dry-run --json
go run ./cmd/gitnix init --repo https://example.com/repo.git --branch main --dir repo-lean --paths packages/mobile-app,packages/sdk --dry-run --json
```

What to check:

1. Running `gitnix` without subcommands opens the interactive dashboard.
2. Dashboard actions execute and return readable result payloads in the right panel.
3. Every command returns the JSON envelope with `ok`, `command`, `data`, and `error`.
4. `focus --verify` returns `changed: false` and normalized `expanded_paths`.
5. Dry-run commands report plan data and do not mutate repository state.

Interactive real-life workflow test:

1. Run `go run ./cmd/gitnix`.
2. Select `Initialize Lean Clone`.
3. Provide repo URL, branch name, destination folder, and sparse folders/files.
4. Keep dry-run ON first to validate plan output.
5. Toggle dry-run OFF and run again to execute clone+sparse setup.
6. Select `Fetch Specific Branch` and provide only the branch you need (for large branch sets).

Safe mutating test in this repository:

```bash
go run ./cmd/gitnix migrate --json
ls -la .git/gitnix/txn
```

Expected result:

1. `migrate` returns a `transaction_id`.
2. A matching journal file exists in `.git/gitnix/txn/` with `status: completed`.

Notes:

1. `branches fetch` without `--dry-run` requires a configured remote and reachable branch.
2. `init` performs real clone+sparse execution when dry-run is OFF.
3. `focus` and `migrate` are still scaffold-level and will be expanded in next iterations.

## Commands (Scaffold)

1. `gitnix init`
2. `gitnix migrate`
3. `gitnix focus`
4. `gitnix doctor`
5. `gitnix branches fetch`
