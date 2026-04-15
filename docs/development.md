# Gitnix Development Guide

Date: April 15, 2026

## Architecture Rules

Gitnix follows strict separation of concerns:

1. `cmd/`:
   - Process entrypoint only.
2. `internal/cli/`:
   - Argument parsing, command wiring, output formatting, exit code orchestration.
3. `internal/usecase/`:
   - Application workflows and business logic.
4. `internal/domain/`:
   - Contracts, normalized errors, global option models.
5. `internal/ports/`:
   - Interfaces for side effects and infrastructure boundaries.
6. `internal/infra/`:
   - Concrete implementations (git subprocess runner, file lock manager, journal store, logger).
7. `internal/ui/`:
   - Interactive TUI components powered by Bubble Tea.

## Coding Guidelines

1. Keep command handlers thin and orchestration-only.
2. Put command-independent logic in usecase services.
3. Depend on interfaces in usecases, not concrete infra types.
4. Normalize all errors using domain error kinds.
5. Preserve stable JSON output envelope for automation.
6. Keep mutating workflows interruption-safe via lock and journal primitives.

## Testing Strategy

1. Unit tests for domain logic and usecases.
2. Adapter tests for infrastructure correctness.
3. Integration tests for command workflows with fixture repos.
4. Keep core coverage at or above 80 percent.

## Development Workflow

1. Implement tests first for new behavior when practical.
2. Keep changes small and layered.
3. Run local checks before pushing:

```bash
make fmt
make vet
make test
```

4. Ensure CI matrix passes on Linux, macOS, and Windows.

## Current Bootstrap Scope

1. Command scaffolds: `init`, `migrate`, `focus`, `doctor`, `branches fetch`.
2. Global flags: `--json`, `--dry-run`, `--no-color`, `--quiet`, `--allow-dirty`, `--debug`.
3. Core safety mechanisms: lock manager and transaction journal store.
