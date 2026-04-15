# Gitnix v0.1.0 Bootstrap Plan (Option A)

Date: April 15, 2026

## Scope

Build the first working Gitnix CLI in Go with strict separation of concerns using:

1. Cobra for CLI command wiring.
2. Bubble Tea for optional interactive UX shell only.
3. zerolog for structured logging.
4. File locking for single-writer mutation safety.
5. Transaction journaling for recover/rollback.
6. Native git command wrapper (no libgit dependency).

## Architecture and Folder Layout (M0-M1)

```text
gitnix/
  cmd/gitnix/main.go
  internal/
    app/
      bootstrap.go          # DI wiring only
    cli/
      root.go               # Cobra root + global flags
      init_cmd.go
      migrate_cmd.go
      focus_cmd.go
      doctor_cmd.go
      branches_cmd.go
      branches_fetch_cmd.go
    tui/
      app.go                # Bubble Tea views/messages; no business rules
    usecase/
      init/service.go
      migrate/service.go
      focus/service.go
      doctor/service.go
      branches/fetch_service.go
    domain/
      txn/model.go          # journal model, state machine
      profile/model.go
      result/envelope.go
    ports/
      git.go                # git runner interface
      lock.go
      journal.go
      clock.go
    infra/
      gitexec/runner.go     # os/exec wrapper with timeout + stderr capture
      lock/file_lock.go     # .git/gitnix.lock
      journal/store.go      # .git/gitnix/txn/<id>.json
      log/logger.go         # zerolog config
  test/
    unit/
    integration/
      fixtures/
```

Separation rule:

1. `cli` parses args and prints output only.
2. `usecase` orchestrates workflows and exit-code mapping.
3. `domain` holds pure rules and models.
4. `ports` are interfaces.
5. `infra` owns side effects (git, fs, locks, journal, logging).

## Phase Plan (M0-M1)

### M0: Foundation Bootstrap (Day 1-2)

Deliverables:

1. Go module, Cobra root command, global flags (`--json`, `--dry-run`, `--quiet`, `--no-color`).
2. zerolog setup with consistent fields (`command`, `txn_id`, `repo_root`).
3. Git runner abstraction + concrete `os/exec` implementation.
4. File lock implementation at `.git/gitnix.lock`.
5. Journal write/read primitives at `.git/gitnix/txn/<id>.json`.
6. Transaction orchestrator skeleton: `Begin -> Step -> Commit/Rollback`.

Exit criteria:

1. `gitnix --help` works.
2. A no-op mutating use case acquires lock, writes journal, and releases lock.
3. Unit tests pass for git runner, lock, and journal modules.

### M1: Minimal MVP Command Scaffold (Day 3-5)

Deliverables:

1. `gitnix init` scaffold (preflight + plan + dry-run path).
2. `gitnix migrate` scaffold (preconditions + transaction skeleton).
3. `gitnix focus` scaffold (path input + planned sparse mutations).
4. `gitnix doctor` scaffold (git version + repo health + pending txn check).
5. `gitnix branches fetch` scaffold (single-branch fetch wrapper).
6. Stable JSON envelope and exit-code mapping for all above commands.

Exit criteria:

1. Every command returns deterministic JSON shape.
2. Failure classes map to stable exit codes.
3. Integration fixtures validate happy path + interrupted transaction detection.

## Test-First Approach (Initial Modules)

Write tests before implementation in this order:

1. `infra/gitexec`: timeout, stderr capture, exit-code mapping.
2. `infra/lock`: exclusive lock behavior and stale-lock handling.
3. `infra/journal`: atomic create/read/update semantics.
4. `usecase/txn`: rollback invoked on injected mid-step failure.
5. Command use cases (`init`, `migrate`, `focus`, `doctor`, `branches fetch`) with mocked ports.
6. CLI contract tests for JSON envelope + exit codes.

Target for bootstrap: >= 80% coverage on `internal/usecase`, `internal/domain`, and safety-critical `infra` modules.

## Validation Commands

```bash
gofmt -w .
go vet ./...
go test ./... -race -coverprofile=coverage.out
go test ./test/integration/... -count=1
```

## Risks and First-Week Priorities

Top risks:

1. Locking and journal edge cases across OS/filesystems.
2. Git behavior drift between minimum supported and latest versions.
3. Business logic leaking into Cobra/Bubble Tea layers.
4. Incomplete rollback metadata during partial failure.

First-week priorities:

1. Lock + journal correctness before feature depth.
2. Shared command contract (JSON envelope + exit codes) implemented once and reused.
3. Minimal end-to-end flow for all five commands (even if scaffold-level behavior).
4. Integration fixture repo setup for interruption/recovery regression tests.
