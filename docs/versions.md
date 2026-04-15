# Gitnix Version Roadmap

Date: April 15, 2026

## Versioning Policy

1. Semantic versioning for CLI behavior and output contracts.
2. `0.1.x` focuses on hard MVP stability.
3. New adapters and major UX changes are minor-version upgrades.

## v0.1.0 Hard MVP (Target)

Goals:

1. Fast new clone path with partial and sparse setup.
2. Existing full-clone migration path with rollback.
3. Focus management with pnpm dependency expansion.
4. Doctor diagnostics and compatibility checks.
5. Minimal branch on-demand fetch helper.
6. Stable non-interactive contract with JSON output and exit codes.

Included Features:

1. `gitnix init`
2. `gitnix migrate`
3. `gitnix focus`
4. `gitnix doctor`
5. `gitnix branches fetch`

Deferred from v0.1.0:

1. Worktree lifecycle orchestration commands.
2. Interactive branch browser.
3. Adapters for npm, Yarn, Nx, Turborepo.

## v0.1.x Stabilization Line

Goals:

1. Performance tuning and reliability hardening.
2. Better diagnostics and error hints.
3. Contract-safe enhancements only.

Likely Additions:

1. Additional doctor checks.
2. Better focus verification diagnostics.
3. Expanded CI matrix and fixture coverage.

## v0.2.0 Branch and Worktree UX

Goals:

1. Complete branch workflows beyond fetch helper.
2. Introduce worktree create/list/switch/prune orchestration.
3. Keep all operations explicitly safe and recoverable.

Candidate Features:

1. `gitnix branches list`
2. `gitnix branches track`
3. `gitnix worktree create`
4. `gitnix worktree list`
5. `gitnix worktree prune`

## v0.3.0 Adapter Expansion

Goals:

1. Extend monorepo adapter model beyond pnpm.
2. Keep command contract consistent across adapters.

Candidate Adapters:

1. npm workspaces
2. Yarn workspaces
3. Nx
4. Turborepo

## v1.0.0 Graduation Criteria

1. Proven stability on Linux, macOS, and Windows.
2. Recovery model validated in real team usage.
3. Stable command contracts documented and adoption-ready.
4. End-user docs, migration guides, and troubleshooting complete.
