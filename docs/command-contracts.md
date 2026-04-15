# Gitnix Command Contracts

Date: April 15, 2026
Status: v1 contract (MVP)

## Contract Principles

1. Commands must be deterministic for the same inputs and repository state.
2. Mutating commands must be interruption-safe and recoverable.
3. Automation behavior must not depend on interactive prompts.
4. Human-readable output and machine-readable output must remain consistent in meaning.

## Global Flags

1. `--json`: emit JSON envelope output to stdout.
2. `--dry-run`: print planned actions without mutating state.
3. `--no-color`: disable ANSI output.
4. `--quiet`: suppress progress lines and only emit final result.
5. `--allow-dirty`: permit mutation in dirty working trees for commands that normally block.

## Exit Codes

| Code | Meaning | Automation Action |
| --- | --- | --- |
| 0 | Success | Continue pipeline |
| 2 | Invalid usage or arguments | Fix invocation |
| 3 | Preconditions failed | Resolve environment or repo state and retry |
| 4 | Network or authentication error | Retry with backoff or re-authenticate |
| 5 | Git execution failure | Inspect stderr and fail job |
| 6 | Interrupted transaction detected | Run recover or rollback flow |

## JSON Envelope

All JSON-enabled commands return the same top-level shape:

```json
{
  "ok": true,
  "command": "focus",
  "version": "0.1.0",
  "repo_root": "/path/to/repo",
  "duration_ms": 1234,
  "data": {},
  "error": null
}
```

Rules:

1. `ok` is always present.
2. `data` is always present; use `{}` when empty.
3. `error` is null on success, object on failure.
4. Failure envelope includes `error.code`, `error.message`, and `error.hint`.

## Command Contracts

### `gitnix init`

Purpose:

1. Create a new clone configured for partial and sparse workflows.

Preconditions:

1. Target directory does not already contain a Git repository.
2. Git version is supported.

Mutations:

1. Creates local clone.
2. Applies partial clone filter and initial sparse settings.
3. Persists local profile state.

Idempotency:

1. Not idempotent in the same destination path.
2. Safe to rerun in a new destination path.

JSON `data` fields:

1. `clone_mode`
2. `default_branch`
3. `sparse_paths`
4. `git_version`

### `gitnix migrate`

Purpose:

1. Convert existing full clone to lean workflow settings.

Preconditions:

1. Repository exists and is valid.
2. No active operation lock.
3. Clean worktree unless `--allow-dirty` is set.

Mutations:

1. Optionally narrows fetch behavior.
2. Enables sparse checkout profile.
3. Writes transaction journal before each mutation stage.

Rollback contract:

1. Restore previous fetch settings.
2. Disable sparse settings and repopulate worktree.

JSON `data` fields:

1. `previous_fetch_mode`
2. `new_fetch_mode`
3. `sparse_enabled`
4. `rollback_available`

### `gitnix focus`

Purpose:

1. Set sparse focus paths and dependency-expanded package selection.

Preconditions:

1. Repository is initialized.
2. Sparse checkout is available in current Git version.

Mutations:

1. Updates sparse path set.
2. Updates profile default focus set.

Dependency expansion behavior:

1. Parse workspace packages.
2. Expand local dependencies by scope (`runtime`, `build`).
3. `build` is the default scope.

Verification behavior:

1. `gitnix focus --verify` returns missing local dependency paths without mutation.

JSON `data` fields:

1. `requested_paths`
2. `expanded_paths`
3. `dep_scope`
4. `changed`

### `gitnix doctor`

Purpose:

1. Diagnose compatibility, clone mode, sparse state, branch mode, and pending transactions.

Preconditions:

1. Can run inside or outside a Git repo.

Mutations:

1. None by default.
2. Optional `--fix` mode performs explicit safe remediations.

JSON `data` fields:

1. `checks`
2. `summary`
3. `fixes_available`

### `gitnix branches fetch`

Purpose:

1. Fetch one remote branch on demand without broad wildcard tracking.

Preconditions:

1. Remote is reachable.
2. Branch name is provided.

Mutations:

1. Fetches one branch ref.
2. Optional local tracking branch creation when explicitly requested.

JSON `data` fields:

1. `remote_branch`
2. `local_branch`
3. `tracking_created`

## Interruption and Recovery Contract

1. Every mutating command creates a transaction journal before first mutation.
2. Journal includes command, timestamp, planned actions, and rollback targets.
3. If command exits unexpectedly, next mutating command returns exit code 6 and recovery guidance.
4. `gitnix doctor --fix` can trigger `recover` or `rollback` flows.

## Compatibility Contract

1. Minimum supported Git version is 2.38.0.
2. On unsupported versions, commands return exit code 3 with clear upgrade hint.
3. Unsupported features are never silently skipped.

## Backward Compatibility Policy

1. Top-level JSON envelope fields are stable for all v0.1.x releases.
2. New optional fields may be added to `data`.
3. Existing field names and exit code semantics do not change in patch releases.
