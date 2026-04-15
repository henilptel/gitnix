# Changelog

All notable changes to this project will be documented in this file.

This format follows Keep a Changelog principles and uses semantic versioning.

## [Unreleased]

### Added

1. Hard-MVP execution plan with measurable Definition of Done.
2. Safety model with lock, transaction journal, and recovery contract.
3. Explicit command automation contract split into dedicated documentation.
4. Version-wise roadmap for feature delivery.
5. Concise M0-M1 Go bootstrap plan with strict separation of concerns and Option A stack choices.
6. Initial Go implementation scaffold with layered architecture (`cmd`, `cli`, `usecase`, `domain`, `ports`, `infra`, `ui`).
7. Core command scaffolds: `gitnix init`, `gitnix migrate`, `gitnix focus`, `gitnix doctor`, `gitnix branches fetch`.
8. Native git runner, worktree-safe lock/journal path handling, atomic journal writes, and transaction helper for mutating commands.
9. Baseline unit tests and cross-platform CI workflow.
10. Interactive full-screen terminal dashboard that launches by default on `gitnix`.
11. Interactive action input flow in dashboard for repo URL, branch, folders/files, remote, tracking, and related command parameters.
12. `gitnix init` live execution path for clone + sparse-checkout setup when dry-run is off.

### Changed

1. Delivery approach from day-by-day task list to milestone gates with exit criteria.
2. CLI name standardized from `glean` to `gitnix` across planning documentation.
3. Repository now includes `README.md`, `CONTRIBUTING.md`, and `docs/development.md` to enforce development workflow and coding boundaries.
4. `gitnix init` command now supports `--dir` and `--paths` flags for destination and sparse selection.

## [0.1.0] - Planned

### Added

1. `gitnix init` for new partial+sparse clones.
2. `gitnix migrate` for existing full-clone conversion with rollback.
3. `gitnix focus` with pnpm dependency-aware expansion and verify mode.
4. `gitnix doctor` for compatibility and health checks.
5. `gitnix branches fetch` for explicit one-branch fetch.
6. Stable non-interactive JSON envelope and exit code contract.
